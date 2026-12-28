// Package desktop contains the Wails application backend: lifecycle hooks,
// system tray, desktop notifications and the RPC methods bound to the React
// frontend. It is the only package that talks to Wails.
package desktop

import (
	"context"
	"fmt"
	"io/fs"
	"log"
	stdruntime "runtime"
	"strings"
	"sync"
	"time"

	"github.com/energye/systray"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/nahom-network/monnet/internal/assets"
	"github.com/nahom-network/monnet/internal/config"
	"github.com/nahom-network/monnet/internal/format"
	"github.com/nahom-network/monnet/internal/hostnames"
	"github.com/nahom-network/monnet/internal/report"
	"github.com/nahom-network/monnet/internal/service"
	"github.com/nahom-network/monnet/internal/store"
)

// Options configures the desktop application. The main package owns the
// database lifecycle and passes already-opened resources in.
type Options struct {
	Version        string
	Config         config.Config
	ConfigPath     string
	DataDir        string
	Store          *store.Store
	Service        *service.Service
	StartMinimized bool
}

// App owns the Wails lifecycle, tray integration and runtime state.
type App struct {
	opts Options

	mu          sync.Mutex
	cfg         config.Config
	ctx         context.Context
	quitting    bool
	started     bool
	trayHinted  bool
	notifyLog   bool
	runCtx      context.Context
	runCancel   context.CancelFunc
	serviceDone chan struct{}
	endTrayOnce sync.Once
	resolver    *hostnames.Resolver

	trayMu    sync.Mutex
	trayReady bool
	trayStart func()
	trayEnd   func()
	trayOpen  *systray.MenuItem
	trayToday *systray.MenuItem
	trayTopIP *systray.MenuItem
	trayPause *systray.MenuItem
	trayQuit  *systray.MenuItem
}

// New builds an App; call Run to start the desktop event loop.
func New(opts Options) *App {
	runCtx, runCancel := context.WithCancel(context.Background())
	var resolver *hostnames.Resolver
	if opts.Store != nil {
		resolver = hostnames.New(opts.Store)
		resolver.SetEnabled(opts.Config.ResolveDomains)
	}
	return &App{
		opts:        opts,
		cfg:         opts.Config,
		runCtx:      runCtx,
		runCancel:   runCancel,
		serviceDone: make(chan struct{}),
		resolver:    resolver,
	}
}

// Run starts the Wails desktop application and blocks until it exits.
func Run(opts Options, webAssets fs.FS) error {
	app := New(opts)
	return wails.Run(&options.App{
		Title:            "monnet",
		Width:            1280,
		Height:           860,
		MinWidth:         1040,
		MinHeight:        700,
		BackgroundColour: &options.RGBA{R: 250, G: 250, B: 250, A: 255},
		StartHidden:      opts.StartMinimized,
		AssetServer:      &assetserver.Options{Assets: webAssets},
		OnStartup:        app.startup,
		OnDomReady:       app.domReady,
		OnBeforeClose:    app.beforeClose,
		OnShutdown:       app.shutdown,
		Bind:             []interface{}{app},
		Linux: &linux.Options{
			ProgramName:      "monnet",
			WebviewGpuPolicy: linux.WebviewGpuPolicyNever,
			Icon:             assets.IconPNG(),
		},
	})
}

func (a *App) startup(ctx context.Context) {
	a.mu.Lock()
	a.ctx = ctx
	a.started = true
	a.mu.Unlock()

	if err := runtime.InitializeNotifications(ctx); err != nil {
		log.Printf("notifications unavailable: %v", err)
	}
	if runtime.IsNotificationAvailable(ctx) {
		if ok, err := runtime.CheckNotificationAuthorization(ctx); err == nil && !ok {
			go func() {
				_, _ = runtime.RequestNotificationAuthorization(ctx)
			}()
		}
	}

	a.applyNativeTheme()
	a.startTray()
	a.startServiceAndTicker()
}

// domReady runs after the webview has loaded. StartHidden already handles the
// initial visibility on all platforms, but hiding again makes Linux window
// managers that ignore the hint behave as requested.
func (a *App) domReady(ctx context.Context) {
	if a.opts.StartMinimized {
		runtime.WindowHide(ctx)
	}
}

