// Package store persists per-day, per-application and per-remote-endpoint
// counters in a local SQLite database. It is deliberately independent of the
// UI and of platform collectors so it can be unit tested everywhere.
package store

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite" // pure-Go SQLite driver
)

// UsageAccum is a cumulative daily total keyed by (Day, AppKey).
type UsageAccum struct {
	Day     string
	AppKey  string
	App     string
	Path    string
	RxBytes int64
	TxBytes int64
}

// EndpointAccum is a cumulative daily total keyed by
// (Day, AppKey, RemoteIP, RemotePort, Protocol).
type EndpointAccum struct {
	Day        string
	AppKey     string
	App        string
	RemoteIP   string
	RemotePort uint16
	Protocol   string
	RxBytes    int64
	TxBytes    int64
}

// AppUsage is an application aggregate for a day or month.
type AppUsage struct {
	AppKey  string
	App     string
	Path    string
	RxBytes int64
	TxBytes int64
}

// Total returns combined download + upload bytes.
func (u AppUsage) Total() int64 { return u.RxBytes + u.TxBytes }

// DailyUsage is one day's combined totals in a month series.
type DailyUsage struct {
	Day     string
	RxBytes int64
	TxBytes int64
}

// Total returns combined download + upload bytes.
func (d DailyUsage) Total() int64 { return d.RxBytes + d.TxBytes }

// EndpointUsage is a remote endpoint aggregate joined with its application.
type EndpointUsage struct {
	AppKey     string
	App        string
	RemoteIP   string
	RemotePort uint16
	Protocol   string
	RxBytes    int64
	TxBytes    int64
}

// Total returns combined download + upload bytes.
func (u EndpointUsage) Total() int64 { return u.RxBytes + u.TxBytes }

// Summary is a downloaded/uploaded byte pair.
type Summary struct {
	RxBytes int64
	TxBytes int64
}

// DomainEntry is a domain name observed for a remote IP through passive DNS
// correlation or packet-level TLS SNI / HTTP Host extraction. RemotePort 0 and
// an empty Protocol represent an IP-wide mapping learned from DNS answers.
type DomainEntry struct {
	RemoteIP   string
	RemotePort uint16
	Protocol   string
	Domain     string
	LastSeen   time.Time
	SeenCount  int64
}

// Total returns combined download + upload bytes.
func (s Summary) Total() int64 { return s.RxBytes + s.TxBytes }

// Store wraps the SQLite database. A single connection is used so writers and
// readers never race on SQLite's write lock inside the process.
type Store struct {
	db   *sql.DB
	path string
}

const schema = `
CREATE TABLE IF NOT EXISTS usage_daily (
	day          TEXT    NOT NULL,
	app_key      TEXT    NOT NULL,
	app_name     TEXT    NOT NULL,
	path         TEXT    NOT NULL DEFAULT '',
	rx_bytes     INTEGER NOT NULL DEFAULT 0,
	tx_bytes     INTEGER NOT NULL DEFAULT 0,
	updated_at   INTEGER NOT NULL DEFAULT (strftime('%s','now')),
	PRIMARY KEY (day, app_key)
) WITHOUT ROWID;

CREATE TABLE IF NOT EXISTS usage_endpoint_daily (
	day          TEXT    NOT NULL,
	app_key      TEXT    NOT NULL,
	app_name     TEXT    NOT NULL,
	remote_ip    TEXT    NOT NULL,
	remote_port  INTEGER NOT NULL DEFAULT 0,
	protocol     TEXT    NOT NULL DEFAULT '',
	rx_bytes     INTEGER NOT NULL DEFAULT 0,
	tx_bytes     INTEGER NOT NULL DEFAULT 0,
	updated_at   INTEGER NOT NULL DEFAULT (strftime('%s','now')),
	PRIMARY KEY (day, app_key, remote_ip, remote_port, protocol)
) WITHOUT ROWID;

DROP TABLE IF EXISTS remote_hosts;

CREATE TABLE IF NOT EXISTS remote_domains (
	remote_ip    TEXT    NOT NULL,
	remote_port  INTEGER NOT NULL DEFAULT 0,
	protocol     TEXT    NOT NULL DEFAULT '',
	domain       TEXT    NOT NULL,
	last_seen    INTEGER NOT NULL DEFAULT 0,
	seen_count   INTEGER NOT NULL DEFAULT 1,
	PRIMARY KEY (remote_ip, remote_port, protocol, domain)
) WITHOUT ROWID;
`

// Open opens (and migrates) the SQLite database at path, creating parent
// directories as needed.
func Open(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("create data directory: %w", err)
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	u := url.URL{Scheme: "file"}
	pathSlash := filepath.ToSlash(abs)
	// Windows drive paths (C:/...) become URI paths (/C:/...) so SQLite treats
	// them as a local file rather than a host name.
	if len(pathSlash) > 0 && pathSlash[0] != '/' {
		pathSlash = "/" + pathSlash
	}
	u.Path = pathSlash
	q := u.Query()
	q.Add("_pragma", "busy_timeout(5000)")
	q.Add("_pragma", "journal_mode(WAL)")
	q.Add("_pragma", "synchronous(NORMAL)")
	q.Add("_pragma", "foreign_keys(1)")
	u.RawQuery = q.Encode()

	db, err := sql.Open("sqlite", u.String())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(schema); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("migrate database: %w", err)
	}
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("open database: %w", err)
	}
	return &Store{db: db, path: path}, nil
}

