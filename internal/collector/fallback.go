package collector

import (
	"context"
	"fmt"
	"strings"
	"time"

	gnet "github.com/shirou/gopsutil/v4/net"

	"github.com/nahom-network/netpulse/internal/model"
)

// fallbackCollector reads system-wide interface counters when per-process
// tracing is unavailable. Traffic is attributed to a single synthetic app so
// the UI never silently displays zero usage.
type fallbackCollector struct {
	interval time.Duration
	tracker  *statusTracker
	mode     string
	detail   string
	limited  bool
	errMsg   string
}

func newFallbackCollector(interval time.Duration, mode, detail string, limited bool, errMsg string) *fallbackCollector {
	return &fallbackCollector{
		interval: interval,
		tracker:  &statusTracker{status: Status{Mode: mode, Detail: detail, Limited: limited, Error: errMsg}},
		mode:     mode,
		detail:   detail,
		limited:  limited,
		errMsg:   errMsg,
	}
}

func (c *fallbackCollector) Status() Status { return c.tracker.Get() }

func (c *fallbackCollector) Start(ctx context.Context, emit EmitFunc) error {
	c.tracker.Set(Status{Mode: c.mode, Detail: c.detail, Limited: c.limited, Error: c.errMsg})
	return runInterfaceFallback(ctx, c.interval, emit, c.tracker, c.mode, c.detail, c.limited, c.errMsg)
}

func runInterfaceFallback(ctx context.Context, interval time.Duration, emit EmitFunc, tracker *statusTracker, mode, detail string, limited bool, errMsg string) error {
	if tracker != nil {
		tracker.Set(Status{Mode: mode, Detail: detail, Limited: limited, Error: errMsg})
	}
	prevRx, prevTx, err := readInterfaceTotals()
	if err != nil {
		return fmt.Errorf("read interface counters: %w", err)
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			rx, tx, err := readInterfaceTotals()
			if err != nil {
				// A transient counter read failure should not kill monitoring.
				continue
			}
			var drx, dtx int64
			if rx >= prevRx {
				drx = clampInt64(rx - prevRx)
			}
			if tx >= prevTx {
				dtx = clampInt64(tx - prevTx)
			}
			prevRx, prevTx = rx, tx
			if (drx > 0 || dtx > 0) && emit != nil {
				emit([]model.Delta{{
					App:     model.UnattributedApp,
					RxBytes: drx,
					TxBytes: dtx,
				}})
			}
		}
	}
}

func readInterfaceTotals() (rx, tx uint64, err error) {
	stats, err := gnet.IOCounters(true)
	if err != nil {
		return 0, 0, err
	}
	for _, s := range stats {
		if isLoopbackName(s.Name) {
			continue
		}
		rx += s.BytesRecv
		tx += s.BytesSent
	}
	return rx, tx, nil
}

func isLoopbackName(name string) bool {
	n := strings.ToLower(strings.TrimSpace(name))
	return n == "lo" || n == "lo0" || strings.HasPrefix(n, "lo0") ||
		strings.Contains(n, "loopback") || strings.Contains(n, "software loopback")
}

func clampInt64(v uint64) int64 {
	const max = uint64(^uint64(0) >> 1)
	if v > max {
		return int64(max)
	}
	return int64(v)
}

// runWithFallback starts a primary collector and falls back to interface
// counters if the primary fails before the context is cancelled.
func runWithFallback(ctx context.Context, primary func(context.Context, EmitFunc) error, interval time.Duration, tracker *statusTracker, emit EmitFunc, fallbackMode, fallbackDetail string) error {
	err := primary(ctx, emit)
	if err == nil || ctx.Err() != nil {
		return nil
	}
	msg := err.Error()
	tracker.Set(Status{
		Mode:    fallbackMode,
		Detail:  fallbackDetail + " (per-app collector failed: " + msg + ")",
		Limited: true,
		Error:   msg,
	})
	return runInterfaceFallback(ctx, interval, emit, nil, fallbackMode, fallbackDetail+" (per-app collector failed: "+msg+")", true, msg)
}
