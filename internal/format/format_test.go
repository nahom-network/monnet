package format

import (
	"testing"
	"time"
)

func TestBytes(t *testing.T) {
	cases := []struct {
		in   int64
		want string
	}{
		{0, "0 B"},
		{999, "999 B"},
		{1000, "1 KB"},
		{1500, "1.5 KB"},
		{12_340, "12.3 KB"},
		{123_400, "123 KB"},
		{1_500_000_000, "1.5 GB"},
		{-1500, "-1.5 KB"},
	}
	for _, tc := range cases {
		if got := Bytes(tc.in); got != tc.want {
			t.Errorf("Bytes(%d) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestRate(t *testing.T) {
	if got := Rate(1500); got != "1.5 KB/s" {
		t.Errorf("Rate = %q", got)
	}
	if got := Rate(-1); got != "0 B/s" {
		t.Errorf("negative Rate = %q", got)
	}
}

func TestDayAndMonthLabels(t *testing.T) {
	now := time.Date(2026, 12, 27, 15, 0, 0, 0, time.Local)
	today := time.Date(2026, 12, 27, 9, 0, 0, 0, time.Local)
	yesterday := today.AddDate(0, 0, -1)
	older := time.Date(2026, 12, 20, 0, 0, 0, 0, time.Local)
	if got := DayLabel(today, now); got != "Today · Sun, 27 Dec 2026" {
		t.Errorf("today label = %q", got)
	}
	if got := DayLabel(yesterday, now); got != "Yesterday · Sat, 26 Dec 2026" {
		t.Errorf("yesterday label = %q", got)
	}
	if got := DayLabel(older, now); got != "Sun, 20 Dec 2026" {
		t.Errorf("older label = %q", got)
	}
	if got := MonthLabel(now, now); got != "This month · December 2026" {
		t.Errorf("month label = %q", got)
	}
	lastMonth := time.Date(2026, 11, 1, 0, 0, 0, 0, time.Local)
	if got := MonthLabel(lastMonth, now); got != "November 2026" {
		t.Errorf("last month label = %q", got)
	}
}