// Path returns the database path.
func (s *Store) Path() string { return s.path }

// Close closes the underlying database.
func (s *Store) Close() error { return s.db.Close() }

// AddUsage atomically merges daily application and endpoint counters.
func (s *Store) AddUsage(usage []UsageAccum, endpoints []EndpointAccum) error {
	if len(usage) == 0 && len(endpoints) == 0 {
		return nil
	}
	ctx := context.Background()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if len(usage) > 0 {
		stmt, err := tx.PrepareContext(ctx, `
INSERT INTO usage_daily (day, app_key, app_name, path, rx_bytes, tx_bytes)
VALUES (?, ?, ?, ?, ?, ?)
ON CONFLICT(day, app_key) DO UPDATE SET
	app_name = excluded.app_name,
	path = CASE WHEN excluded.path <> '' THEN excluded.path ELSE usage_daily.path END,
	rx_bytes = usage_daily.rx_bytes + excluded.rx_bytes,
	tx_bytes = usage_daily.tx_bytes + excluded.tx_bytes,
	updated_at = strftime('%s','now')`)
		if err != nil {
			return err
		}
		defer stmt.Close()
		for _, u := range usage {
			if _, err := stmt.ExecContext(ctx, u.Day, u.AppKey, u.App, u.Path, u.RxBytes, u.TxBytes); err != nil {
				return fmt.Errorf("upsert usage %s/%s: %w", u.Day, u.AppKey, err)
			}
		}
	}

	if len(endpoints) > 0 {
		stmt, err := tx.PrepareContext(ctx, `
INSERT INTO usage_endpoint_daily
	(day, app_key, app_name, remote_ip, remote_port, protocol, rx_bytes, tx_bytes)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(day, app_key, remote_ip, remote_port, protocol) DO UPDATE SET
	app_name = excluded.app_name,
	rx_bytes = usage_endpoint_daily.rx_bytes + excluded.rx_bytes,
	tx_bytes = usage_endpoint_daily.tx_bytes + excluded.tx_bytes,
	updated_at = strftime('%s','now')`)
		if err != nil {
			return err
		}
		defer stmt.Close()
		for _, e := range endpoints {
			if _, err := stmt.ExecContext(ctx, e.Day, e.AppKey, e.App, e.RemoteIP, int(e.RemotePort), e.Protocol, e.RxBytes, e.TxBytes); err != nil {
				return fmt.Errorf("upsert endpoint %s/%s/%s: %w", e.Day, e.AppKey, e.RemoteIP, err)
			}
		}
	}
	return tx.Commit()
}

// DailyApps returns per-application totals for a local day (YYYY-MM-DD),
// ordered by combined usage descending.
func (s *Store) DailyApps(day string) ([]AppUsage, error) {
	rows, err := s.db.Query(`
SELECT app_key, app_name, path, rx_bytes, tx_bytes
FROM usage_daily
WHERE day = ?
ORDER BY (rx_bytes + tx_bytes) DESC, app_name COLLATE NOCASE ASC`, day)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanApps(rows)
}

// MonthApps returns per-application totals across a calendar month (YYYY-MM).
func (s *Store) MonthApps(month string) ([]AppUsage, error) {
	start, end, err := monthRange(month)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.Query(`
SELECT app_key, MAX(app_name), MAX(path), SUM(rx_bytes), SUM(tx_bytes)
FROM usage_daily
WHERE day >= ? AND day < ?
GROUP BY app_key
ORDER BY SUM(rx_bytes + tx_bytes) DESC, MAX(app_name) COLLATE NOCASE ASC`, start, end)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanApps(rows)
}

