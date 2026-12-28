// Command monnet is a cross-platform desktop network activity monitor.
package main

import (
	"embed"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/gofrs/flock"

	"github.com/nahom-network/monnet/internal/collector"
	"github.com/nahom-network/monnet/internal/config"
	"github.com/nahom-network/monnet/internal/desktop"
	"github.com/nahom-network/monnet/internal/service"
	"github.com/nahom-network/monnet/internal/store"
	"github.com/nahom-network/monnet/internal/version"
)

//go:embed all:frontend/dist
var webAssets embed.FS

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
		fmt.Printf("monnet %s\n", version.String())
		return
	}
	if err := run(startMin, dataDirFlag); err != nil {
		log.Printf("monnet: %v", err)
		os.Exit(1)
	}
}

func run(startMin bool, dataDirFlag string) error {
	dataDir, err := resolveDataDir(dataDirFlag)
	if err != nil {
		return err
	}
	// Users upgrading from releases before v0.3.0 have their history in a
	// "netpulse" directory with "netpulse.db". Copy it once into the new
	// "monnet" layout when the destination does not already contain data.
	legacyDir := dataDir
	if dataDirFlag == "" && os.Getenv("MONNET_DATA_DIR") == "" && os.Getenv("NETPULSE_DATA_DIR") == "" {
		if dir, err := legacyDataDir(); err == nil {
			legacyDir = dir
		}
	}
	if migrated, err := migrateLegacyData(legacyDir, dataDir); err != nil {
		log.Printf("could not migrate legacy netpulse data from %s: %v", legacyDir, err)
	} else if migrated {
		if legacyDir == dataDir {
			log.Printf("migrated legacy netpulse.db to monnet.db in %s", dataDir)
		} else {
			log.Printf("migrated legacy netpulse data from %s to %s", legacyDir, dataDir)
		}
	}
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		return fmt.Errorf("create data directory: %w", err)
	}

	// Single-instance guard: two instances would double count and race on the
	// SQLite file. The lock is released automatically by the OS on crash.
	instanceLock := flock.New(filepath.Join(dataDir, "monnet.lock"))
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

	st, err := store.Open(filepath.Join(dataDir, "monnet.db"))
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

	return desktop.Run(desktop.Options{
		Version:        version.String(),
		Config:         cfg,
		ConfigPath:     configPath,
		DataDir:        dataDir,
		Store:          st,
		Service:        svc,
		StartMinimized: startMin || cfg.StartMinimized,
	}, webAssets)
}

func resolveDataDir(flagValue string) (string, error) {
	if flagValue != "" {
		return filepath.Abs(flagValue)
	}
	if env := os.Getenv("MONNET_DATA_DIR"); env != "" {
		return filepath.Abs(env)
	}
	// Legacy environment variable from releases before v0.3.0.
	if env := os.Getenv("NETPULSE_DATA_DIR"); env != "" {
		return filepath.Abs(env)
	}
	return defaultDataDir()
}

func defaultDataDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		home, herr := os.UserHomeDir()
		if herr != nil {
			return "", fmt.Errorf("resolve config directory: %w", err)
		}
		return filepath.Join(home, ".monnet"), nil
	}
	return filepath.Join(base, "monnet"), nil
}

func legacyDataDir() (string, error) {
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

// migrateLegacyData copies a pre-v0.3.0 netpulse data layout into the monnet
// data directory without overwriting files that already exist there. It works
// both across directories (default profile migration) and within one explicit
// --data-dir that still contains netpulse.db.
func migrateLegacyData(legacyDir, dataDir string) (bool, error) {
	legacyDB := filepath.Join(legacyDir, "netpulse.db")
	legacyConfig := filepath.Join(legacyDir, "config.json")
	if _, err := os.Stat(legacyDB); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return false, err
		}
		if _, cerr := os.Stat(legacyConfig); cerr != nil {
			if errors.Is(cerr, os.ErrNotExist) {
				return false, nil
			}
			return false, cerr
		}
	}
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		return false, err
	}
	pairs := []struct{ src, dst string }{
		{legacyConfig, filepath.Join(dataDir, "config.json")},
		{legacyDB, filepath.Join(dataDir, "monnet.db")},
		{legacyDB + "-wal", filepath.Join(dataDir, "monnet.db-wal")},
		{legacyDB + "-shm", filepath.Join(dataDir, "monnet.db-shm")},
	}
	migrated := false
	for _, pair := range pairs {
		if pair.src == pair.dst {
			continue
		}
		if _, err := os.Stat(pair.src); err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			return migrated, err
		}
		if _, err := os.Stat(pair.dst); err == nil {
			continue
		} else if !errors.Is(err, os.ErrNotExist) {
			return migrated, err
		}
		if err := copyFile(pair.src, pair.dst); err != nil {
			return migrated, fmt.Errorf("copy %s: %w", filepath.Base(pair.src), err)
		}
		migrated = true
	}
	return migrated, nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		_ = os.Remove(dst)
		return err
	}
	return out.Close()
}
