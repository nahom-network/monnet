// Package service ties collectors to durable storage. It resolves PIDs to
// applications, aggregates daily and per-endpoint counters, computes live
// throughput, flushes batches to SQLite and evaluates monthly cap alerts.
package service

import (
	"context"
	"fmt"
	"log"
	"net"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v4/process"

	"github.com/nahom-network/netpulse/internal/collector"
	"github.com/nahom-network/netpulse/internal/model"
	"github.com/nahom-network/netpulse/internal/store"
)

const (
	// MaxHistoryPoints is the length of the live sparkline (seconds).
	MaxHistoryPoints = 90
	// DefaultInterval is how often collectors are polled.
	DefaultInterval = time.Second
)

// RatePoint is one second of aggregate throughput.
type RatePoint struct {
	Time time.Time
	RxPS float64
	TxPS float64
}

// LiveSnapshot is a concurrency-safe view of real-time monitoring state.
type LiveSnapshot struct {
	RxPerSec float64
	TxPerSec float64
	Paused   bool
	History  []RatePoint
}

// Alert describes a monthly cap threshold crossing.
type Alert struct {
	Month string
	Level int // 80 or 100
	Used  int64
	Cap   int64
}

// AlertHandler is called (outside internal locks) once per threshold crossing.
type AlertHandler func(Alert)

type usageKey struct{ day, app string }

type endpointKey struct {
	day, app, ip, proto string
	port                uint16
}

type resolvedApp struct {
	app, key, path string
	expires        time.Time
}

// Service is the aggregation core. It is safe for concurrent use.
type Service struct {
	mu        sync.Mutex
	store     *store.Store
	collector collector.Collector
	interval  time.Duration
	now       func() time.Time

	resolver map[int32]resolvedApp

	usage     map[usageKey]*store.UsageAccum
	endpoints map[endpointKey]*store.EndpointAccum

	paused     bool
	pendingRx  int64
	pendingTx  int64
	lastTick   time.Time
	lastRxRate float64
	lastTxRate float64
	history    []RatePoint
	capBytes   int64
	alertFn    AlertHandler
	alerted    map[string]bool
}

// New creates a Service backed by st and collector col. If col is nil a
// platform collector is created with DefaultInterval.
func New(st *store.Store, col collector.Collector, interval time.Duration) *Service {
	if interval <= 0 {
		interval = DefaultInterval
	}
	if col == nil {
		col = collector.New(interval)
	}
	return &Service{
		store:     st,
		collector: col,
		interval:  interval,
		now:       time.Now,
		resolver:  make(map[int32]resolvedApp),
		usage:     make(map[usageKey]*store.UsageAccum),
		endpoints: make(map[endpointKey]*store.EndpointAccum),
		alerted:   make(map[string]bool),
	}
}

// Collector returns the collector used by the service.
func (s *Service) Collector() collector.Collector { return s.collector }

// CollectorStatus returns the collector's current mode and health.
func (s *Service) CollectorStatus() collector.Status { return s.collector.Status() }

// SetMonthlyCap configures the monthly cap in bytes (0 disables alerts).
func (s *Service) SetMonthlyCap(bytes int64) {
	s.mu.Lock()
	if bytes < 0 {
		bytes = 0
	}
	s.capBytes = bytes
	s.mu.Unlock()
}

// MonthlyCap returns the configured cap in bytes.
func (s *Service) MonthlyCap() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.capBytes
}

// SetAlertHandler registers the callback used for cap notifications.
func (s *Service) SetAlertHandler(fn AlertHandler) {
	s.mu.Lock()
	s.alertFn = fn
	s.mu.Unlock()
}

// SetPaused pauses or resumes ingestion of traffic deltas. When paused,
// collectors keep running but Process drops their deltas so no usage is
// recorded or double-counted on resume.
func (s *Service) SetPaused(paused bool) {
	s.mu.Lock()
	if s.paused != paused {
		s.paused = paused
		s.pendingRx = 0
		s.pendingTx = 0
		if paused {
			s.lastRxRate = 0
			s.lastTxRate = 0
		}
	}
	s.mu.Unlock()
}

// Paused reports whether monitoring is paused.
func (s *Service) Paused() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.paused
}

