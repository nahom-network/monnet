//go:build windows

package main

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var procMessageBoxW = windows.NewLazySystemDLL("user32.dll").NewProc("MessageBoxW")

// showAlreadyRunning is shown when another monnet instance owns the lock.
// It uses a native Win32 message box so the message is visible even for
// GUI-subsystem Windows builds that have no console.
func showAlreadyRunning() {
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
