//go:build linux && amd64

package collector

import (
	"math/bits"
	"net"
	"testing"
)

func TestDecodeBPFEndpoint(t *testing.T) {
	// IPv4 142.250.72.14 = 8E FA 48 0E in network byte order. On a little-endian
	// host the u32 load is 0x0E48FA8E, so decode must read low byte first.
	// Port 443 (0x01BB) is stored in network byte order in memory; a
	// little-endian userspace read of the key field yields 0xBB01.
	v4 := bpfFlowKey{PidTgid: 42 << 32, Addr: [4]uint32{0x0E48FA8E}, Port: bits.ReverseBytes16(443), Family: 2, Proto: 6}
	ip, port, proto, ok := decodeBPFEndpoint(v4)
	if !ok || ip != "142.250.72.14" || port != 443 || proto != "TCP" {
		t.Fatalf("v4 decode = %q %d %q %v", ip, port, proto, ok)
	}

	// IPv6 2001:db8::1 in raw network byte order grouped into four little-endian
	// u32 words, matching the in-memory bytes in the BPF flow key.
	want := net.ParseIP("2001:db8::1").To16()
	var addr [4]uint32
	for i := 0; i < 4; i++ {
		addr[i] = uint32(want[i*4]) | uint32(want[i*4+1])<<8 |
			uint32(want[i*4+2])<<16 | uint32(want[i*4+3])<<24
	}
	ip, port, proto, ok = decodeBPFEndpoint(bpfFlowKey{Addr: addr, Port: bits.ReverseBytes16(8443), Family: 10, Proto: 17})
	if !ok || ip != "2001:db8::1" || port != 8443 || proto != "UDP" {
		t.Fatalf("v6 decode = %q %d %q %v", ip, port, proto, ok)
	}

	// Zero address/port means unconnected UDP: not an endpoint, but the
	// caller still accounts the PID's bytes.
	if _, _, _, ok := decodeBPFEndpoint(bpfFlowKey{Family: 2, Proto: 17}); ok {
		t.Fatal("zero endpoint should not decode as valid")
	}
}

func TestEmbeddedTrafficObject(t *testing.T) {
	spec, err := loadTraffic()
	if err != nil {
		t.Fatalf("embedded eBPF object invalid: %v", err)
	}
	for _, name := range []string{"entry_tcp_sendmsg", "ret_tcp_sendmsg", "entry_udp_recvmsg", "ret_udp_recvmsg"} {
		if spec.Programs[name] == nil {
			t.Errorf("missing program %s", name)
		}
	}
	for _, name := range []string{"rx_flows", "tx_flows", "pending_flow"} {
		if spec.Maps[name] == nil {
			t.Errorf("missing map %s", name)
		}
	}
	if spec.Maps["rx_flows"].KeySize != 32 {
		t.Errorf("flow key size = %d, want 32", spec.Maps["rx_flows"].KeySize)
	}
}
