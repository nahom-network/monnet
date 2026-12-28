package domains

import (
	"bytes"
	"encoding/binary"
	"net"
	"strings"
	"sync"
	"time"
)

type parseStatus int

const (
	parseNeedMore parseStatus = iota
	parseFound
	parseNotFound
)

type flowKey struct {
	SrcIP   string
	DstIP   string
	SrcPort uint16
	DstPort uint16
}

type flowState struct {
	nextSeq uint32
	buf     []byte
	done    bool
	updated time.Time
}

// PacketInspector extracts domains from captured packets. It keeps small
// per-flow TCP reassembly buffers for the first client payload and parses DNS
// answers from port 53. It is safe for concurrent use, though a capture loop
// normally feeds it from a single goroutine.
type PacketInspector struct {
	mu       sync.Mutex
	flows    map[flowKey]*flowState
	maxFlows int
	now      func() time.Time
}

// NewPacketInspector creates an inspector with a bounded flow table.
func NewPacketInspector() *PacketInspector {
	return &PacketInspector{
		flows:    make(map[flowKey]*flowState),
		maxFlows: 4096,
		now:      time.Now,
	}
}

// InspectFrame inspects one captured link-layer frame (Ethernet with optional
// VLAN tag, Linux cooked loopback Ethernet, or raw IP) and emits observations.
func (p *PacketInspector) InspectFrame(frame []byte, emit func(Observation)) {
	if emit == nil {
		return
	}
	pkt, ok := stripLinkLayer(frame)
	if !ok {
		return
	}
	switch pkt[0] >> 4 {
	case 4:
		p.inspectIPv4(pkt, emit)
	case 6:
		p.inspectIPv6(pkt, emit)
	}
}

func stripLinkLayer(frame []byte) ([]byte, bool) {
	if len(frame) < 1 {
		return nil, false
	}
	if v := frame[0] >> 4; v == 4 || v == 6 {
		return frame, true
	}
	if len(frame) < 14 {
		return nil, false
	}
	etherType := binary.BigEndian.Uint16(frame[12:14])
	off := 14
	for etherType == 0x8100 || etherType == 0x88a8 || etherType == 0x9100 {
		if len(frame) < off+4 {
			return nil, false
		}
		etherType = binary.BigEndian.Uint16(frame[off+2 : off+4])
		off += 4
	}
	switch etherType {
	case 0x0800, 0x86DD:
		return frame[off:], true
	default:
		return nil, false
	}
}

func (p *PacketInspector) inspectIPv4(pkt []byte, emit func(Observation)) {
	if len(pkt) < 20 {
		return
	}
	ihl := int(pkt[0]&0x0f) * 4
	if ihl < 20 || ihl > len(pkt) {
		return
	}
	total := int(binary.BigEndian.Uint16(pkt[2:4]))
	if total < ihl {
		return
	}
	if total > len(pkt) {
		total = len(pkt)
	}
	// Drop fragmented IPv4 packets; the transport header/payload is incomplete
	// for non-first fragments and SNI can span fragments.
	if binary.BigEndian.Uint16(pkt[6:8])&0x3fff != 0 {
		return
	}
	proto := pkt[9]
	src := net.IP(pkt[12:16]).String()
	dst := net.IP(pkt[16:20]).String()
	p.inspectTransport(src, dst, proto, pkt[ihl:total], emit)
}

func (p *PacketInspector) inspectIPv6(pkt []byte, emit func(Observation)) {
	if len(pkt) < 40 {
		return
	}
	payloadLen := int(binary.BigEndian.Uint16(pkt[4:6]))
	end := 40 + payloadLen
	if end > len(pkt) {
		end = len(pkt)
	}
	next := pkt[6]
	src := net.IP(pkt[8:24]).String()
	dst := net.IP(pkt[24:40]).String()
	off := 40
	for {
		switch next {
		case 0, 43, 60: // Hop-by-Hop, Routing, Destination Options
			if off+2 > end {
				return
			}
			hdrLen := (int(pkt[off+1]) + 1) * 8
			if hdrLen < 8 || off+hdrLen > end {
				return
			}
			next = pkt[off]
			off += hdrLen
		case 44: // Fragment header: skip fragmented traffic.
			return
		case 51: // Authentication Header
			if off+2 > end {
				return
			}
			hdrLen := (int(pkt[off+1]) + 2) * 4
			if hdrLen < 8 || off+hdrLen > end {
				return
			}
			next = pkt[off]
			off += hdrLen
		default:
			p.inspectTransport(src, dst, next, pkt[off:end], emit)
			return
		}
	}
}

