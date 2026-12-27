//go:build linux && !amd64

package collector

import "time"

// On Linux architectures other than amd64, v0.1.0 does not embed an eBPF
// program and uses the system-wide fallback collector.
func newPlatformCollector(interval time.Duration) Collector {
	return newFallbackCollector(
		interval,
		"Linux interface counters (per-app tracing unavailable on this architecture)",
		"eBPF per-app tracing is currently built for linux/amd64 only. Total interface counters are still recorded as System (unattributed).",
		true,
		"",
	)
}
