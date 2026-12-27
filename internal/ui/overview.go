package ui

import (
	"fmt"
	"image/color"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/nahom-network/netpulse/internal/format"
	"github.com/nahom-network/netpulse/internal/report"
	"github.com/nahom-network/netpulse/internal/store"
)

type infoBanner struct {
	obj   *fyne.Container
	bg    *canvas.Rectangle
	title *canvas.Text
	body  *widget.Label
}

func newInfoBanner(a *App) *infoBanner {
	p := a.pal()
	bg := canvas.NewRectangle(withAlpha(p.accent, 10))
	bg.CornerRadius = radiusCard
	bg.StrokeColor = withAlpha(p.accent, 110)
	bg.StrokeWidth = 1
	title := textLabel("", 13, true, p.text)
	body := &widget.Label{Text: "", Wrapping: fyne.TextWrapWord, SizeName: theme.SizeNameCaptionText, Importance: widget.LowImportance}
	inner := container.NewVBox(title, body)
	return &infoBanner{obj: container.NewStack(bg, pad(inner, 12, 12, 16, 16)), bg: bg, title: title, body: body}
}

func (b *infoBanner) set(title, body string, accent color.Color, textCol color.Color) {
	b.title.Text = title
	b.title.Color = textCol
	b.title.Refresh()
	b.body.Text = body
	b.body.Refresh()
	b.bg.FillColor = withAlpha(accent, 10)
	b.bg.StrokeColor = withAlpha(accent, 110)
	b.bg.Refresh()
	b.obj.Refresh()
}

type overviewPage struct {
	*page
	cards        []*statCard
	chart        *rateChart
	chartCaption *canvas.Text
	banner       *infoBanner
	cap          *capCard
	topAppsBox   *fyne.Container
	topIPsBox    *fyne.Container
}

func (a *App) buildOverviewPage() *page {
	p := a.pal()
	op := &overviewPage{}

	op.banner = newInfoBanner(a)
	op.cards = []*statCard{
		newStatCard(a, "Downloaded today", "0 B", "Received bytes", 28, p.blue),
		newStatCard(a, "Uploaded today", "0 B", "Sent bytes", 28, p.accent),
		newStatCard(a, "Combined usage today", "0 B", "0 apps today", 28, p.text),
		newStatCard(a, "Live throughput", "↓ 0 B/s", "↑ 0 B/s", 22, p.accent),
	}
	statsGrid := container.NewGridWithColumns(4, op.cards[0].obj, op.cards[1].obj, op.cards[2].obj, op.cards[3].obj)

	op.chartCaption = canvas.NewText("Waiting for traffic — the chart fills as data arrives", p.muted)
	op.chartCaption.TextSize = textCaption
	op.chart = newRateChart(p.blue, p.accent, p.cardAlt, p.grid)
	legend := container.NewHBox(legendItem("Download", p.blue), legendItem("Upload", p.accent))
	chartHeader := container.NewBorder(nil, nil,
		container.NewVBox(textLabel("Live throughput", textTitle, true, p.text), op.chartCaption),
		legend,
	)
	axis := container.NewBorder(nil, nil,
		textLabel("90 seconds ago", 11, false, p.muted),
		textLabel("now", 11, false, p.muted),
	)
	chartCard := card(a, container.NewVBox(chartHeader, op.chart, axis))

	op.cap = newCapCard(a)

	viewDaily := secondaryButton("Daily report", theme.HistoryIcon(), func() { a.showPage(pageDaily) })
	viewDaily.Importance = widget.LowImportance
	op.topAppsBox = container.NewVBox()
	appsCard := card(a, container.NewVBox(
		listSectionHeader(a, "Top applications today", "Most data used first", viewDaily),
		vspace(4),
		op.topAppsBox,
	))

	viewRemotes := secondaryButton("Remote IPs", theme.ComputerIcon(), func() { a.openRemotes(0) })
	viewRemotes.Importance = widget.LowImportance
	op.topIPsBox = container.NewVBox()
	ipsCard := card(a, container.NewVBox(
		listSectionHeader(a, "Top remote IPs today", "Where today's traffic went", viewRemotes),
		vspace(4),
		op.topIPsBox,
	))
	twoCol := container.NewGridWithColumns(2, appsCard, ipsCard)

	root := container.NewVBox(op.banner.obj, statsGrid, chartCard, op.cap.obj, twoCol)
	scroll := container.NewVScroll(pad(root, 24, 32, 32, 32))
	pg := &page{
		id:       pageOverview,
		title:    "Overview",
		subtitle: "Live network activity and today's usage at a glance",
		icon:     theme.HomeIcon(),
		obj:      scroll,
	}
	op.page = pg
	pg.refresh = func(now time.Time) { a.refreshOverview(op, now) }
	a.refreshOverview(op, time.Now())
	return pg
}

