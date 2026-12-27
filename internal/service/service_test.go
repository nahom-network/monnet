package service

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/nahom-network/netpulse/internal/collector"
	"github.com/nahom-network/netpulse/internal/model"
	"github.com/nahom-network/netpulse/internal/store"
)

type fakeCollector struct {
	status collector.Status
}

func (f *fakeCollector) Start(ctx context.Context, emit collector.EmitFunc) error {
	<-ctx.Done()
	return nil
}
func (f *fakeCollector) Status() collector.Status { return f.status }

func newTestService(t *testing.T, now time.Time) (*Service, *store.Store) {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "service.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	svc := New(st, &fakeCollector{status: collector.Status{Mode: "fake"}}, time.Second)
	svc.now = func() time.Time { return now }
	svc.lastTick = now.Add(-time.Second)
	return svc, st
}

func TestProcessFlushAndEndpoints(t *testing.T) {
	now := time.Date(2026, 12, 27, 12, 0, 0, 0, time.Local)
	svc, st := newTestService(t, now)
	svc.Process([]model.Delta{
		{PID: 10, App: "chrome.exe", Path: `C:\chrome.exe`, RemoteIP: "142.250.72.14", RemotePort: 443, Protocol: "tcp", RxBytes: 1000, TxBytes: 200},
		{PID: 11, App: "chrome", RemoteIP: "142.250.72.14", RemotePort: 443, Protocol: "TCP", RxBytes: 500, TxBytes: 100},
		{PID: 12, App: "firefox", RemoteIP: "2001:0db8::1", RemotePort: 8443, Protocol: "udp", RxBytes: 50, TxBytes: 5},
		{PID: 13, App: "firefox", RemoteIP: "0.0.0.0", RemotePort: 0, Protocol: "UDP", RxBytes: 10, TxBytes: 1},
	})
	apps, err := st.DailyApps("2026-12-27")
	if err != nil {
		t.Fatal(err)
	}
	if len(apps) != 0 {
		t.Fatalf("data should be pending before flush/tick, got %+v", apps)
	}
	svc.tick()
	snap := svc.Snapshot()
	if snap.RxPerSec != 1560 || snap.TxPerSec != 306 {
		t.Fatalf("rates = %+v, want 1560/306", snap)
	}
	if len(snap.History) != 1 {
		t.Fatalf("history len = %d", len(snap.History))
	}
	apps, err = st.DailyApps("2026-12-27")
	if err != nil {
		t.Fatal(err)
	}
	if len(apps) != 2 {
		t.Fatalf("apps = %+v", apps)
	}
	if apps[0].App != "Chrome" || apps[0].Total() != 1800 || apps[0].Path == "" {
		t.Fatalf("top app = %+v", apps[0])
	}
	if apps[1].App != "Firefox" || apps[1].Total() != 66 {
		t.Fatalf("second app = %+v", apps[1])
	}
	eps, err := st.EndpointsForDay("2026-12-27")
	if err != nil {
		t.Fatal(err)
	}
	if len(eps) != 2 {
		t.Fatalf("endpoints = %+v, want 2 (zero endpoint ignored)", eps)
	}
	foundIPv6 := false
	for _, ep := range eps {
		if ep.RemoteIP == "2001:db8::1" && ep.Protocol == "UDP" && ep.RemotePort == 8443 {
			foundIPv6 = true
		}
		if ep.RemoteIP == "142.250.72.14" && ep.Total() != 1800 {
			t.Fatalf("chrome endpoint total = %d, want 1800", ep.Total())
		}
	}
	if !foundIPv6 {
		t.Fatalf("normalized IPv6 endpoint missing: %+v", eps)
	}
}

func TestPauseDropsTraffic(t *testing.T) {
	now := time.Date(2026, 12, 27, 12, 0, 0, 0, time.Local)
	svc, st := newTestService(t, now)
	svc.SetPaused(true)
	svc.Process([]model.Delta{{App: "chrome", RxBytes: 100}})
	svc.tick()
	if sum, _ := st.DaySummary("2026-12-27"); sum.Total() != 0 {
		t.Fatalf("paused traffic was recorded: %+v", sum)
	}
	if snap := svc.Snapshot(); !snap.Paused || snap.RxPerSec != 0 {
		t.Fatalf("snapshot while paused = %+v", snap)
	}
	svc.SetPaused(false)
	svc.Process([]model.Delta{{App: "chrome", RxBytes: 40}})
	now = now.Add(time.Second)
	svc.now = func() time.Time { return now }
	svc.tick()
	if sum, _ := st.DaySummary("2026-12-27"); sum.Total() != 40 {
		t.Fatalf("resumed traffic total = %d, want 40", sum.Total())
	}
}

