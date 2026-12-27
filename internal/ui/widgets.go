package ui

import (
	"fmt"
	"image/color"
	"math"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/nahom-network/netpulse/internal/format"
)

// Design token constants used by canvas-level widgets. Fyne's theme handles
// most controls; canvas objects need explicit values.
const (
	radiusCard  float32 = 6
	radiusSm    float32 = 2
	radiusPill  float32 = 999
	padCard     float32 = 16
	textEyebrow float32 = 11
	textCaption float32 = 12
	textBody    float32 = 14
	textTitle   float32 = 18
	textHeading float32 = 30
)

func pad(obj fyne.CanvasObject, top, bottom, left, right float32) *fyne.Container {
	return container.New(layout.NewCustomPaddedLayout(top, bottom, left, right), obj)
}

func vspace(h float32) fyne.CanvasObject {
	r := canvas.NewRectangle(color.NRGBA{})
	r.SetMinSize(fyne.NewSize(1, h))
	return r
}

func textLabel(text string, size float32, bold bool, col color.Color) *canvas.Text {
	t := canvas.NewText(text, col)
	t.TextSize = size
	if bold {
		t.TextStyle = fyne.TextStyle{Bold: true}
	}
	return t
}

func monoLabel(text string, size float32, col color.Color) *canvas.Text {
	t := canvas.NewText(text, col)
	t.TextSize = size
	t.TextStyle = fyne.TextStyle{Bold: true, Monospace: true}
	return t
}

func eyebrowLabel(text string, col color.Color) *canvas.Text {
	return textLabel(strings.ToUpper(text), textEyebrow, true, col)
}

func headingLabel(text string, col color.Color) *canvas.Text {
	return textLabel(text, 22, true, col)
}

func captionLabel(text string) *widget.Label {
	return &widget.Label{
		Text:       text,
		SizeName:   theme.SizeNameCaptionText,
		Importance: widget.LowImportance,
		Wrapping:   fyne.TextWrapWord,
	}
}

func truncatingLabel(text string) *widget.Label {
	return &widget.Label{
		Text:       text,
		SizeName:   theme.SizeNameCaptionText,
		Importance: widget.LowImportance,
		Truncation: fyne.TextTruncateEllipsis,
	}
}

// card wraps content in a hairline-bordered 6px panel.
func card(a *App, content fyne.CanvasObject) *fyne.Container {
	p := a.pal()
	bg := canvas.NewRectangle(p.card)
	bg.CornerRadius = radiusCard
	bg.StrokeColor = p.border
	bg.StrokeWidth = 1
	return container.NewStack(bg, pad(content, padCard, padCard, padCard, padCard))
}

func rowCard(a *App, content fyne.CanvasObject) *fyne.Container {
	p := a.pal()
	bg := canvas.NewRectangle(p.cardAlt)
	bg.CornerRadius = radiusCard
	bg.StrokeColor = p.border
	bg.StrokeWidth = 1
	return container.NewStack(bg, pad(content, 12, 12, 14, 16))
}

// pill is a small rounded status badge (radius-pills: 9999px).
type pill struct {
	obj fyne.CanvasObject
	bg  *canvas.Rectangle
	txt *canvas.Text
}

func newPill(text string, fg, bg color.Color) *pill {
	rect := canvas.NewRectangle(bg)
	rect.CornerRadius = radiusPill
	t := textLabel(text, textEyebrow, true, fg)
	obj := container.NewStack(rect, pad(t, 4, 4, 10, 10))
	return &pill{obj: obj, bg: rect, txt: t}
}

func (p *pill) set(text string, fg, bg color.Color) {
	p.txt.Text = text
	p.txt.Color = fg
	p.txt.Refresh()
	p.bg.FillColor = bg
	p.bg.Refresh()
}

// statCard is a dashboard metric card with an eyebrow title, large value and caption.
type statCard struct {
	obj   fyne.CanvasObject
	value *canvas.Text
	sub   *canvas.Text
}

func newStatCard(a *App, title, value, sub string, valueSize float32, valueColor color.Color) *statCard {
	p := a.pal()
	titleText := eyebrowLabel(title, p.muted)
	valueText := textLabel(value, valueSize, true, valueColor)
	subText := textLabel(sub, textCaption, false, p.muted)
	inner := container.NewVBox(titleText, valueText, subText)
	obj := card(a, inner)
	return &statCard{obj: obj, value: valueText, sub: subText}
}

func (s *statCard) set(value, sub string, valueColor color.Color) {
	if s.value.Text != value {
		s.value.Text = value
	}
	s.value.Color = valueColor
	s.value.Refresh()
	if s.sub.Text != sub {
		s.sub.Text = sub
		s.sub.Refresh()
	}
}

// useMono switches the value to Geist Mono, used for IP addresses.
func (s *statCard) useMono() {
	s.value.TextStyle = fyne.TextStyle{Bold: true, Monospace: true}
	s.value.Refresh()
}

// thinBar is a compact 6px usage bar with a 2px radius.
type thinBar struct {
	widget.BaseWidget
	value   float64
	bgCol   color.Color
	fillCol color.Color
}

