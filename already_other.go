//go:build !windows && !darwin

package main

import (
	"log"
	"os/exec"
)

const alreadyRunningMessage = "monnet is already running in the system tray.\nUse the tray icon to open it, pause monitoring, or quit."

// showAlreadyRunning is shown when another monnet instance owns the lock.
// It prefers the desktop's native dialog helper and falls back to xmessage.
func showAlreadyRunning() {
	for _, candidate := range []struct {
		bin  string
		args []string
	}{
		{"zenity", []string{"--info", "--title=monnet", "--no-markup", "--text=" + alreadyRunningMessage}},
		{"kdialog", []string{"--title", "monnet", "--msgbox", alreadyRunningMessage}},
		{"xmessage", []string{"-center", "-title", "monnet", alreadyRunningMessage}},
	} {
		path, err := exec.LookPath(candidate.bin)
		if err != nil {
			continue
		}
		if err := exec.Command(path, candidate.args...).Run(); err == nil {
			return
		}
	}
	log.Printf("monnet is already running in the system tray")
}
