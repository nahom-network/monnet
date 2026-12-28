package desktop

import (
	"bytes"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"time"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/nahom-network/monnet/internal/autostart"
	"github.com/nahom-network/monnet/internal/config"
	"github.com/nahom-network/monnet/internal/format"
	"github.com/nahom-network/monnet/internal/report"
	"github.com/nahom-network/monnet/internal/store"
)

// ----- Queries -----

// GetBootstrap returns application-wide metadata loaded once by the frontend.
func (a *App) GetBootstrap() Bootstrap {
	a.mu.Lock()
	cfg := a.cfg
	a.mu.Unlock()
	now := time.Now()
	orders := make([]SortOrderView, len(report.SortOrderLabels))
	for i, label := range report.SortOrderLabels {
		orders[i] = SortOrderView{Value: i, Label: label}
	}
	return Bootstrap{
		Version:       a.opts.Version,
		Config:        ConfigView{CloseToTray: cfg.CloseToTray, StartMinimized: cfg.StartMinimized, LaunchAtLogin: cfg.LaunchAtLogin, MonthlyCapGB: cfg.MonthlyCapGB, RetentionDays: cfg.RetentionDays, Theme: cfg.Theme, CaptureDomains: cfg.CaptureDomains},
		Status:        a.statusView(),
		Live:          a.liveView(),
		DataPath:      a.dataPath(),
		DataDir:       a.opts.DataDir,
		ConfigPath:    a.opts.ConfigPath,
		Platform:      runtime.GOOS,
		AutostartPath: autostart.Path(),
		Today:         now.Format("2006-01-02"),
		Month:         now.Format("2006-01"),
		SortOrders:    orders,
		Capture:       a.domainCaptureView(),
	}
}

func (a *App) dataPath() string {
	if a.opts.Store != nil {
		return a.opts.Store.Path()
	}
	return filepath.Join(a.opts.DataDir, "monnet.db")
}

// aggregateRemoteIPs collapses endpoint rows and attaches domain names learned
// from passive DNS / packet inspection.
func (a *App) aggregateRemoteIPs(rows []store.EndpointUsage) []report.RemoteIP {
	out := report.AggregateRemoteIPs(rows)
	if a.domains == nil {
		return out
	}
	for i := range out {
		out[i].Domains = a.domains.DomainsForIP(out[i].IP)
	}
	return out
}

func (a *App) topEndpointByApp(rows []store.EndpointUsage) map[string]report.RemoteIP {
	out := report.TopEndpointByApp(rows)
	if a.domains == nil {
		return out
	}
	for key, value := range out {
		value.Domains = a.domains.DomainsForIP(value.IP)
		out[key] = value
	}
	return out
}

// GetOverview returns live and today's usage data for the overview page.
func (a *App) GetOverview() OverviewData {
	now := time.Now()
	day := now.Format("2006-01-02")
	month := now.Format("2006-01")
	data := OverviewData{
		Day:        day,
		Month:      month,
		DateLabel:  format.DayLabel(now, now),
		MonthLabel: format.MonthLabel(now, now),
		Live:       a.liveView(),
		Status:     a.statusView(),
		TopApps:    []AppRowView{},
		TopRemotes: []RemoteRowView{},
	}
	if a.opts.Store == nil {
		data.Cap = capView(0, a.monthlyCapBytes(), "current month")
		return data
	}
	apps, _ := a.opts.Store.DailyApps(day)
	rows, _ := a.opts.Store.EndpointsForDay(day)
	sum, _ := a.opts.Store.DaySummary(day)
	monthSum, _ := a.opts.Store.MonthSummary(month)

	remotes := a.aggregateRemoteIPs(rows)
	topByApp := a.topEndpointByApp(rows)

	data.Summary = summaryView(sum)
	data.AppCount = len(apps)
	data.RemoteCount = len(remotes)
	data.MonthTotal = monthSum.Total()
	data.TopApps = appRowViews(apps, sum.Total(), topByApp)
	if len(data.TopApps) > 5 {
		data.TopApps = data.TopApps[:5]
	}
	data.TopRemotes = remoteRowViews(remotes, sum.Total(), 5)
	data.Cap = capView(monthSum.Total(), a.monthlyCapBytes(), "current month")
	return data
}