func TestDayRolloverKeepsDaysSeparate(t *testing.T) {
	now := time.Date(2026, 12, 27, 23, 59, 59, 0, time.Local)
	svc, st := newTestService(t, now)
	svc.Process([]model.Delta{{App: "chrome", RxBytes: 100}})
	svc.tick()
	now = time.Date(2026, 12, 28, 0, 0, 0, 0, time.Local)
	svc.now = func() time.Time { return now }
	svc.Process([]model.Delta{{App: "chrome", RxBytes: 70}})
	svc.tick()
	if s1, _ := st.DaySummary("2026-12-27"); s1.Total() != 100 {
		t.Fatalf("day 1 total = %d", s1.Total())
	}
	if s2, _ := st.DaySummary("2026-12-28"); s2.Total() != 70 {
		t.Fatalf("day 2 total = %d", s2.Total())
	}
}

func TestCapAlertsFireOncePerThreshold(t *testing.T) {
	now := time.Date(2026, 12, 27, 12, 0, 0, 0, time.Local)
	svc, _ := newTestService(t, now)
	svc.SetMonthlyCap(100)
	var alerts []Alert
	svc.SetAlertHandler(func(a Alert) { alerts = append(alerts, a) })
	svc.Process([]model.Delta{{App: "chrome", RxBytes: 85}})
	svc.tick()
	if len(alerts) != 1 || alerts[0].Level != 80 {
		t.Fatalf("alerts after 85 = %+v", alerts)
	}
	svc.Process([]model.Delta{{App: "chrome", RxBytes: 5}})
	svc.tick()
	if len(alerts) != 1 {
		t.Fatalf("80%% alert repeated: %+v", alerts)
	}
	svc.Process([]model.Delta{{App: "chrome", RxBytes: 20}})
	svc.tick()
	if len(alerts) != 2 || alerts[1].Level != 100 {
		t.Fatalf("alerts after 110 = %+v", alerts)
	}
}

func TestPruneAndClearHistory(t *testing.T) {
	now := time.Date(2026, 12, 27, 12, 0, 0, 0, time.Local)
	svc, st := newTestService(t, now)
	svc.Process([]model.Delta{{App: "chrome", RxBytes: 100, RemoteIP: "1.2.3.4", RemotePort: 443, Protocol: "TCP"}})
	svc.tick()
	if err := svc.ClearHistory(); err != nil {
		t.Fatal(err)
	}
	if sum, _ := st.MonthSummary("2026-12"); sum.Total() != 0 {
		t.Fatalf("history not cleared: %+v", sum)
	}
	// Insert an old row directly and prune with a 7-day retention window.
	if err := st.AddUsage([]store.UsageAccum{{Day: "2026-12-20", AppKey: "old", App: "Old", RxBytes: 1}}, nil); err != nil {
		t.Fatal(err)
	}
	if err := st.AddUsage([]store.UsageAccum{{Day: "2026-12-21", AppKey: "keep", App: "Keep", RxBytes: 1}}, nil); err != nil {
		t.Fatal(err)
	}
	n, err := svc.Prune(7)
	if err != nil || n != 1 {
		t.Fatalf("prune = %d, %v", n, err)
	}
	if apps, _ := st.DailyApps("2026-12-21"); len(apps) != 1 {
		t.Fatalf("cutoff day should be kept: %+v", apps)
	}
	if apps, _ := st.DailyApps("2026-12-20"); len(apps) != 0 {
		t.Fatalf("old day should be pruned: %+v", apps)
	}
}

func TestRunStopsAndFlushes(t *testing.T) {
	now := time.Date(2026, 12, 27, 12, 0, 0, 0, time.Local)
	st, err := store.Open(filepath.Join(t.TempDir(), "run.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	svc := New(st, &fakeCollector{}, time.Second)
	svc.now = func() time.Time { return now }
	svc.Process([]model.Delta{{App: "chrome", RxBytes: 123}})
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if err := svc.Run(ctx); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if sum, _ := st.DaySummary("2026-12-27"); sum.Total() != 123 {
		t.Fatalf("Run did not flush pending data on shutdown: %+v", sum)
	}
}
