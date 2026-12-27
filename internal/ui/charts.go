package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"

	"github.com/nahom-network/netpulse/internal/service"
)

const rateChartPoints = service.MaxHistoryPoints

// rateChart is a two-series sparkline showing download and upload throughput.
// It uses canvas.Line segments instead of a third-party chart dependency.
type rateChart struct {
	widget.BaseWidget

	rx, tx             []float64
	rxColor, txColor   color.Color
	bgColor, gridColor color.Color
}

func newRateChart(rxCol, txCol, bgCol, gridCol color.Color) *rateChart {
	c := &rateChart{rxColor: rxCol, txColor: txCol, bgColor: bgCol, gridColor: gridCol}
	c.ExtendBaseWidget(c)
	return c
}

func (c *rateChart) setData(rx, tx []float64, rxCol, txCol, bgCol, gridCol color.Color) {
	if len(rx) > rateChartPoints {
		rx = rx[len(rx)-rateChartPoints:]
	}
	if len(tx) > rateChartPoints {
		tx = tx[len(tx)-rateChartPoints:]
	}
	c.rx = append([]float64(nil), rx...)
	c.tx = append([]float64(nil), tx...)
	c.rxColor, c.txColor, c.bgColor, c.gridColor = rxCol, txCol, bgCol, gridCol
	c.Refresh()
}

func (c *rateChart) CreateRenderer() fyne.WidgetRenderer {
	r := &rateChartRenderer{chart: c, bg: canvas.NewRectangle(c.bgColor)}
	r.bg.CornerRadius = radiusCard
	r.bg.StrokeColor = withAlpha(c.gridColor, 170)
	r.bg.StrokeWidth = 1
	for i := 0; i < 4; i++ {
		r.grid = append(r.grid, &canvas.Line{StrokeColor: c.gridColor, StrokeWidth: 1})
	}
	for i := 0; i < rateChartPoints-1; i++ {
		r.rxLines = append(r.rxLines, &canvas.Line{StrokeColor: c.rxColor, StrokeWidth: 2.0})
		r.txLines = append(r.txLines, &canvas.Line{StrokeColor: c.txColor, StrokeWidth: 2.0})
	}
	r.objects = append(r.objects, r.bg)
	for _, l := range r.grid {
		r.objects = append(r.objects, l)
	}
	for i := range r.rxLines {
		r.objects = append(r.objects, r.rxLines[i], r.txLines[i])
	}
	return r
}

type rateChartRenderer struct {
	chart   *rateChart
	bg      *canvas.Rectangle
	grid    []*canvas.Line
	rxLines []*canvas.Line
	txLines []*canvas.Line
	objects []fyne.CanvasObject
}

func (r *rateChartRenderer) Layout(size fyne.Size)        { r.layout(size) }
func (r *rateChartRenderer) MinSize() fyne.Size           { return fyne.NewSize(300, 150) }
func (r *rateChartRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *rateChartRenderer) Destroy()                     {}

func (r *rateChartRenderer) Refresh() {
	r.bg.FillColor = r.chart.bgColor
	r.bg.StrokeColor = withAlpha(r.chart.gridColor, 170)
	for _, l := range r.grid {
		l.StrokeColor = r.chart.gridColor
	}
	for i := range r.rxLines {
		r.rxLines[i].StrokeColor = r.chart.rxColor
		r.txLines[i].StrokeColor = r.chart.txColor
	}
	r.layout(r.chart.Size())
	canvas.Refresh(r.chart)
}

func (r *rateChartRenderer) layout(size fyne.Size) {
	w, h := size.Width, size.Height
	if w <= 1 || h <= 1 {
		return
	}
	r.bg.Resize(size)
	top, bottom := float32(10), float32(10)
	plotH := h - top - bottom
	for i, l := range r.grid {
		y := top + plotH*float32(i+1)/5
		l.Position1 = fyne.NewPos(0, y)
		l.Position2 = fyne.NewPos(w, y)
		l.Refresh()
	}

	maxVal := 1.0
	for _, v := range r.chart.rx {
		if v > maxVal {
			maxVal = v
		}
	}
	for _, v := range r.chart.tx {
		if v > maxVal {
			maxVal = v
		}
	}
	xAt := func(slot int) float32 {
		return w * float32(slot) / float32(rateChartPoints-1)
	}
	yAt := func(v float64) float32 {
		return top + plotH - float32(v/maxVal)*plotH
	}

	apply := func(lines []*canvas.Line, values []float64) {
		seriesOffset := rateChartPoints - len(values)
		for i, l := range lines {
			// Segment i connects point i to i+1 in the absolute 90-slot timeline.
			if i < seriesOffset || i+1 > seriesOffset+len(values)-1 {
				if l.Visible() {
					l.Hide()
				}
				continue
			}
			v1 := values[i-seriesOffset]
			v2 := values[i+1-seriesOffset]
			l.Position1 = fyne.NewPos(xAt(i), yAt(v1))
			l.Position2 = fyne.NewPos(xAt(i+1), yAt(v2))
			if !l.Visible() {
				l.Show()
			}
			l.Refresh()
		}
	}
	apply(r.rxLines, r.chart.rx)
	apply(r.txLines, r.chart.tx)
}