// Run starts the collector and the one-second aggregation ticker. It blocks
// until ctx is cancelled (then flushes pending data) or returns an error.
func (s *Service) Run(ctx context.Context) error {
	s.mu.Lock()
	s.lastTick = s.now()
	s.mu.Unlock()

	collectorDone := make(chan struct{})
	go func() {
		defer close(collectorDone)
		for {
			if ctx.Err() != nil {
				return
			}
			errCh := make(chan error, 1)
			go func() { errCh <- s.collector.Start(ctx, s.Process) }()
			select {
			case <-ctx.Done():
				// Give collectors a short grace period to detach cleanly.
				select {
				case <-errCh:
				case <-time.After(5 * time.Second):
				}
				return
			case err := <-errCh:
				if ctx.Err() != nil {
					return
				}
				if err != nil {
					log.Printf("collector stopped: %v; retrying", err)
				}
				select {
				case <-ctx.Done():
					return
				case <-time.After(3 * time.Second):
				}
			}
		}
	}()

	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			<-collectorDone
			s.mu.Lock()
			s.lastTick = s.now()
			s.mu.Unlock()
			return s.Flush()
		case <-ticker.C:
			s.tick()
		}
	}
}

// Process ingests a batch of deltas. It is the collector EmitFunc.
func (s *Service) Process(deltas []model.Delta) {
	now := s.now()
	day := now.Format("2006-01-02")

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.paused {
		return
	}
	for _, d := range deltas {
		rx, tx := d.RxBytes, d.TxBytes
		if rx < 0 {
			rx = 0
		}
		if tx < 0 {
			tx = 0
		}
		if rx == 0 && tx == 0 {
			continue
		}

		app, key, path := s.resolveLocked(d.PID, d.App, d.Path, now)
		if key == "" {
			continue
		}
		uk := usageKey{day: day, app: key}
		acc := s.usage[uk]
		if acc == nil {
			acc = &store.UsageAccum{Day: day, AppKey: key, App: app, Path: path}
			s.usage[uk] = acc
		}
		acc.App = app
		if path != "" {
			acc.Path = path
		}
		acc.RxBytes += rx
		acc.TxBytes += tx
		s.pendingRx += rx
		s.pendingTx += tx

		if ip, port, proto, ok := normalizeEndpoint(d.RemoteIP, d.RemotePort, d.Protocol); ok {
			ek := endpointKey{day: day, app: key, ip: ip, proto: proto, port: port}
			eacc := s.endpoints[ek]
			if eacc == nil {
				eacc = &store.EndpointAccum{
					Day: day, AppKey: key, App: app,
					RemoteIP: ip, RemotePort: port, Protocol: proto,
				}
				s.endpoints[ek] = eacc
			}
			eacc.App = app
			eacc.RxBytes += rx
			eacc.TxBytes += tx
		}
	}
}

func normalizeEndpoint(rawIP string, port uint16, proto string) (ip string, normalizedPort uint16, p string, ok bool) {
	rawIP = strings.TrimSpace(rawIP)
	if rawIP == "" || port == 0 {
		return "", 0, "", false
	}
	parsed := net.ParseIP(rawIP)
	if parsed == nil {
		return "", 0, "", false
	}
	if parsed.IsUnspecified() {
		return "", 0, "", false
	}
	// A zero IPv4 address can arrive from unconnected UDP sockets. An IPv4
	// address followed by zero port is invalid for our purposes.
	if v4 := parsed.To4(); v4 != nil {
		if v4[0] == 0 && v4[1] == 0 && v4[2] == 0 && v4[3] == 0 {
			return "", 0, "", false
		}
	}
	proto = strings.ToUpper(strings.TrimSpace(proto))
	if len(proto) > 8 {
		proto = proto[:8]
	}
	return parsed.String(), port, proto, true
}

func (s *Service) resolveLocked(pid int32, explicitApp, explicitPath string, now time.Time) (app, key, path string) {
	if explicitApp != "" {
		app = explicitApp
		if app != model.UnattributedApp {
			app = model.FriendlyName(app)
		}
		if app == "" {
			app = fmt.Sprintf("PID %d", pid)
		}
		return app, model.AppKey(app), explicitPath
	}
	if pid <= 0 {
		return "", "", ""
	}
	if cached, ok := s.resolver[pid]; ok && now.Before(cached.expires) {
		return cached.app, cached.key, cached.path
	}
	app, path = lookupProcess(pid)
	key = model.AppKey(app)
	expiry := now.Add(30 * time.Second)
	if app == fmt.Sprintf("PID %d", pid) {
		expiry = now.Add(5 * time.Second)
	}
	if len(s.resolver) > 4096 {
		clear(s.resolver)
	}
	s.resolver[pid] = resolvedApp{app: app, key: key, path: path, expires: expiry}
	return app, key, path
}

