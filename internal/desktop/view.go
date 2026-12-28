package desktop

import (
	"strings"
	"time"

	"github.com/nahom-network/monnet/internal/report"
	"github.com/nahom-network/monnet/internal/store"
)

// ----- Data transfer objects returned to the React frontend -----

type SummaryView struct {
	RxBytes int64 `json:"rxBytes"`
	TxBytes int64 `json:"txBytes"`
	Total   int64 `json:"total"`
}

type RatePointView struct {
	Rx float64 `json:"rx"`
	Tx float64 `json:"tx"`
}

type LiveView struct {
	RxPerSec float64         `json:"rxPerSec"`
	TxPerSec float64         `json:"txPerSec"`
	Paused   bool            `json:"paused"`
	History  []RatePointView `json:"history"`
	Peak     float64         `json:"peak"`
}

type StatusView struct {
	Mode        string `json:"mode"`
	Detail      string `json:"detail"`
	Limited     bool   `json:"limited"`
	Error       string `json:"error"`
	ShortMode   string `json:"shortMode"`
	State       string `json:"state"`       // live | paused | starting | limited
	StateLabel  string `json:"stateLabel"`  // Live | Paused | Starting | Limited mode
	SidebarText string `json:"sidebarText"` // Live | Paused | Starting | Limited
	Note        string `json:"note"`
	Starting    bool   `json:"starting"`
}

type ConfigView struct {
	CloseToTray    bool    `json:"closeToTray"`
	StartMinimized bool    `json:"startMinimized"`
	LaunchAtLogin  bool    `json:"launchAtLogin"`
	MonthlyCapGB   float64 `json:"monthlyCapGb"`
	RetentionDays  int     `json:"retentionDays"`
	Theme          string  `json:"theme"`
	CaptureDomains bool    `json:"captureDomains"`
}

type SortOrderView struct {
	Value int    `json:"value"`
	Label string `json:"label"`
}

type DomainCaptureView struct {
	Mode    string `json:"mode"`
	Active  bool   `json:"active"`
	Enabled bool   `json:"enabled"`
	Error   string `json:"error"`
}

type Bootstrap struct {
	Version       string            `json:"version"`
	Config        ConfigView        `json:"config"`
	Status        StatusView        `json:"status"`
	Live          LiveView          `json:"live"`
	DataPath      string            `json:"dataPath"`
	DataDir       string            `json:"dataDir"`
	ConfigPath    string            `json:"configPath"`
	Platform      string            `json:"platform"`
	AutostartPath string            `json:"autostartPath"`
	Today         string            `json:"today"`
	Month         string            `json:"month"`
	SortOrders    []SortOrderView   `json:"sortOrders"`
	Capture       DomainCaptureView `json:"capture"`
}

type AppRowView struct {
	AppKey       string   `json:"appKey"`
	App          string   `json:"app"`
	Path         string   `json:"path"`
	RxBytes      int64    `json:"rxBytes"`
	TxBytes      int64    `json:"txBytes"`
	Total        int64    `json:"total"`
	Share        float64  `json:"share"`
	TopIP        string   `json:"topIp"`
	TopIPDomains []string `json:"topIpDomains"`
	TopIPBytes   int64    `json:"topIpBytes"`
}

type RemoteRowView struct {
	IP      string   `json:"ip"`
	Domains []string `json:"domains"`
	RxBytes int64    `json:"rxBytes"`
	TxBytes int64    `json:"txBytes"`
	Total   int64    `json:"total"`
	Share   float64  `json:"share"`
	TopApp  string   `json:"topApp"`
	Apps    []string `json:"apps"`
	Ports   []string `json:"ports"`
}

type CapView struct {
	CapBytes  int64   `json:"capBytes"`
	Used      int64   `json:"used"`
	Percent   float64 `json:"percent"`
	Label     string  `json:"label"`
	State     string  `json:"state"` // disabled | ok | warning | exceeded
	Remaining int64   `json:"remaining"`
}

type OverviewData struct {
	Day         string          `json:"day"`
	Month       string          `json:"month"`
	DateLabel   string          `json:"dateLabel"`
	MonthLabel  string          `json:"monthLabel"`
	Summary     SummaryView     `json:"summary"`
	Live        LiveView        `json:"live"`
	Status      StatusView      `json:"status"`
	Cap         CapView         `json:"cap"`
	TopApps     []AppRowView    `json:"topApps"`
	TopRemotes  []RemoteRowView `json:"topRemotes"`
	AppCount    int             `json:"appCount"`
	RemoteCount int             `json:"remoteCount"`
	MonthTotal  int64           `json:"monthTotal"`
}

