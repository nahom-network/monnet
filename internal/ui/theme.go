// Package ui contains the Fyne desktop interface for NetPulse.
package ui

import (
	"image/color"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"

	"github.com/nahom-network/netpulse/internal/assets"
	"github.com/nahom-network/netpulse/internal/config"
)

// NetPulse's visual language follows the paper/obsidian design tokens:
// paper-white canvas, pure-white cards, hairline borders, obsidian type and
// actions, terminal green for live/upload accents, and a spectrum gradient as
// the signature accent. Radii are deliberately tight (6px cards, pills full).

// Design tokens (light / paper).
const (
	tokenPaperWhite  = "#fafafa"
	tokenPureWhite   = "#ffffff"
	tokenHairline    = "#ebebeb"
	tokenAsh         = "#c9c9c9"
	tokenSmoke       = "#a8a8a8"
	tokenGraphite    = "#8f8f8f"
	tokenSlate       = "#7d7d7d"
	tokenStone       = "#666666"
	tokenCharcoal    = "#4d4d4d"
	tokenObsidian    = "#171717"
	tokenCarbon      = "#000000"
	tokenTerminalGrn = "#297a3a"
	tokenSolarEdge   = "#ffdc30"
)

var spectrumStops = []color.Color{
	hex("#00ff95"),
	hex("#ffd000"),
	hex("#ff1744"),
	hex("#9500ff"),
	hex("#00e5ff"),
}

// palette is a complete set of colours for one visual variant.
type palette struct {
	bg, sidebar, card, cardAlt, input, border color.Color
	text, muted, accent, blue, purple         color.Color
	warning, danger, grid, hover              color.Color
	primary, onPrimary                        color.Color
}

func lightPalette() palette {
	return palette{
		bg:        hex(tokenPaperWhite),
		sidebar:   hex(tokenPureWhite),
		card:      hex(tokenPureWhite),
		cardAlt:   hex(tokenPaperWhite),
		input:     hex(tokenPureWhite),
		border:    hex(tokenHairline),
		text:      hex(tokenObsidian),
		muted:     hex(tokenStone),
		accent:    hex(tokenTerminalGrn),
		blue:      hex(tokenObsidian),
		purple:    hex(tokenCharcoal),
		warning:   hex("#8a5a00"),
		danger:    hex("#d7002f"),
		grid:      hex(tokenHairline),
		hover:     color.NRGBA{R: 0x17, G: 0x17, B: 0x17, A: 10},
		primary:   hex(tokenObsidian),
		onPrimary: hex(tokenPureWhite),
	}
}

func darkPalette() palette {
	return palette{
		bg:        hex("#111111"),
		sidebar:   hex("#171717"),
		card:      hex("#1b1b1b"),
		cardAlt:   hex("#171717"),
		input:     hex("#141414"),
		border:    hex("#2f2f2f"),
		text:      hex(tokenPaperWhite),
		muted:     hex("#a8a8a8"),
		accent:    hex("#5fd17a"),
		blue:      hex(tokenPaperWhite),
		purple:    hex(tokenAsh),
		warning:   hex(tokenSolarEdge),
		danger:    hex("#ff5c77"),
		grid:      hex("#2b2b2b"),
		hover:     color.NRGBA{R: 0xfa, G: 0xfa, B: 0xfa, A: 14},
		primary:   hex(tokenPaperWhite),
		onPrimary: hex(tokenObsidian),
	}
}

func paletteForDark(dark bool) palette {
	if dark {
		return darkPalette()
	}
	return lightPalette()
}

// spectrumAt interpolates the five-stop spectrum gradient at t in [0,1].
func spectrumAt(t float64) color.Color {
	if t <= 0 {
		return spectrumStops[0]
	}
	if t >= 1 {
		return spectrumStops[len(spectrumStops)-1]
	}
	if t != t { // NaN
		return spectrumStops[0]
	}
	scaled := t * float64(len(spectrumStops)-1)
	idx := int(scaled)
	if idx >= len(spectrumStops)-1 {
		return spectrumStops[len(spectrumStops)-1]
	}
	frac := scaled - float64(idx)
	a := color.NRGBAModel.Convert(spectrumStops[idx]).(color.NRGBA)
	b := color.NRGBAModel.Convert(spectrumStops[idx+1]).(color.NRGBA)
	mix := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*frac + 0.5) }
	return color.NRGBA{R: mix(a.R, b.R), G: mix(a.G, b.G), B: mix(a.B, b.B), A: 0xff}
}