func lookupProcess(pid int32) (app, path string) {
	fallback := fmt.Sprintf("PID %d", pid)
	p, err := process.NewProcess(pid)
	if err != nil {
		return fallback, ""
	}
	exe, _ := p.Exe()
	if exe != "" {
		exe = strings.TrimSuffix(exe, " (deleted)")
		path = exe
		base := filepath.Base(strings.ReplaceAll(exe, "\\", "/"))
		if name := model.FriendlyName(base); name != "" && name != "." && name != "/" {
			return name, path
		}
	}
	rawName, _ := p.Name()
	if name := model.FriendlyName(rawName); name != "" {
		return name, path
	}
	return fallback, path
}

// tick computes the current live rate, appends a sparkline point and flushes.
func (s *Service) tick() {
	now := s.now()
	s.mu.Lock()
	dt := now.Sub(s.lastTick).Seconds()
	if s.lastTick.IsZero() || dt <= 0 || dt > 10 {
		dt = 1
	}
	rxRate := float64(s.pendingRx) / dt
	txRate := float64(s.pendingTx) / dt
	s.pendingRx, s.pendingTx = 0, 0
	s.lastTick = now
	if s.paused {
		rxRate, txRate = 0, 0
	}
	s.lastRxRate, s.lastTxRate = rxRate, txRate
	s.history = append(s.history, RatePoint{Time: now, RxPS: rxRate, TxPS: txRate})
	if len(s.history) > MaxHistoryPoints {
		s.history = append([]RatePoint(nil), s.history[len(s.history)-MaxHistoryPoints:]...)
	}
	s.mu.Unlock()

	if err := s.Flush(); err != nil {
		log.Printf("flush usage: %v", err)
	}
	s.checkAlerts(now)
}

// Flush writes all pending counters to SQLite. On failure the pending data is
// retained so a later flush can retry without losing bytes.
func (s *Service) Flush() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.usage) == 0 && len(s.endpoints) == 0 {
		return nil
	}
	usage := make([]store.UsageAccum, 0, len(s.usage))
	for _, u := range s.usage {
		usage = append(usage, *u)
	}
	endpoints := make([]store.EndpointAccum, 0, len(s.endpoints))
	for _, e := range s.endpoints {
		endpoints = append(endpoints, *e)
	}
	if err := s.store.AddUsage(usage, endpoints); err != nil {
		return err
	}
	clear(s.usage)
	clear(s.endpoints)
	return nil
}

func (s *Service) checkAlerts(now time.Time) {
	s.mu.Lock()
	capBytes := s.capBytes
	handler := s.alertFn
	alerted := s.alerted
	s.mu.Unlock()
	if capBytes <= 0 || handler == nil || s.store == nil {
		return
	}
	month := now.Format("2006-01")
	sum, err := s.store.MonthSummary(month)
	if err != nil {
		return
	}
	var level int
	switch {
	case sum.Total() >= capBytes:
		level = 100
	case sum.Total()*10 >= capBytes*8:
		level = 80
	default:
		return
	}
	key := fmt.Sprintf("%s:%d:%d", month, level, capBytes)
	s.mu.Lock()
	already := alerted[key]
	if !already {
		alerted[key] = true
	}
	s.mu.Unlock()
	if !already {
		handler(Alert{Month: month, Level: level, Used: sum.Total(), Cap: capBytes})
	}
}

// Snapshot returns the live rate, pause state and rolling history.
func (s *Service) Snapshot() LiveSnapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	hist := make([]RatePoint, len(s.history))
	copy(hist, s.history)
	return LiveSnapshot{
		RxPerSec: s.lastRxRate,
		TxPerSec: s.lastTxRate,
		Paused:   s.paused,
		History:  hist,
	}
}

// Prune removes history older than retentionDays, keeping today and the
// preceding retentionDays-1 days.
func (s *Service) Prune(retentionDays int) (int64, error) {
	if retentionDays < 1 {
		retentionDays = 1
	}
	cutoff := s.now().AddDate(0, 0, -(retentionDays - 1)).Format("2006-01-02")
	return s.store.PruneBefore(cutoff)
}

// ClearHistory deletes all persisted history and pending counters.
func (s *Service) ClearHistory() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.store.ClearAll(); err != nil {
		return err
	}
	clear(s.usage)
	clear(s.endpoints)
	clear(s.alerted)
	s.pendingRx, s.pendingTx = 0, 0
	return nil
}