func scanApps(rows *sql.Rows) ([]AppUsage, error) {
	var out []AppUsage
	for rows.Next() {
		var u AppUsage
		if err := rows.Scan(&u.AppKey, &u.App, &u.Path, &u.RxBytes, &u.TxBytes); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

// MonthDaily returns one row per day that has data in the month.
func (s *Store) MonthDaily(month string) ([]DailyUsage, error) {
	start, end, err := monthRange(month)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.Query(`
SELECT day, SUM(rx_bytes), SUM(tx_bytes)
FROM usage_daily
WHERE day >= ? AND day < ?
GROUP BY day
ORDER BY day ASC`, start, end)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []DailyUsage
	for rows.Next() {
		var d DailyUsage
		if err := rows.Scan(&d.Day, &d.RxBytes, &d.TxBytes); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// DaySummary returns combined totals for a day.
func (s *Store) DaySummary(day string) (Summary, error) {
	var sum Summary
	err := s.db.QueryRow(`SELECT COALESCE(SUM(rx_bytes),0), COALESCE(SUM(tx_bytes),0) FROM usage_daily WHERE day = ?`, day).
		Scan(&sum.RxBytes, &sum.TxBytes)
	return sum, err
}

// MonthSummary returns combined totals for a month.
func (s *Store) MonthSummary(month string) (Summary, error) {
	start, end, err := monthRange(month)
	if err != nil {
		return Summary{}, err
	}
	var sum Summary
	err = s.db.QueryRow(`SELECT COALESCE(SUM(rx_bytes),0), COALESCE(SUM(tx_bytes),0) FROM usage_daily WHERE day >= ? AND day < ?`, start, end).
		Scan(&sum.RxBytes, &sum.TxBytes)
	return sum, err
}

// EndpointsForDay returns per-app, per-endpoint totals for a day.
func (s *Store) EndpointsForDay(day string) ([]EndpointUsage, error) {
	rows, err := s.db.Query(`
SELECT app_key, app_name, remote_ip, remote_port, protocol, rx_bytes, tx_bytes
FROM usage_endpoint_daily
WHERE day = ?`, day)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanEndpoints(rows)
}

// EndpointsForMonth returns per-app, per-endpoint totals for a month.
func (s *Store) EndpointsForMonth(month string) ([]EndpointUsage, error) {
	start, end, err := monthRange(month)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.Query(`
SELECT app_key, MAX(app_name), remote_ip, remote_port, protocol, SUM(rx_bytes), SUM(tx_bytes)
FROM usage_endpoint_daily
WHERE day >= ? AND day < ?
GROUP BY app_key, remote_ip, remote_port, protocol`, start, end)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanEndpoints(rows)
}

func scanEndpoints(rows *sql.Rows) ([]EndpointUsage, error) {
	var out []EndpointUsage
	for rows.Next() {
		var e EndpointUsage
		var port int
		if err := rows.Scan(&e.AppKey, &e.App, &e.RemoteIP, &port, &e.Protocol, &e.RxBytes, &e.TxBytes); err != nil {
			return nil, err
		}
		if port < 0 || port > 65535 {
			port = 0
		}
		e.RemotePort = uint16(port)
		out = append(out, e)
	}
	return out, rows.Err()
}

// SaveDomain records a domain observation for a remote endpoint. Port 0 and an
// empty protocol store an IP-wide mapping from DNS correlation.
func (s *Store) SaveDomain(ip string, port uint16, protocol, domain string, seenAt time.Time) error {
	if ip == "" || domain == "" {
		return nil
	}
	_, err := s.db.Exec(`
INSERT INTO remote_domains (remote_ip, remote_port, protocol, domain, last_seen, seen_count)
VALUES (?, ?, ?, ?, ?, 1)
ON CONFLICT(remote_ip, remote_port, protocol, domain) DO UPDATE SET
	last_seen = excluded.last_seen,
	seen_count = remote_domains.seen_count + 1`, ip, int(port), protocol, domain, seenAt.Unix())
	return err
}

// DomainCache returns all cached domain observations ordered by IP, most
// recently seen first.
func (s *Store) DomainCache() ([]DomainEntry, error) {
	rows, err := s.db.Query(`
SELECT remote_ip, remote_port, protocol, domain, last_seen, seen_count
FROM remote_domains
ORDER BY remote_ip ASC, last_seen DESC, domain ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []DomainEntry
	for rows.Next() {
		var entry DomainEntry
		var port int
		var lastSeen int64
		if err := rows.Scan(&entry.RemoteIP, &port, &entry.Protocol, &entry.Domain, &lastSeen, &entry.SeenCount); err != nil {
			return nil, err
		}
		if port < 0 || port > 65535 {
			port = 0
		}
		entry.RemotePort = uint16(port)
		entry.LastSeen = time.Unix(lastSeen, 0)
		out = append(out, entry)
	}
	return out, rows.Err()
}

// PruneBefore deletes records older than cutoff (YYYY-MM-DD). The cutoff day
// itself is kept. It returns the number of usage rows removed (endpoint rows
// are counted separately and not included).
func (s *Store) PruneBefore(cutoff string) (int64, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`DELETE FROM usage_endpoint_daily WHERE day < ?`, cutoff); err != nil {
		return 0, err
	}
	res, err := tx.Exec(`DELETE FROM usage_daily WHERE day < ?`, cutoff)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return n, nil
}

// ClearAll removes all stored usage history.
func (s *Store) ClearAll() error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`DELETE FROM usage_endpoint_daily`); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM usage_daily`); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM remote_domains`); err != nil {
		return err
	}
	return tx.Commit()
}

func monthRange(month string) (start, end string, err error) {
	t, err := time.Parse("2006-01", month)
	if err != nil {
		return "", "", fmt.Errorf("invalid month %q: %w", month, err)
	}
	return t.Format("2006-01-02"), t.AddDate(0, 1, 0).Format("2006-01-02"), nil
}
