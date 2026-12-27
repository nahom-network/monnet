package ui

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	fyneapp "fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/nahom-network/netpulse/internal/assets"
	"github.com/nahom-network/netpulse/internal/config"
	"github.com/nahom-network/netpulse/internal/format"
	"github.com/nahom-network/netpulse/internal/report"
	"github.com/nahom-network/netpulse/internal/service"
	"github.com/nahom-network/netpulse/internal/store"
)

type pageID string

const (
	pageOverview pageID = "overview"
	pageDaily    pageID = "daily"
	pageMonthly  pageID = "monthly"
	pageRemotes  pageID = "remotes"
	pageSettings pageID = "settings"
)

// Options configures the UI process. The main package owns the store lifecycle.
type Options struct {
	AppID          string
	Version        string
	Config         config.Config
	ConfigPath     string
	DataDir        string
	Store          *store.Store
	Service        *service.Service
	StartMinimized bool
}

type page struct {
	id       pageID
	title    string
	subtitle string
	icon     fyne.Resource
	obj      fyne.CanvasObject
	refresh  func(now time.Time)
}

// App owns the Fyne window, pages, tray integration and UI refresh loop.
type App struct {
	opts    Options
	fyneApp fyne.App
	win     fyne.Window
	cfg     config.Config
	svc     *service.Service
	st      *store.Store

	ctx           context.Context
	cancel        context.CancelFunc
	serviceDone   chan struct{}
	quitting      bool
	tickCount     int64
	windowVisible bool

	pages       map[pageID]*page
	navOrder    []pageID
	navButtons  map[pageID]*widget.Button
	currentPage pageID
	pageHost    *fyne.Container
	remotePage  *remotesPage

	pageTitle    *canvas.Text
	pageSubtitle *canvas.Text
	pauseBtn     *widget.Button
	statePill    *pill
	sidebarPill  *pill
	sidebarMode  *canvas.Text
	sidebarNote  *widget.Label

	trayMenu   *fyne.Menu
	trayOpen   *fyne.MenuItem
	trayToday  *fyne.MenuItem
	trayTopIP  *fyne.MenuItem
	trayPause  *fyne.MenuItem
	trayHinted bool
}

// Run creates the Fyne app, starts monitoring, shows the UI and blocks until
// the user quits. The service is flushed before Run returns.
func Run(opts Options) error {
	if opts.AppID == "" {
		opts.AppID = "com.netpulse.app"
	}
	a := &App{
		opts:        opts,
		cfg:         opts.Config,
		svc:         opts.Service,
		st:          opts.Store,
		serviceDone: make(chan struct{}),
		pages:       make(map[pageID]*page),
		navButtons:  make(map[pageID]*widget.Button),
		navOrder:    []pageID{pageOverview, pageDaily, pageMonthly, pageRemotes, pageSettings},
	}
	a.ctx, a.cancel = context.WithCancel(context.Background())
	a.fyneApp = fyneapp.NewWithID(opts.AppID)
	a.fyneApp.Settings().SetTheme(newUITheme(a.cfg.Theme))

	a.buildWindow()
	a.setupTray()
	a.setupServiceAndTicker()

	if !opts.StartMinimized {
		a.win.CenterOnScreen()
		a.win.Show()
		a.windowVisible = true
	}

	a.fyneApp.Run()

	// The user has left the event loop. Stop the collector/service and give it
	// time to flush pending counters before the caller closes the database.
	a.cancel()
	select {
	case <-a.serviceDone:
	case <-time.After(8 * time.Second):
		log.Printf("timed out waiting for collector shutdown; pending data may be lost")
	}
	return nil
}

func (a *App) buildWindow() {
	a.win = a.fyneApp.NewWindow("NetPulse — Network Activity Monitor")
	a.win.SetMaster()
	a.win.Resize(fyne.NewSize(1240, 840))
	a.win.SetIcon(assets.Icon())
	a.win.SetCloseIntercept(a.onCloseRequested)
	a.rebuild()
}