type DailyData struct {
	Day           string       `json:"day"`
	Label         string       `json:"label"`
	IsToday       bool         `json:"isToday"`
	CanGoNext     bool         `json:"canGoNext"`
	Summary       SummaryView  `json:"summary"`
	Apps          []AppRowView `json:"apps"`
	AppCount      int          `json:"appCount"`
	FilteredCount int          `json:"filteredCount"`
	TopIP         string       `json:"topIp"`
	TopIPDomains  []string     `json:"topIpDomains"`
	TopIPApp      string       `json:"topIpApp"`
	TopIPBytes    int64        `json:"topIpBytes"`
}

type DailyPointView struct {
	Day   int    `json:"day"`
	Date  string `json:"date"`
	Rx    int64  `json:"rx"`
	Tx    int64  `json:"tx"`
	Total int64  `json:"total"`
}

type MonthlyData struct {
	Month         string           `json:"month"`
	Label         string           `json:"label"`
	IsCurrent     bool             `json:"isCurrent"`
	CanGoNext     bool             `json:"canGoNext"`
	Summary       SummaryView      `json:"summary"`
	Apps          []AppRowView     `json:"apps"`
	AppCount      int              `json:"appCount"`
	FilteredCount int              `json:"filteredCount"`
	Daily         []DailyPointView `json:"daily"`
	DaysInMonth   int              `json:"daysInMonth"`
	ElapsedDays   int              `json:"elapsedDays"`
	Average       int64            `json:"average"`
	PeakDayBytes  int64            `json:"peakDayBytes"`
	TopRemotes    []RemoteRowView  `json:"topRemotes"`
	RemoteCount   int              `json:"remoteCount"`
	Cap           CapView          `json:"cap"`
}

type RemotesData struct {
	Period          string          `json:"period"`
	PeriodID        string          `json:"periodId"`
	Label           string          `json:"label"`
	PeriodTotal     int64           `json:"periodTotal"`
	Attributed      int64           `json:"attributed"`
	AttributedShare float64         `json:"attributedShare"`
	TopIP           string          `json:"topIp"`
	TopIPDomains    []string        `json:"topIpDomains"`
	TopIPApp        string          `json:"topIpApp"`
	TopIPBytes      int64           `json:"topIpBytes"`
	UniqueCount     int             `json:"uniqueCount"`
	Remotes         []RemoteRowView `json:"remotes"`
	FilteredCount   int             `json:"filteredCount"`
	Status          StatusView      `json:"status"`
}

type SettingsData struct {
	Config        ConfigView        `json:"config"`
	Status        StatusView        `json:"status"`
	Version       string            `json:"version"`
	DataPath      string            `json:"dataPath"`
	ConfigPath    string            `json:"configPath"`
	DataDir       string            `json:"dataDir"`
	AutostartPath string            `json:"autostartPath"`
	Platform      string            `json:"platform"`
	Capture       DomainCaptureView `json:"capture"`
}

type ActionResult struct {
	OK      bool       `json:"ok"`
	Message string     `json:"message"`
	Config  ConfigView `json:"config"`
}

type ExportResult struct {
	OK       bool   `json:"ok"`
	Canceled bool   `json:"canceled"`
	Path     string `json:"path"`
	Message  string `json:"message"`
}

type AlertView struct {
	Month   string `json:"month"`
	Level   int    `json:"level"`
	Used    int64  `json:"used"`
	Cap     int64  `json:"cap"`
	Title   string `json:"title"`
	Message string `json:"message"`
}

// TickView is emitted every second on the "monnet:tick" event.
type TickView struct {
	Live    LiveView          `json:"live"`
	Status  StatusView        `json:"status"`
	Paused  bool              `json:"paused"`
	Capture DomainCaptureView `json:"capture"`
}

// ----- Builders -----

func (a *App) configViewLocked() ConfigView {
	c := a.cfg
	return ConfigView{
		CloseToTray:    c.CloseToTray,
		StartMinimized: c.StartMinimized,
		LaunchAtLogin:  c.LaunchAtLogin,
		MonthlyCapGB:   c.MonthlyCapGB,
		RetentionDays:  c.RetentionDays,
		Theme:          c.Theme,
		CaptureDomains: c.CaptureDomains,
	}
}

func (a *App) configView() ConfigView {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.configViewLocked()
}