// GetDaily returns the daily report for day (YYYY-MM-DD), filtered by query
// and ordered by order (report.SortOrder).
func (a *App) GetDaily(day, query string, order int) DailyData {
	now := time.Now()
	loc := now.Location()
	parsed, err := time.ParseInLocation("2006-01-02", day, loc)
	if err != nil {
		parsed = dayStart(now)
	}
	parsed = dayStart(parsed)
	dayStr := parsed.Format("2006-01-02")
	todayStr := now.Format("2006-01-02")
	orderValue := clampOrder(order)

	data := DailyData{
		Day:       dayStr,
		Label:     format.DayLabel(parsed, now),
		IsToday:   dayStr == todayStr,
		CanGoNext: dayStr < todayStr,
		Apps:      []AppRowView{},
	}
	if a.opts.Store == nil {
		return data
	}
	apps, _ := a.opts.Store.DailyApps(dayStr)
	rows, _ := a.opts.Store.EndpointsForDay(dayStr)
	sum, _ := a.opts.Store.DaySummary(dayStr)
	remotes := a.aggregateRemoteIPs(rows)
	topByApp := a.topEndpointByApp(rows)

	data.Summary = summaryView(sum)
	data.AppCount = len(apps)
	if len(remotes) > 0 {
		data.TopIP = remotes[0].IP
		data.TopIPDomains = nonNilStrings(remotes[0].Domains)
		data.TopIPApp = remotes[0].TopApp
		data.TopIPBytes = remotes[0].Total()
	}

	filtered := report.FilterApps(append([]store.AppUsage(nil), apps...), query)
	report.SortApps(filtered, orderValue)
	data.FilteredCount = len(filtered)
	data.Apps = appRowViews(filtered, sum.Total(), topByApp)
	return data
}

// GetMonthly returns monthly aggregated usage for month (YYYY-MM), filtered
// by query and ordered by order.
func (a *App) GetMonthly(month, query string, order int) MonthlyData {
	now := time.Now()
	loc := now.Location()
	parsed, err := time.ParseInLocation("2006-01", month, loc)
	if err != nil {
		parsed = monthStart(now)
	}
	parsed = monthStart(parsed)
	monthStr := parsed.Format("2006-01")
	currentMonth := now.Format("2006-01")
	orderValue := clampOrder(order)

	daysInMonth := parsed.AddDate(0, 1, -1).Day()
	elapsedDays := daysInMonth
	isCurrent := monthStr == currentMonth
	if isCurrent {
		elapsedDays = now.Day()
	}
	if elapsedDays < 1 {
		elapsedDays = 1
	}

	data := MonthlyData{
		Month:       monthStr,
		Label:       format.MonthLabel(parsed, now),
		IsCurrent:   isCurrent,
		CanGoNext:   monthStr < currentMonth,
		Apps:        []AppRowView{},
		DaysInMonth: daysInMonth,
		ElapsedDays: elapsedDays,
		TopRemotes:  []RemoteRowView{},
	}
	if a.opts.Store == nil {
		return data
	}
	apps, _ := a.opts.Store.MonthApps(monthStr)
	rows, _ := a.opts.Store.EndpointsForMonth(monthStr)
	daily, _ := a.opts.Store.MonthDaily(monthStr)
	sum, _ := a.opts.Store.MonthSummary(monthStr)

	data.Summary = summaryView(sum)
	data.Average = sum.Total() / int64(elapsedDays)
	data.AppCount = len(apps)

	byDay := make(map[string]store.DailyUsage, len(daily))
	for _, d := range daily {
		byDay[d.Day] = d
	}
	data.Daily = make([]DailyPointView, daysInMonth)
	for i := 0; i < daysInMonth; i++ {
		date := fmt.Sprintf("%s-%02d", monthStr, i+1)
		point := DailyPointView{Day: i + 1, Date: date}
		if d, ok := byDay[date]; ok {
			point.Rx = d.RxBytes
			point.Tx = d.TxBytes
			point.Total = d.Total()
		}
		if point.Total > data.PeakDayBytes {
			data.PeakDayBytes = point.Total
		}
		data.Daily[i] = point
	}

	remotes := a.aggregateRemoteIPs(rows)
	topByApp := a.topEndpointByApp(rows)
	data.RemoteCount = len(remotes)
	data.TopRemotes = remoteRowViews(remotes, sum.Total(), 5)

	filtered := report.FilterApps(append([]store.AppUsage(nil), apps...), query)
	report.SortApps(filtered, orderValue)
	data.FilteredCount = len(filtered)
	data.Apps = appRowViews(filtered, sum.Total(), topByApp)

	capLabel := "selected month"
	if isCurrent {
		capLabel = "current month"
	}
	data.Cap = capView(sum.Total(), a.monthlyCapBytes(), capLabel)
	return data
}

