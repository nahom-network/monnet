package main

import (
	"os"
	"path/filepath"
	"testing"
)

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func readTestFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestMigrateLegacyDataDirectory(t *testing.T) {
	root := t.TempDir()
	legacy := filepath.Join(root, "netpulse")
	dest := filepath.Join(root, "monnet")
	writeTestFile(t, filepath.Join(legacy, "config.json"), `{"theme":"dark"}`)
	writeTestFile(t, filepath.Join(legacy, "netpulse.db"), "db-bytes")
	writeTestFile(t, filepath.Join(legacy, "netpulse.db-wal"), "wal-bytes")
	writeTestFile(t, filepath.Join(legacy, "netpulse.db-shm"), "shm-bytes")

	migrated, err := migrateLegacyData(legacy, dest)
	if err != nil || !migrated {
		t.Fatalf("migrate = %v, %v; want true, nil", migrated, err)
	}
	for name, want := range map[string]string{
		"config.json":   `{"theme":"dark"}`,
		"monnet.db":     "db-bytes",
		"monnet.db-wal": "wal-bytes",
		"monnet.db-shm": "shm-bytes",
	} {
		if got := readTestFile(t, filepath.Join(dest, name)); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}

	// A second migration must not overwrite an existing destination database or config.
	writeTestFile(t, filepath.Join(dest, "monnet.db"), "new-db")
	writeTestFile(t, filepath.Join(legacy, "config.json"), `{"theme":"light"}`)
	migrated, err = migrateLegacyData(legacy, dest)
	if err != nil || migrated {
		t.Fatalf("second migrate = %v, %v; want false, nil", migrated, err)
	}
	if got := readTestFile(t, filepath.Join(dest, "monnet.db")); got != "new-db" {
		t.Errorf("existing monnet.db was overwritten: %q", got)
	}
	if got := readTestFile(t, filepath.Join(dest, "config.json")); got != `{"theme":"dark"}` {
		t.Errorf("existing config.json was overwritten: %q", got)
	}
}

func TestMigrateLegacyDataInPlace(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "netpulse.db"), "old-db")
	writeTestFile(t, filepath.Join(dir, "config.json"), `{"theme":"light"}`)
	writeTestFile(t, filepath.Join(dir, "netpulse.lock"), "")

	migrated, err := migrateLegacyData(dir, dir)
	if err != nil || !migrated {
		t.Fatalf("migrate = %v, %v; want true, nil", migrated, err)
	}
	if got := readTestFile(t, filepath.Join(dir, "monnet.db")); got != "old-db" {
		t.Errorf("monnet.db = %q, want old-db", got)
	}
	if got := readTestFile(t, filepath.Join(dir, "config.json")); got != `{"theme":"light"}` {
		t.Errorf("config.json = %q", got)
	}
	// Legacy files remain as a fallback; the new layout is what the app opens.
	if _, err := os.Stat(filepath.Join(dir, "netpulse.db")); err != nil {
		t.Errorf("legacy db should remain: %v", err)
	}
}

func TestMigrateLegacyDataMissing(t *testing.T) {
	root := t.TempDir()
	migrated, err := migrateLegacyData(filepath.Join(root, "none"), filepath.Join(root, "dest"))
	if err != nil || migrated {
		t.Fatalf("migrate missing = %v, %v; want false, nil", migrated, err)
	}
	if _, err := os.Stat(filepath.Join(root, "dest")); !os.IsNotExist(err) {
		t.Errorf("destination should not be created when nothing exists: %v", err)
	}
}

func TestResolveDataDirPrecedence(t *testing.T) {
	root := t.TempDir()
	flagDir := filepath.Join(root, "flag")
	monnetEnv := filepath.Join(root, "monnet-env")
	legacyEnv := filepath.Join(root, "legacy-env")

	t.Setenv("MONNET_DATA_DIR", monnetEnv)
	t.Setenv("NETPULSE_DATA_DIR", legacyEnv)
	got, err := resolveDataDir("")
	if err != nil || got != monnetEnv {
		t.Fatalf("resolveDataDir env = %q, %v; want %q", got, err, monnetEnv)
	}
	got, err = resolveDataDir(flagDir)
	if err != nil || got != flagDir {
		t.Fatalf("resolveDataDir flag = %q, %v; want %q", got, err, flagDir)
	}
	t.Setenv("MONNET_DATA_DIR", "")
	got, err = resolveDataDir("")
	if err != nil || got != legacyEnv {
		t.Fatalf("resolveDataDir legacy env = %q, %v; want %q", got, err, legacyEnv)
	}
	t.Setenv("NETPULSE_DATA_DIR", "")
	got, err = resolveDataDir("")
	if err != nil || got == "" || filepath.Base(got) != "monnet" {
		t.Fatalf("resolveDataDir default = %q, %v; want .../monnet", got, err)
	}
}
