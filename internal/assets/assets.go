// Package assets embeds static resources shipped inside the NetPulse binary.
package assets

import (
	_ "embed"

	"fyne.io/fyne/v2"
)

//go:embed icon.png
var iconPNG []byte

//go:embed fonts/Geist-Regular.ttf
var fontRegular []byte

//go:embed fonts/Geist-SemiBold.ttf
var fontSemiBold []byte

//go:embed fonts/GeistMono-Regular.ttf
var fontMono []byte

// Icon returns the NetPulse application and tray icon.
func Icon() fyne.Resource {
	return fyne.NewStaticResource("netpulse.png", iconPNG)
}

// FontRegular is Geist Sans Regular (SIL OFL 1.1).
func FontRegular() fyne.Resource {
	return fyne.NewStaticResource("Geist-Regular.ttf", fontRegular)
}

// FontSemiBold is Geist Sans SemiBold (SIL OFL 1.1).
func FontSemiBold() fyne.Resource {
	return fyne.NewStaticResource("Geist-SemiBold.ttf", fontSemiBold)
}

// FontMono is Geist Mono Regular (SIL OFL 1.1).
func FontMono() fyne.Resource {
	return fyne.NewStaticResource("GeistMono-Regular.ttf", fontMono)
}
