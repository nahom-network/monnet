package model

import "testing"

func TestFriendlyName(t *testing.T) {
	cases := map[string]string{
		"chrome.exe":                   "Chrome",
		`C:\Program Files\App\app.EXE`: "App",
		"firefox":                      "Firefox",
		"Google Chrome":                "Google Chrome",
		"msedge.exe":                   "Msedge",
		"":                             "",
		"System (unattributed)":        "System (unattributed)",
	}
	for in, want := range cases {
		if got := FriendlyName(in); got != want {
			t.Errorf("FriendlyName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestAppKey(t *testing.T) {
	if got := AppKey("  Google Chrome "); got != "google chrome" {
		t.Fatalf("AppKey = %q", got)
	}
}
