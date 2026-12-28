// Package domains learns real domain names for remote endpoints from network
// telemetry instead of reverse DNS: passive DNS answers and, where the platform
// exposes packet payloads, TLS ClientHello SNI and HTTP Host headers. Observed
// mappings are cached in memory and persisted in SQLite.
package domains

import (
	"context"
	"errors"
	"log"
	"net"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/nahom-network/monnet/internal/store"
)

// ErrUnsupported is returned by RunCapture on platforms without a domain
// capture backend.
var ErrUnsupported = errors.New("domain capture is not available on this platform")

// Observation is a domain-to-IP mapping learned from traffic.
type Observation struct {
	IP       string
	Port     uint16
	Protocol string
	Domain   string
}

// CaptureStatus describes the current domain capture backend state.
type CaptureStatus struct {
	Mode    string `json:"mode"`
	Active  bool   `json:"active"`
	Enabled bool   `json:"enabled"`
	Error   string `json:"error"`
}

// Manager owns the in-memory domain cache, its SQLite persistence and the
// background capture loop. It is safe for concurrent use.
type Manager struct {
	store *store.Store
	now   func() time.Time

	enabled atomic.Bool
	wake    chan struct{}

	mu     sync.RWMutex
	byIP   map[string]map[string]time.Time // IP -> domain -> last seen
	status CaptureStatus

	capMu      sync.Mutex
	captureEnd context.CancelFunc

	logMu     sync.Mutex
	lastError string
}

// New creates a Manager and preloads any previously cached domains. It starts
// disabled until SetEnabled(true) is called (typically from config).
func New(st *store.Store, enabled bool) *Manager {
	m := &Manager{
		store:  st,
		now:    time.Now,
		wake:   make(chan struct{}, 1),
		byIP:   make(map[string]map[string]time.Time),
		status: CaptureStatus{Mode: "Starting domain capture", Enabled: enabled},
	}
	m.enabled.Store(enabled)
	if st != nil {
		if cached, err := st.DomainCache(); err == nil {
			for _, entry := range cached {
				if cachedDomain, ok := NormalizeDomain(entry.Domain); ok {
					m.addMemory(entry.RemoteIP, cachedDomain, entry.LastSeen)
				}
			}
		}
	}
	return m
}

// SetEnabled turns domain capture and display on or off. Disabling cancels an
// active capture backend; cached domains are retained on disk and in memory but
// hidden while disabled.
func (m *Manager) SetEnabled(enabled bool) {
	previous := m.enabled.Swap(enabled)
	if enabled && !previous {
		m.Wake()
	}
	if !enabled {
		m.capMu.Lock()
		cancel := m.captureEnd
		m.capMu.Unlock()
		if cancel != nil {
			cancel()
		}
	}
}

// Enabled reports whether domain capture/display is enabled.
func (m *Manager) Enabled() bool { return m.enabled.Load() }

// Wake requests the Run loop to re-check state/start capture promptly.
func (m *Manager) Wake() {
	select {
	case m.wake <- struct{}{}:
	default:
	}
}

// Status returns a snapshot of the capture backend state.
func (m *Manager) Status() CaptureStatus {
	m.mu.RLock()
	status := m.status
	m.mu.RUnlock()
	status.Enabled = m.Enabled()
	if !status.Enabled {
		status.Active = false
		status.Error = ""
		status.Mode = "Domain capture disabled"
	} else if status.Mode == "" {
		status.Mode = "Starting domain capture"
	}
	return status
}

// Observe records a domain observation. Observations are ignored while disabled.
func (m *Manager) Observe(obs Observation) {
	if !m.Enabled() {
		return
	}
	ip := normalizeIP(obs.IP)
	if ip == "" {
		return
	}
	domain, ok := NormalizeDomain(obs.Domain)
	if !ok {
		return
	}
	protocol := strings.ToUpper(strings.TrimSpace(obs.Protocol))
	if len(protocol) > 8 {
		protocol = protocol[:8]
	}
	seenAt := m.now()
	if m.store != nil {
		if err := m.store.SaveDomain(ip, obs.Port, protocol, domain, seenAt); err != nil {
			m.logOnce("save domain: " + err.Error())
		}
	}
	m.addMemory(ip, domain, seenAt)
}

func (m *Manager) addMemory(ip, domain string, seenAt time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	set := m.byIP[ip]
	if set == nil {
		set = make(map[string]time.Time)
		m.byIP[ip] = set
	}
	if previous, ok := set[domain]; !ok || seenAt.After(previous) {
		set[domain] = seenAt
	}
}

