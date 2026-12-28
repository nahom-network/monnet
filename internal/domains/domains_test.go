package domains

import (
	"encoding/binary"
	"net"
	"path/filepath"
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

func TestNormalizeDomain(t *testing.T) {
	valid := map[string]string{
		"Example.COM.":           "example.com",
		" api.example.com:8443 ": "api.example.com",
		"a-b.c_d.example.test":   "a-b.c_d.example.test",
		"xn--bcher-kva.example":  "xn--bcher-kva.example",
	}
	for input, want := range valid {
		got, ok := NormalizeDomain(input)
		if !ok || got != want {
			t.Errorf("NormalizeDomain(%q) = %q, %v; want %q, true", input, got, ok, want)
		}
	}
	invalid := []string{"", "localhost", "142.250.72.14", "-bad.example", "bad-.example", "bad..example", "bad domain.com", "a." + string(make([]byte, 64)) + ".com"}
	for _, input := range invalid {
		if got, ok := NormalizeDomain(input); ok {
			t.Errorf("NormalizeDomain(%q) = %q, true; want invalid", input, got)
		}
	}
}

func TestExtractIPsFromText(t *testing.T) {
	cases := []struct {
		input string
		want  []string
	}{
		{"142.250.186.68;", []string{"142.250.186.68"}},
		{"type:  5 name: alias.example; 142.250.1.2; 2606:4700:10::6814:179a;", []string{"142.250.1.2", "2606:4700:10::6814:179a"}},
		{"::ffff:104.20.23.154; 104.20.23.154;", []string{"104.20.23.154"}},
		{"-", nil},
		{"", nil},
	}
	for _, tc := range cases {
		got := ExtractIPsFromText(tc.input)
		if len(got) != len(tc.want) {
			t.Errorf("ExtractIPsFromText(%q) = %v, want %v", tc.input, got, tc.want)
			continue
		}
		for i := range got {
			if got[i] != tc.want[i] {
				t.Errorf("ExtractIPsFromText(%q)[%d] = %q, want %q", tc.input, i, got[i], tc.want[i])
			}
		}
	}
}

func TestManagerObservePersistAndToggle(t *testing.T) {
	st := openTestStore(t)
	now := time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)
	m := New(st, true)
	m.now = func() time.Time { return now }
	m.Observe(Observation{IP: "142.250.72.14", Port: 443, Protocol: "tcp", Domain: "www.google.com"})
	now = now.Add(time.Minute)
	m.Observe(Observation{IP: "142.250.72.14", Domain: "youtube.com"})
	m.Observe(Observation{IP: "not-an-ip", Domain: "ignored.example"})
	m.Observe(Observation{IP: "1.1.1.1", Domain: "not a domain"})

	got := m.DomainsForIP("142.250.72.14")
	if len(got) != 2 || got[0] != "youtube.com" || got[1] != "www.google.com" {
		t.Fatalf("DomainsForIP = %v, want newest first", got)
	}
	if got := m.DomainsForIP("1.1.1.1"); len(got) != 0 {
		t.Fatalf("invalid observation stored: %v", got)
	}

	// A fresh manager preloads the persisted cache.
	reloaded := New(st, true)
	if got := reloaded.DomainsForIP("142.250.72.14"); len(got) != 2 || got[0] != "youtube.com" {
		t.Fatalf("reloaded domains = %v", got)
	}

	// Disabling hides domains and drops observations; re-enabling restores cache.
	reloaded.SetEnabled(false)
	if got := reloaded.DomainsForIP("142.250.72.14"); got != nil {
		t.Fatalf("disabled manager returned domains: %v", got)
	}
	reloaded.Observe(Observation{IP: "142.250.72.14", Domain: "hidden.example"})
	reloaded.SetEnabled(true)
	if got := reloaded.DomainsForIP("142.250.72.14"); len(got) != 2 {
		t.Fatalf("re-enabled domains = %v", got)
	}

	reloaded.Clear()
	if got := reloaded.DomainsForIP("142.250.72.14"); got != nil {
		t.Fatalf("Clear left domains in memory: %v", got)
	}
}

