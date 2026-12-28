//go:build darwin && cgo

package desktop

/*
void monnet_tray_start_on_main(void);
*/
import "C"

import "github.com/energye/systray"

var trayStartOnMain func()

// startTrayBackend schedules systray setup on the Cocoa main queue. AppKit
// status item creation must happen on the main thread.
func startTrayBackend(onReady func()) func() {
	start, end := systray.RunWithExternalLoop(onReady, func() {})
	dispatchTrayStart(start)
	return end
}

// dispatchTrayStart schedules systray's start callback on the Cocoa main queue.
func dispatchTrayStart(start func()) {
	trayStartOnMain = start
	C.monnet_tray_start_on_main()
}

//export goMonnetTrayStart
func goMonnetTrayStart() {
	if trayStartOnMain != nil {
		trayStartOnMain()
	}
}
