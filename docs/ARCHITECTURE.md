# NetPulse architecture

## Overview

NetPulse is a single Go binary with an embedded Fyne desktop UI and a local
SQLite database. It is split into four layers:

```
platform collector  ──►  service  ──►  store (SQLite)  ──►  Fyne UI
(ETW / eBPF / nettop)    resolve,      daily app +          dashboard, reports,
                         aggregate,    daily remote-IP      charts, tray
                         live rates,   counters
                         alerts
```

The UI never talks to an OS collector directly. This keeps platform code small
and lets the aggregation, rate, alert and report logic be tested on any OS.

## Package layout

| Path | Responsibility |
|------|----------------|
| `cmd/netpulse` | CLI flags, data directory, single-instance lock, error dialog, process lifecycle. |
| `internal/collector` | `Collector` interface, platform selection, fallback collector, Windows ETW, Linux eBPF, macOS nettop parser, embedded eBPF bindings. |
| `internal/collector/bpf` | C source and minimal fallback vmlinux header for the Linux eBPF program. |
| `internal/model` | `Delta` (collector output) and app-name helpers. |
| `internal/service` | PID→application resolution, daily/endpoint aggregation, live 90-second rates, batched SQLite flush, monthly cap alerts, pruning. |
| `internal/store` | Pure-Go SQLite (`modernc.org/sqlite`) schema and queries. |
| `internal/report` | Pure functions for sorting/filtering apps, aggregating endpoint rows by remote IP, top IP per app, and CSV export. |
| `internal/config` | Versioned JSON preferences. |
| `internal/format` | Human-readable decimal bytes, rates, day/month labels. |
| `internal/autostart` | Per-user launch-at-login implementations for Windows, Linux/BSD and macOS. |
| `internal/ui` | Fyne app: custom theme, sidebar, pages, charts, tray, dialogs, notification wiring. |
| `internal/assets` | Embedded PNG app/tray icon (SVG source also kept). |
| `internal/version` | Build version metadata injected by ldflags. |

## Collector contract

```go
type Collector interface {
    Start(ctx context.Context, emit EmitFunc) error
    Status() Status
}
```

Collectors emit batches of `model.Delta`:

```go
type Delta struct {
    PID        int32
    App, Path  string // explicit identity for fallback collectors
    RemoteIP   string
    RemotePort uint16
    Protocol   string // TCP or UDP
    RxBytes    int64
    TxBytes    int64
}
```

`Start` blocks until the context is cancelled. If per-process tracing fails,
platform collectors fall back to system-wide interface counters through
gopsutil and emit one delta per interval for `System (unattributed)`. The
fallback is visible in the header badge, Overview banner, sidebar and Settings,
so users are never misled into thinking per-app data is zero.

The service restarts a collector that returns unexpectedly (with a three-second
delay). On shutdown it waits for the collector, flushes pending counters, and
then returns.

## Per-platform collection

### Windows: ETW

`collector_windows.go` creates a real-time ETW session named
`NetPulse-Realtime` and enables `Microsoft-Windows-Kernel-Network` with event
IDs:

- TCPv4: 10 (send), 11 (receive)
- TCPv6: 26 (send), 27 (receive)
- UDPv4: 42 (send), 43 (receive)
- UDPv6: 58 (send), 59 (receive)

`golang-etw` formats each record's `PID`, `size`, `daddr`, `saddr`, `dport`
and `sport` fields. For send events the remote endpoint is `daddr:dport`; for
receive events it is `saddr:sport`. Events are accumulated in memory into
(pid, remote IP, remote port, protocol, direction) buckets and flushed every
sample interval. Retransmit events (14/30) are not counted, so totals track
bytes delivered to/from applications rather than raw link-layer overhead.
An `EventRecordCallback` filters unrelated IDs before TDH property parsing.

Standard users may not have permission to start an ETW trace. In that case
`runWithFallback` switches to interface counters and the error is surfaced.

### Linux amd64: eBPF

`collector/bpf/traffic.bpf.c` attaches kprobes/kretprobes to `tcp_sendmsg`,
`tcp_recvmsg`, `udp_sendmsg` and `udp_recvmsg`:

- Entry probes read the socket's `skc_family`, `skc_daddr` / `skc_v6_daddr`
  and `skc_dport` using CO-RE, storing the remote endpoint in a `pending_flow`
  hash keyed by `pid_tgid`.
- Return probes read the `int` return value. Non-positive values (errors) are
  discarded. Positive byte counts are added to per-CPU LRU hash maps
  (`rx_flows`, `tx_flows`) keyed by (pid_tgid, address, port, family, protocol).
- Unconnected UDP sockets have no remote address; their bytes are still
  attributed to the PID without an endpoint.
- Userspace sums the per-CPU values each poll, diffs against the prior snapshot
  and emits deltas. TCP is required; UDP hooks are optional so TCP still works
  if a kernel hides a UDP symbol.
- If the BPF object cannot be loaded (no privileges, missing BTF, unsupported
  kernel), the collector falls back to interface counters.

Generated bindings (`internal/collector/traffic_x86_bpfel.{go,o}`) are checked
in, so normal builds do not need clang or kernel headers. `scripts/gen-ebpf.sh`
regenerates them from host BTF; in containers without `/sys/kernel/btf/vmlinux`
it compiles against `bpf/vmlinux_min.h`, which mirrors the field names and
x86-64 `pt_regs` layout needed for CO-RE relocations.

Linux non-amd64 currently uses the fallback collector.

### macOS: nettop

`collector_darwin.go` runs:

```
/usr/bin/nettop -P -d -L 0 -x -n -t external -s 1 -J bytes_in,bytes_out
```