// DomainsForIP returns cached domains for ip, most recently observed first.
// It returns nil when capture is disabled or no domains are known.
func (m *Manager) DomainsForIP(ip string) []string {
	if !m.Enabled() || ip == "" {
		return nil
	}
	type item struct {
		domain string
		seen   time.Time
	}
	m.mu.RLock()
	set := m.byIP[ip]
	items := make([]item, 0, len(set))
	for domain, seen := range set {
		items = append(items, item{domain: domain, seen: seen})
	}
	m.mu.RUnlock()
	if len(items) == 0 {
		return nil
	}
	sort.Slice(items, func(i, j int) bool {
		if !items[i].seen.Equal(items[j].seen) {
			return items[i].seen.After(items[j].seen)
		}
		return items[i].domain < items[j].domain
	})
	out := make([]string, len(items))
	for i, it := range items {
		out[i] = it.domain
	}
	return out
}

// Clear drops all in-memory domain mappings (used after ClearHistory).
func (m *Manager) Clear() {
	m.mu.Lock()
	m.byIP = make(map[string]map[string]time.Time)
	m.mu.Unlock()
}

// Run keeps the platform capture backend active while enabled, retrying after
// errors, until ctx is cancelled.
func (m *Manager) Run(ctx context.Context) {
	for {
		if ctx.Err() != nil {
			m.setStopped()
			return
		}
		if !m.Enabled() {
			m.setDisabled()
			select {
			case <-ctx.Done():
				return
			case <-m.wake:
				continue
			}
		}

		capCtx, cancel := context.WithCancel(ctx)
		m.capMu.Lock()
		m.captureEnd = cancel
		m.capMu.Unlock()
		m.setRunning(captureModeName())

		err := runCapture(capCtx, m.Observe)
		cancel()
		m.capMu.Lock()
		m.captureEnd = nil
		m.capMu.Unlock()

		if ctx.Err() != nil {
			m.setStopped()
			return
		}
		if !m.Enabled() {
			continue
		}
		if err == nil {
			err = errors.New("capture stopped unexpectedly")
		}
		m.setError(err)
		if errors.Is(err, ErrUnsupported) {
			// No backend on this platform; don't spin retrying.
			select {
			case <-ctx.Done():
				return
			case <-m.wake:
				select {
				case <-ctx.Done():
					return
				case <-time.After(50 * time.Millisecond):
				}
			}
			continue
		}
		m.logOnce(err.Error())
		select {
		case <-ctx.Done():
			return
		case <-time.After(15 * time.Second):
		case <-m.wake:
		}
	}
}

func (m *Manager) setRunning(mode string) {
	m.mu.Lock()
	m.status = CaptureStatus{Mode: mode, Active: true, Enabled: true}
	m.mu.Unlock()
}

func (m *Manager) setError(err error) {
	m.mu.Lock()
	if m.status.Mode == "" {
		m.status.Mode = captureModeName()
	}
	m.status.Active = false
	m.status.Error = err.Error()
	m.status.Enabled = true
	m.mu.Unlock()
}

func (m *Manager) setDisabled() {
	m.mu.Lock()
	m.status = CaptureStatus{Mode: "Domain capture disabled", Enabled: false}
	m.mu.Unlock()
}

func (m *Manager) setStopped() {
	m.mu.Lock()
	m.status.Active = false
	m.mu.Unlock()
}

func (m *Manager) logOnce(message string) {
	m.logMu.Lock()
	if m.lastError == message {
		m.logMu.Unlock()
		return
	}
	m.lastError = message
	m.logMu.Unlock()
	log.Printf("domain capture: %s", message)
}

func normalizeIP(raw string) string {
	raw = strings.TrimSpace(raw)
	if i := strings.IndexByte(raw, '%'); i >= 0 {
		raw = raw[:i]
	}
	ip := net.ParseIP(raw)
	if ip == nil || ip.IsUnspecified() {
		return ""
	}
	return ip.String()
}

// NormalizeDomain validates and canonicalizes a hostname for display/storage.
func NormalizeDomain(raw string) (string, bool) {
	s := strings.TrimSpace(raw)
	if host, _, err := net.SplitHostPort(s); err == nil {
		s = host
	} else if i := strings.LastIndexByte(s, ':'); i > 0 && strings.Count(s, ":") == 1 {
		// Host header without a scheme commonly carries :port.
		s = s[:i]
	}
	s = strings.TrimSuffix(s, ".")
	s = strings.ToLower(s)
	if s == "" || len(s) > 253 {
		return "", false
	}
	if net.ParseIP(s) != nil {
		return "", false
	}
	labels := strings.Split(s, ".")
	if len(labels) < 2 {
		return "", false
	}
	for _, label := range labels {
		if label == "" || len(label) > 63 {
			return "", false
		}
		if label[0] == '-' || label[len(label)-1] == '-' {
			return "", false
		}
		for i := 0; i < len(label); i++ {
			c := label[i]
			if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-' || c == '_' {
				continue
			}
			return "", false
		}
	}
	return s, true
}
