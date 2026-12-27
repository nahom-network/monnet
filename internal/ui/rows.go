package ui

import (
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/nahom-network/netpulse/internal/format"
	"github.com/nahom-network/netpulse/internal/report"
	"github.com/nahom-network/netpulse/internal/store"
)

func rankBadge(a *App, rank int) fyne.CanvasObject {
	p := a.pal()
	num := monoLabel(fmt.Sprintf("%02d", rank), 11, p.muted)
	return container.NewGridWrap(fyne.NewSize(30, 32), container.NewCenter(num))
}

func usageRightBlock(a *App, total, rx, tx int64) fyne.CanvasObject {
	p := a.pal()
	totalText := monoLabel(format.Bytes(total), 15, p.text)
	totalText.Alignment = fyne.TextAlignTrailing
	ioText := monoLabel("↓ "+format.Bytes(rx)+"  ↑ "+format.Bytes(tx), 11, p.muted)
	ioText.TextStyle = fyne.TextStyle{Monospace: true}
	ioText.Alignment = fyne.TextAlignTrailing
	return container.NewVBox(totalText, ioText)
}

func usageBar(a *App, part, whole int64) fyne.CanvasObject {
	ratio := 0.0
	if whole > 0 {
		ratio = float64(part) / float64(whole)
	}
	p := a.pal()
	return makeBar(ratio, p.border, p.accent)
}

// appRow renders one application ranking row.
func (a *App) appRow(rank int, app store.AppUsage, periodTotal int64, top *report.RemoteIP) fyne.CanvasObject {
	name := widget.NewLabel(app.App)
	name.TextStyle = fyne.TextStyle{Bold: true}
	name.Truncation = fyne.TextTruncateEllipsis

	subtitleWithShare := fmt.Sprintf("%.1f%% of total", report.Share(app.Total(), periodTotal))
	if top != nil && top.IP != "" {
		subtitleWithShare = fmt.Sprintf("Top IP %s · %s · %s", top.IP, format.Bytes(top.Total()), subtitleWithShare)
	} else if app.Path != "" {
		subtitleWithShare = app.Path + " · " + subtitleWithShare
	}
	sub := truncatingLabel(subtitleWithShare)

	info := container.NewVBox(name, sub)
	mid := container.NewVBox(
		container.NewBorder(nil, nil, rankBadge(a, rank), usageRightBlock(a, app.Total(), app.RxBytes, app.TxBytes), info),
		usageBar(a, app.Total(), periodTotal),
	)
	return rowCard(a, mid)
}

// remoteRow renders one remote-IP ranking row.
func (a *App) remoteRow(rank int, r report.RemoteIP, periodTotal int64) fyne.CanvasObject {
	ip := widget.NewLabel(r.IP)
	ip.TextStyle = fyne.TextStyle{Bold: true, Monospace: true}
	ip.Truncation = fyne.TextTruncateEllipsis

	var parts []string
	if r.TopApp != "" {
		parts = append(parts, "Top app: "+r.TopApp)
	}
	if len(r.Apps) > 1 {
		parts = append(parts, fmt.Sprintf("%d apps", len(r.Apps)))
	}
	if len(r.Ports) > 0 {
		ports := r.Ports
		if len(ports) > 3 {
			ports = append(append([]string(nil), ports[:3]...), "…")
		}
		parts = append(parts, "via "+strings.Join(ports, ", "))
	}
	subtitle := "No app/port detail"
	if len(parts) > 0 {
		subtitle = strings.Join(parts, " · ")
	}
	subtitle += fmt.Sprintf(" · %.1f%% of period traffic", report.Share(r.Total(), periodTotal))
	info := container.NewVBox(ip, truncatingLabel(subtitle))
	mid := container.NewVBox(
		container.NewBorder(nil, nil, rankBadge(a, rank), usageRightBlock(a, r.Total(), r.RxBytes, r.TxBytes), info),
		usageBar(a, r.Total(), periodTotal),
	)
	return rowCard(a, mid)
}