`parseNettopCSV` handles the CSV stream, skips the noisy first delta block and
emits one delta per `process.pid` row. The service resolves PIDs to executable
names with gopsutil. nettop's per-process summary does not expose stable remote
peers, so remote-IP attribution is unavailable on macOS in v0.1.0 and the UI
says so explicitly. If nettop cannot start, interface counters are used.

### Fallback: interface counters

gopsutil's per-interface counters are summed (loopback excluded) and diffed each
interval. Counter resets are ignored for that tick rather than recorded as a
negative delta.

## Service aggregation

`service.Service.Process` is called by the collector. While monitoring is paused
it drops deltas completely. Otherwise, for each non-zero delta it:

1. Attributes explicit apps (fallback) or resolves the PID via gopsutil with a
   30-second cache. Display names strip `.exe`, take the executable basename and
   title-case all-lowercase names (`chrome.exe` → `Chrome`). Grouping uses the
   lowercased display name.
2. Adds download/upload bytes to an in-memory daily per-app accumulator keyed
   by local date (`YYYY-MM-DD`) and app key.
3. Normalizes valid remote endpoints (including IPv6) and adds bytes to a
   daily per-app/per-IP/port/protocol accumulator.

A one-second ticker computes throughput from bytes accumulated since the last
tick, appends a point to a 90-point ring buffer, flushes all pending
accumulators in one SQLite transaction, and evaluates cap alerts. If a flush
fails, pending data is kept in memory and retried on the next tick. The local
date is evaluated per sample, so traffic around midnight is split across days
without double counting.

Cap alerts fire at 80% and 100% of the configured monthly cap, once per
threshold per month per cap value. The callback sends a Fyne desktop
notification from the UI layer.

## SQLite schema

```sql
CREATE TABLE usage_daily (
    day          TEXT    NOT NULL, -- local YYYY-MM-DD
    app_key      TEXT    NOT NULL, -- lowercase display name
    app_name     TEXT    NOT NULL,
    path         TEXT    NOT NULL DEFAULT '',
    rx_bytes     INTEGER NOT NULL DEFAULT 0,
    tx_bytes     INTEGER NOT NULL DEFAULT 0,
    updated_at   INTEGER NOT NULL DEFAULT (strftime('%s','now')),
    PRIMARY KEY (day, app_key)
) WITHOUT ROWID;

CREATE TABLE usage_endpoint_daily (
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
```

Writes use upserts inside one transaction with WAL mode, `synchronous=NORMAL`
and a five-second busy timeout. A single connection is used; the service and UI
share the same `*store.Store` and SQLite allows reads while no write
transaction is active.

Daily reports query the first table; monthly reports aggregate a date range
(`day >= first AND day < next-month-first`) so the primary-key index is used.
Remote-IP ranking rows come only from the endpoint table; traffic without a
known endpoint still contributes to app totals. Per-IP UI rows are aggregated
across apps, ports and protocols by `internal/report`.

## UI architecture

- **Threading:** Fyne objects are touched only on the Fyne main thread. A
  background ticker calls `fyne.Do` once per second; alert callbacks also hop
  via `fyne.Do`.
- **Rebuild on theme change:** pages are cheap to construct, so switching theme
  updates the Fyne theme and reconstructs pages and palette-dependent canvas
  colours. Service state and the current page are preserved; page-local filters
  reset.
- **Tray:** the desktop app extension gets a PNG tray icon and a menu with Open,
  Today's total, Top IP, Pause/Resume and Quit. `SetSystemTrayWindow` lets a
  left click restore the window where supported. Closing hides the window when
  "Close window to the system tray" is enabled; otherwise it quits.
- **Theme:** the default Light theme uses the paper/obsidian design system:
  `#fafafa` canvas, `#ffffff` cards, `#ebebeb` hairlines, `#171717` type and
  primary actions, terminal green `#297a3a` for live/upload accents, 6px card
  and button radii, full-radius pills, a five-stop spectrum gradient strip at
  the top of the main area, and bundled Geist Sans/Mono typography. Dark mode
  is the obsidian inversion of the same tokens; System follows the desktop.
- **Charts:** custom Fyne widgets (`rateChart` with canvas.Line, `monthChart`
  with canvas.Rectangles, `thinBar`, and `spectrumStrip` with LinearGradient
  segments). No charting dependency is required.
- **Radius vocabulary:** cards, row cards, inputs, buttons and chart panels use
  6px; bars use 2px; status pills use full radius. Keep new surfaces consistent
  with these tokens rather than reintroducing the earlier large-radius dark
  dashboard look.
- **Capacity:** lists are built as vertical boxes inside a scroll container and
  refreshed with the page. Search/sort controls are not recreated during refresh,
  so typing and scroll state remain stable. The data model stores compact
  aggregates, not per-packet history.

## Data locations

The data directory is the user config directory joined with `netpulse`:

- Windows: `%APPDATA%\netpulse`
- macOS: `~/Library/Application Support/netpulse`
- Linux/BSD: `${XDG_CONFIG_HOME:-~/.config}/netpulse`

Override with `--data-dir PATH` or `NETPULSE_DATA_DIR`. It contains
`netpulse.db`, `config.json` and `netpulse.lock`.

## Failure handling

- **Corrupt config:** backed up as `config.json.corrupt-<timestamp>` and defaults
  are used.
- **Second instance:** a cross-process file lock (`gofrs/flock`) prevents double
  counting; a small Fyne dialog tells the user to use the existing tray icon.
- **Collector permissions:** fallback with explicit limited-mode UI and details.
- **SQLite flush failure:** pending counters stay in memory and retry; errors
  are logged.
- **Pruning:** runs on startup and when retention changes, deleting days strictly
  older than the cutoff; today and the preceding `retentionDays-1` days remain.
