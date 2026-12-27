// Package collector defines the platform collector contract and shared
// fallbacks. Platform-specific files provide newPlatformCollector.
package collector

import (
	"context"
	"sync"
	"time"

	"github.com/nahom-network/netpulse/internal/model"
)

// EmitFunc receives a batch of traffic deltas from a collector. Collectors call
// it from at most one goroutine at a time.
type EmitFunc func([]model.Delta)

// Status describes how traffic is currently being collected and whether the
// collector has full per-application attribution.
type Status struct {
	Mode    string
	Detail  string
	Limited bool
	Error   string
}

// Collector is implemented by every platform collector.
type Collector interface {
	// Start blocks until ctx is cancelled or a fatal error occurs. On some
	// platforms Start handles fallback internally and reports it via Status.
	Start(ctx context.Context, emit EmitFunc) error
	// Status returns a concurrency-safe snapshot of collector health.
	Status() Status
}

// statusTracker is shared by collectors that set their own status.
type statusTracker struct {
	mu     sync.RWMutex
	status Status
}

func (t *statusTracker) Set(s Status) {
	t.mu.Lock()
	t.status = s
	t.mu.Unlock()
}

func (t *statusTracker) Get() Status {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.status
}

// New returns the collector for the current platform. interval is the target
// sampling period; it is clamped to at least 250ms.
func New(interval time.Duration) Collector {
	if interval < 250*time.Millisecond {
		interval = time.Second
	}
	return newPlatformCollector(interval)
}
