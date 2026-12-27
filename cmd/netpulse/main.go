// Command netpulse is a cross-platform desktop network activity monitor.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"github.com/gofrs/flock"

	"github.com/nahom-network/netpulse/internal/collector"
	"github.com/nahom-network/netpulse/internal/config"
	"github.com/nahom-network/netpulse/internal/service"
	"github.com/nahom-network/netpulse/internal/store"
	"github.com/nahom-network/netpulse/internal/ui"
	"github.com/nahom-network/netpulse/internal/version"
)

func main() {
	var (
		showVersion bool
		startMin    bool
		dataDirFlag string
	)
	flag.BoolVar(&showVersion, "version", false, "print version information and exit")
	flag.BoolVar(&startMin, "minimized", false, "start hidden in the system tray")
	flag.StringVar(&dataDirFlag, "data-dir", "", "directory for config and usage database (default: user config directory)")
	flag.Parse()

	if showVersion {
		fmt.Printf("NetPulse %s\n", version.String())
		return
	}
	if err := run(startMin, dataDirFlag); err != nil {
		log.Printf("netpulse: %v", err)
		os.Exit(1)
	}
}

func run(startMin bool, dataDirFlag string) error {
	dataDir, err := resolveDataDir(dataDirFlag)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		return fmt.Errorf("create data directory: %w", err)
	}

	// Single-instance guard: two instances would double count and race on the
	// SQLite file. The lock is released automatically by the OS on crash.
	instanceLock := flock.New(filepath.Join(dataDir, "netpulse.lock"))
	locked, err := instanceLock.TryLock()
	if err != nil {
		return fmt.Errorf("acquire instance lock: %w", err)
	}
	if !locked {
		showAlreadyRunning()
		return nil
	}
	defer func() { _ = instanceLock.Unlock() }()

	configPath := filepath.Join(dataDir, "config.json")
	cfg, err := config.Load(configPath)
	if err != nil {
		// Keep the broken file for debugging and continue with defaults rather
		// than preventing the monitor from starting.
		backup := configPath + ".corrupt-" + time.Now().Format("20060102-150405")
		if renameErr := os.Rename(configPath, backup); renameErr == nil {
			log.Printf("config was invalid (%v); moved to %s and restored defaults", err, backup)
		} else {
			log.Printf("config was invalid (%v); using defaults", err)
		}
		cfg = config.Default()
	}

	st, err := store.Open(filepath.Join(dataDir, "netpulse.db"))
	if err != nil {
		return err
	}
	defer func() { _ = st.Close() }()

	col := collector.New(service.DefaultInterval)
	svc := service.New(st, col, service.DefaultInterval)
	if n, err := svc.Prune(cfg.RetentionDays); err != nil {
		log.Printf("could not prune old history: %v", err)
	} else if n > 0 {
		log.Printf("pruned %d old daily history rows (retention %d days)", n, cfg.RetentionDays)
	}

	return ui.Run(ui.Options{
		AppID:          "com.netpulse.app",
		Version:        version.String(),
		Config:         cfg,
		ConfigPath:     configPath,
		DataDir:        dataDir,
		Store:          st,
		Service:        svc,
		StartMinimized: startMin || cfg.StartMinimized,
	})
}

func resolveDataDir(flagValue string) (string, error) {
	if flagValue != "" {
		return filepath.Abs(flagValue)
	}
	if env := os.Getenv("NETPULSE_DATA_DIR"); env != "" {
		return filepath.Abs(env)
	}
	base, err := os.UserConfigDir()
	if err != nil {
		home, herr := os.UserHomeDir()
		if herr != nil {
			return "", fmt.Errorf("resolve config directory: %w", err)
		}
		return filepath.Join(home, ".netpulse"), nil
	}
	return filepath.Join(base, "netpulse"), nil
}

// showAlreadyRunning is shown when another NetPulse instance owns the lock.
// It uses a tiny Fyne window so the message is visible even for GUI-subsystem
// Windows builds that have no console.
func showAlreadyRunning() {
	a := app.NewWithID("com.netpulse.app")
	w := a.NewWindow("NetPulse is already running")
	w.Resize(fyne.NewSize(460, 150))
	msg := widget.NewLabel("NetPulse is already running in the system tray.\nUse the tray icon to open it, pause monitoring, or quit.")
	msg.Wrapping = fyne.TextWrapWord
	closeBtn := widget.NewButton("OK", func() { w.Close() })
	closeBtn.Importance = widget.HighImportance
	w.SetContent(container.NewPadded(container.NewVBox(msg, container.NewHBox(closeBtn))))
	w.CenterOnScreen()
	w.ShowAndRun()
}
