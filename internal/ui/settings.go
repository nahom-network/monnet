package ui

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/nahom-network/netpulse/internal/autostart"
	"github.com/nahom-network/netpulse/internal/config"
)

type settingsPage struct {
	*page
	collectorMode   *canvas.Text
	collectorDetail *widget.Label
	collectorErr    *widget.Label
}

func (a *App) buildSettingsPage() *page {
	p := a.pal()
	sp := &settingsPage{}

	// ----- General -----
	closeCheck := widget.NewCheck("Close window to the system tray", func(checked bool) {
		a.cfg.CloseToTray = checked
		if err := a.saveConfig(); err != nil {
			a.showError(err)
		}
	})
	closeCheck.Checked = a.cfg.CloseToTray
	startCheck := widget.NewCheck("Start minimized in the system tray", func(checked bool) {
		a.cfg.StartMinimized = checked
		if err := a.saveConfig(); err != nil {
			a.showError(err)
		}
	})
	startCheck.Checked = a.cfg.StartMinimized
	loginCheck := widget.NewCheck("Launch NetPulse at login", nil)
	loginCheck.Checked = a.cfg.LaunchAtLogin
	loginCheck.OnChanged = a.makeLoginHandler(loginCheck)

	themeOptions := []string{"Light", "Dark", "System"}
	themeSel := widget.NewSelect(themeOptions, nil)
	themeSel.Selected = themeDisplay(a.cfg.Theme)
	themeSel.OnChanged = func(label string) {
		pref := themeFromDisplay(label)
		if pref == a.cfg.Theme {
			return
		}
		a.cfg.Theme = pref
		if err := a.saveConfig(); err != nil {
			a.showError(err)
			return
		}
		// Defer the rebuild until the Select popup has finished closing.
		time.AfterFunc(40*time.Millisecond, func() {
			fyne.Do(func() {
				if !a.quitting {
					a.rebuild()
				}
			})
		})
	}
	themeSelBox := container.NewGridWrap(fyne.NewSize(170, 36), themeSel)
	themeRow := container.NewBorder(nil, nil, widget.NewLabel("Appearance"), nil, themeSelBox)

	generalCard := card(a, container.NewVBox(
		sectionTitle(a, "General", "Window, startup and appearance preferences are saved immediately."),
		closeCheck,
		startCheck,
		loginCheck,
		captionLabel("Launch at login starts NetPulse with --minimized. Entry: "+autostart.Path()),
		themeRow,
	))

	// ----- Data cap & history -----
	capEntry := widget.NewEntry()
	capEntry.PlaceHolder = "e.g. 25"
	capEntry.Text = formatCapInput(a.cfg.MonthlyCapGB)
	capEntryBox := container.NewGridWrap(fyne.NewSize(120, 36), capEntry)
	capStatus := canvas.NewText("", p.muted)
	capStatus.TextSize = 12
	applyCap := secondaryButton("Apply", theme.ConfirmIcon(), func() {
		val, err := strconv.ParseFloat(strings.TrimSpace(capEntry.Text), 64)
		if err != nil || val < 0 || val > 1_000_000 {
			capStatus.Text = "Enter a non-negative number of GB, for example 25 or 0.5."
			capStatus.Color = p.danger
			capStatus.Refresh()
			return
		}
		old := a.cfg.MonthlyCapGB
		a.cfg.MonthlyCapGB = val
		if err := a.saveConfig(); err != nil {
			a.cfg.MonthlyCapGB = old
			a.showError(err)
			return
		}
		a.svc.SetMonthlyCap(a.cfg.MonthlyCapBytes())
		if val <= 0 {
			capStatus.Text = "Monthly cap disabled. 80% and 100% notifications are off."
			capStatus.Color = p.muted
		} else {
			capStatus.Text = fmt.Sprintf("Monthly cap saved: %.3g GB (decimal). Alerts fire at 80%% and 100%% once per threshold.", val)
			capStatus.Color = p.accent
		}
		capStatus.Refresh()
	})
	capRow := container.NewVBox(
		widget.NewLabel("Monthly data cap (GB)"),
		captionLabel("0 disables the cap. Decimal GB, matching ISP and Windows usage figures."),
		container.NewHBox(layout.NewSpacer(), capEntryBox, applyCap),
	)

	retentionEntry := widget.NewEntry()
	retentionEntry.Text = strconv.Itoa(a.cfg.RetentionDays)
	retentionEntryBox := container.NewGridWrap(fyne.NewSize(120, 36), retentionEntry)
	retentionStatus := canvas.NewText(fmt.Sprintf("Keeping the last %d days of history.", a.cfg.RetentionDays), p.muted)
	retentionStatus.TextSize = 12
	applyRetention := secondaryButton("Apply", theme.ConfirmIcon(), func() {
		days, err := strconv.Atoi(strings.TrimSpace(retentionEntry.Text))
		if err != nil || days < 1 || days > 36500 {
			retentionStatus.Text = "Enter a whole number of days between 1 and 36500."
			retentionStatus.Color = p.danger
			retentionStatus.Refresh()
			return
		}
		old := a.cfg.RetentionDays
		a.cfg.RetentionDays = days
		if err := a.saveConfig(); err != nil {
			a.cfg.RetentionDays = old
			a.showError(err)
			return
		}
		removed, err := a.svc.Prune(days)
		if err != nil {
			retentionStatus.Text = "Saved, but pruning old history failed: " + err.Error()
			retentionStatus.Color = p.danger
		} else {
			retentionStatus.Text = fmt.Sprintf("Keeping the last %d days. Removed %d older day %s.", days, removed, plural(int(removed), "row", "rows"))
			retentionStatus.Color = p.accent
		}
		retentionStatus.Refresh()
		a.refreshTray(time.Now())
	})
	retentionRow := container.NewVBox(
		widget.NewLabel("Keep history for (days)"),
		captionLabel("Older days are pruned now and on launch. Today is always kept."),
		container.NewHBox(layout.NewSpacer(), retentionEntryBox, applyRetention),
	)

	dbLabel := &widget.Label{
		Text:       "Local database: " + a.dataPath(),
		SizeName:   theme.SizeNameCaptionText,
		Importance: widget.LowImportance,
		Wrapping:   fyne.TextWrapWord,
		Selectable: true,
	}
	clearBtn := &widget.Button{Text: "Clear all history…", Icon: theme.DeleteIcon(), Importance: widget.DangerImportance, OnTapped: func() {
		dialog.NewConfirm("Clear all usage history?",
			"This permanently deletes every stored daily total, per-app total, and remote-IP breakdown. Your preferences and data cap are kept. This cannot be undone.",
			func(ok bool) {
				if !ok || a.svc == nil {
					return
				}
				if err := a.svc.ClearHistory(); err != nil {
					a.showError(err)
					return
				}
				retentionStatus.Text = "All usage history cleared."
				retentionStatus.Color = p.accent
				retentionStatus.Refresh()
				a.notify("History cleared", "All stored NetPulse usage history has been deleted.")
				a.refreshTray(time.Now())
			}, a.win).Show()
	}}

	dataCard := card(a, container.NewVBox(
		sectionTitle(a, "Data cap & history", "Cap alerts are desktop notifications. History lives in a local SQLite database."),
		capRow, capStatus,
		widget.NewSeparator(),
		retentionRow, retentionStatus,
		widget.NewSeparator(),
		dbLabel,
		container.NewHBox(clearBtn),
	))

	// ----- Collector & privacy -----
	sp.collectorMode = canvas.NewText("", p.text)
	sp.collectorMode.TextSize = 14
	sp.collectorMode.TextStyle = fyne.TextStyle{Bold: true}
	sp.collectorDetail = &widget.Label{Text: "", Wrapping: fyne.TextWrapWord, SizeName: theme.SizeNameCaptionText, Importance: widget.LowImportance}
	sp.collectorErr = &widget.Label{Text: "", Wrapping: fyne.TextWrapWord, SizeName: theme.SizeNameCaptionText, Importance: widget.LowImportance}
	privileges := captionLabel("Privileges: Windows uses a real-time ETW session (run as Administrator if per-app events are denied). Linux eBPF needs root or CAP_BPF + CAP_PERFMON. macOS uses Apple's nettop for per-app totals; remote IPs are not attributed there.")
	privacy := captionLabel("Privacy: NetPulse stores only byte counts, application names, executable paths, remote IP addresses, ports, and protocols. It never captures packet payloads, page URLs or DNS history, opens no network connections of its own, and sends no telemetry.")
	collectorCard := card(a, container.NewVBox(
		sectionTitle(a, "Collector health & privacy", "What is being measured right now and how much detail it provides."),
		sp.collectorMode,
		sp.collectorDetail,
		sp.collectorErr,
		widget.NewSeparator(),
		privileges,
		privacy,
	))

	// ----- About -----
	aboutText := &widget.Label{
		Text:       "NetPulse v" + a.opts.Version + "\nMIT License · github.com/nahom-network/netpulse\nBuilt with Go and Fyne. Data stays on this computer.",
		SizeName:   theme.SizeNameCaptionText,
		Importance: widget.LowImportance,
		Selectable: true,
	}
	aboutCard := card(a, container.NewVBox(
		sectionTitle(a, "About NetPulse", "Cross-platform per-application network activity monitor."),
		aboutText,
	))

	root := container.NewVBox(generalCard, dataCard, collectorCard, aboutCard)
	scroll := container.NewVScroll(pad(root, 24, 32, 32, 32))
	pg := &page{
		id:       pageSettings,
		title:    "Settings",
		subtitle: "Tray, startup, alerts, retention, privacy and collector diagnostics",
		icon:     theme.SettingsIcon(),
		obj:      scroll,
	}
	sp.page = pg
	pg.refresh = func(now time.Time) { a.refreshSettings(sp, now) }
	a.refreshSettings(sp, time.Now())
	return pg
}

