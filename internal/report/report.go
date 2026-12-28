// Package report contains pure aggregation, sorting, filtering and export
// helpers shared by the UI and tests.
package report

import (
	"encoding/csv"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"

	"github.com/nahom-network/monnet/internal/store"
)

// SortOrder controls how application rows are ordered.
type SortOrder int

const (
	MostUsed SortOrder = iota
	LeastUsed
	NameAZ
	MostDownloaded
	MostUploaded
)

// SortOrderLabels are the labels shown in sort selectors.
var SortOrderLabels = []string{
	"Most data first",
	"Least data first",
	"Name A–Z",
	"Most downloaded",
	"Most uploaded",
}

// SortApps orders apps in place.
func SortApps(apps []store.AppUsage, order SortOrder) {
	sort.SliceStable(apps, func(i, j int) bool {
		a, b := apps[i], apps[j]
		switch order {
		case LeastUsed:
			if a.Total() != b.Total() {
				return a.Total() < b.Total()
			}
		case NameAZ:
			return strings.ToLower(a.App) < strings.ToLower(b.App)
		case MostDownloaded:
			if a.RxBytes != b.RxBytes {
				return a.RxBytes > b.RxBytes
			}
		case MostUploaded:
			if a.TxBytes != b.TxBytes {
				return a.TxBytes > b.TxBytes
			}
		default: // MostUsed
			if a.Total() != b.Total() {
				return a.Total() > b.Total()
			}
		}
		return strings.ToLower(a.App) < strings.ToLower(b.App)
	})
}

// FilterApps keeps rows whose app name or path contains query (case-insensitive).
func FilterApps(apps []store.AppUsage, query string) []store.AppUsage {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return apps
	}
	out := make([]store.AppUsage, 0, len(apps))
	for _, a := range apps {
		if strings.Contains(strings.ToLower(a.App), q) || strings.Contains(strings.ToLower(a.Path), q) {
			out = append(out, a)
		}
	}
	return out
}

// RemoteIP is traffic aggregated by remote IP address across apps, ports and
// protocols for a selected period.
type RemoteIP struct {
	IP       string
	Domains  []string
	RxBytes  int64
	TxBytes  int64
	TopApp   string
	Ports    []string
	Apps     []string
	appBytes map[string]int64
	portSet  map[string]struct{}
}

// Total returns combined download + upload bytes.
func (r RemoteIP) Total() int64 { return r.RxBytes + r.TxBytes }

// AggregateRemoteIPs collapses per-app endpoint rows into per-IP rows. Ties
// are ordered deterministically by IP.
func AggregateRemoteIPs(rows []store.EndpointUsage) []RemoteIP {
	byIP := make(map[string]*RemoteIP)
	for _, row := range rows {
		if row.RemoteIP == "" {
			continue
		}
		agg := byIP[row.RemoteIP]
		if agg == nil {
			agg = &RemoteIP{
				IP:       row.RemoteIP,
				appBytes: make(map[string]int64),
				portSet:  make(map[string]struct{}),
			}
			byIP[row.RemoteIP] = agg
		}
		agg.RxBytes += row.RxBytes
		agg.TxBytes += row.TxBytes
		agg.appBytes[row.App] += row.Total()
		if row.RemotePort > 0 {
			proto := row.Protocol
			if proto == "" {
				proto = "IP"
			}
			agg.portSet[fmt.Sprintf("%d/%s", row.RemotePort, proto)] = struct{}{}
		}
	}
	out := make([]RemoteIP, 0, len(byIP))
	for _, agg := range byIP {
		type appBytes struct {
			name  string
			bytes int64
		}
		apps := make([]appBytes, 0, len(agg.appBytes))
		for name, n := range agg.appBytes {
			apps = append(apps, appBytes{name, n})
		}
		sort.Slice(apps, func(i, j int) bool {
			if apps[i].bytes != apps[j].bytes {
				return apps[i].bytes > apps[j].bytes
			}
			return apps[i].name < apps[j].name
		})
		for _, a := range apps {
			agg.Apps = append(agg.Apps, a.name)
		}
		if len(apps) > 0 {
			agg.TopApp = apps[0].name
		}
		for p := range agg.portSet {
			agg.Ports = append(agg.Ports, p)
		}
		sort.Strings(agg.Ports)
		out = append(out, *agg)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Total() != out[j].Total() {
			return out[i].Total() > out[j].Total()
		}
		return out[i].IP < out[j].IP
	})
	return out
}