// GetRemotes returns the remote-IP leaderboard for "today" or "month".
func (a *App) GetRemotes(period, query string, mostFirst bool) RemotesData {
	now := time.Now()
	if period != "month" {
		period = "today"
	}
	data := RemotesData{
		Period:   period,
		Remotes:  []RemoteRowView{},
		Status:   a.statusView(),
		PeriodID: now.Format("2006-01-02"),
		Label:    format.DayLabel(now, now),
	}
	var rows []store.EndpointUsage
	if period == "month" {
		data.PeriodID = now.Format("2006-01")
		data.Label = format.MonthLabel(now, now)
		if a.opts.Store != nil {
			rows, _ = a.opts.Store.EndpointsForMonth(data.PeriodID)
			if s, err := a.opts.Store.MonthSummary(data.PeriodID); err == nil {
				data.PeriodTotal = s.Total()
			}
		}
	} else if a.opts.Store != nil {
		rows, _ = a.opts.Store.EndpointsForDay(data.PeriodID)
		if s, err := a.opts.Store.DaySummary(data.PeriodID); err == nil {
			data.PeriodTotal = s.Total()
		}
	}

	most := a.aggregateRemoteIPs(rows)
	for _, r := range most {
		data.Attributed += r.Total()
	}
	data.AttributedShare = report.Share(data.Attributed, data.PeriodTotal)
	data.UniqueCount = len(most)
	if len(most) > 0 {
		data.TopIP = most[0].IP
		data.TopIPDomains = nonNilStrings(most[0].Domains)
		data.TopIPApp = most[0].TopApp
		data.TopIPBytes = most[0].Total()
	}

	sorted := append([]report.RemoteIP(nil), most...)
	if !mostFirst {
		report.SortRemoteIPs(sorted, false)
	}
	filtered := report.FilterRemoteIPs(sorted, query)
	data.FilteredCount = len(filtered)
	data.Remotes = remoteRowViews(filtered, data.PeriodTotal, 0)
	return data
}

// GetSettings returns preferences, paths and collector diagnostics.
func (a *App) GetSettings() SettingsData {
	return SettingsData{
		Config:        a.configView(),
		Status:        a.statusView(),
		Version:       a.opts.Version,
		DataPath:      a.dataPath(),
		ConfigPath:    a.opts.ConfigPath,
		DataDir:       a.opts.DataDir,
		AutostartPath: autostart.Path(),
		Platform:      runtime.GOOS,
		Capture:       a.domainCaptureView(),
	}
}

// ----- Mutations -----

// SetPaused pauses or resumes recording and returns the updated live state.
func (a *App) SetPaused(paused bool) (TickView, error) {
	a.opts.Service.SetPaused(paused)
	a.refreshTray()
	return a.tickView(), nil
}

// SetCloseToTray persists the close-to-tray preference.
func (a *App) SetCloseToTray(enabled bool) (ConfigView, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.cfg.CloseToTray = enabled
	if err := a.saveConfigLocked(); err != nil {
		return a.configViewLocked(), err
	}
	return a.configViewLocked(), nil
}

// SetStartMinimized persists the start-minimized preference.
func (a *App) SetStartMinimized(enabled bool) (ConfigView, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.cfg.StartMinimized = enabled
	if err := a.saveConfigLocked(); err != nil {
		return a.configViewLocked(), err
	}
	return a.configViewLocked(), nil
}