func (p *PacketInspector) inspectTransport(srcIP, dstIP string, proto byte, payload []byte, emit func(Observation)) {
	switch proto {
	case 6: // TCP
		if len(payload) < 20 {
			return
		}
		srcPort := binary.BigEndian.Uint16(payload[0:2])
		dstPort := binary.BigEndian.Uint16(payload[2:4])
		seq := binary.BigEndian.Uint32(payload[4:8])
		dataOff := int(payload[12]>>4) * 4
		if dataOff < 20 || dataOff > len(payload) {
			return
		}
		// DNS over TCP is uncommon; skip it rather than misinterpret the 2-byte
		// length prefix as a TLS/HTTP stream.
		if srcPort == 53 || dstPort == 53 {
			return
		}
		data := payload[dataOff:]
		if len(data) == 0 {
			return
		}
		key := flowKey{SrcIP: srcIP, DstIP: dstIP, SrcPort: srcPort, DstPort: dstPort}
		p.inspectTCP(key, seq, data, emit)
	case 17: // UDP
		if len(payload) < 8 {
			return
		}
		srcPort := binary.BigEndian.Uint16(payload[0:2])
		dstPort := binary.BigEndian.Uint16(payload[2:4])
		if srcPort != 53 && dstPort != 53 {
			return
		}
		for _, answer := range parseDNSAnswers(payload[8:]) {
			emit(Observation{IP: answer.IP, Domain: answer.Domain})
		}
	}
}

func (p *PacketInspector) inspectTCP(key flowKey, seq uint32, data []byte, emit func(Observation)) {
	p.mu.Lock()
	if len(p.flows) >= p.maxFlows {
		now := p.now()
		for k, state := range p.flows {
			if state.done || now.Sub(state.updated) > 2*time.Minute {
				delete(p.flows, k)
			}
		}
		if len(p.flows) >= p.maxFlows {
			p.flows = make(map[flowKey]*flowState)
		}
	}
	state := p.flows[key]
	if state == nil {
		state = &flowState{}
		p.flows[key] = state
	}
	state.updated = p.now()
	if state.done {
		p.mu.Unlock()
		return
	}

	switch {
	case len(state.buf) == 0:
		state.buf = append(state.buf[:0], data...)
		state.nextSeq = seq + uint32(len(data))
	case seq == state.nextSeq:
		state.buf = append(state.buf, data...)
		state.nextSeq += uint32(len(data))
	case seq < state.nextSeq:
		overlap := state.nextSeq - seq
		if int(overlap) < len(data) {
			state.buf = append(state.buf, data[overlap:]...)
			state.nextSeq += uint32(len(data)) - overlap
		}
	default:
		// Gap: restart at the newest segment.
		state.buf = append(state.buf[:0], data...)
		state.nextSeq = seq + uint32(len(data))
	}

	if len(state.buf) > 16384 {
		state.done = true
		state.buf = nil
		p.mu.Unlock()
		return
	}
	buf := append([]byte(nil), state.buf...)
	p.mu.Unlock()

	domain, status := inspectStream(buf)
	if status == parseNeedMore {
		return
	}
	p.mu.Lock()
	if current := p.flows[key]; current != nil {
		current.done = true
		current.buf = nil
	}
	p.mu.Unlock()
	if status == parseFound && domain != "" {
		emit(Observation{
			IP:       key.DstIP,
			Port:     key.DstPort,
			Protocol: "TCP",
			Domain:   domain,
		})
	}
}

func inspectStream(buf []byte) (string, parseStatus) {
	if len(buf) == 0 {
		return "", parseNeedMore
	}
	if buf[0] == 0x16 {
		return parseTLSClientHello(buf)
	}
	return parseHTTPHost(buf)
}

var httpMethods = []string{"GET", "POST", "HEAD", "PUT", "DELETE", "OPTIONS", "PATCH", "CONNECT", "TRACE"}