// rebuild constructs the whole UI using the active theme/palette. It is called
// at startup and after a theme change.
func (a *App) rebuild() {
	a.cfg.Normalize()
	a.fyneApp.Settings().SetTheme(newUITheme(a.cfg.Theme))
	a.pages = make(map[pageID]*page)
	a.navButtons = make(map[pageID]*widget.Button)

	a.pages[pageOverview] = a.buildOverviewPage()
	a.pages[pageDaily] = a.buildDailyPage()
	a.pages[pageMonthly] = a.buildMonthlyPage()
	a.pages[pageRemotes] = a.buildRemotesPage()
	a.pages[pageSettings] = a.buildSettingsPage()

	a.pageTitle = textLabel("", textHeading, true, a.pal().text)
	a.pageSubtitle = canvas.NewText("", a.pal().muted)
	a.pageSubtitle.TextSize = textCaption
	a.pageHost = container.NewStack()
	a.statePill = newPill("Starting", a.pal().muted, withAlpha(a.pal().muted, 22))
	a.pauseBtn = &widget.Button{Text: "Pause", Icon: theme.MediaPauseIcon(), Importance: widget.MediumImportance, OnTapped: a.togglePause}

	header := a.buildHeader()
	sidebar := a.buildSidebar()

	p := a.pal()
	top := container.NewVBox(newSpectrumStrip(), header)
	mainCol := container.NewBorder(top, nil, nil, nil, a.pageHost)
	root := container.NewStack(canvas.NewRectangle(p.bg), container.NewBorder(nil, nil, sidebar, nil, mainCol))
	a.win.SetContent(root)

	if _, ok := a.pages[a.currentPage]; !ok {
		a.currentPage = pageOverview
	}
	a.showPage(a.currentPage)
	a.refreshChrome(time.Now())
}

func (a *App) buildHeader() fyne.CanvasObject {
	titles := container.NewVBox(a.pageTitle, a.pageSubtitle)
	right := container.NewHBox(a.pauseBtn, a.statePill.obj)
	bar := container.NewBorder(nil, nil, titles, right)
	return container.NewVBox(pad(bar, 20, 16, 32, 24), widget.NewSeparator())
}

func (a *App) buildSidebar() fyne.CanvasObject {
	p := a.pal()
	icon := canvas.NewImageFromResource(assets.Icon())
	icon.FillMode = canvas.ImageFillContain
	iconBox := container.NewGridWrap(fyne.NewSize(38, 38), icon)
	brand := container.NewVBox(
		textLabel("NetPulse", 20, true, p.text),
		eyebrowLabel("NETWORK MONITOR", p.muted),
	)
	top := container.NewHBox(iconBox, brand)

	var navItems []fyne.CanvasObject
	for _, id := range a.navOrder {
		pg := a.pages[id]
		if pg == nil {
			continue
		}
		id := id
		btn := &widget.Button{
			Text:       "  " + pg.title,
			Icon:       pg.icon,
			Alignment:  widget.ButtonAlignLeading,
			Importance: widget.LowImportance,
			OnTapped:   func() { a.showPage(id) },
		}
		a.navButtons[id] = btn
		navItems = append(navItems, btn)
	}
	nav := container.NewVBox(navItems...)

	a.sidebarPill = newPill("Starting", p.muted, withAlpha(p.muted, 22))
	a.sidebarMode = textLabel("Connecting…", 13, true, p.text)
	a.sidebarNote = &widget.Label{
		Text:       "Starting collector",
		SizeName:   theme.SizeNameCaptionText,
		Importance: widget.LowImportance,
		Wrapping:   fyne.TextWrapWord,
	}
	collectorBG := canvas.NewRectangle(p.bg)
	collectorBG.CornerRadius = radiusCard
	collectorBG.StrokeColor = p.border
	collectorBG.StrokeWidth = 1
	collectorCard := container.NewStack(collectorBG, pad(container.NewVBox(
		container.NewHBox(eyebrowLabel("COLLECTOR", p.muted), a.sidebarPill.obj),
		a.sidebarMode,
		a.sidebarNote,
	), 14, 14, 14, 14))
	bottom := container.NewVBox(collectorCard, pad(textLabel("v"+a.opts.Version+"  ·  LOCAL-ONLY", textEyebrow, true, p.muted), 6, 0, 4, 0))

	edge := canvas.NewRectangle(p.border)
	edge.SetMinSize(fyne.NewSize(1, 0))
	content := container.NewBorder(top, bottom, nil, nil, pad(nav, 20, 0, 0, 0))
	bg := canvas.NewRectangle(p.sidebar)
	bg.SetMinSize(fyne.NewSize(230, 0))
	return container.NewStack(bg, container.NewBorder(nil, nil, nil, edge, pad(content, 20, 18, 20, 18)))
}

