// Package config loads and persists user preferences as JSON in the data
// directory. It intentionally does not depend on the desktop toolkit so it can
// be tested and used from headless contexts.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
)

const (
	ThemeSystem = "system"
	ThemeDark   = "dark"
	ThemeLight  = "light"

	DefaultRetentionDays = 365
)

// Config is the persisted application configuration.
type Config struct {
	CloseToTray    bool    `json:"close_to_tray"`
	StartMinimized bool    `json:"start_minimized"`
	LaunchAtLogin  bool    `json:"launch_at_login"`
	MonthlyCapGB   float64 `json:"monthly_cap_gb"`
	RetentionDays  int     `json:"retention_days"`
	Theme          string  `json:"theme"`
	ResolveDomains bool    `json:"resolve_domains"`
}

// Default returns sensible defaults for a first launch.
func Default() Config {
	return Config{
		CloseToTray:    true,
		StartMinimized: false,
		LaunchAtLogin:  false,
		MonthlyCapGB:   0,
		RetentionDays:  DefaultRetentionDays,
		Theme:          ThemeLight,
		ResolveDomains: true,
	}
}

// MonthlyCapBytes returns the configured monthly cap in decimal bytes (GB).
func (c Config) MonthlyCapBytes() int64 {
	if c.MonthlyCapGB <= 0 {
		return 0
	}
	return int64(c.MonthlyCapGB * 1_000_000_000)
}

// Normalize clamps invalid values to supported ranges.
func (c *Config) Normalize() {
	if c.RetentionDays < 1 {
		c.RetentionDays = DefaultRetentionDays
	}
	if c.MonthlyCapGB < 0 || math.IsNaN(c.MonthlyCapGB) || math.IsInf(c.MonthlyCapGB, 0) {
		c.MonthlyCapGB = 0
	}
	if c.MonthlyCapGB > 1_000_000 {
		c.MonthlyCapGB = 1_000_000
	}
	switch strings.ToLower(c.Theme) {
	case ThemeDark:
		c.Theme = ThemeDark
	case ThemeLight:
		c.Theme = ThemeLight
	default:
		c.Theme = ThemeSystem
	}
}

// Load reads a config file. A missing file returns defaults and no error.
// Invalid JSON returns an error so callers can decide whether to back it up.
func Load(path string) (Config, error) {
	cfg := Default()
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return cfg, nil
	}
	if err != nil {
		return cfg, err
	}
	if len(strings.TrimSpace(string(data))) == 0 {
		return cfg, nil
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Default(), fmt.Errorf("parse %s: %w", path, err)
	}
	cfg.Normalize()
	return cfg, nil
}

// Save atomically writes the configuration file.
func Save(path string, cfg Config) error {
	cfg.Normalize()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}