func TestPacketInspectorTLSClientHelloAcrossSegments(t *testing.T) {
	inspector := NewPacketInspector()
	hello := buildClientHello("Video.Example.COM")
	var got []Observation
	emit := func(o Observation) { got = append(got, o) }

	frame1 := buildTCPFrame("10.0.0.5", "93.184.216.34", 51000, 443, 1000, hello[:11])
	frame2 := buildTCPFrame("10.0.0.5", "93.184.216.34", 51000, 443, 1011, hello[11:])
	inspector.InspectFrame(frame1, emit)
	if len(got) != 0 {
		t.Fatalf("observation emitted before ClientHello complete: %+v", got)
	}
	inspector.InspectFrame(frame2, emit)
	if len(got) != 1 {
		t.Fatalf("observations = %+v, want 1", got)
	}
	want := Observation{IP: "93.184.216.34", Port: 443, Protocol: "TCP", Domain: "video.example.com"}
	if got[0] != want {
		t.Fatalf("observation = %+v, want %+v", got[0], want)
	}
	// Subsequent segments on the finished flow do not duplicate observations.
	inspector.InspectFrame(frame2, emit)
	if len(got) != 1 {
		t.Fatalf("duplicate observation emitted: %+v", got)
	}
}

func TestPacketInspectorHTTPHost(t *testing.T) {
	inspector := NewPacketInspector()
	request := []byte("GET /download HTTP/1.1\r\nUser-Agent: test\r\nHost: API.Example.co.uk:8080\r\nAccept: */*\r\n\r\n")
	var got []Observation
	inspector.InspectFrame(buildTCPFrame("10.0.0.5", "203.0.113.10", 51001, 8080, 77, request), func(o Observation) {
		got = append(got, o)
	})
	if len(got) != 1 {
		t.Fatalf("observations = %+v, want 1", got)
	}
	want := Observation{IP: "203.0.113.10", Port: 8080, Protocol: "TCP", Domain: "api.example.co.uk"}
	if got[0] != want {
		t.Fatalf("observation = %+v, want %+v", got[0], want)
	}
}

func TestPacketInspectorDNSResponse(t *testing.T) {
	inspector := NewPacketInspector()
	response := buildDNSResponse("cdn.example.com", net.ParseIP("93.184.216.34").To4())
	var got []Observation
	inspector.InspectFrame(buildUDPFrame("10.0.0.1", "10.0.0.5", 53, 53000, response), func(o Observation) {
		got = append(got, o)
	})
	if len(got) != 1 {
		t.Fatalf("observations = %+v, want 1", got)
	}
	if got[0].IP != "93.184.216.34" || got[0].Domain != "cdn.example.com" || got[0].Port != 0 || got[0].Protocol != "" {
		t.Fatalf("unexpected DNS observation: %+v", got[0])
	}
}

func TestPacketInspectorIgnoresNonDomainTraffic(t *testing.T) {
	inspector := NewPacketInspector()
	var got []Observation
	emit := func(o Observation) { got = append(got, o) }
	// Plaintext that is neither HTTP nor TLS.
	inspector.InspectFrame(buildTCPFrame("10.0.0.5", "203.0.113.1", 50000, 9999, 1, []byte("SSH-2.0-OpenSSH_9.0\r\n")), emit)
	// TLS ServerHello (handshake type 2) must not be parsed as a client hello.
	serverHello := []byte{0x16, 0x03, 0x03, 0x00, 0x04, 0x02, 0x00, 0x00, 0x00}
	inspector.InspectFrame(buildTCPFrame("203.0.113.1", "10.0.0.5", 443, 50000, 1, serverHello), emit)
	// DNS query (QR=0) has no answers to correlate.
	query := buildDNSQuery("example.com")
	inspector.InspectFrame(buildUDPFrame("10.0.0.5", "10.0.0.1", 53001, 53, query), emit)
	if len(got) != 0 {
		t.Fatalf("unexpected observations: %+v", got)
	}
}

