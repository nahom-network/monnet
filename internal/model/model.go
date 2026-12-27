// Package model contains the shared data types passed between collectors,
// the aggregation service and persistent storage.
package model

import (
	"path/filepath"
	"strings"
	"unicode"
)

// UnattributedApp is used when the operating system will only reveal total
// interface counters and not the owning process.
const UnattributedApp = "System (unattributed)"

// Delta is one unit of observed traffic emitted by a platform collector.
// A collector may emit many deltas per sample interval. App/Path may be set
// explicitly (used by fallback collectors); otherwise the service resolves
// PID to an application.
type Delta struct {
	PID        int32
	App        string
	Path       string
	RemoteIP   string
	RemotePort uint16
	Protocol   string // "TCP" or "UDP" when known
	RxBytes    int64
	TxBytes    int64
}

// AppKey returns the stable grouping key for an application display name.
func AppKey(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

// FriendlyName turns a raw process name such as "chrome.exe" or "firefox"
// into a display name such as "Chrome" or "Firefox". Existing mixed-case
// names are left alone.
func FriendlyName(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	raw = filepath.Base(strings.ReplaceAll(raw, "\\", "/"))
	if strings.EqualFold(filepath.Ext(raw), ".exe") {
		raw = strings.TrimSuffix(raw, filepath.Ext(raw))
	}
	runes := []rune(raw)
	allLower := true
	hasLetter := false
	for _, r := range runes {
		if unicode.IsLetter(r) {
			hasLetter = true
			if unicode.IsUpper(r) {
				allLower = false
				break
			}
		}
	}
	if hasLetter && allLower {
		runes[0] = unicode.ToUpper(runes[0])
	}
	return string(runes)
}