func newThinBar(value float64, bgCol, fillCol color.Color) *thinBar {
	b := &thinBar{value: clamp01(value), bgCol: bgCol, fillCol: fillCol}
	b.ExtendBaseWidget(b)
	return b
}

func (b *thinBar) SetValueColor(v float64, col color.Color) {
	b.value = clamp01(v)
	b.fillCol = col
	b.Refresh()
}

func (b *thinBar) CreateRenderer() fyne.WidgetRenderer {
	bg := canvas.NewRectangle(b.bgCol)
	bg.CornerRadius = radiusSm
	fill := canvas.NewRectangle(b.fillCol)
	fill.CornerRadius = radiusSm
	return &thinBarRenderer{bar: b, bg: bg, fill: fill, objects: []fyne.CanvasObject{bg, fill}}
}

type thinBarRenderer struct {
	bar     *thinBar
	bg      *canvas.Rectangle
	fill    *canvas.Rectangle
	objects []fyne.CanvasObject
}

func (r *thinBarRenderer) Layout(size fyne.Size)        { r.layout(size) }
func (r *thinBarRenderer) MinSize() fyne.Size           { return fyne.NewSize(60, 6) }
func (r *thinBarRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *thinBarRenderer) Destroy()                     {}

func (r *thinBarRenderer) Refresh() {
	r.bg.FillColor = r.bar.bgCol
	r.fill.FillColor = r.bar.fillCol
	r.bg.Refresh()
	r.fill.Refresh()
	r.layout(r.bar.Size())
	canvas.Refresh(r.bar)
}

func (r *thinBarRenderer) layout(size fyne.Size) {
	if size.Width <= 0 || size.Height <= 0 {
		return
	}
	r.bg.Resize(size)
	w := size.Width * float32(r.bar.value)
	if w < 0.5 {
		r.fill.Hide()
		return
	}
	r.fill.Move(fyne.NewPos(0, 0))
	r.fill.Resize(fyne.NewSize(w, size.Height))
	r.fill.Show()
}

func makeBar(value float64, bgCol, fillCol color.Color) *thinBar {
	return newThinBar(value, bgCol, fillCol)
}

func clamp01(v float64) float64 {
	if math.IsNaN(v) || v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// legendItem renders a series key: a small filled square token plus a Geist caption.
func legendItem(text string, col color.Color) fyne.CanvasObject {
	return textLabel("■ "+text, textCaption, true, col)
}

type capCard struct {
	obj   fyne.CanvasObject
	title *canvas.Text
	state *canvas.Text
	bar   *thinBar
	note  *canvas.Text
}

func newCapCard(a *App) *capCard {
	p := a.pal()
	title := eyebrowLabel("MONTHLY DATA CAP", p.muted)
	state := canvas.NewText("", p.muted)
	state.TextSize = 16
	state.TextStyle = fyne.TextStyle{Bold: true}
	bar := makeBar(0, p.border, p.accent)
	note := canvas.NewText("", p.muted)
	note.TextSize = textCaption
	content := container.NewVBox(title, state, bar, note)
	return &capCard{obj: card(a, content), title: title, state: state, bar: bar, note: note}
}

// refresh updates the cap meter. periodLabel lets the monthly page show that
// the meter refers to the selected month.
func (c *capCard) refresh(total, capBytes int64, periodLabel string, p palette) {
	c.title.Color = p.muted
	c.note.Color = p.muted
	if capBytes <= 0 {
		c.state.Text = "No cap configured"
		c.state.Color = p.muted
		c.bar.SetValueColor(0, p.accent)
		c.note.Text = "Set a monthly data cap in Settings to receive 80% and 100% desktop alerts."
	} else {
		pct := float64(total) * 100 / float64(capBytes)
		c.bar.SetValueColor(pct/100, p.accent)
		switch {
		case total >= capBytes:
			c.state.Text = fmt.Sprintf("%s of %s used · cap exceeded by %s", format.Bytes(total), format.Bytes(capBytes), format.Bytes(total-capBytes))
			c.state.Color = p.danger
			c.bar.SetValueColor(1, p.danger)
			c.note.Text = fmt.Sprintf("%s cap · 100%% alert threshold reached.", periodLabel)
		case pct >= 80:
			c.state.Text = fmt.Sprintf("%s of %s used (%.0f%%)", format.Bytes(total), format.Bytes(capBytes), pct)
			c.state.Color = p.warning
			c.bar.SetValueColor(pct/100, p.warning)
			c.note.Text = fmt.Sprintf("%s remaining · 80%% alert threshold reached.", format.Bytes(capBytes-total))
		default:
			c.state.Text = fmt.Sprintf("%s of %s used (%.0f%%)", format.Bytes(total), format.Bytes(capBytes), pct)
			c.state.Color = p.text
			c.note.Text = fmt.Sprintf("%s remaining in the %s cap.", format.Bytes(capBytes-total), periodLabel)
		}
	}
	c.title.Refresh()
	c.state.Refresh()
	c.note.Refresh()
}
