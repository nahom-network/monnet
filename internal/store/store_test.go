package store

import (
	"path/filepath"
	"testing"
	"time"
)

func openTestStore(t *testing.T) *Store {
	t.Helper()
	st, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

func TestAddUsageDailyAndMonthly(t *testing.T) {
	st := openTestStore(t)
	err := st.AddUsage([]UsageAccum{
		{Day: "2026-11-30", AppKey: "chrome", App: "Chrome", Path: "/usr/bin/chrome", RxBytes: 100, TxBytes: 50},
		{Day: "2026-12-01", AppKey: "chrome", App: "Chrome", Path: "/usr/bin/chrome", RxBytes: 1000, TxBytes: 200},
		{Day: "2026-12-01", AppKey: "firefox", App: "Firefox", Path: "/usr/bin/firefox", RxBytes: 300, TxBytes: 100},
		{Day: "2026-12-02", AppKey: "chrome", App: "Chrome", Path: "/usr/bin/chrome", RxBytes: 400, TxBytes: 100},
	}, nil)
	if err != nil {
		t.Fatalf("AddUsage: %v", err)
	}
	// Merge another batch into the same key.
	if err := st.AddUsage([]UsageAccum{
		{Day: "2026-12-01", AppKey: "chrome", App: "Chrome", RxBytes: 50, TxBytes: 25},
	}, nil); err != nil {
		t.Fatalf("AddUsage merge: %v", err)
	}

	day, err := st.DailyApps("2026-12-01")
	if err != nil {
		t.Fatal(err)
	}
	if len(day) != 2 {
		t.Fatalf("daily rows = %d, want 2", len(day))
	}
	if day[0].App != "Chrome" || day[0].RxBytes != 1050 || day[0].TxBytes != 225 || day[0].Total() != 1275 {
		t.Fatalf("unexpected first daily row: %+v", day[0])
	}
	if day[1].App != "Firefox" {
		t.Fatalf("unexpected second daily row: %+v", day[1])
	}

	month, err := st.MonthApps("2026-12")
	if err != nil {
		t.Fatal(err)
	}
	if len(month) != 2 {
		t.Fatalf("month rows = %d, want 2", len(month))
	}
	if month[0].App != "Chrome" || month[0].Total() != 1775 {
		t.Fatalf("unexpected month top: %+v", month[0])
	}
	if month[1].App != "Firefox" || month[1].Total() != 400 {
		t.Fatalf("unexpected month second: %+v", month[1])
	}

	daily, err := st.MonthDaily("2026-12")
	if err != nil {
		t.Fatal(err)
	}
	if len(daily) != 2 || daily[0].Day != "2026-12-01" || daily[0].Total() != 1675 || daily[1].Total() != 500 {
		t.Fatalf("unexpected month daily: %+v", daily)
	}

	sum, err := st.DaySummary("2026-12-01")
	if err != nil || sum.Total() != 1675 {
		t.Fatalf("day summary = %+v err=%v", sum, err)
	}
	sum, err = st.MonthSummary("2026-12")
	if err != nil || sum.Total() != 2175 {
		t.Fatalf("month summary = %+v err=%v", sum, err)
	}
	if _, err := st.MonthSummary("not-a-month"); err == nil {
		t.Fatal("expected invalid month error")
	}
}

func TestEndpointsPruneAndClear(t *testing.T) {
	st := openTestStore(t)
	err := st.AddUsage([]UsageAccum{
		{Day: "2025-01-01", AppKey: "chrome", App: "Chrome", RxBytes: 10, TxBytes: 5},
		{Day: "2026-12-01", AppKey: "chrome", App: "Chrome", RxBytes: 100, TxBytes: 50},
		{Day: "2026-12-02", AppKey: "chrome", App: "Chrome", RxBytes: 200, TxBytes: 60},
	}, []EndpointAccum{
		{Day: "2025-01-01", AppKey: "chrome", App: "Chrome", RemoteIP: "1.1.1.1", RemotePort: 443, Protocol: "TCP", RxBytes: 10, TxBytes: 5},
		{Day: "2026-12-01", AppKey: "chrome", App: "Chrome", RemoteIP: "142.250.72.14", RemotePort: 443, Protocol: "TCP", RxBytes: 70, TxBytes: 20},
		{Day: "2026-12-01", AppKey: "chrome", App: "Chrome", RemoteIP: "142.250.72.14", RemotePort: 443, Protocol: "TCP", RxBytes: 30, TxBytes: 10},
		{Day: "2026-12-02", AppKey: "chrome", App: "Chrome", RemoteIP: "142.250.72.14", RemotePort: 443, Protocol: "TCP", RxBytes: 150, TxBytes: 30},
		{Day: "2026-12-02", AppKey: "firefox", App: "Firefox", RemoteIP: "142.250.72.14", RemotePort: 8443, Protocol: "UDP", RxBytes: 20, TxBytes: 5},
	})
	if err != nil {
		t.Fatal(err)
	}
	eps, err := st.EndpointsForDay("2026-12-01")
	if err != nil {
		t.Fatal(err)
	}
	if len(eps) != 1 || eps[0].RemotePort != 443 || eps[0].RxBytes != 100 || eps[0].TxBytes != 30 {
		t.Fatalf("unexpected day endpoints: %+v", eps)
	}
	monthEps, err := st.EndpointsForMonth("2026-12")
	if err != nil {
		t.Fatal(err)
	}
	if len(monthEps) != 2 {
		t.Fatalf("month endpoints = %d, want 2 (grouped by app/IP/port/protocol)", len(monthEps))
	}

	pruned, err := st.PruneBefore("2026-12-02")
	if err != nil || pruned != 2 {
		t.Fatalf("prune = %d, %v; want 2", pruned, err)
	}
	if eps, _ := st.EndpointsForDay("2025-01-01"); len(eps) != 0 {
		t.Fatalf("old endpoints not pruned: %+v", eps)
	}
	if day, _ := st.DailyApps("2026-12-01"); len(day) != 0 {
		t.Fatalf("old day not pruned: %+v", day)
	}
	if day, _ := st.DailyApps("2026-12-02"); len(day) != 1 {
		t.Fatalf("cutoff day should remain: %+v", day)
	}

	if err := st.ClearAll(); err != nil {
		t.Fatal(err)
	}
	if day, _ := st.DailyApps("2026-12-02"); len(day) != 0 {
		t.Fatalf("clear did not remove usage: %+v", day)
	}
	if eps, _ := st.EndpointsForDay("2026-12-02"); len(eps) != 0 {
		t.Fatalf("clear did not remove endpoints: %+v", eps)
	}
}

func TestHostnameCacheAndRemoteIPs(t *testing.T) {
	st := openTestStore(t)
	err := st.AddUsage(nil, []EndpointAccum{
		{Day: "2026-12-01", AppKey: "chrome", App: "Chrome", RemoteIP: "142.250.72.14", RemotePort: 443, Protocol: "TCP", RxBytes: 10},
		{Day: "2026-12-02", AppKey: "chrome", App: "Chrome", RemoteIP: "142.250.72.14", RemotePort: 443, Protocol: "TCP", RxBytes: 10},
		{Day: "2026-12-02", AppKey: "chrome", App: "Chrome", RemoteIP: "1.1.1.1", RemotePort: 443, Protocol: "TCP", RxBytes: 10},
		{Day: "2026-11-01", AppKey: "chrome", App: "Chrome", RemoteIP: "9.9.9.9", RemotePort: 443, Protocol: "TCP", RxBytes: 10},
	})
	if err != nil {
		t.Fatal(err)
	}
	ips, err := st.RemoteIPsSince("2026-12-01")
	if err != nil {
		t.Fatal(err)
	}
	if len(ips) != 2 || ips[0] != "1.1.1.1" || ips[1] != "142.250.72.14" {
		t.Fatalf("RemoteIPsSince = %v", ips)
	}

	resolvedAt := time.Unix(1_800_000_000, 0).UTC()
	if err := st.SaveHostname("142.250.72.14", "lga25s71-in-f14.1e100.net", resolvedAt); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveHostname("1.1.1.1", "", resolvedAt); err != nil {
		t.Fatal(err)
	}
	// Upsert replaces the previous answer.
	if err := st.SaveHostname("1.1.1.1", "one.one.one.one", resolvedAt.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	cache, err := st.HostnameCache()
	if err != nil {
		t.Fatal(err)
	}
	if len(cache) != 2 {
		t.Fatalf("cache entries = %d, want 2", len(cache))
	}
	if cache["142.250.72.14"].Hostname != "lga25s71-in-f14.1e100.net" || !cache["142.250.72.14"].ResolvedAt.Equal(resolvedAt) {
		t.Errorf("unexpected cache entry: %+v", cache["142.250.72.14"])
	}
	if cache["1.1.1.1"].Hostname != "one.one.one.one" || !cache["1.1.1.1"].ResolvedAt.Equal(resolvedAt.Add(time.Hour)) {
		t.Errorf("unexpected upserted cache entry: %+v", cache["1.1.1.1"])
	}
	// Clearing usage history keeps the DNS cache.
	if err := st.ClearAll(); err != nil {
		t.Fatal(err)
	}
	cache, _ = st.HostnameCache()
	if len(cache) != 2 {
		t.Errorf("ClearAll should keep hostname cache, got %d entries", len(cache))
	}
}