// SetTheme persists the appearance preference and updates the native window.
func (a *App) SetTheme(theme string) (ConfigView, error) {
	switch theme {
	case config.ThemeLight, config.ThemeDark, config.ThemeSystem:
	default:
		return a.configView(), fmt.Errorf("unknown theme %q", theme)
	}
	a.mu.Lock()
	a.cfg.Theme = theme
	if err := a.saveConfigLocked(); err != nil {
		return a.configViewLocked(), err
	}
	cfg := a.configViewLocked()
	a.mu.Unlock()
	a.applyNativeTheme()
	return cfg, nil
}

// SetLaunchAtLogin registers or removes the OS autostart entry.
func (a *App) SetLaunchAtLogin(enabled bool) (ConfigView, error) {
	exe := exePath()
	if enabled {
		if err := autostart.Set(true, exe); err != nil {
			return a.configView(), fmt.Errorf("could not enable launch at login: %w", err)
		}
	} else if err := autostart.Set(false, ""); err != nil {
		return a.configView(), fmt.Errorf("could not disable launch at login: %w", err)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.cfg.LaunchAtLogin = enabled
	if err := a.saveConfigLocked(); err != nil {
		return a.configViewLocked(), err
	}
	return a.configViewLocked(), nil
}

// SetCaptureDomains persists whether passive domain capture and display are
// enabled. Disabling hides cached domains and stops the capture backend.
func (a *App) SetCaptureDomains(enabled bool) (ConfigView, error) {
	a.mu.Lock()
	old := a.cfg.CaptureDomains
	a.cfg.CaptureDomains = enabled
	if err := a.saveConfigLocked(); err != nil {
		a.cfg.CaptureDomains = old
		cfg := a.configViewLocked()
		a.mu.Unlock()
		return cfg, err
	}
	cfg := a.configViewLocked()
	a.mu.Unlock()
	if a.domains != nil {
		a.domains.SetEnabled(enabled)
		if enabled {
			a.domains.Wake()
		}
	}
	return cfg, nil
}

// ApplyMonthlyCap validates and stores the monthly data cap in decimal GB.
func (a *App) ApplyMonthlyCap(gb float64) ActionResult {
	if math.IsNaN(gb) || math.IsInf(gb, 0) || gb < 0 || gb > 1_000_000 {
		return ActionResult{
			OK:      false,
			Message: "Enter a non-negative number of GB, for example 25 or 0.5.",
			Config:  a.configView(),
		}
	}
	a.mu.Lock()
	old := a.cfg.MonthlyCapGB
	a.cfg.MonthlyCapGB = gb
	if err := a.saveConfigLocked(); err != nil {
		a.cfg.MonthlyCapGB = old
		cfg := a.configViewLocked()
		a.mu.Unlock()
		return ActionResult{OK: false, Message: err.Error(), Config: cfg}
	}
	capBytes := a.cfg.MonthlyCapBytes()
	cfg := a.configViewLocked()
	a.mu.Unlock()

	a.opts.Service.SetMonthlyCap(capBytes)
	msg := "Monthly cap disabled. 80% and 100% notifications are off."
	if gb > 0 {
		msg = fmt.Sprintf("Monthly cap saved: %.3g GB (decimal). Alerts fire at 80%% and 100%% once per threshold.", gb)
	}
	return ActionResult{OK: true, Message: msg, Config: cfg}
}

// ApplyRetention validates and stores the retention window, then prunes.
func (a *App) ApplyRetention(days int) ActionResult {
	if days < 1 || days > 36500 {
		return ActionResult{
			OK:      false,
			Message: "Enter a whole number of days between 1 and 36500.",
			Config:  a.configView(),
		}
	}
	a.mu.Lock()
	old := a.cfg.RetentionDays
	a.cfg.RetentionDays = days
	if err := a.saveConfigLocked(); err != nil {
		a.cfg.RetentionDays = old
		cfg := a.configViewLocked()
		a.mu.Unlock()
		return ActionResult{OK: false, Message: err.Error(), Config: cfg}
	}
	cfg := a.configViewLocked()
	a.mu.Unlock()

	removed, err := a.opts.Service.Prune(days)
	if err != nil {
		return ActionResult{
			OK:      false,
			Message: "Saved, but pruning old history failed: " + err.Error(),
			Config:  cfg,
		}
	}
	a.refreshTray()
	return ActionResult{
		OK:      true,
		Message: fmt.Sprintf("Keeping the last %d days. Removed %d older day %s.", days, removed, plural(int(removed), "row", "rows")),
		Config:  cfg,
	}
}

// ClearHistory permanently deletes every stored usage row.
func (a *App) ClearHistory() ActionResult {
	if err := a.opts.Service.ClearHistory(); err != nil {
		return ActionResult{OK: false, Message: err.Error(), Config: a.configView()}
	}
	if a.domains != nil {
		a.domains.Clear()
	}
	a.refreshTray()
	return ActionResult{OK: true, Message: "All usage history cleared.", Config: a.configView()}
}

func (a *App) monthlyCapBytes() int64 {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.cfg.MonthlyCapBytes()
}

func (a *App) saveConfigLocked() error {
	a.cfg.Normalize()
	return config.Save(a.opts.ConfigPath, a.cfg)
}

func exePath() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	return exe
}