// showPage switches the visible page and refreshes it immediately.
func (a *App) showPage(id pageID) {
	pg := a.pages[id]
	if pg == nil {
		return
	}
	a.currentPage = id
	a.pageHost.Objects = []fyne.CanvasObject{pg.obj}
	a.pageHost.Refresh()
	if a.pageTitle != nil {
		a.pageTitle.Text = pg.title
		a.pageTitle.Refresh()
		a.pageSubtitle.Text = pg.subtitle
		a.pageSubtitle.Refresh()
	}
	for pid, btn := range a.navButtons {
		if pid == id {
			btn.Importance = widget.HighImportance
		} else {
			btn.Importance = widget.LowImportance
		}
		btn.Refresh()
	}
	if pg.refresh != nil {
		pg.refresh(time.Now())
	}
}

func (a *App) setupServiceAndTicker() {
	a.svc.SetMonthlyCap(a.cfg.MonthlyCapBytes())
	a.svc.SetAlertHandler(func(al service.Alert) {
		title := "NetPulse data cap"
		content := fmt.Sprintf("%d%% of your monthly cap reached: %s of %s used.", al.Level, format.Bytes(al.Used), format.Bytes(al.Cap))
		if al.Level >= 100 {
			content = fmt.Sprintf("Monthly data cap reached: %s of %s used.", format.Bytes(al.Used), format.Bytes(al.Cap))
		}
		select {
		case <-a.ctx.Done():
			return
		default:
		}
		fyne.Do(func() {
			if a.quitting {
				return
			}
			a.notify(title, content)
			a.refreshTray(time.Now())
		})
	})

	go func() {
		defer close(a.serviceDone)
		if err := a.svc.Run(a.ctx); err != nil && a.ctx.Err() == nil {
			log.Printf("monitoring service stopped: %v", err)
		}
	}()

	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-a.ctx.Done():
				return
			case now := <-ticker.C:
				fyne.Do(func() { a.onTick(now) })
			}
		}
	}()
}

func (a *App) onTick(now time.Time) {
	if a.quitting {
		return
	}
	a.tickCount++
	a.refreshChrome(now)
	if a.windowVisible {
		if pg := a.pages[a.currentPage]; pg != nil && pg.refresh != nil {
			pg.refresh(now)
		}
	}
	if a.tickCount%5 == 0 || a.tickCount == 1 {
		a.refreshTray(now)
	}
}

func (a *App) refreshChrome(now time.Time) {
	p := a.pal()
	if a.statePill == nil {
		return
	}
	paused := a.svc.Paused()
	status := a.svc.CollectorStatus()

	// Header pause button.
	if paused {
		a.pauseBtn.SetText("Resume")
		a.pauseBtn.SetIcon(theme.MediaPlayIcon())
		a.pauseBtn.Importance = widget.HighImportance
	} else {
		a.pauseBtn.SetText("Pause")
		a.pauseBtn.SetIcon(theme.MediaPauseIcon())
		a.pauseBtn.Importance = widget.MediumImportance
	}
	a.pauseBtn.Refresh()

	label := "Live"
	fg, bg := p.accent, withAlpha(p.accent, 30)
	switch {
	case paused:
		label, fg, bg = "Paused", p.warning, withAlpha(p.warning, 24)
	case strings.Contains(status.Mode, "Starting"):
		label, fg, bg = "Starting", p.muted, withAlpha(p.muted, 22)
	case status.Limited || status.Error != "":
		label, fg, bg = "Limited mode", p.warning, withAlpha(p.warning, 24)
	}
	a.statePill.set(label, fg, bg)
	if a.sidebarPill != nil {
		sidebarLabel := label
		if label == "Limited mode" {
			sidebarLabel = "Limited"
		}
		a.sidebarPill.set(sidebarLabel, fg, bg)
		a.sidebarMode.Text = shortMode(status.Mode)
		a.sidebarMode.Color = p.text
		a.sidebarMode.Refresh()
		note := status.Detail
		if note == "" {
			note = status.Mode
		}
		if status.Limited || status.Error != "" {
			note = "Per-app attribution is unavailable. NetPulse is safely recording system-wide interface totals instead."
		}
		if paused {
			note = "Monitoring is paused. Resume from the header or the tray menu."
		}
		a.sidebarNote.Text = note
		a.sidebarNote.Refresh()
	}
}

// shortMode maps verbose collector status names to compact sidebar labels.
func shortMode(mode string) string {
	switch {
	case strings.Contains(mode, "ETW"):
		return "Windows ETW"
	case strings.Contains(mode, "eBPF"):
		return "Linux eBPF"
	case strings.Contains(mode, "nettop"):
		return "macOS nettop"
	case strings.Contains(mode, "Starting"):
		return "Connecting…"
	case strings.Contains(mode, "counters") || strings.Contains(mode, "fallback") || strings.Contains(mode, "System"):
		return "Interface counters"
	default:
		if mode == "" {
			return "Collector"
		}
		return mode
	}
}