func buildClientHello(host string) []byte {
	hostBytes := []byte(host)
	sni := make([]byte, 0, 9+len(hostBytes))
	sni = append(sni, 0x00, 0x00) // server_name extension type
	extLen := 2 + 1 + 2 + len(hostBytes)
	sni = append(sni, byte(extLen>>8), byte(extLen))
	listLen := 1 + 2 + len(hostBytes)
	sni = append(sni, byte(listLen>>8), byte(listLen), 0x00)
	sni = append(sni, byte(len(hostBytes)>>8), byte(len(hostBytes)))
	sni = append(sni, hostBytes...)

	body := []byte{0x03, 0x03}
	body = append(body, make([]byte, 32)...) // random
	body = append(body, 0)                   // session id length
	body = append(body, 0x00, 0x02, 0x13, 0x01)
	body = append(body, 0x01, 0x00)
	body = append(body, byte(len(sni)>>8), byte(len(sni)))
	body = append(body, sni...)

	handshake := []byte{0x01, byte(len(body) >> 16), byte(len(body) >> 8), byte(len(body))}
	handshake = append(handshake, body...)
	record := []byte{0x16, 0x03, 0x01, byte(len(handshake) >> 8), byte(len(handshake))}
	return append(record, handshake...)
}

func buildTCPFrame(src, dst string, sport, dport uint16, seq uint32, payload []byte) []byte {
	tcp := make([]byte, 20, 20+len(payload))
	binary.BigEndian.PutUint16(tcp[0:2], sport)
	binary.BigEndian.PutUint16(tcp[2:4], dport)
	binary.BigEndian.PutUint32(tcp[4:8], seq)
	tcp[12] = 5 << 4
	tcp = append(tcp, payload...)
	return buildIPv4Frame(src, dst, 6, tcp)
}

func buildUDPFrame(src, dst string, sport, dport uint16, payload []byte) []byte {
	udp := make([]byte, 8, 8+len(payload))
	binary.BigEndian.PutUint16(udp[0:2], sport)
	binary.BigEndian.PutUint16(udp[2:4], dport)
	binary.BigEndian.PutUint16(udp[4:6], uint16(8+len(payload)))
	udp = append(udp, payload...)
	return buildIPv4Frame(src, dst, 17, udp)
}

func buildIPv4Frame(src, dst string, proto byte, payload []byte) []byte {
	ip := make([]byte, 20, 20+len(payload))
	ip[0] = 0x45
	binary.BigEndian.PutUint16(ip[2:4], uint16(20+len(payload)))
	ip[8] = 64
	ip[9] = proto
	copy(ip[12:16], net.ParseIP(src).To4())
	copy(ip[16:20], net.ParseIP(dst).To4())
	ip = append(ip, payload...)
	frame := make([]byte, 14, 14+len(ip))
	binary.BigEndian.PutUint16(frame[12:14], 0x0800)
	return append(frame, ip...)
}

func buildDNSQuery(name string) []byte {
	msg := make([]byte, 12)
	binary.BigEndian.PutUint16(msg[4:6], 1)
	for _, label := range splitLabels(name) {
		msg = append(msg, byte(len(label)))
		msg = append(msg, label...)
	}
	msg = append(msg, 0, 0, 1, 0, 1)
	return msg
}

func buildDNSResponse(name string, ip4 []byte) []byte {
	msg := buildDNSQuery(name)
	binary.BigEndian.PutUint16(msg[2:4], 0x8180) // response, recursion available
	binary.BigEndian.PutUint16(msg[6:8], 1)      // one answer
	msg = append(msg, 0xc0, 0x0c)                // pointer to question name
	msg = append(msg, 0x00, 0x01, 0x00, 0x01)    // type A, class IN
	msg = append(msg, 0x00, 0x00, 0x00, 0x3c)    // TTL 60
	msg = append(msg, 0x00, 0x04)                // RDLENGTH
	return append(msg, ip4...)
}

func splitLabels(name string) [][]byte {
	var parts [][]byte
	start := 0
	for i := 0; i <= len(name); i++ {
		if i == len(name) || name[i] == '.' {
			parts = append(parts, []byte(name[start:i]))
			start = i + 1
		}
	}
	return parts
}
