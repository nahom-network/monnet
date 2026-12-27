//go:build darwin

// Package autostart registers NetPulse to launch when the user signs in.
package autostart

import (
	"fmt"
	"html"
	"os"
	"path/filepath"
	"strings"
)

const label = "com.netpulse.app"

// Set enables or disables launch at login by installing a per-user LaunchAgent.
func Set(enabled bool, exePath string) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	dir := filepath.Join(home, "Library", "LaunchAgents")
	path := filepath.Join(dir, label+".plist")
	if !enabled {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	if strings.TrimSpace(exePath) == "" {
		return fmt.Errorf("autostart: executable path is empty")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	content := `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key><string>` + label + `</string>
  <key>ProgramArguments</key>
  <array>
    <string>` + html.EscapeString(exePath) + `</string>
    <string>--minimized</string>
  </array>
  <key>RunAtLoad</key><true/>
  <key>ProcessType</key><string>Interactive</string>
</dict>
</plist>
`
	return os.WriteFile(path, []byte(content), 0o644)
}

// Path returns the LaunchAgent path.
func Path() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, "Library", "LaunchAgents", label+".plist")
}
