//go:build !darwin

package desktop

// dispatchTrayStart starts energye/systray without blocking Wails. Linux uses
// DBus and Windows uses a native message loop; neither needs the process main
// thread for setup.
func dispatchTrayStart(start func()) {
	go start()
}
