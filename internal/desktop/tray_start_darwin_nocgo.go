//go:build darwin && !cgo

package desktop

import "github.com/energye/systray"

// startTrayBackend is only a compile fallback for non-cgo darwin builds;
// Wails itself requires cgo on macOS.
func startTrayBackend(onReady func()) func() {
	start, end := systray.RunWithExternalLoop(onReady, func() {})
	go start()
	return end
}