func (a *App) beforeClose(ctx context.Context) bool {
	a.mu.Lock()
	if a.quitting || !a.cfg.CloseToTray {
		a.mu.Unlock()
		return false
	}
	shouldNotify := !a.trayHinted
	a.trayHinted = true
	a.mu.Unlock()

	runtime.WindowHide(ctx)
	if shouldNotify {
		go a.notify("monnet is still running",
			"Monitoring continues in the system tray. Use the tray icon to reopen monnet or quit it.")
	}
	return true
}

func (a *App) shutdown(ctx context.Context) {
	a.mu.Lock()
	a.quitting = true
	started := a.started
	a.mu.Unlock()

	a.runCancel()
	if started {
		select {
		case <-a.serviceDone:
		case <-time.After(8 * time.Second):
			log.Printf("timed out waiting for collector shutdown; pending data may be lost")
		}
	}
	a.stopTray()
	runtime.CleanupNotifications(ctx)
}

// startServiceAndTicker launches the collector service and the one-second UI
// ticker. Safe to call once from startup.
func (a *App) startServiceAndTicker() {
	a.mu.Lock()
	cfg := a.cfg
	a.mu.Unlock()

	a.opts.Service.SetMonthlyCap(cfg.MonthlyCapBytes())
	a.opts.Service.SetAlertHandler(func(al service.Alert) {
		a.handleAlert(al)
	})

	go func() {
		defer close(a.serviceDone)
		if err := a.opts.Service.Run(a.runCtx); err != nil && a.runCtx.Err() == nil {
			log.Printf("monitoring service stopped: %v", err)
		}
	}()

	if a.resolver != nil {
		go a.resolver.Run(a.runCtx)
	}

	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		count := 0
		for {
			select {
			case <-a.runCtx.Done():
				return
			case <-ticker.C:
				count++
				a.mu.Lock()
				quitting := a.quitting
				a.mu.Unlock()
				if quitting {
					return
				}
				a.emit("monnet:tick", a.tickView())
				if count == 1 || count%5 == 0 {
					a.refreshTray()
					if a.resolver != nil {
						a.resolver.Wake()
					}
				}
			}
		}
	}()
}

func (a *App) handleAlert(al service.Alert) {
	title := "monnet data cap"
	content := fmt.Sprintf("%d%% of your monthly cap reached: %s of %s used.",
		al.Level, format.Bytes(al.Used), format.Bytes(al.Cap))
	if al.Level >= 100 {
		content = fmt.Sprintf("Monthly data cap reached: %s of %s used.",
			format.Bytes(al.Used), format.Bytes(al.Cap))
	}
	a.notify(title, content)
	a.emit("monnet:alert", AlertView{
		Month:   al.Month,
		Level:   al.Level,
		Used:    al.Used,
		Cap:     al.Cap,
		Title:   title,
		Message: content,
	})
}

func (a *App) emit(name string, data interface{}) {
	a.mu.Lock()
	ctx := a.ctx
	quitting := a.quitting
	a.mu.Unlock()
	if ctx == nil || quitting {
		return
	}
	runtime.EventsEmit(ctx, name, data)
}

func (a *App) notify(title, body string) {
	a.mu.Lock()
	ctx := a.ctx
	a.mu.Unlock()
	if ctx == nil {
		return
	}
	if err := runtime.SendNotification(ctx, runtime.NotificationOptions{Title: title, Body: body}); err != nil {
		a.mu.Lock()
		first := !a.notifyLog
		a.notifyLog = true
		a.mu.Unlock()
		if first {
			log.Printf("desktop notifications unavailable: %v", err)
		}
	}
}

func (a *App) applyNativeTheme() {
	a.mu.Lock()
	ctx := a.ctx
	pref := a.cfg.Theme
	a.mu.Unlock()
	if ctx == nil {
		return
	}
	switch pref {
	case config.ThemeDark:
		runtime.WindowSetDarkTheme(ctx)
	case config.ThemeLight:
		runtime.WindowSetLightTheme(ctx)
	default:
		runtime.WindowSetSystemDefaultTheme(ctx)
	}
}

