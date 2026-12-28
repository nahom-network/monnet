//go:build darwin && cgo

package desktop

/*
void monnet_tray_start_on_main(void);
*/
import "C"

var trayStartOnMain func()

// dispatchTrayStart schedules systray setup on the Cocoa main queue. AppKit
// status item creation must happen on the main thread.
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
