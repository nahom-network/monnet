//go:build windows

package desktop

import "github.com/nahom-network/monnet/internal/assets"

// trayIcon returns ICO bytes on Windows because the native tray loader
// (LoadImage with IMAGE_ICON) cannot decode the PNG asset.
func trayIcon() []byte {
	return assets.IconICO()
}