func (a *App) refreshOverview(op *overviewPage, now time.Time) {
	p := a.pal()
	day := now.Format("2006-01-02")
	month := now.Format("2006-01")
	status := a.svc.CollectorStatus()

	if status.Limited || status.Error != "" {
		op.banner.set("Limited collector mode — per-app attribution may be incomplete", status.Detail, p.warning, p.text)
	} else {
		op.banner.set("Private by design — everything stays on this PC",
			"NetPulse stores byte counts and remote endpoints locally. It never captures page contents, URLs or telemetry.", p.accent, p.text)
	}

	var apps []store.AppUsage
	var rows []store.EndpointUsage
	var sum store.Summary
	if a.st != nil {
		apps, _ = a.st.DailyApps(day)
		rows, _ = a.st.EndpointsForDay(day)
		sum, _ = a.st.DaySummary(day)
	}
	remotes := report.AggregateRemoteIPs(rows)
	topByApp := report.TopEndpointByApp(rows)
	snap := a.svc.Snapshot()

	op.cards[0].set(format.Bytes(sum.RxBytes), "Received today", p.blue)
	op.cards[1].set(format.Bytes(sum.TxBytes), "Sent today", p.accent)
	op.cards[2].set(format.Bytes(sum.Total()), fmt.Sprintf("%d %s today", len(apps), plural(len(apps), "app", "apps")), p.text)
	op.cards[3].set("↓ "+format.Rate(snap.RxPerSec), "↑ "+format.Rate(snap.TxPerSec), p.accent)

	// Live chart.
	seriesRx := make([]float64, len(snap.History))
	seriesTx := make([]float64, len(snap.History))
	peak := 0.0
	for i, pt := range snap.History {
		seriesRx[i] = pt.RxPS
		seriesTx[i] = pt.TxPS
		if pt.RxPS > peak {
			peak = pt.RxPS
		}
		if pt.TxPS > peak {
			peak = pt.TxPS
		}
	}
	op.chart.setData(seriesRx, seriesTx, p.blue, p.accent, p.cardAlt, p.grid)
	if peak > 0 {
		op.chartCaption.Text = fmt.Sprintf("Last 90 seconds · peak %s", format.Rate(peak))
	} else if a.svc.Paused() {
		op.chartCaption.Text = "Monitoring is paused — resume to add new samples"
	} else {
		op.chartCaption.Text = "Waiting for traffic — the chart fills as data arrives"
	}
	op.chartCaption.Color = p.muted
	op.chartCaption.Refresh()

	// Top apps today.
	appObjs := make([]fyne.CanvasObject, 0, 6)
	for i, app := range apps {
		if i >= 5 {
			break
		}
		var top *report.RemoteIP
		if t, ok := topByApp[app.AppKey]; ok {
			tt := t
			top = &tt
		}
		appObjs = append(appObjs, a.appMiniRow(i+1, app, sum.Total(), top))
	}
	if len(appObjs) == 0 {
		op.topAppsBox.Objects = []fyne.CanvasObject{emptyState(a, "No traffic recorded yet today", "Browse, stream or download something and NetPulse will rank the applications that used the most data.")}
	} else {
		op.topAppsBox.Objects = appObjs
	}
	op.topAppsBox.Refresh()

	// Top remote IPs today.
	ipObjs := make([]fyne.CanvasObject, 0, 6)
	for i, r := range remotes {
		if i >= 5 {
			break
		}
		ipObjs = append(ipObjs, a.remoteMiniRow(i+1, r, sum.Total()))
	}
	if len(ipObjs) == 0 {
		body := "Browse or stream something and the remote endpoints that carried your traffic will appear here."
		if status.Limited || status.Error != "" {
			body = "Per-remote-IP attribution needs the per-app collector. NetPulse is currently using system-wide interface counters, so it can show app totals only as System (unattributed)."
		} else if strings.Contains(status.Mode, "remote IPs not attributed") {
			body = "The macOS nettop collector reports per-app totals but does not expose stable remote peers. Use Windows ETW or Linux eBPF for per-IP attribution."
		}
		ipObjs = append(ipObjs, emptyState(a, "No remote IPs attributed yet today", body))
	}
	op.topIPsBox.Objects = ipObjs
	op.topIPsBox.Refresh()

	// Monthly cap meter (current month).
	var monthTotal int64
	if a.st != nil {
		if ms, err := a.st.MonthSummary(month); err == nil {
			monthTotal = ms.Total()
		}
	}
	op.cap.refresh(monthTotal, a.svc.MonthlyCap(), "current month", p)
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}
