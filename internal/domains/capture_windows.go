//go:build windows

package domains

import (
	"context"
	"fmt"
	"strings"

	"github.com/0xrawsec/golang-etw/etw"
)

const dnsClientProviderName = "Microsoft-Windows-DNS-Client"

var dnsClientGUID = etw.MustParseGUIDFromString("1C95126E-7EEA-49A9-A3FE-A378B03DDB4D")

func captureModeName() string {
	return "Windows DNS Client ETW (passive DNS correlation)"
}

// runCapture subscribes to Microsoft-Windows-DNS-Client ETW event 3008 (query
// completed) and correlates each successful query name with the IPv4/IPv6
// answers returned by Windows. It requires an elevated process, which the
// application manifest requests (requireAdministrator).
func runCapture(ctx context.Context, emit func(Observation)) error {
	// Level 0xff, no server-side event-ID descriptor, MatchAnyKeyword
	// 0x400000000000 is the DNS-Client query keyword in the provider manifest.
	provider, err := etw.ParseProvider(dnsClientProviderName + ":0xff::0x400000000000")
	if err != nil {
		return fmt.Errorf("resolve DNS-Client provider: %w", err)
	}
	provider.EnableLevel = 0xff

	session := etw.NewRealTimeSession("monnet-Domains")
	if err := session.EnableProvider(provider); err != nil {
		return fmt.Errorf("enable DNS-Client provider (run as Administrator): %w", err)
	}

	consumer := etw.NewRealTimeConsumer(ctx)
	consumer.EventRecordCallback = func(er *etw.EventRecord) bool {
		if er == nil {
			return false
		}
		return er.EventHeader.ProviderId.Equals(dnsClientGUID) &&
			er.EventHeader.EventDescriptor.Id == 3008
	}
	consumer.EventCallback = func(e *etw.Event) error {
		if e != nil {
			handleDNSEvent(e, emit)
		}
		return nil
	}
	consumer.FromSessions(session)
	if err := consumer.Start(); err != nil {
		_ = consumer.Stop()
		_ = session.Stop()
		return fmt.Errorf("start DNS-Client ETW consumer: %w", err)
	}

	<-ctx.Done()
	_ = consumer.Stop()
	_ = session.Stop()
	return nil
}

func handleDNSEvent(e *etw.Event, emit func(Observation)) {
	if e.System.EventID != 3008 {
		return
	}
	if propertyUint(e, "QueryStatus") != 0 {
		return
	}
	queryName := propertyString(e, "QueryName")
	domain, ok := NormalizeDomain(queryName)
	if !ok {
		return
	}
	for _, ip := range ExtractIPsFromText(propertyString(e, "QueryResults")) {
		emit(Observation{IP: ip, Domain: domain})
	}
}

func propertyString(e *etw.Event, name string) string {
	if e == nil {
		return ""
	}
	value, ok := e.GetProperty(name)
	if !ok || value == nil {
		return ""
	}
	switch typed := value.(type) {
	case string:
		return strings.TrimSpace(typed)
	case []string:
		return strings.Join(typed, "")
	case []interface{}:
		parts := make([]string, 0, len(typed))
		for _, item := range typed {
			parts = append(parts, fmt.Sprint(item))
		}
		return strings.Join(parts, ";")
	default:
		return strings.TrimSpace(fmt.Sprint(typed))
	}
}

func propertyUint(e *etw.Event, name string) uint64 {
	if e == nil {
		return 0
	}
	value, ok := e.GetProperty(name)
	if !ok || value == nil {
		return 0
	}
	switch typed := value.(type) {
	case string:
		s := strings.TrimSpace(typed)
		if n, err := parseUintAuto(s); err == nil {
			return n
		}
	case float64:
		if typed >= 0 {
			return uint64(typed)
		}
	case uint64:
		return typed
	case uint32:
		return uint64(typed)
	case int64:
		if typed >= 0 {
			return uint64(typed)
		}
	case int:
		if typed >= 0 {
			return uint64(typed)
		}
	default:
		if n, err := parseUintAuto(strings.TrimSpace(fmt.Sprint(typed))); err == nil {
			return n
		}
	}
	return 0
}

func parseUintAuto(s string) (uint64, error) {
	if s == "" {
		return 0, fmt.Errorf("empty")
	}
	var n uint64
	_, err := fmt.Sscanf(s, "%d", &n)
	if err == nil {
		return n, nil
	}
	if strings.HasPrefix(strings.ToLower(s), "0x") {
		_, err = fmt.Sscanf(s, "%x", &n)
	}
	return n, err
}
