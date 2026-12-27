//go:build linux && amd64

package collector

import (
	"context"
	"encoding/binary"
	"fmt"
	"math/bits"
	"net"
	"strings"
	"time"

	"github.com/cilium/ebpf"
	"github.com/cilium/ebpf/link"
	"github.com/cilium/ebpf/rlimit"

	"github.com/nahom-network/netpulse/internal/model"
)

// ebpfLinuxCollector traces TCP/UDP send and receive calls with kprobes and
// attributes returned byte counts to (pid, remote IP, remote port, protocol).
// It needs root or CAP_BPF + CAP_PERFMON and a kernel with BTF; otherwise
// Start falls back to system-wide interface counters.
type ebpfLinuxCollector struct {
	interval time.Duration
	tracker  statusTracker
}

type bpfFlowKey struct {
	PidTgid uint64
	Addr    [4]uint32
	Port    uint16
	Family  uint16
	Proto   uint16
	Pad     uint16
}

type bpfEndpointKey struct {
	pid   int32
	ip    string
	port  uint16
	proto string
}

func newPlatformCollector(interval time.Duration) Collector {
	return &ebpfLinuxCollector{
		interval: interval,
		tracker: statusTracker{status: Status{
			Mode:    "Starting Linux eBPF collector",
			Detail:  "Kprobes on TCP/UDP send and receive paths attribute bytes to PIDs and remote endpoints. Requires root or CAP_BPF + CAP_PERFMON.",
			Limited: true,
		}},
	}
}

func (c *ebpfLinuxCollector) Status() Status { return c.tracker.Get() }

func (c *ebpfLinuxCollector) Start(ctx context.Context, emit EmitFunc) error {
	return runWithFallback(ctx, func(ctx context.Context, emit EmitFunc) error {
		return c.run(ctx, emit)
	}, c.interval, &c.tracker, emit,
		"Linux interface counters (per-app tracing unavailable)",
		"eBPF per-app tracing could not start (run as root or grant CAP_BPF and CAP_PERFMON).",
	)
}

func (c *ebpfLinuxCollector) run(ctx context.Context, emit EmitFunc) error {
	// Older kernels charge BPF map memory to RLIMIT_MEMLOCK. Raising the soft
	// limit is harmless on kernels that use memcg accounting instead.
	_ = rlimit.RemoveMemlock()
	var objs trafficObjects
	if err := loadTrafficObjects(&objs, nil); err != nil {
		lower := strings.ToLower(err.Error())
		if strings.Contains(lower, "operation not permitted") || strings.Contains(lower, "permission denied") ||
			strings.Contains(lower, "memlock") || strings.Contains(lower, "rlimit") {
			return fmt.Errorf("permission denied while loading eBPF programs (run as root or grant CAP_BPF and CAP_PERFMON)")
		}
		return fmt.Errorf("load eBPF objects: %w", err)
	}
	defer objs.Close()

	var links []link.Link
	defer func() {
		for _, l := range links {
			_ = l.Close()
		}
	}()

	attachPair := func(entrySym string, entryProg *ebpf.Program, retSym string, retProg *ebpf.Program, optional bool) error {
		l1, err := link.Kprobe(entrySym, entryProg, nil)
		if err != nil {
			if optional {
				return err
			}
			return fmt.Errorf("attach kprobe/%s: %w", entrySym, err)
		}
		l2, err := link.Kretprobe(retSym, retProg, nil)
		if err != nil {
			_ = l1.Close()
			if optional {
				return err
			}
			return fmt.Errorf("attach kretprobe/%s: %w", retSym, err)
		}
		links = append(links, l1, l2)
		return nil
	}

	// TCP is required; without it fall back rather than show incomplete data.
	if err := attachPair("tcp_sendmsg", objs.EntryTcpSendmsg, "tcp_sendmsg", objs.RetTcpSendmsg, false); err != nil {
		return err
	}
	if err := attachPair("tcp_recvmsg", objs.EntryTcpRecvmsg, "tcp_recvmsg", objs.RetTcpRecvmsg, false); err != nil {
		return err
	}
	// UDP symbols exist on supported kernels, but keep them optional so a
	// hardening patch that hides one does not disable TCP attribution.
	udpOK := true
	if err := attachPair("udp_sendmsg", objs.EntryUdpSendmsg, "udp_sendmsg", objs.RetUdpSendmsg, true); err != nil {
		udpOK = false
	}
	if err := attachPair("udp_recvmsg", objs.EntryUdpRecvmsg, "udp_recvmsg", objs.RetUdpRecvmsg, true); err != nil {
		udpOK = false
	}

	detail := "eBPF kretprobes attribute TCP bytes to PIDs and remote IP endpoints."
	if udpOK {
		detail = "eBPF kretprobes attribute TCP and UDP bytes to PIDs and remote IP endpoints."
	} else {
		detail += " UDP hooks were unavailable on this kernel, so only TCP is attributed."
	}
	c.tracker.Set(Status{
		Mode:    "Linux eBPF (per-app + remote IP)",
		Detail:  detail,
		Limited: false,
	})

	prevRx := make(map[bpfFlowKey]uint64)
	prevTx := make(map[bpfFlowKey]uint64)
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			c.poll(objs.RxFlows, objs.TxFlows, prevRx, prevTx, emit)
			return nil
		case <-ticker.C:
			c.poll(objs.RxFlows, objs.TxFlows, prevRx, prevTx, emit)
		}
	}
}

