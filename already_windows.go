//go:build windows

package main

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32              = windows.NewLazySystemDLL("user32.dll")
	procMessageBoxW     = user32.NewProc("MessageBoxW")
	procFindWindowW     = user32.NewProc("FindWindowW")
	procShowWindow      = user32.NewProc("ShowWindow")
	procSetForegroundFn = user32.NewProc("SetForegroundWindow")
)

// showAlreadyRunning is called when another monnet instance owns the lock.
// If that instance's Wails window can be found, bring it to the foreground so
// relaunching the app restores the hidden window instead of only showing a
// dialog. The message box is kept as a fallback so the message is visible even
// for GUI-subsystem Windows builds that have no console.
func showAlreadyRunning() {
	class, _ := windows.UTF16PtrFromString("wailsWindow")
	title, _ := windows.UTF16PtrFromString("monnet")
	if hwnd, _, _ := procFindWindowW.Call(
		uintptr(unsafe.Pointer(class)),
		uintptr(unsafe.Pointer(title)),
	); hwnd != 0 {
		const swShow = 5
		const swRestore = 9
		_, _, _ = procShowWindow.Call(hwnd, swShow)
		_, _, _ = procShowWindow.Call(hwnd, swRestore)
		_, _, _ = procSetForegroundFn.Call(hwnd)
		return
	}
	text, _ := windows.UTF16PtrFromString("monnet is already running in the system tray.\nUse the tray icon to open it, pause monitoring, or quit.")
	caption, _ := windows.UTF16PtrFromString("monnet")
	const mbOK = 0x00000000
	const mbIconInformation = 0x00000040
	const mbSetForeground = 0x00010000
	_, _, _ = procMessageBoxW.Call(
		0,
		uintptr(unsafe.Pointer(text)),
		uintptr(unsafe.Pointer(caption)),
		mbOK|mbIconInformation|mbSetForeground,
	)
}
