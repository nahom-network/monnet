//go:build windows

package desktop

import (
	"runtime"

	"github.com/energye/systray"
)

// startTrayBackend runs systray's hidden window and message loop on one
// dedicated, locked OS thread. Windows only dispatches clicks and menu events
// while the thread that created the tray window pumps its message queue; the
// Wails OnStartup goroutine (and systray's own external loop) do not guarantee
// that, which left the tray icon visible but unresponsive.
func startTrayBackend(onReady func()) func() {
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		systray.Run(onReady, func() {})
	}()
	return func() {
		systray.Quit()
	}
}