func (c *ebpfLinuxCollector) poll(rxMap, txMap *ebpf.Map, prevRx, prevTx map[bpfFlowKey]uint64, emit EmitFunc) {
	if emit == nil || rxMap == nil || txMap == nil {
		return
	}
	acc := make(map[bpfEndpointKey]*model.Delta)
	collect := func(m *ebpf.Map, prev map[bpfFlowKey]uint64, outbound bool) {
		if m == nil {
			return
		}
		next := make(map[bpfFlowKey]uint64)
		local := make(map[bpfEndpointKey]*model.Delta)
		iter := m.Iterate()
		var key bpfFlowKey
		var perCPU []uint64
		for iter.Next(&key, &perCPU) {
			var total uint64
			for _, v := range perCPU {
				total += v
			}
			if total == 0 {
				continue
			}
			next[key] = total
			delta := total
			if old, ok := prev[key]; ok && total >= old {
				delta = total - old
			}
			if delta == 0 {
				continue
			}
			ip, port, proto, ok := decodeBPFEndpoint(key)
			if !ok {
				ip, port = "", 0
			}
			ek := bpfEndpointKey{pid: int32(key.PidTgid >> 32), ip: ip, port: port, proto: proto}
			d := local[ek]
			if d == nil {
				d = &model.Delta{PID: ek.pid, RemoteIP: ek.ip, RemotePort: ek.port, Protocol: ek.proto}
				local[ek] = d
			}
			if outbound {
				d.TxBytes += clampInt64(delta)
			} else {
				d.RxBytes += clampInt64(delta)
			}
		}
		// A concurrent LRU eviction can abort iteration. In that case discard
		// this map's sample and keep the old snapshot so bytes are neither lost
		// nor double counted; the next poll will pick them up.
		if err := iter.Err(); err != nil {
			return
		}
		for k, v := range local {
			d := acc[k]
			if d == nil {
				acc[k] = v
				continue
			}
			d.RxBytes += v.RxBytes
			d.TxBytes += v.TxBytes
		}
		// prev is a map reference; copy the new snapshot into it in place.
		clear(prev)
		for k, v := range next {
			prev[k] = v
		}
	}
	collect(rxMap, prevRx, false)
	collect(txMap, prevTx, true)
	if len(acc) == 0 {
		return
	}
	deltas := make([]model.Delta, 0, len(acc))
	for _, d := range acc {
		deltas = append(deltas, *d)
	}
	emit(deltas)
}

// decodeBPFEndpoint converts the in-kernel key into a display endpoint.
// IPv4 addresses are stored in network byte order inside a u32 loaded on a
// little-endian host, so the in-memory bytes are recovered low byte first.
// IPv6 words are written back into their original 16-byte memory order.
func decodeBPFEndpoint(k bpfFlowKey) (ip string, port uint16, proto string, ok bool) {
	switch k.Proto {
	case 6:
		proto = "TCP"
	case 17:
		proto = "UDP"
	default:
		proto = "TCP"
	}
	if k.Port == 0 || k.Family == 0 {
		return "", 0, proto, false
	}
	// skc_dport is network byte order. The raw 16-bit value is carried through
	// the BPF key in memory order, so a little-endian userspace read sees the
	// bytes swapped; convert back to host order before displaying the port.
	port = bits.ReverseBytes16(k.Port)
	if port == 0 {
		return "", 0, proto, false
	}
	switch k.Family {
	case 2:
		a := k.Addr[0]
		if a == 0 {
			return "", 0, proto, false
		}
		b := []byte{byte(a), byte(a >> 8), byte(a >> 16), byte(a >> 24)}
		parsed := net.IP(b)
		if parsed.IsUnspecified() {
			return "", 0, proto, false
		}
		return parsed.String(), port, proto, true
	case 10:
		b := make([]byte, 16)
		for i := 0; i < 4; i++ {
			binary.LittleEndian.PutUint32(b[i*4:], k.Addr[i])
		}
		parsed := net.IP(b)
		if parsed.IsUnspecified() {
			return "", 0, proto, false
		}
		return parsed.String(), port, proto, true
	default:
		return "", 0, proto, false
	}
}