// SortRemoteIPs orders per-IP rows by total usage (most or least first).
func SortRemoteIPs(rows []RemoteIP, mostFirst bool) {
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].Total() != rows[j].Total() {
			if mostFirst {
				return rows[i].Total() > rows[j].Total()
			}
			return rows[i].Total() < rows[j].Total()
		}
		return rows[i].IP < rows[j].IP
	})
}

// FilterRemoteIPs matches IP address, app name or port text.
func FilterRemoteIPs(rows []RemoteIP, query string) []RemoteIP {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return rows
	}
	out := make([]RemoteIP, 0, len(rows))
	for _, r := range rows {
		if strings.Contains(strings.ToLower(r.IP), q) ||
			strings.Contains(strings.ToLower(strings.Join(r.Domains, " ")), q) ||
			strings.Contains(strings.ToLower(r.TopApp), q) ||
			strings.Contains(strings.ToLower(strings.Join(r.Apps, " ")), q) ||
			strings.Contains(strings.ToLower(strings.Join(r.Ports, " ")), q) {
			out = append(out, r)
		}
	}
	return out
}

// TopEndpointByApp returns the highest-traffic remote IP for each app key.
func TopEndpointByApp(rows []store.EndpointUsage) map[string]RemoteIP {
	byAppIP := make(map[string]map[string]*RemoteIP)
	for _, row := range rows {
		if row.RemoteIP == "" {
			continue
		}
		appMap := byAppIP[row.AppKey]
		if appMap == nil {
			appMap = make(map[string]*RemoteIP)
			byAppIP[row.AppKey] = appMap
		}
		agg := appMap[row.RemoteIP]
		if agg == nil {
			agg = &RemoteIP{IP: row.RemoteIP, TopApp: row.App}
			appMap[row.RemoteIP] = agg
		}
		agg.RxBytes += row.RxBytes
		agg.TxBytes += row.TxBytes
	}
	out := make(map[string]RemoteIP)
	for app, appMap := range byAppIP {
		var best *RemoteIP
		for _, agg := range appMap {
			if best == nil || agg.Total() > best.Total() || (agg.Total() == best.Total() && agg.IP < best.IP) {
				best = agg
			}
		}
		if best != nil {
			out[app] = *best
		}
	}
	return out
}

// WriteAppsCSV writes application usage rows as CSV.
func WriteAppsCSV(w io.Writer, period string, apps []store.AppUsage) error {
	cw := csv.NewWriter(w)
	if err := cw.Write([]string{"period", "app", "path", "download_bytes", "upload_bytes", "total_bytes"}); err != nil {
		return err
	}
	for _, a := range apps {
		if err := cw.Write([]string{
			period, a.App, a.Path,
			strconv.FormatInt(a.RxBytes, 10),
			strconv.FormatInt(a.TxBytes, 10),
			strconv.FormatInt(a.Total(), 10),
		}); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}

// WriteRemoteIPsCSV writes aggregated remote-IP rows as CSV.
func WriteRemoteIPsCSV(w io.Writer, period string, rows []RemoteIP) error {
	cw := csv.NewWriter(w)
	if err := cw.Write([]string{"period", "remote_ip", "domains", "top_app", "contributing_apps", "ports", "download_bytes", "upload_bytes", "total_bytes"}); err != nil {
		return err
	}
	for _, r := range rows {
		if err := cw.Write([]string{
			period, r.IP, strings.Join(r.Domains, "; "), r.TopApp,
			strings.Join(r.Apps, "; "),
			strings.Join(r.Ports, "; "),
			strconv.FormatInt(r.RxBytes, 10),
			strconv.FormatInt(r.TxBytes, 10),
			strconv.FormatInt(r.Total(), 10),
		}); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}

// Share returns part/whole as a rounded percentage, guarding divide-by-zero.
func Share(part, whole int64) float64 {
	if whole <= 0 || part <= 0 {
		return 0
	}
	return float64(part) * 100 / float64(whole)
}