// ----- Tray -----

func (a *App) startTray() {
	start, end := systray.RunWithExternalLoop(a.onTrayReady, func() {})
	a.trayMu.Lock()
	a.trayStart = start
	a.trayEnd = end
	a.trayMu.Unlock()
	dispatchTrayStart(start)
}

func (a *App) onTrayReady() {
	systray.SetIcon(assets.IconPNG())
	systray.SetTitle("monnet")
	systray.SetTooltip("monnet — network activity monitor")
	systray.SetOnClick(func(menu systray.IMenu) {
		// On macOS a menu bar item conventionally opens its menu on a left
		// click; on Windows/Linux a left click restores the window.
		if stdruntime.GOOS == "darwin" {
			if menu != nil {
				menu.ShowMenu()
			}
			return
		}
		a.showWindow()
	})
	systray.SetOnDClick(func(menu systray.IMenu) { a.showWindow() })
	systray.SetOnRClick(func(menu systray.IMenu) {
		if menu != nil {
			menu.ShowMenu()
		}
	})

	open := systray.AddMenuItem("Open monnet", "Open the monnet window")
	today := systray.AddMenuItem("Today: 0 B", "Combined usage today")
	today.Disable()
	topIP := systray.AddMenuItem("Top remote IP: gathering data…", "Top remote IP today")
	topIP.Disable()
	systray.AddSeparator()
	pause := systray.AddMenuItem("Pause monitoring", "Pause or resume recording")
	systray.AddSeparator()
	quit := systray.AddMenuItem("Quit monnet", "Quit monnet completely")

	open.Click(func() { a.showWindow() })
	pause.Click(func() {
		_, _ = a.SetPaused(!a.opts.Service.Paused())
	})
	quit.Click(func() { a.quit() })

	a.trayMu.Lock()
	a.trayOpen, a.trayToday, a.trayTopIP, a.trayPause, a.trayQuit = open, today, topIP, pause, quit
	a.trayReady = true
	a.trayMu.Unlock()
	a.refreshTray()
}

func (a *App) stopTray() {
	a.endTrayOnce.Do(func() {
		a.trayMu.Lock()
		end := a.trayEnd
		a.trayReady = false
		a.trayMu.Unlock()
		if end != nil {
			end()
		}
	})
}

func (a *App) refreshTray() {
	a.trayMu.Lock()
	ready := a.trayReady
	today, topIP, pause := a.trayToday, a.trayTopIP, a.trayPause
	a.trayMu.Unlock()
	if !ready {
		return
	}
	paused := a.opts.Service.Paused()
	if pause != nil {
		if paused {
			pause.SetTitle("Resume monitoring")
		} else {
			pause.SetTitle("Pause monitoring")
		}
	}
	if a.opts.Store == nil {
		return
	}
	now := time.Now()
	day := now.Format("2006-01-02")
	if sum, err := a.opts.Store.DaySummary(day); err == nil {
		if today != nil {
			today.SetTitle("Today: " + format.Bytes(sum.Total()) + " used")
		}
		if rows, err := a.opts.Store.EndpointsForDay(day); err == nil {
			remotes := report.AggregateRemoteIPs(rows)
			if topIP != nil {
				if len(remotes) > 0 {
					topIP.SetTitle("Top IP: " + remotes[0].IP + " · " + format.Bytes(remotes[0].Total()))
				} else {
					topIP.SetTitle("Top IP: awaiting endpoint attribution")
				}
			}
		}
	}
}

func (a *App) showWindow() {
	a.mu.Lock()
	ctx := a.ctx
	a.mu.Unlock()
	if ctx == nil {
		return
	}
	runtime.WindowUnminimise(ctx)
	runtime.WindowShow(ctx)
}

func (a *App) quit() {
	a.mu.Lock()
	if a.quitting {
		a.mu.Unlock()
		return
	}
	a.quitting = true
	ctx := a.ctx
	a.mu.Unlock()
	if ctx != nil {
		runtime.Quit(ctx)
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
