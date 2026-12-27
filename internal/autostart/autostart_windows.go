//go:build windows

// Package autostart registers NetPulse to launch when the user signs in.
package autostart

import (
	"fmt"
	"strings"

	"golang.org/x/sys/windows/registry"
)

const runKey = `Software\Microsoft\Windows\CurrentVersion\Run`

// Set enables or disables launch at login for the current user by writing a
// value under HKCU\Software\Microsoft\Windows\CurrentVersion\Run.
func Set(enabled bool, exePath string) error {
	key, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()
	if !enabled {
		if err := key.DeleteValue("NetPulse"); err != nil && err != registry.ErrNotExist {
			return err
		}
		return nil
	}
	if strings.TrimSpace(exePath) == "" {
		return fmt.Errorf("autostart: executable path is empty")
	}
	// Quoted path followed by the --minimized flag so startup lands in the tray.
	value := `"` + exePath + `" --minimized`
	return key.SetStringValue("NetPulse", value)
}

// Path documents the registry location in the settings UI.
func Path() string {
	return `HKCU\` + runKey + `\NetPulse`
}
