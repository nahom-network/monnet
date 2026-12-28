package desktop

import (
	"context"
	"math"
	"path/filepath"
	"testing"
	"time"

	"github.com/nahom-network/monnet/internal/collector"
	"github.com/nahom-network/monnet/internal/config"
	"github.com/nahom-network/monnet/internal/report"
	"github.com/nahom-network/monnet/internal/service"
	"github.com/nahom-network/monnet/internal/store"
)

type fakeCollector struct{}

func (fakeCollector) Start(ctx context.Context, _ collector.EmitFunc) error {
	<-ctx.Done()
	return nil
}

func (fakeCollector) Status() collector.Status {
	return collector.Status{Mode: "Test collector", Detail: "in-memory test collector"}
}

func TestCapViewStates(t *testing.T) {
	cases := []struct {
		name      string
		used, cap int64
		state     string
		remaining int64
		percent   float64
	}{
		{"disabled zero cap", 500, 0, "disabled", 0, 0},
		{"on track", 500, 1000, "ok", 500, 50},
		{"warning at 80 percent", 800, 1000, "warning", 200, 80},
		{"exceeded", 1200, 1000, "exceeded", 0, 120},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := capView(tc.used, tc.cap, "current month")
			if got.State != tc.state {
				t.Errorf("State = %q, want %q", got.State, tc.state)
			}
			if got.Remaining != tc.remaining {
				t.Errorf("Remaining = %d, want %d", got.Remaining, tc.remaining)
			}
			if math.Abs(got.Percent-tc.percent) > 1e-9 {
				t.Errorf("Percent = %v, want %v", got.Percent, tc.percent)
			}
			if got.Used != tc.used || got.CapBytes != tc.cap || got.Label != "current month" {
				t.Errorf("unexpected cap view: %+v", got)
			}
		})
	}
}

func TestClampOrder(t *testing.T) {
	if got := clampOrder(-1); got != 0 {
		t.Errorf("clampOrder(-1) = %d, want 0", got)
	}
	if got := clampOrder(99); got != 0 {
		t.Errorf("clampOrder(99) = %d, want 0", got)
	}
	if got := clampOrder(4); got != 4 {
		t.Errorf("clampOrder(4) = %d, want 4", got)
	}
}