func hex(s string) color.Color {
	v, err := strconv.ParseUint(strings.TrimPrefix(s, "#"), 16, 32)
	if err != nil {
		return color.NRGBA{R: 0x80, G: 0x80, B: 0x80, A: 0xff}
	}
	return color.NRGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 0xff}
}

func withAlpha(c color.Color, a uint8) color.Color {
	n := color.NRGBAModel.Convert(c).(color.NRGBA)
	n.A = a
	return n
}

// uiTheme implements fyne.Theme. A fixed preference overrides the variant
// passed by the system; "system" follows Fyne's detected variant.
type uiTheme struct {
	pref string
}

func newUITheme(pref string) uiTheme {
	return uiTheme{pref: pref}
}

func (t uiTheme) dark(v fyne.ThemeVariant) bool {
	switch t.pref {
	case config.ThemeDark:
		return true
	case config.ThemeLight:
		return false
	default:
		return v != theme.VariantLight
	}
}

func (t uiTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	p := paletteForDark(t.dark(variant))
	switch name {
	case theme.ColorNameBackground:
		return p.bg
	case theme.ColorNameForeground:
		return p.text
	case theme.ColorNamePrimary:
		return p.primary
	case theme.ColorNameForegroundOnPrimary:
		return p.onPrimary
	case theme.ColorNameButton:
		return p.card
	case theme.ColorNameDisabledButton:
		return p.cardAlt
	case theme.ColorNameInputBackground:
		return p.input
	case theme.ColorNameInputBorder:
		return p.border
	case theme.ColorNameSeparator:
		return p.border
	case theme.ColorNamePlaceHolder:
		return hex(tokenGraphite)
	case theme.ColorNameDisabled:
		return withAlpha(p.muted, 190)
	case theme.ColorNameHover:
		return p.hover
	case theme.ColorNamePressed:
		return withAlpha(p.primary, 22)
	case theme.ColorNameSelection:
		return withAlpha(p.primary, 32)
	case theme.ColorNameHeaderBackground:
		return p.sidebar
	case theme.ColorNameShadow:
		return p.border
	case theme.ColorNameOverlayBackground:
		return p.card
	case theme.ColorNameMenuBackground:
		return p.card
	case theme.ColorNameSuccess:
		return p.accent
	case theme.ColorNameWarning:
		return p.warning
	case theme.ColorNameError:
		return p.danger
	case theme.ColorNameFocus:
		return withAlpha(p.primary, 70)
	case theme.ColorNameHyperlink:
		return p.accent
	case theme.ColorNameInnerWindowBorder, theme.ColorNameInnerWindowBorderInactive:
		return p.border
	case theme.ColorNameScrollBar:
		return hex(tokenAsh)
	case theme.ColorNameScrollBarBackground:
		return color.NRGBA{A: 0}
	case theme.ColorNameForegroundOnError, theme.ColorNameForegroundOnWarning:
		return p.onPrimary
	case theme.ColorNameForegroundOnSuccess:
		return p.onPrimary
	}
	return theme.DefaultTheme().Color(name, variant)
}

func (t uiTheme) Font(style fyne.TextStyle) fyne.Resource {
	// Keep Fyne's symbol font for icons/glyphs such as disclosure arrows and
	// checkmarks; use Geist for actual UI type.
	if style.Symbol {
		return theme.DefaultTheme().Font(style)
	}
	if style.Monospace {
		return assets.FontMono()
	}
	if style.Bold {
		return assets.FontSemiBold()
	}
	return assets.FontRegular()
}

func (t uiTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}

func (t uiTheme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNameText:
		return 15
	case theme.SizeNameCaptionText:
		return 12
	case theme.SizeNameHeadingText:
		return 28
	case theme.SizeNameSubHeadingText:
		return 18
	case theme.SizeNamePadding:
		return 8
	case theme.SizeNameInnerPadding:
		return 8
	case theme.SizeNameInputRadius:
		return 6
	case theme.SizeNameSelectionRadius:
		return 6
	case theme.SizeNameSeparatorThickness:
		return 1
	}
	return theme.DefaultTheme().Size(name)
}

// pal returns the active palette for the current setup/theme state.
func (a *App) pal() palette {
	return paletteForDark(a.darkActive())
}

func (a *App) darkActive() bool {
	switch a.cfg.Theme {
	case config.ThemeDark:
		return true
	case config.ThemeLight:
		return false
	default:
		return a.fyneApp.Settings().ThemeVariant() != theme.VariantLight
	}
}
