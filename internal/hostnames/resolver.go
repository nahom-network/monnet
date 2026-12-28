// Package hostnames resolves reverse-DNS (PTR) hostnames for remote IP
// addresses and caches the results in SQLite. Lookups only run while enabled
// and are bounded by a per-lookup timeout and a small concurrency limit. The
// package is independent of Wails and safe for concurrent use.
package hostnames

import (
	"context"
	"log"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/nahom-network/monnet/internal/store"
)

const (
	// DefaultRefreshInterval is how often unresolved or stale IPs are retried.
	DefaultRefreshInterval = 20 * time.Second
	// DefaultSuccessTTL is how long a successful PTR answer is trusted.
	DefaultSuccessTTL = 7 * 24 * time.Hour
	// DefaultFailureTTL is how long a failed or empty answer is remembered.
	DefaultFailureTTL = time.Hour
	// DefaultLookupTimeout bounds a single reverse-DNS query.
	DefaultLookupTimeout = 2 * time.Second
	// DefaultConcurrency limits parallel reverse-DNS queries.
	DefaultConcurrency = 4
	// DefaultHistoryDays limits lookups to IPs observed within this window.
	DefaultHistoryDays = 60
)

// Resolver maps remote IPs to cached PTR hostnames.
type Resolver struct {
	store *store.Store

	lookup        func(ctx context.Context, ip string) (string, error)
	now           func() time.Time
	refreshEvery  time.Duration
	successTTL    time.Duration
	failureTTL    time.Duration
	lookupTimeout time.Duration
	concurrency   int
	historyDays   int

	enabled atomic.Bool

	refreshMu sync.Mutex
	mu        sync.RWMutex
	cache     map[string]store.HostnameEntry
	wake      chan struct{}
}

// New creates a resolver backed by st and preloads any cached hostnames from
// the database. It starts disabled until SetEnabled(true) is called.
func New(st *store.Store) *Resolver {
	r := &Resolver{
		store:         st,
		lookup:        lookupReverse,
		now:           time.Now,
		refreshEvery:  DefaultRefreshInterval,
		successTTL:    DefaultSuccessTTL,
		failureTTL:    DefaultFailureTTL,
		lookupTimeout: DefaultLookupTimeout,
		concurrency:   DefaultConcurrency,
		historyDays:   DefaultHistoryDays,
		cache:         make(map[string]store.HostnameEntry),
		wake:          make(chan struct{}, 1),
	}
	if st != nil {
		if cached, err := st.HostnameCache(); err == nil && cached != nil {
			r.cache = cached
		}
	}
	return r
}

// SetEnabled turns reverse-DNS lookups and hostname display on or off. Cached
// entries are retained so re-enabling does not require resolving everything
// again.
func (r *Resolver) SetEnabled(enabled bool) {
	previous := r.enabled.Swap(enabled)
	if enabled && !previous {
		r.Wake()
	}
}

// Enabled reports whether hostname lookups/display are active.
func (r *Resolver) Enabled() bool { return r.enabled.Load() }

// Wake requests a refresh without blocking if one is already pending.
func (r *Resolver) Wake() {
	select {
	case r.wake <- struct{}{}:
	default:
	}
}

// Hostname returns the cached hostname for ip, or "" when disabled or unknown.
// Failed/empty lookups are also cached and return "".
func (r *Resolver) Hostname(ip string) string {
	if ip == "" || !r.enabled.Load() {
		return ""
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.cache[ip].Hostname
}

// Run refreshes cache misses immediately and then on a timer or whenever Wake
// is called, until ctx is cancelled.
func (r *Resolver) Run(ctx context.Context) {
	r.Refresh(ctx)
	ticker := time.NewTicker(r.refreshEvery)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			r.Refresh(ctx)
		case <-r.wake:
			r.Refresh(ctx)
		}
	}
}

// Refresh resolves missing or stale hostnames for recent remote IPs. It is
// synchronous and safe to call directly from tests or background goroutines.
func (r *Resolver) Refresh(ctx context.Context) {
	if r.store == nil || !r.Enabled() {
		return
	}
	r.refreshMu.Lock()
	defer r.refreshMu.Unlock()
	if ctx.Err() != nil {
		return
	}

	now := r.now()
	since := now.AddDate(0, 0, -r.historyDays).Format("2006-01-02")
	ips, err := r.store.RemoteIPsSince(since)
	if err != nil {
		log.Printf("hostname cache: list remote IPs: %v", err)
		return
	}
	if len(ips) == 0 {
		return
	}

	r.mu.RLock()
	jobList := make([]string, 0, len(ips))
	for _, ip := range ips {
		if entry, ok := r.cache[ip]; ok && r.fresh(entry, now) {
			continue
		}
		jobList = append(jobList, ip)
	}
	r.mu.RUnlock()
	if len(jobList) == 0 {
		return
	}

	limit := r.concurrency
	if limit < 1 {
		limit = 1
	}
	sem := make(chan struct{}, limit)
	var wg sync.WaitGroup

jobs:
	for _, ip := range jobList {
		select {
		case <-ctx.Done():
			break jobs
		case sem <- struct{}{}:
		}
		wg.Add(1)
		go func(ip string) {
			defer wg.Done()
			defer func() { <-sem }()

			lookupCtx, cancel := context.WithTimeout(ctx, r.lookupTimeout)
			name, err := r.lookup(lookupCtx, ip)
			cancel()
			if err != nil {
				name = ""
			}
			name = normalizeHostname(name)
			resolvedAt := r.now()
			if err := r.store.SaveHostname(ip, name, resolvedAt); err != nil {
				log.Printf("hostname cache: save %s: %v", ip, err)
			}
			r.mu.Lock()
			r.cache[ip] = store.HostnameEntry{Hostname: name, ResolvedAt: resolvedAt}
			r.mu.Unlock()
		}(ip)
	}
	wg.Wait()
}

func (r *Resolver) fresh(entry store.HostnameEntry, now time.Time) bool {
	if entry.ResolvedAt.IsZero() {
		return false
	}
	ttl := r.successTTL
	if entry.Hostname == "" {
		ttl = r.failureTTL
	}
	age := now.Sub(entry.ResolvedAt)
	return age >= 0 && age < ttl
}

func lookupReverse(ctx context.Context, ip string) (string, error) {
	names, err := net.DefaultResolver.LookupAddr(ctx, ip)
	if err != nil {
		return "", err
	}
	if len(names) == 0 {
		return "", nil
	}
	return names[0], nil
}

func normalizeHostname(name string) string {
	name = strings.TrimSpace(name)
	name = strings.TrimSuffix(name, ".")
	name = strings.ToLower(name)
	if len(name) > 253 {
		name = name[:253]
	}
	return name
}
