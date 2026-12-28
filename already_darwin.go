//go:build darwin

package main

import (
	"log"
	"os/exec"
)

// showAlreadyRunning is shown when another monnet instance owns the lock.
func showAlreadyRunning() {
	script := `display dialog "monnet is already running in the system tray.\nUse the tray icon to open it, pause monitoring, or quit." with title "monnet" buttons {"OK"} default button "OK" with icon note`
	if err := exec.Command("osascript", "-e", script).Run(); err != nil {
		log.Printf("monnet is already running in the system tray")
	}
}