func (a *App) makeLoginHandler(check *widget.Check) func(bool) {
	return func(checked bool) {
		var err error
		if checked {
			err = autostart.Set(true, a.exePath())
		} else {
			err = autostart.Set(false, "")
		}
		if err != nil {
			a.showError(fmt.Errorf("could not update launch at login: %w", err))
			check.OnChanged = nil
			check.SetChecked(!checked)
			check.OnChanged = a.makeLoginHandler(check)
			return
		}
		a.cfg.LaunchAtLogin = checked
		if err := a.saveConfig(); err != nil {
			a.showError(err)
		}
	}
}

func (a *App) refreshSettings(sp *settingsPage, now time.Time) {
	p := a.pal()
	status := a.svc.CollectorStatus()
	mode := status.Mode
	state := "full attribution"
	if status.Limited {
		state = "limited / fallback"
	}
	sp.collectorMode.Text = mode + " · " + state
	if status.Limited || status.Error != "" {
		sp.collectorMode.Color = p.warning
	} else {
		sp.collectorMode.Color = p.accent
	}
	sp.collectorMode.Refresh()
	sp.collectorDetail.Text = status.Detail
	if sp.collectorDetail.Text == "" {
		sp.collectorDetail.Text = "No collector detail reported yet."
	}
	sp.collectorDetail.Refresh()
	if status.Error != "" {
		sp.collectorErr.Text = "Collector issue: " + status.Error
	} else {
		sp.collectorErr.Text = "Collector health: no errors reported."
	}
	sp.collectorErr.Refresh()
}

func (a *App) showError(err error) {
	log.Printf("NetPulse error: %v", err)
	dialog.ShowError(err, a.win)
}

func themeDisplay(pref string) string {
	switch pref {
	case config.ThemeDark:
		return "Dark"
	case config.ThemeLight:
		return "Light"
	default:
		return "System"
	}
}

func themeFromDisplay(label string) string {
	switch label {
	case "Dark":
		return config.ThemeDark
	case "Light":
		return config.ThemeLight
	default:
		return config.ThemeSystem
	}
}

func formatCapInput(gb float64) string {
	if gb <= 0 {
		return "0"
	}
	return strconv.FormatFloat(gb, 'f', -1, 64)
}
