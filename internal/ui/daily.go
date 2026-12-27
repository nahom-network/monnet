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

func dayStart(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
}

type dailyPage struct {
	*page
	day       time.Time
	query     string
	order     report.SortOrder
	apps      []store.AppUsage
	dateLabel *canvas.Text
	nextBtn   *widget.Button
	cards     []*statCard
	search    *widget.Entry
	sortSel   *widget.Select
	exportBtn *widget.Button
	listBox   *fyne.Container
}

func (a *App) buildDailyPage() *page {
	p := a.pal()
	dp := &dailyPage{day: dayStart(time.Now()), order: report.MostUsed}

	dp.dateLabel = textLabel("Today", 24, true, p.text)
	prevBtn := &widget.Button{Text: "Previous", Icon: theme.NavigateBackIcon(), Importance: widget.LowImportance, OnTapped: func() {
		dp.day = dp.day.AddDate(0, 0, -1)
		a.refreshDaily(dp, time.Now())
	}}
	todayBtn := &widget.Button{Text: "Today", Importance: widget.LowImportance, OnTapped: func() {
		dp.day = dayStart(time.Now())
		a.refreshDaily(dp, time.Now())
	}}
	dp.nextBtn = &widget.Button{Text: "Next", Icon: theme.NavigateNextIcon(), Importance: widget.LowImportance, OnTapped: func() {
		dp.day = dp.day.AddDate(0, 0, 1)
		a.refreshDaily(dp, time.Now())
	}}
	navRow := container.NewBorder(nil, nil,
		container.NewVBox(dp.dateLabel, textLabel("Apps ranked most-used to least-used", 12, false, p.muted)),
		container.NewCenter(container.NewHBox(prevBtn, todayBtn, dp.nextBtn)),
	)

	dp.cards = []*statCard{
		newStatCard(a, "Downloaded", "0 B", "Received", 28, p.blue),
		newStatCard(a, "Uploaded", "0 B", "Sent", 28, p.accent),
		newStatCard(a, "Combined total", "0 B", "0 apps", 28, p.text),
		newStatCard(a, "Top remote IP", "—", "No endpoint attribution", 16, p.purple),
	}
	dp.cards[3].useMono()
	statsGrid := container.NewGridWithColumns(4, dp.cards[0].obj, dp.cards[1].obj, dp.cards[2].obj, dp.cards[3].obj)

	dp.search = searchEntry("Search applications or executable paths…", func(q string) {
		dp.query = q
		a.refreshDaily(dp, time.Now())
	})
	dp.sortSel = sortSelect(func(order report.SortOrder) {
		dp.order = order
		a.refreshDaily(dp, time.Now())
	})
	dp.exportBtn = secondaryButton("Export CSV", theme.DownloadIcon(), func() {
		a.exportDailyCSV(dp)
	})
	sortBox := container.NewGridWrap(fyne.NewSize(190, 36), dp.sortSel)
	exportBox := container.NewGridWrap(fyne.NewSize(132, 36), dp.exportBtn)
	toolbar := container.NewBorder(nil, nil, nil, container.NewCenter(container.NewHBox(sortBox, exportBox)), dp.search)

	dp.listBox = container.NewVBox()
	listCard := card(a, dp.listBox)

	root := container.NewVBox(navRow, statsGrid, toolbar, listCard)
	scroll := container.NewVScroll(pad(root, 24, 32, 32, 32))
	pg := &page{
		id:       pageDaily,
		title:    "Daily report",
		subtitle: "Which applications used the most data on a selected day",
		icon:     theme.HistoryIcon(),
		obj:      scroll,
	}
	dp.page = pg
	pg.refresh = func(now time.Time) { a.refreshDaily(dp, now) }
	a.refreshDaily(dp, time.Now())
	return pg
}

func (a *App) refreshDaily(dp *dailyPage, now time.Time) {
	p := a.pal()
	if dp.day.IsZero() {
		dp.day = dayStart(now)
	}
	day := dp.day.Format("2006-01-02")
	dp.dateLabel.Text = format.DayLabel(dp.day, now)
	dp.dateLabel.Color = p.text
	dp.dateLabel.Refresh()
	if dp.day.Before(dayStart(now)) {
		dp.nextBtn.Enable()
	} else {
		dp.nextBtn.Disable()
	}

	var apps []store.AppUsage
	var endpoints []store.EndpointUsage
	var sum store.Summary
	if a.st != nil {
		apps, _ = a.st.DailyApps(day)
		endpoints, _ = a.st.EndpointsForDay(day)
		sum, _ = a.st.DaySummary(day)
	}
	dp.apps = apps
	remotes := report.AggregateRemoteIPs(endpoints)
	topByApp := report.TopEndpointByApp(endpoints)

	dp.cards[0].set(format.Bytes(sum.RxBytes), "Received", p.blue)
	dp.cards[1].set(format.Bytes(sum.TxBytes), "Sent", p.accent)
	dp.cards[2].set(format.Bytes(sum.Total()), fmt.Sprintf("%d %s", len(apps), plural(len(apps), "app", "apps")), p.text)
	if len(remotes) > 0 {
		top := remotes[0]
		dp.cards[3].set(top.IP, fmt.Sprintf("Top app: %s · %s", top.TopApp, format.Bytes(top.Total())), p.purple)
	} else {
		dp.cards[3].set("—", "No endpoint attribution", p.muted)
	}

	filtered := report.FilterApps(append([]store.AppUsage(nil), apps...), dp.query)
	report.SortApps(filtered, dp.order)

	objs := make([]fyne.CanvasObject, 0, len(filtered)+2)
	switch {
	case len(apps) == 0:
		objs = append(objs, emptyState(a, "No traffic recorded on this day",
			"Pick another day with Previous/Next or Today. NetPulse only records traffic while it is running on this computer."))
	case len(filtered) == 0:
		objs = append(objs, emptyState(a, "No applications match your search",
			"Try a different name or clear the search field to see all applications for "+day+"."))
	default:
		objs = append(objs, container.NewHBox(
			textLabel(fmt.Sprintf("%d %s", len(filtered), plural(len(filtered), "application", "applications")), 12, true, p.muted),
			textLabel("·", 12, true, p.muted),
			textLabel("sorted "+report.SortOrderLabels[int(dp.order)], 12, false, p.muted),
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
	dp.listBox.Objects = objs
	dp.listBox.Refresh()
}

func (a *App) exportDailyCSV(dp *dailyPage) {
	day := dp.day.Format("2006-01-02")
	apps := append([]store.AppUsage(nil), dp.apps...)
	report.SortApps(apps, dp.order)
	a.exportCSV("netpulse-apps-"+day+".csv", func(w io.Writer) error {
		return report.WriteAppsCSV(w, day, apps)
	})
}
