//go:build !windows && !darwin

// Package autostart registers NetPulse to launch when the user signs in.
package autostart

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Set enables or disables launch at login for the current user. exePath should
// be the absolute path to the NetPulse executable.
func Set(enabled bool, exePath string) error {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	dir := filepath.Join(configDir, "autostart")
	path := filepath.Join(dir, "netpulse.desktop")
	if !enabled {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	if exePath == "" {
		return fmt.Errorf("autostart: executable path is empty")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	content := "[Desktop Entry]\n" +
		"Type=Application\n" +
		"Version=1.0\n" +
		"Name=NetPulse\n" +
		"Comment=Per-application network activity monitor\n" +
		"Exec=" + desktopQuote(exePath) + " --minimized\n" +
		"Terminal=false\n" +
		"X-GNOME-Autostart-enabled=true\n"
	return os.WriteFile(path, []byte(content), 0o644)
}

func desktopQuote(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "`", "\\`", "$", `\$`, "%", "%%")
	return `"` + r.Replace(s) + `"`
}

// Path returns the desktop entry path used on Linux/BSD systems.
func Path() string {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(configDir, "autostart", "netpulse.desktop")
}