func parseHTTPHost(buf []byte) (string, parseStatus) {
	space := bytes.IndexByte(buf, ' ')
	if space < 0 {
		for _, method := range httpMethods {
			if strings.HasPrefix(method, string(buf)) {
				return "", parseNeedMore
			}
		}
		return "", parseNotFound
	}
	method := string(buf[:space])
	validMethod := false
	for _, candidate := range httpMethods {
		if method == candidate {
			validMethod = true
			break
		}
	}
	if !validMethod {
		return "", parseNotFound
	}

	end := bytes.Index(buf, []byte("\r\n\r\n"))
	sep := 4
	if end < 0 {
		end = bytes.Index(buf, []byte("\n\n"))
		sep = 2
	}
	if end < 0 {
		if len(buf) > 16384 {
			return "", parseNotFound
		}
		return "", parseNeedMore
	}
	_ = sep
	headers := strings.ReplaceAll(string(buf[space+1:end]), "\r\n", "\n")
	lines := strings.Split(headers, "\n")
	for _, line := range lines[1:] {
		colon := strings.IndexByte(line, ':')
		if colon <= 0 {
			continue
		}
		if !strings.EqualFold(strings.TrimSpace(line[:colon]), "host") {
			continue
		}
		host := strings.TrimSpace(line[colon+1:])
		if h, _, err := net.SplitHostPort(host); err == nil {
			host = h
		} else if i := strings.LastIndexByte(host, ':'); i > 0 && strings.Count(host, ":") == 1 {
			host = host[:i]
		}
		domain, ok := NormalizeDomain(host)
		if !ok {
			return "", parseNotFound
		}
		return domain, parseFound
	}
	return "", parseNotFound
}

func parseTLSClientHello(buf []byte) (string, parseStatus) {
	var handshake []byte
	pos := 0
	for {
		if len(handshake) >= 4 {
			if handshake[0] != 0x01 {
				return "", parseNotFound
			}
			msgLen := int(handshake[1])<<16 | int(handshake[2])<<8 | int(handshake[3])
			if msgLen < 34 || msgLen > 65535 {
				return "", parseNotFound
			}
			if len(handshake) >= 4+msgLen {
				host, ok := parseClientHelloBody(handshake[4 : 4+msgLen])
				if ok && host != "" {
					return host, parseFound
				}
				return "", parseNotFound
			}
		}
		if pos == len(buf) {
			return "", parseNeedMore
		}
		if len(buf)-pos < 5 {
			return "", parseNeedMore
		}
		if buf[pos] != 0x16 || buf[pos+1] != 0x03 {
			return "", parseNotFound
		}
		recLen := int(binary.BigEndian.Uint16(buf[pos+3 : pos+5]))
		if recLen <= 0 || recLen > 18432 {
			return "", parseNotFound
		}
		if len(buf)-pos-5 < recLen {
			return "", parseNeedMore
		}
		handshake = append(handshake, buf[pos+5:pos+5+recLen]...)
		pos += 5 + recLen
		if len(handshake) > 65539 {
			return "", parseNotFound
		}
	}
}

func parseClientHelloBody(body []byte) (string, bool) {
	if len(body) < 34 {
		return "", false
	}
	off := 34
	if off >= len(body) {
		return "", false
	}
	sessionLen := int(body[off])
	off++
	if off+sessionLen > len(body) {
		return "", false
	}
	off += sessionLen
	if off+2 > len(body) {
		return "", false
	}
	cipherLen := int(binary.BigEndian.Uint16(body[off : off+2]))
	off += 2
	if off+cipherLen > len(body) {
		return "", false
	}
	off += cipherLen
	if off >= len(body) {
		return "", false
	}
	compLen := int(body[off])
	off++
	if off+compLen > len(body) {
		return "", false
	}
	off += compLen
	if off == len(body) {
		return "", true // No extensions, hence no SNI.
	}
	if off+2 > len(body) {
		return "", false
	}
	extLen := int(binary.BigEndian.Uint16(body[off : off+2]))
	off += 2
	end := off + extLen
	if end > len(body) {
		return "", false
	}
	for off+4 <= end {
		extType := binary.BigEndian.Uint16(body[off : off+2])
		extSize := int(binary.BigEndian.Uint16(body[off+2 : off+4]))
		off += 4
		if off+extSize > end {
			return "", false
		}
		if extType == 0x0000 {
			ext := body[off : off+extSize]
			if len(ext) < 2 {
				return "", false
			}
			listLen := int(binary.BigEndian.Uint16(ext[:2]))
			if 2+listLen > len(ext) {
				return "", false
			}
			pos := 2
			for pos+3 <= 2+listLen {
				nameType := ext[pos]
				nameLen := int(binary.BigEndian.Uint16(ext[pos+1 : pos+3]))
				pos += 3
				if pos+nameLen > 2+listLen {
					return "", false
				}
				if nameType == 0 {
					domain, ok := NormalizeDomain(string(ext[pos : pos+nameLen]))
					if ok {
						return domain, true
					}
					return "", false
				}
				pos += nameLen
			}
			return "", false
		}
		off += extSize
	}
	return "", true // No SNI extension (e.g. ECH-only handshakes).
}

