//go:build !windows

package desktop

import "github.com/nahom-network/monnet/internal/assets"

// trayIcon returns PNG bytes on Linux and macOS.
func trayIcon() []byte {
	return assets.IconPNG()
}
