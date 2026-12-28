//go:build darwin && !cgo

package desktop

// dispatchTrayStart is only a compile fallback for non-cgo darwin builds;
// Wails itself requires cgo on macOS.
func dispatchTrayStart(start func()) {
	go start()
}
