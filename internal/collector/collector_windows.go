//go:build windows

package collector

import (
	"context"
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/0xrawsec/golang-etw/etw"

	"github.com/nahom-network/netpulse/internal/model"
)

// windowsCollector consumes Microsoft-Windows-Kernel-Network ETW events. Each
// TCP/UDP send/receive event carries the owning PID, byte count and remote
// address/port, which gives both per-app and per-remote-IP attribution.
type windowsCollector struct {
	interval time.Duration
	tracker  statusTracker

	mu      sync.Mutex
	pending map[windowsFlow]int64
}

type windowsFlow struct {
	pid      int32
	ip       string
	port     uint16
	proto    string
	outbound bool
}

func newPlatformCollector(interval time.Duration) Collector {
	return &windowsCollector{
		interval: interval,
		tracker: statusTracker{status: Status{
			Mode:    "Starting Windows ETW collector",
			Detail:  "A real-time ETW session on Microsoft-Windows-Kernel-Network attributes TCP and UDP bytes to processes and remote IPs.",
			Limited: true,
		}},
		pending: make(map[windowsFlow]int64),
	}
}

func (c *windowsCollector) Status() Status { return c.tracker.Get() }

func (c *windowsCollector) Start(ctx context.Context, emit EmitFunc) error {
	return runWithFallback(ctx, func(ctx context.Context, emit EmitFunc) error {
		return c.runETW(ctx, emit)
	}, c.interval, &c.tracker, emit,
		"System-wide counters (per-app tracing unavailable)",
		"ETW per-app tracing could not start (run NetPulse as Administrator for per-app and remote-IP data).",
	)
}

func (c *windowsCollector) runETW(ctx context.Context, emit EmitFunc) error {
	// Enable the provider at all levels and filter traffic IDs in the cheap
	// record callback below. Avoiding a server-side event-ID filter descriptor
	// keeps this working across Windows builds with different ETW filter support.
	provider, err := etw.ParseProvider("Microsoft-Windows-Kernel-Network:0xff")
	if err != nil {
		return fmt.Errorf("resolve Kernel-Network provider: %w", err)
	}

	session := etw.NewRealTimeSession("NetPulse-Realtime")
	if err := session.EnableProvider(provider); err != nil {
		return fmt.Errorf("enable Kernel-Network provider: %w", err)
	}

	consumer := etw.NewRealTimeConsumer(ctx)
	// Filter in the ETW record callback as well so unrelated provider events
	// never reach the (more expensive) TDH property parser.
	consumer.EventRecordCallback = func(er *etw.EventRecord) bool {
		return isTrafficEventID(er.EventHeader.EventDescriptor.Id)
	}
	consumer.EventCallback = func(e *etw.Event) error {
		if e != nil {
			c.handleEvent(e)
		}
		return nil
	}
	consumer.FromSessions(session)
	if err := consumer.Start(); err != nil {
		_ = consumer.Stop()
		_ = session.Stop()
		return fmt.Errorf("start ETW consumer: %w", err)
	}

	c.tracker.Set(Status{
		Mode:    "Windows ETW (per-app + remote IP)",
		Detail:  "Real-time Microsoft-Windows-Kernel-Network events are attributed to PIDs, applications and remote IP endpoints.",
		Limited: false,
	})

	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			_ = consumer.Stop()
			_ = session.Stop()
			c.flush(emit)
			return nil
		case <-ticker.C:
			c.flush(emit)
		}
	}
}

func isTrafficEventID(id uint16) bool {
	switch id {
	case 10, 11, 26, 27, 42, 43, 58, 59:
		return true
	}
	return false
}

func (c *windowsCollector) handleEvent(e *etw.Event) {
	id := e.System.EventID
	var proto string
	var outbound bool
	switch id {
	case 10, 26:
		proto, outbound = "TCP", true
	case 11, 27:
		proto, outbound = "TCP", false
	case 42, 58:
		proto, outbound = "UDP", true
	case 43, 59:
		proto, outbound = "UDP", false
	default:
		return
	}

	pid := uint64(propertyUint(e, "PID"))
	size := propertyUint(e, "size")
	if size == 0 {
		return
	}
	var remoteIP, remotePort string
	if outbound {
		remoteIP = propertyString(e, "daddr")
		remotePort = propertyString(e, "dport")
	} else {
		remoteIP = propertyString(e, "saddr")
		remotePort = propertyString(e, "sport")
	}
	flow := windowsFlow{
		pid:      clampPID(pid),
		ip:       normalizeEventIP(remoteIP),
		port:     parsePort(remotePort, proto),
		proto:    proto,
		outbound: outbound,
	}
	if flow.port == 0 {
		flow.ip = ""
	}

	c.mu.Lock()
	c.pending[flow] += clampInt64(size)
	c.mu.Unlock()
}

func (c *windowsCollector) flush(emit EmitFunc) {
	if emit == nil {
		return
	}
	c.mu.Lock()
	if len(c.pending) == 0 {
		c.mu.Unlock()
		return
	}
	pending := c.pending
	c.pending = make(map[windowsFlow]int64)
	c.mu.Unlock()

	combined := make(map[windowsFlow]int64, len(pending))
	for f, n := range pending {
		combined[f] += n
	}
	deltas := make([]model.Delta, 0, len(combined))
	for f, n := range combined {
		d := model.Delta{
			PID:        f.pid,
			RemoteIP:   f.ip,
			RemotePort: f.port,
			Protocol:   f.proto,
		}
		if f.outbound {
			d.TxBytes = n
		} else {
			d.RxBytes = n
		}
		deltas = append(deltas, d)
	}
	emit(deltas)
}

func propertyString(e *etw.Event, name string) string {
	if e == nil {
		return ""
	}
	v, ok := e.GetProperty(name)
	if !ok || v == nil {
		return ""
	}
	switch t := v.(type) {
	case string:
		return strings.TrimSpace(t)
	default:
		return fmt.Sprint(t)
	}
}

func propertyUint(e *etw.Event, name string) uint64 {
	s := propertyString(e, name)
	if s == "" {
		return 0
	}
	// TDH normally formats integers in decimal, but tolerate 0x prefixes and
	// signed values from operator overrides.
	if n, err := strconv.ParseUint(s, 0, 64); err == nil {
		return n
	}
	if n, err := strconv.ParseInt(s, 0, 64); err == nil && n > 0 {
		return uint64(n)
	}
	return 0
}

func normalizeEventIP(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	// Some Windows builds include the scope id for IPv6; ParseIP rejects it.
	if i := strings.IndexByte(raw, '%'); i >= 0 {
		raw = raw[:i]
	}
	ip := net.ParseIP(raw)
	if ip == nil {
		return ""
	}
	if ip.IsUnspecified() {
		return ""
	}
	return ip.String()
}

func parsePort(raw, proto string) uint16 {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0
	}
	if n, err := strconv.ParseUint(raw, 10, 16); err == nil {
		return uint16(n)
	}
	network := "tcp"
	if strings.EqualFold(proto, "UDP") {
		network = "udp"
	}
	if n, err := net.LookupPort(network, strings.ToLower(raw)); err == nil && n > 0 && n < 65536 {
		return uint16(n)
	}
	return 0
}

func clampPID(v uint64) int32 {
	if v > 0x7fffffff {
		return 0
	}
	return int32(v)
}
