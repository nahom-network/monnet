//go:build !windows && !darwin

package desktop

import "github.com/energye/systray"

// startTrayBackend runs systray via the external-loop API used on Linux; the
// tray setup starts without blocking Wails.
func startTrayBackend(onReady func()) func() {
	start, end := systray.RunWithExternalLoop(onReady, func() {})
	go start()
	return end
}