// monthChart displays one download/upload bar pair per day of a month.
type monthChart struct {
	widget.BaseWidget

	rx, tx             []float64
	labels             []chartLabel
	rxColor, txColor   color.Color
	bgColor, gridColor color.Color
	labelColor         color.Color
}

type chartLabel struct {
	index int
	text  string
}

const maxMonthDays = 31

func newMonthChart(rxCol, txCol, bgCol, gridCol, labelCol color.Color) *monthChart {
	c := &monthChart{rxColor: rxCol, txColor: txCol, bgColor: bgCol, gridColor: gridCol, labelColor: labelCol}
	c.ExtendBaseWidget(c)
	return c
}

func (c *monthChart) setData(rx, tx []float64, labels []chartLabel, rxCol, txCol, bgCol, gridCol, labelCol color.Color) {
	c.rx = append([]float64(nil), rx...)
	c.tx = append([]float64(nil), tx...)
	c.labels = append([]chartLabel(nil), labels...)
	c.rxColor, c.txColor, c.bgColor, c.gridColor, c.labelColor = rxCol, txCol, bgCol, gridCol, labelCol
	c.Refresh()
}

func (c *monthChart) CreateRenderer() fyne.WidgetRenderer {
	r := &monthChartRenderer{chart: c, bg: canvas.NewRectangle(c.bgColor)}
	r.bg.CornerRadius = radiusCard
	r.bg.StrokeColor = withAlpha(c.gridColor, 170)
	r.bg.StrokeWidth = 1
	for i := 0; i < 4; i++ {
		r.grid = append(r.grid, &canvas.Line{StrokeColor: c.gridColor, StrokeWidth: 1})
	}
	r.objects = append(r.objects, r.bg)
	for _, l := range r.grid {
		r.objects = append(r.objects, l)
	}
	for i := 0; i < maxMonthDays; i++ {
		rxBar := canvas.NewRectangle(c.rxColor)
		txBar := canvas.NewRectangle(c.txColor)
		rxBar.CornerRadius = radiusSm
		txBar.CornerRadius = radiusSm
		r.rxBars = append(r.rxBars, rxBar)
		r.txBars = append(r.txBars, txBar)
		r.objects = append(r.objects, rxBar, txBar)
	}
	for i := 0; i < 5; i++ {
		t := canvas.NewText("", c.labelColor)
		t.TextSize = 11
		t.Alignment = fyne.TextAlignCenter
		r.labels = append(r.labels, t)
		r.objects = append(r.objects, t)
	}
	return r
}

type monthChartRenderer struct {
	chart   *monthChart
	bg      *canvas.Rectangle
	grid    []*canvas.Line
	rxBars  []*canvas.Rectangle
	txBars  []*canvas.Rectangle
	labels  []*canvas.Text
	objects []fyne.CanvasObject
}

func (r *monthChartRenderer) Layout(size fyne.Size)        { r.layout(size) }
func (r *monthChartRenderer) MinSize() fyne.Size           { return fyne.NewSize(320, 190) }
func (r *monthChartRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *monthChartRenderer) Destroy()                     {}

func (r *monthChartRenderer) Refresh() {
	r.bg.FillColor = r.chart.bgColor
	r.bg.StrokeColor = withAlpha(r.chart.gridColor, 170)
	for _, l := range r.grid {
		l.StrokeColor = r.chart.gridColor
	}
	for i := range r.rxBars {
		r.rxBars[i].FillColor = r.chart.rxColor
		r.txBars[i].FillColor = r.chart.txColor
		r.rxBars[i].Refresh()
		r.txBars[i].Refresh()
	}
	for i, lbl := range r.labels {
		lbl.Color = r.chart.labelColor
		lbl.Text = ""
		if i < len(r.chart.labels) {
			lbl.Text = r.chart.labels[i].text
		}
		lbl.Refresh()
	}
	r.layout(r.chart.Size())
	canvas.Refresh(r.chart)
}