func TestShortMode(t *testing.T) {
	cases := map[string]string{
		"Windows ETW (real-time)":   "Windows ETW",
		"Linux eBPF (kprobes)":      "Linux eBPF",
		"macOS nettop":              "macOS nettop",
		"Starting collector":        "Connecting…",
		"System interface counters": "Interface counters",
		"":                          "Collector",
	}
	for input, want := range cases {
		if got := shortMode(input); got != want {
			t.Errorf("shortMode(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestRowViews(t *testing.T) {
	apps := appRowViews([]store.AppUsage{
		{AppKey: "chrome", App: "Chrome", Path: `C:\chrome.exe`, RxBytes: 700, TxBytes: 300},
	}, 2000, map[string]report.RemoteIP{"chrome": {IP: "1.1.1.1", Domains: []string{"one.one.one.one"}, RxBytes: 600, TxBytes: 100}})
	if len(apps) != 1 {
		t.Fatalf("len(apps) = %d, want 1", len(apps))
	}
	row := apps[0]
	if row.Total != 1000 || row.Share != 50 {
		t.Errorf("row total/share = %d/%v, want 1000/50", row.Total, row.Share)
	}
	if row.TopIP != "1.1.1.1" || len(row.TopIPDomains) != 1 || row.TopIPDomains[0] != "one.one.one.one" || row.TopIPBytes != 700 {
		t.Errorf("top ip = %q/%v/%d, want 1.1.1.1/[one.one.one.one]/700", row.TopIP, row.TopIPDomains, row.TopIPBytes)
	}

	remotes := remoteRowViews([]report.RemoteIP{
		{IP: "1.1.1.1", Domains: []string{"one.one.one.one"}, Apps: []string{"Chrome"}, Ports: []string{"443/TCP"}, RxBytes: 300, TxBytes: 100},
		{IP: "2.2.2.2", RxBytes: 100, TxBytes: 100},
	}, 1000, 1)
	if len(remotes) != 1 {
		t.Fatalf("len(remotes) = %d, want 1", len(remotes))
	}
	if remotes[0].Share != 40 || len(remotes[0].Domains) != 1 || remotes[0].Domains[0] != "one.one.one.one" || remotes[0].Apps == nil || remotes[0].Ports == nil {
		t.Errorf("unexpected remote row: %+v", remotes[0])
	}
}

func TestAppQueries(t *testing.T) {
	dir := t.TempDir()
	st, err := store.Open(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	now := time.Now()
	today := now.Format("2006-01-02")
	// Pick a second day in the current month so the test is stable on the 1st.
	other := now.AddDate(0, 0, -1)
	if other.Month() != now.Month() {
		other = now.AddDate(0, 0, 1)
	}
	otherDay := other.Format("2006-01-02")
	month := now.Format("2006-01")
	usage := []store.UsageAccum{
		{Day: today, AppKey: "chrome", App: "Chrome", Path: `C:\Program Files\Chrome\chrome.exe`, RxBytes: 900, TxBytes: 100},
		{Day: today, AppKey: "spotify", App: "Spotify", Path: `C:\Spotify\Spotify.exe`, RxBytes: 400, TxBytes: 100},
		{Day: otherDay, AppKey: "chrome", App: "Chrome", RxBytes: 500, TxBytes: 500},
	}
	endpoints := []store.EndpointAccum{
		{Day: today, AppKey: "chrome", App: "Chrome", RemoteIP: "142.250.72.14", RemotePort: 443, Protocol: "TCP", RxBytes: 800, TxBytes: 100},
		{Day: today, AppKey: "spotify", App: "Spotify", RemoteIP: "35.186.224.25", RemotePort: 443, Protocol: "TCP", RxBytes: 400, TxBytes: 100},
		{Day: today, AppKey: "chrome", App: "Chrome", RemoteIP: "142.250.72.14", RemotePort: 443, Protocol: "UDP", RxBytes: 100, TxBytes: 0},
	}
	if err := st.AddUsage(usage, endpoints); err != nil {
		t.Fatal(err)
	}
	svc := service.New(st, fakeCollector{}, time.Second)
	a := New(Options{
		Version:    "test",
		Config:     config.Default(),
		ConfigPath: filepath.Join(dir, "config.json"),
		DataDir:    dir,
		Store:      st,
		Service:    svc,
	})

	overview := a.GetOverview()
	if overview.Summary.Total != 1500 || overview.AppCount != 2 || overview.TopApps[0].App != "Chrome" {
		t.Errorf("unexpected overview: %+v", overview)
	}
	if len(overview.TopRemotes) != 2 || overview.TopRemotes[0].IP != "142.250.72.14" || overview.TopRemotes[0].Total != 1000 {
		t.Errorf("unexpected overview remotes: %+v", overview.TopRemotes)
	}

	daily := a.GetDaily(today, "spot", 0)
	if daily.FilteredCount != 1 || daily.Apps[0].App != "Spotify" || daily.TopIP != "142.250.72.14" {
		t.Errorf("unexpected daily: %+v", daily)
	}
	if daily.AppCount != 2 || daily.Summary.Total != 1500 {
		t.Errorf("daily totals should ignore search filter: %+v", daily)
	}
	if daily.CanGoNext {
		t.Error("today should not allow next-day navigation")
	}
	otherDaily := a.GetDaily(otherDay, "", 0)
	if otherDaily.Summary.Total != 1000 {
		t.Errorf("unexpected other-day totals: %+v", otherDaily)
	}
	if otherDay < today && !otherDaily.CanGoNext {
		t.Error("a past day should allow next-day navigation")
	}

	monthly := a.GetMonthly(month, "", 0)
	if monthly.Summary.Total != 2500 || len(monthly.Daily) == 0 || monthly.TopRemotes[0].Total != 1000 {
		t.Errorf("unexpected monthly: %+v", monthly)
	}
	if monthly.Average != monthly.Summary.Total/int64(now.Day()) {
		t.Errorf("unexpected monthly average: %d", monthly.Average)
	}

	remotes := a.GetRemotes("today", "142.250", true)
	if remotes.FilteredCount != 1 || remotes.Remotes[0].IP != "142.250.72.14" || remotes.UniqueCount != 2 {
		t.Errorf("unexpected remotes: %+v", remotes)
	}
	if len(remotes.Remotes[0].Ports) != 2 {
		t.Errorf("expected two port/protocol entries, got %v", remotes.Remotes[0].Ports)
	}

	// Cached passive-DNS domains are attached to remote rows, app top-IP
	// columns and summary cards when domain capture is enabled.
	baseTime := time.Now().Add(-2 * time.Minute)
	if err := st.SaveDomain("142.250.72.14", 0, "", "www.google.com", baseTime); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveDomain("142.250.72.14", 0, "", "youtube.com", baseTime.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	a2 := New(Options{
		Version:    "test",
		Config:     config.Default(),
		ConfigPath: filepath.Join(dir, "config.json"),
		DataDir:    dir,
		Store:      st,
		Service:    svc,
	})
	ov := a2.GetOverview()
	if len(ov.TopRemotes[0].Domains) != 2 || ov.TopRemotes[0].Domains[0] != "youtube.com" {
		t.Fatalf("overview domains missing: remote=%+v", ov.TopRemotes[0])
	}
	if len(ov.TopApps[0].TopIPDomains) != 2 || ov.TopApps[0].TopIPDomains[0] != "youtube.com" {
		t.Fatalf("overview app top-ip domains missing: %+v", ov.TopApps[0])
	}
	d := a2.GetDaily(today, "", 0)
	if len(d.TopIPDomains) != 2 || len(d.Apps[0].TopIPDomains) != 2 {
		t.Fatalf("daily domains missing: top=%v app=%+v", d.TopIPDomains, d.Apps[0])
	}
	r := a2.GetRemotes("today", "youtube", true)
	if r.FilteredCount != 1 || len(r.TopIPDomains) != 2 || len(r.Remotes[0].Domains) != 2 {
		t.Fatalf("remote domain/filter failed: %+v", r)
	}

	cfg, err := a2.SetCaptureDomains(false)
	if err != nil || cfg.CaptureDomains {
		t.Fatalf("disable capture domains = %+v, %v", cfg, err)
	}
	off := a2.GetOverview()
	if len(off.TopRemotes[0].Domains) != 0 || len(off.TopApps[0].TopIPDomains) != 0 {
		t.Fatalf("domains should be hidden when disabled: %+v", off.TopRemotes[0])
	}
	cfg, err = a2.SetCaptureDomains(true)
	if err != nil || !cfg.CaptureDomains {
		t.Fatalf("enable capture domains = %+v, %v", cfg, err)
	}
	if on := a2.GetRemotes("today", "", true); len(on.Remotes[0].Domains) != 2 {
		t.Fatalf("domains not restored after re-enable: %+v", on.Remotes[0])
	}
}
