package report

import (
	"bytes"
	"encoding/csv"
	"strings"
	"testing"

	"github.com/nahom-network/monnet/internal/store"
)

func TestSortAndFilterApps(t *testing.T) {
	apps := []store.AppUsage{
		{App: "Chrome", RxBytes: 100, TxBytes: 50},
		{App: "Firefox", RxBytes: 300, TxBytes: 10},
		{App: "Slack", RxBytes: 20, TxBytes: 200},
	}
	SortApps(apps, MostUsed)
	if apps[0].App != "Firefox" || apps[1].App != "Slack" || apps[2].App != "Chrome" {
		t.Fatalf("most used: %+v", apps)
	}
	SortApps(apps, LeastUsed)
	if apps[0].App != "Chrome" {
		t.Fatalf("least used: %+v", apps)
	}
	SortApps(apps, MostDownloaded)
	if apps[0].App != "Firefox" {
		t.Fatalf("most downloaded: %+v", apps)
	}
	SortApps(apps, MostUploaded)
	if apps[0].App != "Slack" {
		t.Fatalf("most uploaded: %+v", apps)
	}
	SortApps(apps, NameAZ)
	if apps[0].App != "Chrome" || apps[2].App != "Slack" {
		t.Fatalf("name sort: %+v", apps)
	}
	if got := FilterApps(apps, "fire"); len(got) != 1 || got[0].App != "Firefox" {
		t.Fatalf("filter: %+v", got)
	}
	if got := FilterApps(apps, "  "); len(got) != 3 {
		t.Fatalf("blank filter should return all: %+v", got)
	}
}

func TestAggregateRemoteIPs(t *testing.T) {
	rows := []store.EndpointUsage{
		{AppKey: "chrome", App: "Chrome", RemoteIP: "142.250.72.14", RemotePort: 443, Protocol: "TCP", RxBytes: 100, TxBytes: 50},
		{AppKey: "firefox", App: "Firefox", RemoteIP: "142.250.72.14", RemotePort: 8443, Protocol: "TCP", RxBytes: 200, TxBytes: 20},
		{AppKey: "chrome", App: "Chrome", RemoteIP: "142.250.72.14", RemotePort: 443, Protocol: "TCP", RxBytes: 10, TxBytes: 5},
		{AppKey: "slack", App: "Slack", RemoteIP: "1.1.1.1", RemotePort: 443, Protocol: "TCP", RxBytes: 50, TxBytes: 50},
	}
	got := AggregateRemoteIPs(rows)
	if len(got) != 2 {
		t.Fatalf("got %+v", got)
	}
	top := got[0]
	if top.IP != "142.250.72.14" || top.Total() != 385 || top.TopApp != "Firefox" {
		t.Fatalf("unexpected top remote: %+v", top)
	}
	if len(top.Apps) != 2 || top.Apps[0] != "Firefox" || top.Apps[1] != "Chrome" {
		t.Fatalf("apps order: %+v", top.Apps)
	}
	if strings.Join(top.Ports, ",") != "443/TCP,8443/TCP" {
		t.Fatalf("ports: %+v", top.Ports)
	}
	SortRemoteIPs(got, false)
	if got[0].IP != "1.1.1.1" {
		t.Fatalf("least-first sort: %+v", got)
	}
	if filtered := FilterRemoteIPs(got, "firefox"); len(filtered) != 1 || filtered[0].IP != "142.250.72.14" {
		t.Fatalf("filter by app: %+v", filtered)
	}
	if filtered := FilterRemoteIPs(got, "8443"); len(filtered) != 1 {
		t.Fatalf("filter by port: %+v", filtered)
	}
	for i := range got {
		if got[i].IP == "142.250.72.14" {
			got[i].Domains = []string{"www.google.com", "youtube.com"}
		}
	}
	if filtered := FilterRemoteIPs(got, "youtube"); len(filtered) != 1 || filtered[0].IP != "142.250.72.14" {
		t.Fatalf("filter by domain: %+v", filtered)
	}
}

func TestTopEndpointByApp(t *testing.T) {
	rows := []store.EndpointUsage{
		{AppKey: "chrome", App: "Chrome", RemoteIP: "1.1.1.1", RemotePort: 443, Protocol: "TCP", RxBytes: 10},
		{AppKey: "chrome", App: "Chrome", RemoteIP: "1.1.1.1", RemotePort: 80, Protocol: "TCP", RxBytes: 30},
		{AppKey: "chrome", App: "Chrome", RemoteIP: "2.2.2.2", RemotePort: 443, Protocol: "TCP", RxBytes: 25},
		{AppKey: "firefox", App: "Firefox", RemoteIP: "3.3.3.3", RemotePort: 443, Protocol: "TCP", TxBytes: 99},
	}
	top := TopEndpointByApp(rows)
	if top["chrome"].IP != "1.1.1.1" || top["chrome"].Total() != 40 {
		t.Fatalf("chrome top = %+v", top["chrome"])
	}
	if top["firefox"].IP != "3.3.3.3" || top["firefox"].Total() != 99 {
		t.Fatalf("firefox top = %+v", top["firefox"])
	}
}

func TestWriteCSVs(t *testing.T) {
	var buf bytes.Buffer
	apps := []store.AppUsage{{App: "Chrome", Path: "/usr/bin/chrome", RxBytes: 10, TxBytes: 5}}
	if err := WriteAppsCSV(&buf, "2026-12-27", apps); err != nil {
		t.Fatal(err)
	}
	recs, err := csv.NewReader(&buf).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != 2 || recs[1][0] != "2026-12-27" || recs[1][1] != "Chrome" || recs[1][5] != "15" {
		t.Fatalf("unexpected apps csv: %v", recs)
	}

	buf.Reset()
	rows := []RemoteIP{{IP: "1.2.3.4", Domains: []string{"host.example.test", "cdn.example.test"}, TopApp: "Chrome", Apps: []string{"Chrome", "Slack"}, Ports: []string{"443/TCP"}, RxBytes: 10, TxBytes: 5}}
	if err := WriteRemoteIPsCSV(&buf, "2026-12", rows); err != nil {
		t.Fatal(err)
	}
	recs, err = csv.NewReader(&buf).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != 2 || recs[1][1] != "1.2.3.4" || recs[1][2] != "host.example.test; cdn.example.test" || recs[1][4] != "Chrome; Slack" || recs[1][8] != "15" {
		t.Fatalf("unexpected remote csv: %v", recs)
	}
	if recs[0][2] != "domains" {
		t.Fatalf("expected domains column in header: %v", recs[0])
	}
}

func TestShare(t *testing.T) {
	if Share(50, 200) != 25 || Share(1, 0) != 0 {
		t.Fatal("share calculation failed")
	}
}