func (r *monthChartRenderer) layout(size fyne.Size) {
	w, h := size.Width, size.Height
	if w <= 1 || h <= 1 {
		return
	}
	r.bg.Resize(size)
	const left, right, top, labelH = float32(4), float32(4), float32(10), float32(24)
	plotW := w - left - right
	plotH := h - top - labelH
	for i, l := range r.grid {
		y := top + plotH*float32(i+1)/5
		l.Position1 = fyne.NewPos(left, y)
		l.Position2 = fyne.NewPos(w-right, y)
		l.Refresh()
	}

	n := len(r.chart.rx)
	if len(r.chart.tx) > n {
		n = len(r.chart.tx)
	}
	maxVal := 0.0
	for _, v := range r.chart.rx {
		if v > maxVal {
			maxVal = v
		}
	}
	for _, v := range r.chart.tx {
		if v > maxVal {
			maxVal = v
		}
	}
	hasData := n > 0 && maxVal > 0
	if n == 0 {
		n = 0
	}
	// Use a fixed 31-slot timeline so a month keeps its calendar shape even on
	// the first day; bars only appear for days present in the data slice.
	cellW := plotW / float32(maxMonthDays)
	for i := 0; i < maxMonthDays; i++ {
		rxBar, txBar := r.rxBars[i], r.txBars[i]
		if !hasData || i >= len(r.chart.rx) {
			rxBar.Hide()
			txBar.Hide()
			continue
		}
		rxV, txV := 0.0, 0.0
		if i < len(r.chart.rx) {
			rxV = r.chart.rx[i]
		}
		if i < len(r.chart.tx) {
			txV = r.chart.tx[i]
		}
		if rxV <= 0 && txV <= 0 {
			rxBar.Hide()
			txBar.Hide()
			continue
		}
		barW := cellW * 0.27
		if barW > 12 {
			barW = 12
		}
		if barW < 2 {
			barW = 2
		}
		const gap = float32(1.5)
		center := left + cellW*(float32(i)+0.5)
		baseY := top + plotH
		rxH := float32(rxV/maxVal) * plotH
		txH := float32(txV/maxVal) * plotH
		if rxV > 0 && rxH < 2 {
			rxH = 2
		}
		if txV > 0 && txH < 2 {
			txH = 2
		}
		if rxV > 0 {
			rxBar.Move(fyne.NewPos(center-barW-gap/2, baseY-rxH))
			rxBar.Resize(fyne.NewSize(barW, rxH))
			rxBar.Show()
			rxBar.Refresh()
		} else {
			rxBar.Hide()
		}
		if txV > 0 {
			txBar.Move(fyne.NewPos(center+gap/2, baseY-txH))
			txBar.Resize(fyne.NewSize(barW, txH))
			txBar.Show()
			txBar.Refresh()
		} else {
			txBar.Hide()
		}
	}
	for i, lbl := range r.labels {
		if i >= len(r.chart.labels) {
			lbl.Hide()
			continue
		}
		idx := r.chart.labels[i].index
		x := left + cellW*(float32(idx)+0.5)
		y := top + plotH + 5
		lbl.Move(fyne.NewPos(x-lbl.MinSize().Width/2, y))
		lbl.Resize(lbl.MinSize())
		lbl.Show()
		lbl.Refresh()
	}
}

// spectrumStrip is the signature five-stop spectrum gradient used as a thin
// editorial accent at the top of the main content area.
type spectrumStrip struct {
	widget.BaseWidget
}

func newSpectrumStrip() *spectrumStrip {
	s := &spectrumStrip{}
	s.ExtendBaseWidget(s)
	return s
}

func (s *spectrumStrip) CreateRenderer() fyne.WidgetRenderer {
	r := &spectrumStripRenderer{}
	for i := 0; i+1 < len(spectrumStops); i++ {
		g := canvas.NewLinearGradient(spectrumStops[i], spectrumStops[i+1], 270)
		r.segments = append(r.segments, g)
		r.objects = append(r.objects, g)
	}
	return r
}

type spectrumStripRenderer struct {
	segments []*canvas.LinearGradient
	objects  []fyne.CanvasObject
}

func (r *spectrumStripRenderer) Layout(size fyne.Size)        { r.layout(size) }
func (r *spectrumStripRenderer) MinSize() fyne.Size           { return fyne.NewSize(20, 3) }
func (r *spectrumStripRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *spectrumStripRenderer) Destroy()                     {}
func (r *spectrumStripRenderer) Refresh()                     { r.layout(r.segments[0].Size()) }

func (r *spectrumStripRenderer) layout(size fyne.Size) {
	if len(r.segments) == 0 || size.Width <= 0 {
		return
	}
	w := size.Width / float32(len(r.segments))
	for i, g := range r.segments {
		g.Move(fyne.NewPos(float32(i)*w, 0))
		g.Resize(fyne.NewSize(w+0.5, size.Height))
	}
}