type dnsResult struct {
	IP     string
	Domain string
}

func parseDNSAnswers(msg []byte) []dnsResult {
	if len(msg) < 12 {
		return nil
	}
	flags := binary.BigEndian.Uint16(msg[2:4])
	if flags&0x8000 == 0 { // Not a response.
		return nil
	}
	qdCount := int(binary.BigEndian.Uint16(msg[4:6]))
	anCount := int(binary.BigEndian.Uint16(msg[6:8]))
	if qdCount < 1 || anCount < 1 {
		return nil
	}
	off := 12
	var qname string
	for i := 0; i < qdCount; i++ {
		name, next, ok := readDNSName(msg, off)
		if !ok {
			return nil
		}
		if i == 0 {
			qname = name
		}
		off = next
		if off+4 > len(msg) {
			return nil
		}
		off += 4
	}
	domain, ok := NormalizeDomain(qname)
	if !ok {
		return nil
	}
	var out []dnsResult
	for i := 0; i < anCount; i++ {
		_, next, ok := readDNSName(msg, off)
		if !ok {
			return out
		}
		off = next
		if off+10 > len(msg) {
			return out
		}
		rrType := binary.BigEndian.Uint16(msg[off : off+2])
		rdLen := int(binary.BigEndian.Uint16(msg[off+8 : off+10]))
		off += 10
		if off+rdLen > len(msg) {
			return out
		}
		switch rrType {
		case 1: // A
			if rdLen == 4 {
				out = append(out, dnsResult{IP: net.IP(msg[off : off+4]).String(), Domain: domain})
			}
		case 28: // AAAA
			if rdLen == 16 {
				out = append(out, dnsResult{IP: net.IP(msg[off : off+16]).String(), Domain: domain})
			}
		}
		off += rdLen
	}
	return out
}

func readDNSName(msg []byte, off int) (string, int, bool) {
	if off < 0 || off >= len(msg) {
		return "", off, false
	}
	var labels []string
	pos := off
	end := off
	jumped := false
	jumps := 0
	for {
		if pos >= len(msg) {
			return "", off, false
		}
		length := int(msg[pos])
		if length == 0 {
			if !jumped {
				end = pos + 1
			}
			break
		}
		if length&0xc0 == 0xc0 {
			if pos+1 >= len(msg) {
				return "", off, false
			}
			ptr := int(binary.BigEndian.Uint16(msg[pos:pos+2]) & 0x3fff)
			if !jumped {
				end = pos + 2
				jumped = true
			}
			pos = ptr
			jumps++
			if jumps > 16 || pos >= len(msg) {
				return "", off, false
			}
			continue
		}
		if length&0xc0 != 0 || length > 63 {
			return "", off, false
		}
		pos++
		if pos+length > len(msg) {
			return "", off, false
		}
		labels = append(labels, string(msg[pos:pos+length]))
		pos += length
		if len(labels) > 127 {
			return "", off, false
		}
		if !jumped {
			end = pos
		}
	}
	if len(labels) == 0 {
		return "", end, true
	}
	return strings.Join(labels, "."), end, true
}

// ExtractIPsFromText pulls IPv4/IPv6 addresses out of a Windows DNS-Client
// QueryResults string, which can look like "142.250.186.68;" or
// "type: 5 name: alias; 142.250.1.2; 2606:4700::1;".
func ExtractIPsFromText(text string) []string {
	fields := strings.FieldsFunc(text, func(r rune) bool {
		switch r {
		case ';', ' ', '\t', '\r', '\n', ',', '[', ']', '(', ')', '"', '\'':
			return true
		}
		return false
	})
	seen := make(map[string]struct{})
	var out []string
	for _, field := range fields {
		ip := normalizeIP(strings.TrimSuffix(field, "."))
		if ip == "" {
			continue
		}
		if _, ok := seen[ip]; ok {
			continue
		}
		seen[ip] = struct{}{}
		out = append(out, ip)
	}
	return out
}
