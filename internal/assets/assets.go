// Package assets embeds static resources shipped inside the monnet binary.
package assets

import _ "embed"

//go:embed icon.png
var iconPNG []byte

// IconPNG returns the monnet application and tray icon as PNG bytes.
func IconPNG() []byte { return iconPNG }
