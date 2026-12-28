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

func TestDomainCache(t *testing.T) {
	st := openTestStore(t)
	seen := time.Unix(1_800_000_000, 0).UTC()
	if err := st.SaveDomain("142.250.72.14", 443, "TCP", "www.google.com", seen); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveDomain("142.250.72.14", 443, "TCP", "www.google.com", seen.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveDomain("142.250.72.14", 0, "", "youtube.com", seen.Add(2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveDomain("140.82.112.3", 443, "TCP", "github.com", seen); err != nil {
		t.Fatal(err)
	}
	// Empty IP/domain observations are ignored.
	if err := st.SaveDomain("", 443, "TCP", "ignored.test", seen); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveDomain("1.1.1.1", 443, "TCP", "", seen); err != nil {
		t.Fatal(err)
	}

	cache, err := st.DomainCache()
	if err != nil {
		t.Fatal(err)
	}
	if len(cache) != 3 {
		t.Fatalf("domain cache rows = %d, want 3: %+v", len(cache), cache)
	}
	// Ordered by IP ascending, then most recently seen first.
	if cache[0].RemoteIP != "140.82.112.3" || cache[0].Domain != "github.com" {
		t.Errorf("unexpected first entry: %+v", cache[0])
	}
	if cache[1].RemoteIP != "142.250.72.14" || cache[1].Domain != "youtube.com" || cache[1].RemotePort != 0 || cache[1].Protocol != "" {
		t.Errorf("unexpected IP-wide entry: %+v", cache[1])
	}
	if cache[2].Domain != "www.google.com" || cache[2].SeenCount != 2 || !cache[2].LastSeen.Equal(seen.Add(time.Minute)) {
		t.Errorf("unexpected upserted entry: %+v", cache[2])
	}
	if cache[2].RemotePort != 443 || cache[2].Protocol != "TCP" {
		t.Errorf("unexpected endpoint fields: %+v", cache[2])
	}
}

func TestClearAllRemovesDomains(t *testing.T) {
	st := openTestStore(t)
	if err := st.AddUsage([]UsageAccum{{Day: "2026-12-28", AppKey: "chrome", App: "Chrome", RxBytes: 1}}, nil); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveDomain("1.1.1.1", 0, "", "one.one.one.one", time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := st.ClearAll(); err != nil {
		t.Fatal(err)
	}
	cache, err := st.DomainCache()
	if err != nil {
		t.Fatal(err)
	}
	if len(cache) != 0 {
		t.Fatalf("ClearAll should clear cached domains, got %+v", cache)
	}
}
