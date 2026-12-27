//go:build darwin

package collector

import (
	"bytes"
	"context"
	"fmt"
	"math"
	"os/exec"
	"strconv"
	"time"
)

// darwinCollector runs Apple's nettop in delta CSV mode. nettop reports
// per-process byte deltas for non-loopback interfaces; it does not expose a
// stable remote-peer breakdown, so macOS reports remote IPs only through the
// fallback (none) and shows the limitation in Settings.
type darwinCollector struct {
	interval time.Duration
	tracker  statusTracker
}

func newPlatformCollector(interval time.Duration) Collector {
	return &darwinCollector{
		interval: interval,
		tracker: statusTracker{status: Status{
			Mode:    "Starting macOS nettop collector",
			Detail:  "Apple's nettop reports per-process byte deltas.",
			Limited: true,
		}},
	}
}

func (c *darwinCollector) Status() Status { return c.tracker.Get() }

func (c *darwinCollector) Start(ctx context.Context, emit EmitFunc) error {
	return runWithFallback(ctx, func(ctx context.Context, emit EmitFunc) error {
		return c.runNettop(ctx, emit)
	}, c.interval, &c.tracker, emit,
		"System-wide counters (per-app tracing unavailable)",
		"nettop could not be started; interface counters are being used.",
	)
}

func (c *darwinCollector) runNettop(ctx context.Context, emit EmitFunc) error {
	seconds := int(math.Round(c.interval.Seconds()))
	if seconds < 1 {
		seconds = 1
	}
	cmd := exec.CommandContext(ctx, "/usr/bin/nettop",
		"-P", "-d", "-L", "0", "-x", "-n", "-t", "external",
		"-s", strconv.Itoa(seconds),
		"-J", "bytes_in,bytes_out",
	)
	// Keep stdin closed; otherwise nettop can spin the CPU on some macOS builds.
	cmd.Stdin = nil
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("nettop stdout pipe: %w", err)
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start nettop: %w", err)
	}

	c.tracker.Set(Status{
		Mode:    "macOS nettop (per-app; remote IPs not attributed)",
		Detail:  "Apple's nettop reports per-process download/upload byte deltas every second. Per-remote-IP attribution is not available in this macOS collector.",
		Limited: false,
	})

	parseErr := parseNettopCSV(stdout, emit, true)
	waitErr := cmd.Wait()
	if ctx.Err() != nil {
		return nil
	}
	if parseErr != nil {
		return parseErr
	}
	if waitErr != nil {
		msg := stderr.String()
		if len(msg) > 200 {
			msg = msg[:200]
		}
		return fmt.Errorf("nettop stopped: %v (%s)", waitErr, msg)
	}
	return nil
}
