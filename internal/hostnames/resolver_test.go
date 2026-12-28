package hostnames

import (
	"context"
	"errors"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/nahom-network/monnet/internal/store"
)

func openTestStore(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

func seedEndpoint(t *testing.T, st *store.Store, day, ip string) {
	t.Helper()
	err := st.AddUsage(nil, []store.EndpointAccum{{
		Day: day, AppKey: "chrome", App: "Chrome", RemoteIP: ip,
		RemotePort: 443, Protocol: "TCP", RxBytes: 10, TxBytes: 5,
	}})
	if err != nil {
		t.Fatal(err)
	}
}

func TestRefreshResolvesCachesAndRetries(t *testing.T) {
	st := openTestStore(t)
	now := time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)
	day := now.Format("2006-01-02")
	seedEndpoint(t, st, day, "142.250.72.14")
	seedEndpoint(t, st, day, "35.186.224.25")

	r := New(st)
	r.enabled.Store(true)
	r.now = func() time.Time { return now }
	var mu sync.Mutex
	calls := map[string]int{}
	failLookup := map[string]bool{"35.186.224.25": true}
	r.lookup = func(ctx context.Context, ip string) (string, error) {
		mu.Lock()
		calls[ip]++
		shouldFail := failLookup[ip]
		mu.Unlock()
		if shouldFail {
			return "", errors.New("no PTR")
		}
		return "LGA25S71-IN-F14.1e100.net.", nil
	}

	r.Refresh(context.Background())
	if got := r.Hostname("142.250.72.14"); got != "lga25s71-in-f14.1e100.net" {
		t.Fatalf("hostname = %q, want lowercase name without trailing dot", got)
	}
	if got := r.Hostname("35.186.224.25"); got != "" {
		t.Fatalf("failed lookup hostname = %q, want empty", got)
	}
	cached, err := st.HostnameCache()
	if err != nil {
		t.Fatal(err)
	}
	if cached["142.250.72.14"].Hostname != "lga25s71-in-f14.1e100.net" || cached["142.250.72.14"].ResolvedAt.Unix() != now.Unix() {
		t.Fatalf("unexpected saved success entry: %+v", cached["142.250.72.14"])
	}
	if entry, ok := cached["35.186.224.25"]; !ok || entry.Hostname != "" {
		t.Fatalf("failed lookup should be cached as empty: %+v", cached)
	}
	if calls["142.250.72.14"] != 1 || calls["35.186.224.25"] != 1 {
		t.Fatalf("calls = %v, want one each", calls)
	}

	// Fresh success and failure entries are not retried immediately.
	r.Refresh(context.Background())
	if calls["142.250.72.14"] != 1 || calls["35.186.224.25"] != 1 {
		t.Fatalf("fresh cache should skip lookups: %v", calls)
	}

	// Failures are retried after failure TTL; successes remain cached.
	now = now.Add(2 * time.Hour)
	mu.Lock()
	failLookup["35.186.224.25"] = false
	mu.Unlock()
	r.Refresh(context.Background())
	if calls["142.250.72.14"] != 1 || calls["35.186.224.25"] != 2 {
		t.Fatalf("after failure TTL calls = %v", calls)
	}
	if got := r.Hostname("35.186.224.25"); got != "lga25s71-in-f14.1e100.net" {
		t.Fatalf("retried hostname = %q", got)
	}

	// Successes are retried after success TTL.
	now = now.Add(8 * 24 * time.Hour)
	r.Refresh(context.Background())
	if calls["142.250.72.14"] != 2 || calls["35.186.224.25"] != 3 {
		t.Fatalf("after success TTL calls = %v", calls)
	}
}

func TestRefreshDisabledAndOldIPs(t *testing.T) {
	st := openTestStore(t)
	now := time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)
	seedEndpoint(t, st, now.Format("2006-01-02"), "142.250.72.14")
	seedEndpoint(t, st, now.AddDate(0, 0, -90).Format("2006-01-02"), "1.1.1.1")

	r := New(st)
	r.now = func() time.Time { return now }
	var mu sync.Mutex
	calls := 0
	r.lookup = func(ctx context.Context, ip string) (string, error) {
		mu.Lock()
		calls++
		mu.Unlock()
		return "one.one.one.one.", nil
	}

	r.Refresh(context.Background())
	if calls != 0 {
		t.Fatalf("disabled resolver made %d lookups", calls)
	}
	r.SetEnabled(true)
	r.Refresh(context.Background())
	if calls != 1 {
		t.Fatalf("calls = %d, want 1 (old IP outside history window must be skipped)", calls)
	}
	if r.Hostname("1.1.1.1") != "" {
		t.Fatal("old IP should not have been resolved")
	}
	r.SetEnabled(false)
	if r.Hostname("142.250.72.14") != "" {
		t.Fatal("disabled resolver should not expose hostnames")
	}
}

func TestPreloadsCacheFromStore(t *testing.T) {
	st := openTestStore(t)
	resolvedAt := time.Now().Add(-time.Hour)
	if err := st.SaveHostname("142.250.72.14", "cached.example.test", resolvedAt); err != nil {
		t.Fatal(err)
	}
	r := New(st)
	r.SetEnabled(true)
	if got := r.Hostname("142.250.72.14"); got != "cached.example.test" {
		t.Fatalf("preloaded hostname = %q", got)
	}
}

func TestNormalizeHostname(t *testing.T) {
	cases := map[string]string{
		"  LGA25S71-IN-F14.1E100.NET. ": "lga25s71-in-f14.1e100.net",
		"example.test":                  "example.test",
		"":                              "",
	}
	for input, want := range cases {
		if got := normalizeHostname(input); got != want {
			t.Errorf("normalizeHostname(%q) = %q, want %q", input, got, want)
		}
	}
	long := normalizeHostname(string(make([]byte, 300)))
	if len(long) != 253 {
		t.Errorf("long hostname length = %d, want 253", len(long))
	}
}