func (a *App) statusView() StatusView {
	st := a.opts.Service.CollectorStatus()
	paused := a.opts.Service.Paused()
	starting := st.Mode == "" || strings.Contains(st.Mode, "Starting")
	v := StatusView{
		Mode:      st.Mode,
		Detail:    st.Detail,
		Limited:   st.Limited,
		Error:     st.Error,
		ShortMode: shortMode(st.Mode),
		Starting:  starting,
	}
	note := st.Detail
	if note == "" {
		note = st.Mode
	}
	if note == "" {
		note = "Starting collector"
	}
	switch {
	case paused:
		v.State, v.StateLabel, v.SidebarText = "paused", "Paused", "Paused"
		note = "Monitoring is paused. Resume from the header or the tray menu."
	case starting:
		v.State, v.StateLabel, v.SidebarText = "starting", "Starting", "Starting"
	case st.Limited || st.Error != "":
		v.State, v.StateLabel, v.SidebarText = "limited", "Limited mode", "Limited"
		note = "Per-app attribution is unavailable. monnet is safely recording system-wide interface totals instead."
	default:
		v.State, v.StateLabel, v.SidebarText = "live", "Live", "Live"
	}
	v.Note = note
	return v
}

func (a *App) liveView() LiveView {
	snap := a.opts.Service.Snapshot()
	hist := make([]RatePointView, len(snap.History))
	peak := 0.0
	for i, p := range snap.History {
		hist[i] = RatePointView{Rx: p.RxPS, Tx: p.TxPS}
		if p.RxPS > peak {
			peak = p.RxPS
		}
		if p.TxPS > peak {
			peak = p.TxPS
		}
	}
	return LiveView{
		RxPerSec: snap.RxPerSec,
		TxPerSec: snap.TxPerSec,
		Paused:   snap.Paused,
		History:  hist,
		Peak:     peak,
	}
}

func (a *App) tickView() TickView {
	return TickView{
		Live:    a.liveView(),
		Status:  a.statusView(),
		Paused:  a.opts.Service.Paused(),
		Capture: a.domainCaptureView(),
	}
}

func (a *App) domainCaptureView() DomainCaptureView {
	if a.domains == nil {
		return DomainCaptureView{Mode: "Domain capture unavailable", Enabled: false}
	}
	status := a.domains.Status()
	return DomainCaptureView{
		Mode:    status.Mode,
		Active:  status.Active,
		Enabled: status.Enabled,
		Error:   status.Error,
	}
}

func summaryView(s store.Summary) SummaryView {
	return SummaryView{RxBytes: s.RxBytes, TxBytes: s.TxBytes, Total: s.Total()}
}

func appRowViews(apps []store.AppUsage, periodTotal int64, topByApp map[string]report.RemoteIP) []AppRowView {
	out := make([]AppRowView, 0, len(apps))
	for _, app := range apps {
		row := AppRowView{
			AppKey:  app.AppKey,
			App:     app.App,
			Path:    app.Path,
			RxBytes: app.RxBytes,
			TxBytes: app.TxBytes,
			Total:   app.Total(),
			Share:   report.Share(app.Total(), periodTotal),
		}
		if top, ok := topByApp[app.AppKey]; ok {
			row.TopIP = top.IP
			row.TopIPDomains = nonNilStrings(top.Domains)
			row.TopIPBytes = top.Total()
		}
		out = append(out, row)
	}
	return out
}

func remoteRowViews(rows []report.RemoteIP, periodTotal int64, limit int) []RemoteRowView {
	if limit > 0 && len(rows) > limit {
		rows = rows[:limit]
	}
	out := make([]RemoteRowView, 0, len(rows))
	for _, r := range rows {
		apps := r.Apps
		if apps == nil {
			apps = []string{}
		}
		ports := r.Ports
		if ports == nil {
			ports = []string{}
		}
		out = append(out, RemoteRowView{
			IP:      r.IP,
			Domains: nonNilStrings(r.Domains),
			RxBytes: r.RxBytes,
			TxBytes: r.TxBytes,
			Total:   r.Total(),
			Share:   report.Share(r.Total(), periodTotal),
			TopApp:  r.TopApp,
			Apps:    apps,
			Ports:   ports,
		})
	}
	return out
}

func capView(used, capBytes int64, label string) CapView {
	v := CapView{CapBytes: capBytes, Used: used, Label: label, State: "disabled"}
	if capBytes <= 0 {
		return v
	}
	v.Percent = float64(used) * 100 / float64(capBytes)
	v.Remaining = capBytes - used
	if v.Remaining < 0 {
		v.Remaining = 0
	}
	switch {
	case used >= capBytes:
		v.State = "exceeded"
	case used*10 >= capBytes*8:
		v.State = "warning"
	default:
		v.State = "ok"
	}
	return v
}

func dayStart(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
}

func monthStart(t time.Time) time.Time {
	y, m, _ := t.Date()
	return time.Date(y, m, 1, 0, 0, 0, 0, t.Location())
}

func clampOrder(order int) report.SortOrder {
	if order < int(report.MostUsed) || order > int(report.MostUploaded) {
		return report.MostUsed
	}
	return report.SortOrder(order)
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

func nonNilStrings(in []string) []string {
	if in == nil {
		return []string{}
	}
	return in
}
