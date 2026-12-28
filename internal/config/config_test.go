package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultAndNormalize(t *testing.T) {
	cfg := Default()
	if !cfg.CloseToTray || !cfg.ResolveDomains || cfg.RetentionDays != DefaultRetentionDays || cfg.Theme != ThemeLight {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
	cfg.RetentionDays = 0
	cfg.MonthlyCapGB = -3
	cfg.Theme = "weird"
	cfg.Normalize()
	if cfg.RetentionDays != DefaultRetentionDays || cfg.MonthlyCapGB != 0 || cfg.Theme != ThemeSystem {
		t.Fatalf("normalize failed: %+v", cfg)
	}
	cfg.MonthlyCapGB = 5
	if got, want := cfg.MonthlyCapBytes(), int64(5_000_000_000); got != want {
		t.Fatalf("cap bytes = %d, want %d", got, want)
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nested", "config.json")
	// Missing file yields defaults.
	got, err := Load(path)
	if err != nil {
		t.Fatalf("load missing: %v", err)
	}
	if got != Default() {
		t.Fatalf("missing file defaults mismatch: %+v", got)
	}
	want := Config{CloseToTray: false, StartMinimized: true, LaunchAtLogin: true, MonthlyCapGB: 12, RetentionDays: 30, Theme: ThemeDark, ResolveDomains: true}
	if err := Save(path, want); err != nil {
		t.Fatalf("save: %v", err)
	}
	got, err = Load(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if got != want {
		t.Fatalf("roundtrip mismatch: got %+v want %+v", got, want)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("config permissions = %o, want 600", info.Mode().Perm())
	}
}

func TestLoadInvalidJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte("{broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("expected parse error")
	}
}

func TestLegacyConfigWithoutResolveDomainsDefaultsOn(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	legacy := `{"close_to_tray":true,"start_minimized":false,"launch_at_login":false,"monthly_cap_gb":160,"retention_days":365,"theme":"dark"}`
	if err := os.WriteFile(path, []byte(legacy), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.ResolveDomains {
		t.Fatal("legacy config without resolve_domains should keep the default (enabled)")
	}
	if cfg.Theme != ThemeDark || cfg.MonthlyCapGB != 160 {
		t.Fatalf("legacy fields not preserved: %+v", cfg)
	}
}
