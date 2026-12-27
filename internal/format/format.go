// Package format provides consistent human-readable byte and rate formatting.
package format

import (
	"fmt"
	"math"
	"strings"
	"time"
)

var units = []string{"B", "KB", "MB", "GB", "TB", "PB"}

// Bytes formats a byte count using decimal units, which match how Windows,
// ISPs and data caps report usage.
func Bytes(n int64) string {
	if n < 0 {
		return "-" + Bytes(-n)
	}
	if n < 1000 {
		return fmt.Sprintf("%d B", n)
	}
	v := float64(n)
	i := 0
	for v >= 1000 && i < len(units)-1 {
		v /= 1000
		i++
	}
	if v >= 100 {
		return fmt.Sprintf("%.0f %s", v, units[i])
	}
	if v >= 10 {
		return fmt.Sprintf("%.1f %s", v, units[i])
	}
	return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.2f", v), "0"), ".") + " " + units[i]
}

// Rate formats a bytes-per-second value.
func Rate(bytesPerSec float64) string {
	if math.IsNaN(bytesPerSec) || math.IsInf(bytesPerSec, 0) || bytesPerSec < 0 {
		bytesPerSec = 0
	}
	return Bytes(int64(bytesPerSec+0.5)) + "/s"
}

// GB converts bytes to a compact decimal GB value for input fields.
func GB(bytes int64) string {
	if bytes == 0 {
		return "0"
	}
	return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.3f", float64(bytes)/1_000_000_000), "0"), ".")
}

// DayLabel renders "Today · Sun, 27 Dec 2026" for the current local day.
func DayLabel(day time.Time, now time.Time) string {
	day = day.In(now.Location())
	if sameDay(day, now) {
		return "Today · " + day.Format("Mon, 02 Jan 2006")
	}
	if sameDay(day, now.AddDate(0, 0, -1)) {
		return "Yesterday · " + day.Format("Mon, 02 Jan 2006")
	}
	return day.Format("Mon, 02 Jan 2006")
}

// MonthLabel renders "This month · December 2026" or "December 2026".
func MonthLabel(month time.Time, now time.Time) string {
	label := month.Format("January 2006")
	if month.Year() == now.Year() && month.Month() == now.Month() {
		return "This month · " + label
	}
	return label
}

func sameDay(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}