// remoteMiniRow is a compact row for dashboard "top IP" cards.
func (a *App) remoteMiniRow(rank int, r report.RemoteIP, periodTotal int64) fyne.CanvasObject {
	p := a.pal()
	num := monoLabel(fmt.Sprintf("%d", rank), 11, p.muted)
	ip := widget.NewLabel(r.IP)
	ip.TextStyle = fyne.TextStyle{Bold: true, Monospace: true}
	ip.Truncation = fyne.TextTruncateEllipsis
	sub := truncatingLabel("Top app: " + r.TopApp)
	right := monoLabel(format.Bytes(r.Total()), 13, p.text)
	right.Alignment = fyne.TextAlignTrailing
	rankBox := container.NewGridWrap(fyne.NewSize(26, 28), container.NewCenter(num))
	row := container.NewBorder(nil, nil, rankBox, right, container.NewVBox(ip, sub))
	bar := usageBar(a, r.Total(), periodTotal)
	return container.NewVBox(row, bar)
}

func (a *App) appMiniRow(rank int, app store.AppUsage, periodTotal int64, top *report.RemoteIP) fyne.CanvasObject {
	p := a.pal()
	num := monoLabel(fmt.Sprintf("%d", rank), 11, p.muted)
	name := widget.NewLabel(app.App)
	name.TextStyle = fyne.TextStyle{Bold: true}
	name.Truncation = fyne.TextTruncateEllipsis
	subtitle := app.Path
	if top != nil && top.IP != "" {
		subtitle = "Top IP " + top.IP
	}
	sub := truncatingLabel(subtitle)
	right := monoLabel(format.Bytes(app.Total()), 13, p.text)
	right.Alignment = fyne.TextAlignTrailing
	ioText := monoLabel("↓ "+format.Bytes(app.RxBytes)+"  ↑ "+format.Bytes(app.TxBytes), 10.5, p.muted)
	ioText.TextStyle = fyne.TextStyle{Monospace: true}
	ioText.Alignment = fyne.TextAlignTrailing
	rankBox := container.NewGridWrap(fyne.NewSize(26, 28), container.NewCenter(num))
	row := container.NewBorder(nil, nil, rankBox, container.NewVBox(right, ioText), container.NewVBox(name, sub))
	return container.NewVBox(row, usageBar(a, app.Total(), periodTotal))
}

func emptyState(a *App, title, body string) fyne.CanvasObject {
	p := a.pal()
	heading := textLabel(title, 16, true, p.text)
	desc := &widget.Label{Text: body, Wrapping: fyne.TextWrapWord, SizeName: theme.SizeNameCaptionText, Importance: widget.LowImportance}
	return card(a, container.NewVBox(heading, vspace(2), desc))
}

func listSectionHeader(a *App, title, caption string, right fyne.CanvasObject) fyne.CanvasObject {
	p := a.pal()
	left := container.NewVBox(textLabel(title, 18, true, p.text), textLabel(caption, 12, false, p.muted))
	if right == nil {
		return left
	}
	return container.NewBorder(nil, nil, left, container.NewCenter(right))
}

func sectionTitle(a *App, title, subtitle string) fyne.CanvasObject {
	p := a.pal()
	box := container.NewVBox(textLabel(title, 18, true, p.text))
	if subtitle != "" {
		box.Add(captionLabel(subtitle))
	}
	return box
}

func searchEntry(placeholder string, onChanged func(string)) *widget.Entry {
	e := widget.NewEntry()
	e.PlaceHolder = placeholder
	e.Icon = theme.SearchIcon()
	e.OnChanged = onChanged
	return e
}

func sortSelect(onChanged func(report.SortOrder)) *widget.Select {
	sel := widget.NewSelect(report.SortOrderLabels, nil)
	sel.Selected = report.SortOrderLabels[0]
	sel.OnChanged = func(s string) {
		for i, label := range report.SortOrderLabels {
			if label == s {
				onChanged(report.SortOrder(i))
				return
			}
		}
	}
	return sel
}

func primaryButton(text string, icon fyne.Resource, tapped func()) *widget.Button {
	return &widget.Button{Text: text, Icon: icon, Importance: widget.HighImportance, OnTapped: tapped}
}

func secondaryButton(text string, icon fyne.Resource, tapped func()) *widget.Button {
	return &widget.Button{Text: text, Icon: icon, Importance: widget.MediumImportance, OnTapped: tapped}
}
