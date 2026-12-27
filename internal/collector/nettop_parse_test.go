package collector

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/nahom-network/netpulse/internal/model"
)

func TestParseNettopCSVSkipsFirstSampleAndEmitsDeltas(t *testing.T) {
	input := `,bytes_in,bytes_out,
kernel_task.0,1000,500,
Google Chrome Helper.487,900,100,
,bytes_in,bytes_out,
kernel_task.0,10,20,
Google Chrome Helper.487,300,40,
Safari.99,0,0,
`
	var got [][]int64
	err := parseNettopCSV(strings.NewReader(input), func(deltas []model.Delta) {
		for _, d := range deltas {
			got = append(got, []int64{int64(d.PID), d.RxBytes, d.TxBytes})
		}
	}, true)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	want := [][]int64{{0, 10, 20}, {487, 300, 40}}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		for j := range want[i] {
			if got[i][j] != want[i][j] {
				t.Fatalf("row %d = %v, want %v", i, got[i], want[i])
			}
		}
	}
}

func TestParseNettopCSVHeaderWithTimeColumn(t *testing.T) {
	input := `time,,bytes_in,bytes_out,
kernel_task.0,999,999,
12:00:01.000,bytes_in,bytes_out,
kernel_task.0,5,7,
com.apple.WebKit.Networking.4139,11,13,
`
	var deltas []model.Delta
	err := parseNettopCSV(strings.NewReader(input), func(ds []model.Delta) {
		deltas = append(deltas, ds...)
	}, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(deltas) != 2 || deltas[0].PID != 0 || deltas[0].RxBytes != 5 || deltas[1].PID != 4139 || deltas[1].TxBytes != 13 {
		t.Fatalf("unexpected deltas: %+v", deltas)
	}
}

func TestNettopBytesHumanSuffix(t *testing.T) {
	if got := parseNettopBytes("1.5 KiB"); got != 1536 {
		t.Fatalf("got %d", got)
	}
	if got := parseNettopBytes("bad"); got != 0 {
		t.Fatalf("got %d", got)
	}
}

func TestLoopbackAndFallbackNames(t *testing.T) {
	for _, name := range []string{"lo", "lo0", "Loopback Pseudo-Interface 1", "Software Loopback"} {
		if !isLoopbackName(name) {
			t.Errorf("%q should be loopback", name)
		}
	}
	for _, name := range []string{"eth0", "en0", "Wi-Fi", "utun3"} {
		if isLoopbackName(name) {
			t.Errorf("%q should not be loopback", name)
		}
	}
}

func TestFallbackCollectorStatus(t *testing.T) {
	c := newFallbackCollector(time.Second, "Test counters", "detail", true, "boom")
	s := c.Status()
	if s.Mode != "Test counters" || !s.Limited || s.Error != "boom" {
		t.Fatalf("unexpected status: %+v", s)
	}
}

// Compile-time assertion that fallbackCollector implements Collector.
var _ Collector = (*fallbackCollector)(nil)

func TestFallbackStopsWithContext(t *testing.T) {
	// readInterfaceTotals works on Linux/macOS/Windows CI runners; if it fails
	// on a restricted runner, Start returns quickly with an error, which is
	// also acceptable for this cancellation smoke test.
	c := newFallbackCollector(250*time.Millisecond, "Counters", "detail", true, "")
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- c.Start(ctx, func([]model.Delta) {}) }()
	time.Sleep(30 * time.Millisecond)
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("fallback collector did not stop after cancel")
	}
}