// ----- CSV export -----

// ExportDailyCSV opens a native save dialog and writes the day's apps CSV.
func (a *App) ExportDailyCSV(day string, order int) ExportResult {
	return a.exportCSV("monnet-apps-"+day+".csv", "Export daily applications", func(w io.Writer) error {
		apps, _ := a.opts.Store.DailyApps(day)
		report.SortApps(apps, clampOrder(order))
		return report.WriteAppsCSV(w, day, apps)
	})
}

// ExportMonthlyCSV opens a native save dialog and writes the month's apps CSV.
func (a *App) ExportMonthlyCSV(month string, order int) ExportResult {
	return a.exportCSV("monnet-apps-"+month+".csv", "Export monthly applications", func(w io.Writer) error {
		apps, _ := a.opts.Store.MonthApps(month)
		report.SortApps(apps, clampOrder(order))
		return report.WriteAppsCSV(w, month, apps)
	})
}

// ExportRemotesCSV opens a native save dialog and writes the remote-IP CSV.
func (a *App) ExportRemotesCSV(period string, mostFirst bool) ExportResult {
	now := time.Now()
	periodID := now.Format("2006-01-02")
	suffix := "today"
	var rows []store.EndpointUsage
	if period == "month" {
		periodID = now.Format("2006-01")
		suffix = periodID
		if a.opts.Store != nil {
			rows, _ = a.opts.Store.EndpointsForMonth(periodID)
		}
	} else if a.opts.Store != nil {
		rows, _ = a.opts.Store.EndpointsForDay(periodID)
	}
	remotes := a.aggregateRemoteIPs(rows)
	report.SortRemoteIPs(remotes, mostFirst)
	return a.exportCSV("monnet-remote-ips-"+suffix+".csv", "Export remote IP leaderboard", func(w io.Writer) error {
		return report.WriteRemoteIPsCSV(w, periodID, remotes)
	})
}

func (a *App) exportCSV(defaultFilename, title string, write func(io.Writer) error) ExportResult {
	a.mu.Lock()
	ctx := a.ctx
	a.mu.Unlock()
	if ctx == nil {
		return ExportResult{Message: "Application is not ready yet."}
	}
	path, err := wailsruntime.SaveFileDialog(ctx, wailsruntime.SaveDialogOptions{
		Title:                title,
		DefaultFilename:      defaultFilename,
		CanCreateDirectories: true,
		Filters: []wailsruntime.FileFilter{
			{DisplayName: "CSV files (*.csv)", Pattern: "*.csv"},
		},
	})
	if err != nil {
		return ExportResult{Message: err.Error()}
	}
	if path == "" {
		return ExportResult{Canceled: true}
	}
	var buf bytes.Buffer
	if err := write(&buf); err != nil {
		return ExportResult{Message: err.Error()}
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		return ExportResult{Message: err.Error()}
	}
	return ExportResult{OK: true, Path: path, Message: "Saved to " + path}
}
