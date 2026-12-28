// Package assets embeds static resources shipped inside the monnet binary.
package assets

import _ "embed"

//go:embed icon.png
var iconPNG []byte

//go:embed icon.ico
var iconICO []byte

// IconPNG returns the monnet application and tray icon as PNG bytes.
func IconPNG() []byte { return iconPNG }

// IconICO returns the monnet tray icon as ICO bytes. Windows needs ICO data
// for Shell_NotifyIcon/LoadImage; it cannot load the PNG variant as a tray icon.
func IconICO() []byte { return iconICO }
