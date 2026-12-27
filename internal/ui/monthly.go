package ui

import (
	"fmt"
	"io"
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

func monthStart(t time.Time) time.Time {
	y, m, _ := t.Date()
	return time.Date(y, m, 1, 0, 0, 0, 0, t.Location())
}

type monthlyPage struct {
	*page
	month        time.Time
	query        string
	order        report.SortOrder
	apps         []store.AppUsage
	monthLabel   *canvas.Text
	nextBtn      *widget.Button
	cards        []*statCard
	chart        *monthChart
	chartCaption *canvas.Text
	cap          *capCard
	topIPsBox    *fyne.Container
	search       *widget.Entry
	sortSel      *widget.Select
	exportBtn    *widget.Button
	listBox      *fyne.Container
}

func (a *App) buildMonthlyPage() *page {
	p := a.pal()
	mp := &monthlyPage{month: monthStart(time.Now()), order: report.MostUsed}

	mp.monthLabel = textLabel("This month", 24, true, p.text)
	prevBtn := &widget.Button{Text: "Previous", Icon: theme.NavigateBackIcon(), Importance: widget.LowImportance, OnTapped: func() {
		mp.month = mp.month.AddDate(0, -1, 0)
		a.refreshMonthly(mp, time.Now())
	}}
	thisBtn := &widget.Button{Text: "This month", Importance: widget.LowImportance, OnTapped: func() {
		mp.month = monthStart(time.Now())
		a.refreshMonthly(mp, time.Now())
	}}
	mp.nextBtn = &widget.Button{Text: "Next", Icon: theme.NavigateNextIcon(), Importance: widget.LowImportance, OnTapped: func() {
		mp.month = mp.month.AddDate(0, 1, 0)
		a.refreshMonthly(mp, time.Now())
	}}
	navRow := container.NewBorder(nil, nil,
		container.NewVBox(mp.monthLabel, textLabel("Monthly filter · daily chart and per-app totals", 12, false, p.muted)),
		container.NewCenter(container.NewHBox(prevBtn, thisBtn, mp.nextBtn)),
	)

	mp.cards = []*statCard{
		newStatCard(a, "Combined usage", "0 B", "Applications total", 28, p.text),
		newStatCard(a, "Downloaded", "0 B", "Received", 28, p.blue),
		newStatCard(a, "Uploaded", "0 B", "Sent", 28, p.accent),
		newStatCard(a, "Daily average", "0 B", "per elapsed day", 28, p.purple),
	}
	statsGrid := container.NewGridWithColumns(4, mp.cards[0].obj, mp.cards[1].obj, mp.cards[2].obj, mp.cards[3].obj)

	mp.chartCaption = canvas.NewText("", p.muted)
	mp.chartCaption.TextSize = 12
	mp.chart = newMonthChart(p.blue, p.accent, p.cardAlt, p.grid, p.muted)
	legend := container.NewHBox(legendItem("Download", p.blue), legendItem("Upload", p.accent))
	chartHeader := container.NewBorder(nil, nil,
		container.NewVBox(textLabel("Daily traffic", textTitle, true, p.text), mp.chartCaption),
		legend,
	)
	chartCard := card(a, container.NewVBox(chartHeader, mp.chart))

	mp.cap = newCapCard(a)

	viewIPs := secondaryButton("Remote IPs", theme.ComputerIcon(), func() { a.openRemotes(1) })
	viewIPs.Importance = widget.LowImportance
	mp.topIPsBox = container.NewVBox()
	ipsCard := card(a, container.NewVBox(
		listSectionHeader(a, "Top remote IPs", "Remote destinations ranked by combined bytes for the selected month", viewIPs),
		vspace(4),
		mp.topIPsBox,
	))

	mp.search = searchEntry("Search applications or executable paths…", func(q string) {
		mp.query = q
		a.refreshMonthly(mp, time.Now())
	})
	mp.sortSel = sortSelect(func(order report.SortOrder) {
		mp.order = order
		a.refreshMonthly(mp, time.Now())
	})
	mp.exportBtn = secondaryButton("Export CSV", theme.DownloadIcon(), func() { a.exportMonthlyCSV(mp) })
	sortBox := container.NewGridWrap(fyne.NewSize(190, 36), mp.sortSel)
	exportBox := container.NewGridWrap(fyne.NewSize(132, 36), mp.exportBtn)
	toolbar := container.NewBorder(nil, nil, nil, container.NewCenter(container.NewHBox(sortBox, exportBox)), mp.search)
	mp.listBox = container.NewVBox()
	appsCard := card(a, container.NewVBox(
		sectionTitle(a, "Applications", "All recorded days in the selected month, combined per application"),
		toolbar,
		mp.listBox,
	))

	root := container.NewVBox(navRow, statsGrid, chartCard, mp.cap.obj, ipsCard, appsCard)
	scroll := container.NewVScroll(pad(root, 24, 32, 32, 32))
	pg := &page{
		id:       pageMonthly,
		title:    "Monthly usage",
		subtitle: "Filter usage by calendar month and compare daily and per-app totals",
		icon:     theme.CalendarIcon(),
		obj:      scroll,
	}
	mp.page = pg
	pg.refresh = func(now time.Time) { a.refreshMonthly(mp, now) }
	a.refreshMonthly(mp, time.Now())
	return pg
}

func (a *App) refreshMonthly(mp *monthlyPage, now time.Time) {
	p := a.pal()
	if mp.month.IsZero() {
		mp.month = monthStart(now)
	}
	month := mp.month.Format("2006-01")
	mp.monthLabel.Text = format.MonthLabel(mp.month, now)
	mp.monthLabel.Color = p.text
	mp.monthLabel.Refresh()
	if mp.month.Before(monthStart(now)) {
		mp.nextBtn.Enable()
	} else {
		mp.nextBtn.Disable()
	}

	var apps []store.AppUsage
	var endpoints []store.EndpointUsage
	var daily []store.DailyUsage
	var sum store.Summary
	if a.st != nil {
		apps, _ = a.st.MonthApps(month)
		endpoints, _ = a.st.EndpointsForMonth(month)
		daily, _ = a.st.MonthDaily(month)
		sum, _ = a.st.MonthSummary(month)
	}
	mp.apps = apps
	remotes := report.AggregateRemoteIPs(endpoints)
	topByApp := report.TopEndpointByApp(endpoints)

	daysInMonth := mp.month.AddDate(0, 1, -1).Day()
	elapsedDays := daysInMonth
	capLabel := "selected month"
	if mp.month.Year() == now.Year() && mp.month.Month() == now.Month() {
		elapsedDays = now.Day()
		capLabel = "current month"
	}
	if elapsedDays < 1 {
		elapsedDays = 1
	}
	avg := sum.Total() / int64(elapsedDays)

	mp.cards[0].set(format.Bytes(sum.Total()), fmt.Sprintf("%d %s", len(apps), plural(len(apps), "app", "apps")), p.text)
	mp.cards[1].set(format.Bytes(sum.RxBytes), "Received", p.blue)
	mp.cards[2].set(format.Bytes(sum.TxBytes), "Sent", p.accent)
	mp.cards[3].set(format.Bytes(avg), fmt.Sprintf("over %d %s", elapsedDays, plural(elapsedDays, "day", "days")), p.purple)

	// Daily chart series for every calendar day in the month.
	rxSeries := make([]float64, daysInMonth)
	txSeries := make([]float64, daysInMonth)
	peak := int64(0)
	for _, d := range daily {
		t, err := time.ParseInLocation("2006-01-02", d.Day, now.Location())
		if err != nil || t.Year() != mp.month.Year() || t.Month() != mp.month.Month() {
			continue
		}
		idx := t.Day() - 1
		if idx >= 0 && idx < daysInMonth {
			rxSeries[idx] = float64(d.RxBytes)
			txSeries[idx] = float64(d.TxBytes)
			if d.Total() > peak {
				peak = d.Total()
			}
		}
	}
	labelDays := []int{1, 8, 15, 22, daysInMonth}
	seen := map[int]bool{}
	var labels []chartLabel
	for _, d := range labelDays {
		if d < 1 || d > daysInMonth || seen[d] {
			continue
		}
		seen[d] = true
		labels = append(labels, chartLabel{index: d - 1, text: fmt.Sprintf("%d", d)})
	}
	mp.chart.setData(rxSeries, txSeries, labels, p.blue, p.accent, p.cardAlt, p.grid, p.muted)
	mp.chartCaption.Text = mp.month.Format("January 2006") + " · no traffic recorded yet"
	if peak > 0 {
		mp.chartCaption.Text = fmt.Sprintf("%s · peak day %s", mp.month.Format("January 2006"), format.Bytes(peak))
	}
	mp.chartCaption.Color = p.muted
	mp.chartCaption.Refresh()

	mp.cap.refresh(sum.Total(), a.svc.MonthlyCap(), capLabel, p)

	ipObjs := make([]fyne.CanvasObject, 0, 6)
	for i, r := range remotes {
		if i >= 5 {
			break
		}
		ipObjs = append(ipObjs, a.remoteMiniRow(i+1, r, sum.Total()))
	}
	if len(ipObjs) == 0 {
		body := "No remote endpoints were recorded for this month. Per-IP attribution requires the per-app collector and some attributed traffic."
		if a.svc.CollectorStatus().Limited {
			body = "Per-remote-IP attribution needs the per-app collector. NetPulse is currently using system-wide interface counters."
		}
		ipObjs = append(ipObjs, emptyState(a, "No remote IP data for this month", body))
	}
	mp.topIPsBox.Objects = ipObjs
	mp.topIPsBox.Refresh()

	filtered := report.FilterApps(append([]store.AppUsage(nil), apps...), mp.query)
	report.SortApps(filtered, mp.order)
	objs := make([]fyne.CanvasObject, 0, len(filtered)+2)
	switch {
	case len(apps) == 0:
		objs = append(objs, emptyState(a, "No traffic recorded this month",
			"Choose another month with Previous/Next or This month. Data appears once NetPulse records traffic while running."))
	case len(filtered) == 0:
		objs = append(objs, emptyState(a, "No applications match your search",
			"Try a different name or clear the search field to see all applications for "+mp.month.Format("January 2006")+"."))
	default:
		objs = append(objs, container.NewHBox(
			textLabel(fmt.Sprintf("%d %s", len(filtered), plural(len(filtered), "application", "applications")), 12, true, p.muted),
			textLabel("·", 12, true, p.muted),
			textLabel("sorted "+report.SortOrderLabels[int(mp.order)], 12, false, p.muted),
		))
		for i, app := range filtered {
			var top *report.RemoteIP
			if t, ok := topByApp[app.AppKey]; ok {
				tt := t
				top = &tt
			}
			objs = append(objs, a.appRow(i+1, app, sum.Total(), top))
		}
	}
	mp.listBox.Objects = objs
	mp.listBox.Refresh()
}

func (a *App) exportMonthlyCSV(mp *monthlyPage) {
	month := mp.month.Format("2006-01")
	apps := append([]store.AppUsage(nil), mp.apps...)
	report.SortApps(apps, mp.order)
	a.exportCSV("netpulse-apps-"+month+".csv", func(w io.Writer) error {
		return report.WriteAppsCSV(w, month, apps)
	})
}
