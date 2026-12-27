package ui

import (
	"fmt"
	"io"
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

type remotesPage struct {
	*page
	period      int // 0 = today, 1 = this month
	query       string
	mostFirst   bool
	remotes     []report.RemoteIP
	periodID    string
	todayBtn    *widget.Button
	monthBtn    *widget.Button
	periodLabel *canvas.Text
	cards       []*statCard
	search      *widget.Entry
	sortSel     *widget.Select
	listBox     *fyne.Container
}

func (a *App) buildRemotesPage() *page {
	p := a.pal()
	rp := &remotesPage{period: 0, mostFirst: true}

	rp.todayBtn = &widget.Button{Text: "Today", Importance: widget.HighImportance, OnTapped: func() {
		rp.period = 0
		a.refreshRemotes(rp, time.Now())
	}}
	rp.monthBtn = &widget.Button{Text: "This month", Importance: widget.LowImportance, OnTapped: func() {
		rp.period = 1
		a.refreshRemotes(rp, time.Now())
	}}
	rp.periodLabel = canvas.NewText("", p.muted)
	rp.periodLabel.TextSize = 12
	toggle := container.NewHBox(rp.todayBtn, rp.monthBtn, pad(rp.periodLabel, 0, 0, 8, 0))

	rp.cards = []*statCard{
		newStatCard(a, "Top remote IP", "—", "No endpoint attribution", 17, p.purple),
		newStatCard(a, "Remote IPs contacted", "0", "unique remote addresses", 28, p.text),
		newStatCard(a, "Attributed traffic", "0 B", "0% of period total", 28, p.accent),
	}
	rp.cards[0].useMono()
	statsGrid := container.NewGridWithColumns(3, rp.cards[0].obj, rp.cards[1].obj, rp.cards[2].obj)

	search := searchEntry("Search by IP, application, port or protocol…", func(q string) {
		rp.query = q
		a.refreshRemotes(rp, time.Now())
	})
	rp.search = search
	rp.sortSel = widget.NewSelect([]string{"Most data first", "Least data first"}, nil)
	rp.sortSel.Selected = "Most data first"
	rp.sortSel.OnChanged = func(s string) {
		rp.mostFirst = s == "Most data first"
		a.refreshRemotes(rp, time.Now())
	}
	exportBtn := secondaryButton("Export CSV", theme.DownloadIcon(), func() { a.exportRemotesCSV(rp) })
	leaderboardHeader := container.NewVBox(
		textLabel("Remote IP leaderboard", textTitle, true, p.text),
		captionLabel("Which remote IP addresses carried the most traffic, ranked most-to-least or least-to-most"),
	)
	sortBox := container.NewGridWrap(fyne.NewSize(190, 36), rp.sortSel)
	exportBox := container.NewGridWrap(fyne.NewSize(132, 36), exportBtn)
	controls := container.NewBorder(nil, nil, nil, container.NewCenter(container.NewHBox(sortBox, exportBox)), rp.search)

	rp.listBox = container.NewVBox()
	listCard := card(a, rp.listBox)
	root := container.NewVBox(toggle, statsGrid, leaderboardHeader, controls, listCard)
	scroll := container.NewVScroll(pad(root, 24, 32, 32, 32))
	pg := &page{
		id:       pageRemotes,
		title:    "Remote IPs",
		subtitle: "See which remote IP addresses your apps communicated with the most",
		icon:     theme.ComputerIcon(),
		obj:      scroll,
	}
	rp.page = pg
	a.remotePage = rp
	pg.refresh = func(now time.Time) { a.refreshRemotes(rp, now) }
	a.refreshRemotes(rp, time.Now())
	return pg
}

func (a *App) openRemotes(period int) {
	if a.remotePage != nil {
		a.remotePage.period = period
	}
	a.showPage(pageRemotes)
}

func (a *App) refreshRemotes(rp *remotesPage, now time.Time) {
	p := a.pal()
	if rp.period == 0 {
		rp.todayBtn.Importance = widget.HighImportance
		rp.monthBtn.Importance = widget.LowImportance
	} else {
		rp.todayBtn.Importance = widget.LowImportance
		rp.monthBtn.Importance = widget.HighImportance
	}
	rp.todayBtn.Refresh()
	rp.monthBtn.Refresh()

	var rows []store.EndpointUsage
	var periodTotal, attributed int64
	periodID := now.Format("2006-01-02")
	periodLabel := format.DayLabel(now, now)
	dateRange := periodID
	if rp.period == 0 {
		if a.st != nil {
			rows, _ = a.st.EndpointsForDay(periodID)
			if s, err := a.st.DaySummary(periodID); err == nil {
				periodTotal = s.Total()
			}
		}
	} else {
		periodID = now.Format("2006-01")
		dateRange = periodID
		periodLabel = format.MonthLabel(now, now)
		if a.st != nil {
			rows, _ = a.st.EndpointsForMonth(periodID)
			if s, err := a.st.MonthSummary(periodID); err == nil {
				periodTotal = s.Total()
			}
		}
	}
	rp.periodID = dateRange
	rp.periodLabel.Text = periodLabel
	rp.periodLabel.Color = p.muted
	rp.periodLabel.Refresh()

	allMost := report.AggregateRemoteIPs(rows)
	for _, r := range allMost {
		attributed += r.Total()
	}
	remotes := append([]report.RemoteIP(nil), allMost...)
	if !rp.mostFirst {
		report.SortRemoteIPs(remotes, false)
	}
	rp.remotes = remotes

	if len(allMost) > 0 {
		top := allMost[0]
		rp.cards[0].set(top.IP, fmt.Sprintf("%s · %s", top.TopApp, format.Bytes(top.Total())), p.purple)
	} else {
		rp.cards[0].set("—", "No endpoint attribution", p.muted)
	}
	rp.cards[1].set(fmt.Sprintf("%d", len(allMost)), "unique remote addresses", p.text)
	rp.cards[2].set(format.Bytes(attributed), fmt.Sprintf("%.1f%% of period's total traffic", report.Share(attributed, periodTotal)), p.accent)

	filtered := report.FilterRemoteIPs(remotes, rp.query)
	objs := make([]fyne.CanvasObject, 0, len(filtered)+2)
	status := a.svc.CollectorStatus()
	switch {
	case len(remotes) == 0:
		title := "No remote IPs attributed yet"
		body := "Browse or stream something and the remote endpoints that carried your traffic will appear here. Loopback and local-only traffic may also stay unattributed."
		if status.Limited || status.Error != "" {
			body = "Per-remote-IP attribution needs the per-app collector. NetPulse is currently using system-wide interface counters, so remote IPs cannot be identified."
		} else if strings.Contains(status.Mode, "remote IPs not attributed") {
			body = "The macOS nettop collector reports per-app totals but does not expose stable remote peers. Windows ETW and Linux eBPF collectors provide per-IP attribution."
		}
		objs = append(objs, emptyState(a, title, body))
	case len(filtered) == 0:
		objs = append(objs, emptyState(a, "No remote IPs match your search",
			"Try a different IP address, application name, port or protocol, or clear the search field."))
	default:
		objs = append(objs, container.NewHBox(
			textLabel(fmt.Sprintf("%d %s", len(filtered), plural(len(filtered), "remote IP", "remote IPs")), 12, true, p.muted),
			textLabel("·", 12, true, p.muted),
			textLabel(map[bool]string{true: "most data first", false: "least data first"}[rp.mostFirst], 12, false, p.muted),
		))
		for i, r := range filtered {
			objs = append(objs, a.remoteRow(i+1, r, periodTotal))
		}
	}
	rp.listBox.Objects = objs
	rp.listBox.Refresh()
}

func (a *App) exportRemotesCSV(rp *remotesPage) {
	rows := append([]report.RemoteIP(nil), rp.remotes...)
	if !rp.mostFirst {
		report.SortRemoteIPs(rows, false)
	}
	suffix := "today"
	if rp.period == 1 {
		suffix = rp.periodID
	}
	a.exportCSV("netpulse-remote-ips-"+suffix+".csv", func(w io.Writer) error {
		return report.WriteRemoteIPsCSV(w, rp.periodID, rows)
	})
}