func (a *App) setupTray() {
	a.trayOpen = fyne.NewMenuItem("Open NetPulse", a.showWindow)
	a.trayToday = fyne.NewMenuItem("Today: 0 B", nil)
	a.trayToday.Disabled = true
	a.trayTopIP = fyne.NewMenuItem("Top remote IP: gathering data…", nil)
	a.trayTopIP.Disabled = true
	a.trayPause = fyne.NewMenuItem("Pause monitoring", a.togglePause)
	quitItem := fyne.NewMenuItem("Quit NetPulse", a.quit)
	quitItem.IsQuit = true
	a.trayMenu = fyne.NewMenu("NetPulse",
		a.trayOpen,
		a.trayToday,
		a.trayTopIP,
		fyne.NewMenuItemSeparator(),
		a.trayPause,
		fyne.NewMenuItemSeparator(),
		quitItem,
	)
	if desk, ok := a.fyneApp.(desktop.App); ok {
		desk.SetSystemTrayIcon(assets.Icon())
		desk.SetSystemTrayMenu(a.trayMenu)
		desk.SetSystemTrayWindow(a.win)
	}
}

func (a *App) refreshTray(now time.Time) {
	if a.trayMenu == nil {
		return
	}
	if a.svc.Paused() {
		a.trayPause.Label = "Resume monitoring"
	} else {
		a.trayPause.Label = "Pause monitoring"
	}
	if a.st != nil {
		if sum, err := a.st.DaySummary(now.Format("2006-01-02")); err == nil {
			a.trayToday.Label = "Today: " + format.Bytes(sum.Total()) + " used"
			if rows, err := a.st.EndpointsForDay(now.Format("2006-01-02")); err == nil {
				remotes := report.AggregateRemoteIPs(rows)
				if len(remotes) > 0 {
					a.trayTopIP.Label = "Top IP: " + remotes[0].IP + " · " + format.Bytes(remotes[0].Total())
				} else {
					a.trayTopIP.Label = "Top IP: awaiting endpoint attribution"
				}
			}
		}
	}
	a.trayMenu.Refresh()
}

func (a *App) showWindow() {
	a.windowVisible = true
	a.win.Show()
	a.win.RequestFocus()
	a.showPage(a.currentPage)
}

func (a *App) onCloseRequested() {
	if a.quitting {
		return
	}
	if a.cfg.CloseToTray {
		a.windowVisible = false
		a.win.Hide()
		if !a.trayHinted {
			a.trayHinted = true
			a.notify("NetPulse is still running", "Monitoring continues in the system tray. Use the tray icon to reopen NetPulse or quit it.")
		}
		return
	}
	a.quit()
}

func (a *App) togglePause() {
	paused := !a.svc.Paused()
	a.svc.SetPaused(paused)
	now := time.Now()
	a.refreshChrome(now)
	a.refreshTray(now)
	if a.windowVisible {
		if pg := a.pages[a.currentPage]; pg != nil && pg.refresh != nil {
			pg.refresh(now)
		}
	}
}

func (a *App) quit() {
	if a.quitting {
		return
	}
	a.quitting = true
	a.cancel()
	a.fyneApp.Quit()
}

func (a *App) notify(title, content string) {
	a.fyneApp.SendNotification(&fyne.Notification{Title: title, Content: content})
}

func (a *App) saveConfig() error {
	a.cfg.Normalize()
	return config.Save(a.opts.ConfigPath, a.cfg)
}

func (a *App) exportCSV(suggested string, write func(io.Writer) error) {
	d := dialog.NewFileSave(func(w fyne.URIWriteCloser, err error) {
		if err != nil {
			dialog.ShowError(err, a.win)
			return
		}
		if w == nil {
			return
		}
		defer w.Close()
		var buf strings.Builder
		if err := write(&buf); err != nil {
			dialog.ShowError(err, a.win)
			return
		}
		if _, err := io.WriteString(w, buf.String()); err != nil {
			dialog.ShowError(err, a.win)
			return
		}
		a.notify("Export complete", "Saved to "+w.URI().Path())
	}, a.win)
	d.SetFileName(suggested)
	d.Resize(fyne.NewSize(860, 580))
	d.Show()
}

func (a *App) dataPath() string {
	if a.st != nil {
		return a.st.Path()
	}
	return filepath.Join(a.opts.DataDir, "netpulse.db")
}

func (a *App) exePath() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	return exe
}
