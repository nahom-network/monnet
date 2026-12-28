# monnet architecture

## Overview

monnet is a single Go binary with an embedded **Wails v2** desktop shell and a
**React + Vite** frontend compiled into static assets. A local SQLite database
stores history. It is split into four layers:

```
platform collector  ──►  service  ──►  store (SQLite)  ──►  internal/desktop
(ETW / eBPF / nettop)    resolve,      daily app +          Wails bindings, tray,
                         aggregate,    daily remote-IP      notifications, files
                         live rates,   counters                    │
                         alerts                                    ▼ JSON RPC + events
                                                           frontend (React 19, Vite,
                                                           Tailwind v4, shadcn/ui)
```

The UI never talks to an OS collector directly. Core packages (`collector`,
`service`, `store`, `report`, `config`, `format`, `model`) know nothing about
Wails, React or any desktop toolkit, so they stay headless and testable on any
OS. Only `internal/desktop` and the root `main.go` import Wails.

## Package layout

| Path | Responsibility |
|------|----------------|
| `main.go` (repo root) | CLI flags (`--version`, `--minimized`, `--data-dir`), data directory resolution (`MONNET_DATA_DIR`, legacy `NETPULSE_DATA_DIR`), legacy `netpulse` → `monnet` data migration, single-instance lock (`monnet.lock`), corrupt-config recovery, SQLite/service bootstrap, Wails entry point and `//go:embed all:frontend/dist`. |
| `already_{windows,darwin,other}.go` | Native "monnet is already running" message box/dialog per OS (Win32 `MessageBoxW`, `osascript`, `zenity`/`kdialog`/`xmessage`). |
| `internal/desktop/app.go` | Wails lifecycle hooks (`OnStartup`, `OnDomReady`, `OnBeforeClose`, `OnShutdown`), one-second UI ticker, alert wiring, energye/systray tray, desktop notifications, native theme. |
| `internal/desktop/bindings.go` | Exported Wails RPC methods (`Get*`, `Set*`, `Apply*`, `Export*CSV`), native save dialog integration, config mutation validation. |
| `internal/desktop/view.go` | JSON DTOs (camelCase tags) and pure view-model builders (`capView`, `appRowViews`, `remoteRowViews`, status mapping). |
| `internal/desktop/view_test.go` | Unit tests for cap state, order clamping, mode labels, row views and RPC query behavior against a temporary SQLite store. |
| `internal/desktop/tray_start_*.go` | Platform dispatch for tray setup: Cocoa main-queue scheduling on macOS (`dispatch_async_f`), goroutine startup on Linux/Windows. |
| `frontend/` | React 19 + TypeScript + Vite 8 + Tailwind CSS v4 + shadcn/ui (Radix primitives, CVA) app managed with pnpm. |
| `frontend/src/App.tsx` | Bootstrap loading, `Workspace` state (page, config, tick, per-page filters), theme application, event listeners, layout. |
| `frontend/src/pages/` | Overview, Daily, Monthly, Remotes and Settings pages. |
| `frontend/src/components/` | Sidebar, PageHeader, StatCard, CapCard, charts, row renderers, Segmented, EmptyState, Skeleton, `ui/` primitives. |
| `frontend/src/lib/` | `api.ts` typed wrapper over generated bindings, formatters, status helpers, navigation metadata. |
| `frontend/wailsjs/` | Generated JS/TS bindings and Wails browser runtime (committed). |
| `frontend/dist/` | Vite production build embedded into the Go binary (committed; CI checks it is in sync). |
| `internal/collector` | `Collector` interface, platform selection, fallback collector, Windows ETW, Linux eBPF, macOS nettop parser, embedded eBPF bindings. |
| `internal/collector/bpf` | C source and minimal fallback vmlinux header for the Linux eBPF program. |
| `internal/model` | `Delta` (collector output) and app-name helpers. |
| `internal/service` | PID→application resolution, daily/endpoint aggregation, live 90-second rates, batched SQLite flush, monthly cap alerts, pruning. |
| `internal/store` | Pure-Go SQLite (`modernc.org/sqlite`) schema and queries, including the `remote_domains` domain cache. |
| `internal/report` | Pure functions for sorting/filtering apps, aggregating endpoint rows by remote IP, top IP per app, and CSV export (remote-IP CSV includes a `domains` column). |
| `internal/domains` | Passive domain attribution: `Manager` cache/lifecycle, pure packet parsers (DNS answers, TLS ClientHello SNI, HTTP Host, TCP reassembly), Windows DNS-Client ETW backend and Linux AF_PACKET capture backend. |
| `internal/config` | JSON preferences with normalization and atomic writes. |
| `internal/format` | Human-readable decimal bytes, rates, day/month labels. |
| `internal/autostart` | Per-user launch-at-login implementations for Windows, Linux/BSD and macOS. |
| `internal/assets` | Embedded PNG app/tray icon (SVG source also kept). |
| `internal/version` | Build version metadata injected by ldflags. |

## Wails shell

`main.go` embeds `frontend/dist` with `//go:embed all:frontend/dist` and calls
`desktop.Run(opts, webAssets)`, which invokes `wails.Run` with:

- Title `monnet`, 1280×860 default, 1040×700 minimum, `StartHidden` when
  `--minimized` or `start_minimized` is set, background `#fafafa`.
- `AssetServer` serving the embedded Vite build.
- `Bind: []interface{}{app}` exposing `internal/desktop.App` methods under
  `window.go.desktop.App.*`.
- Lifecycle hooks `OnStartup`, `OnDomReady`, `OnBeforeClose`, `OnShutdown`.
- Linux options with `ProgramName: "monnet"`, `WebviewGpuPolicyNever`, and the
  PNG icon; the Linux build uses the `webkit2_41` tag (WebKit2GTK 4.1).

`wails.json` defines the pnpm-based frontend commands and Wails project metadata
(`name: monnet`, `outputfilename: monnet`, `build:dir: build`). `build/`
contains the square app icon and Windows resource templates generated by
`wails build`.

### Lifecycle

- **Startup:** store Wails context; initialize desktop notifications; apply the
  native window theme; start the tray (`RunWithExternalLoop`); configure the
  service cap/alert handler; start the service goroutine and the one-second
  ticker.
- **Close request:** `OnBeforeClose` returns `true` and hides the window when
  `close_to_tray` is enabled and the app is not quitting; the first hide sends a
  one-time "monnet is still running" notification. When close-to-tray is off (or
  quit was requested) it returns `false`.
- **Shutdown:** mark quitting, cancel the run context, wait up to 8 seconds for
  the service to flush, stop the tray, and clean up notification resources
  before the main package closes SQLite.
- **Tray:** energye/systray runs with an external loop. Menu items: Open monnet;
  disabled quick-stat lines for today's combined usage and top remote IP;
  Pause/Resume monitoring; Quit monnet. Left click restores the window on
  Windows/Linux (menu stays on right click); on macOS left click opens the menu.
  Labels refresh on startup and every five ticks. On macOS tray setup is
  dispatched to the Cocoa main queue because AppKit status items must be created
  on the main thread. On Linux the tray uses the StatusNotifier/DBus spec and
  logs a warning if no watcher is running.

### Passive domain capture

Remote IPs and applications are paired with **domain names observed in traffic**
in a dedicated Domain column (`www.google.com +2` when several domains map to
the same IP, with the full list in a tooltip). There is no reverse-DNS lookup.
`internal/domains` owns the feature:

- **Manager (`domain.go`):** maintains an in-memory `IP -> domain -> last seen`
  cache preloaded from `store.DomainCache()`, and persists new observations via
  `store.SaveDomain(ip, port, protocol, domain, seenAt)` into `remote_domains`.
  Observations with port 0/protocol `""` represent IP-wide mappings learned from
  DNS answers; packet-level SNI/Host observations carry the destination port and
  `TCP`. `DomainsForIP` returns unique domains ordered most recently seen first
  (nil when capture is disabled). The manager runs the platform backend in a
  retry loop (`Run`), cancels it when disabled, and exposes `Status()` (mode,
  active, enabled, error) for the UI. `Clear()` drops the in-memory cache after
  `ClearAll` deletes persisted rows.
- **Windows backend (`capture_windows.go`):** enables the built-in
  `Microsoft-Windows-DNS-Client` provider in a real-time ETW session named
  `monnet-Domains` (level `0xff`, MatchAnyKeyword `0` — events 3008/3018 carry
  no keyword bits in the provider manifest, so a non-zero keyword filter
  suppresses them). The record callback keeps only provider GUID
  `{1C95126E-7EEA-49A9-A3FE-A378B03DDB4D}` event IDs `3008` (network query
  completed) and `3018` (cached query completed). Successful events
  (`QueryStatus == 0` / `Status == 0`) yield `QueryName` and a `QueryResults`
  string; `ExtractIPsFromText` scans it for IPv4/IPv6 answers (tolerating
  `type: 5 name: ...` CNAME tokens) and emits one observation per IP. No
  third-party driver is installed. The app manifest requests
  `requireAdministrator`, so Windows launches with a UAC prompt and the ETW
  session has the required privileges.
- **Linux backend (`capture_linux.go`):** opens an `AF_PACKET`/`SOCK_RAW` socket
  bound to all interfaces (`ETH_P_ALL`, 300ms receive timeout, requires root or
  `CAP_NET_RAW`). `PacketInspector` parses Ethernet/VLAN/raw-IP frames:
  - UDP port 53 responses are decoded (names, compression pointers, A/AAAA
    answers) into IP-wide domain observations.
  - TCP payloads feed a bounded per-flow reassembly buffer (in-order sequence
    handling, 16KB cap, 4096-flow cap with stale eviction). The first client
    stream bytes are classified as TLS (`0x16` record, handshake type
    ClientHello across one or more records, SNI extension) or HTTP (known
    method, headers, `Host`). A match emits an observation keyed by destination
    IP/port with protocol `TCP`; a non-match closes the flow so responses are
    not re-parsed. IPv4/IPv6 extension headers and VLAN tags are supported;
    fragmented IP packets and TCP DNS are skipped.
- **Other platforms (`capture_other.go`):** return `ErrUnsupported` (macOS uses
  `nettop` and already lacks remote-IP attribution).
- **Toggle/config:** `config.CaptureDomains` (`capture_domains`, default true;
  old configs without it keep the default). `SetCaptureDomains(false)` stops
  the capture backend, hides cached domains immediately and leaves cached rows
  on disk; re-enabling starts the backend again and shows cached/new domains.
  `SetCaptureDomains` and `Status` are exposed through `DomainCaptureView` in
  `Bootstrap`, `TickView` and `SettingsData`.

RPC builders attach `Domains`/`TopIPDomains` through `aggregateRemoteIPs` and
`topEndpointByApp`; these fields are empty while capture is disabled or no
domain has been observed. Frontend tables render a dedicated Domain column with
the primary domain plus `+N` (full list in a title tooltip), compact
Overview/Monthly lists and top-IP cards label the domain separately, search
matches domains (`report.FilterRemoteIPs`), and the remote-IP CSV writes a
`domains` column (semicolon-separated) after `remote_ip`.

### Ticker and events

Every second the ticker emits the Wails event `monnet:tick` with a `TickView`:

```json
{
  "live": { "rxPerSec": 0, "txPerSec": 0, "paused": false, "history": [{"rx":0,"tx":0}], "peak": 0 },
  "status": { "mode": "...", "detail": "...", "limited": false, "error": "", "state": "live", "stateLabel": "Live", "sidebarText": "Live", "shortMode": "Windows ETW", "note": "..." },
  "paused": false
}
```

The frontend updates the header, sidebar collector card and live chart from the
tick, and the active page refetches its RPC data on each tick while visible. A
`document.visibilityState === "hidden"` guard in `App.tsx` stops applying ticks
when the window is hidden to the tray, avoiding needless webview work and IPC
while the Go collector continues recording; the next tick after reopening
refreshes everything.

Cap alerts are produced by `service.checkAlerts` and delivered to
`App.handleAlert`, which sends a native desktop notification through Wails
runtime notifications and emits `monnet:alert` with level, month, used/cap bytes
and title/body. The frontend listens for the event and shows a Sonner toast.

### Bound RPC methods

All frontend data access goes through `frontend/src/lib/api.ts`, which imports
the generated `frontend/wailsjs/go/desktop/App.js` functions. JSON field names
are camelCase via struct tags in `view.go`.

| Method | Purpose |
|--------|---------|
| `GetBootstrap()` | Version, config, collector status, live snapshot, paths, platform, today's day/month keys and sort-order labels. |
| `GetOverview()` | Today's summary, top 5 apps (with top-IP domains), top 5 remote IPs (with domains), app/remote counts, current-month total, cap view and domain-capture status. |
| `GetDaily(day, query, order)` | Daily summary, top IP + domains, filtered/sorted app rows with top-IP domains, app counts, previous/next availability and label. |
| `GetMonthly(month, query, order)` | Monthly summary, average, all daily points (one per calendar day), filtered/sorted app rows, top 5 remote IPs, cap view. |
| `GetRemotes(period, query, mostFirst)` | `today`/`month` leaderboard with period totals, attributed share, unique IP count, top IP+domains and filtered rows (search covers IP, domain, app, port and protocol). |
| `GetSettings()` | Config, status, paths, autostart path, platform, version and domain-capture status. |
| `SetPaused(paused)` | Pauses/resumes ingestion and returns a fresh `TickView`. |
| `SetCloseToTray(enabled)`, `SetStartMinimized(enabled)`, `SetTheme(theme)`, `SetLaunchAtLogin(enabled)` | Validate/persist individual preferences and return the new `ConfigView`. `SetLaunchAtLogin` updates the OS autostart entry first. `SetTheme` also updates the native Wails window theme. |
| `ApplyMonthlyCap(gb)`, `ApplyRetention(days)` | Validate input, persist config, update service cap or prune history, and return `ActionResult{ok, message, config}`. |
| `ClearHistory()` | Destroys all usage rows, pending counters and cached domains (and clears the in-memory domain manager), returning `ActionResult`. |
| `ExportDailyCSV(day, order)`, `ExportMonthlyCSV(month, order)`, `ExportRemotesCSV(period, mostFirst)` | Open a native Wails save dialog, write the CSV to the chosen path and return `ExportResult{ok, canceled, path, message}`. |

Mutations are serialized with `App.mu` where they touch config; the service owns
its own locks for traffic state. Query methods read directly from SQLite (one
connection, WAL mode) and never mutate service state.

### Desktop notifications and dialogs

- Notifications use `wailsruntime.InitializeNotifications` at startup and
  `SendNotification` for cap thresholds and the one-time close-to-tray hint. If
  the OS notification service is unavailable, the first failure is logged and
  the in-app alert toast/header state still communicates the event.
- CSV export and the clear-history flow use a native save dialog plus the
  AlertDialog component in React; errors are returned to the frontend and
  surfaced as toasts or inline feedback.
- The single-instance guard remains an OS file lock (`gofrs/flock`) in `main.go`
  so it works even if the UI toolkit cannot initialize. A second instance shows a
  native OS dialog rather than starting Wails.

## Frontend architecture

- **Stack:** React 19, TypeScript (strict), Vite 8, Tailwind CSS v4 (`@theme`
  inline tokens and `@custom-variant dark`), shadcn/ui-style components built on
  Radix primitives with CVA, lucide-react icons, and Sonner toasts. pnpm is the
  only package manager (`packageManager` pinned in `frontend/package.json`).
- **State:** `App.tsx` loads `GetBootstrap` once (showing a branded loading/error
  screen), then mounts `Workspace`. Workspace owns the current page, config,
  live tick, system-dark preference and per-page UI state (selected day/month,
  search text, sort order, remote period/direction). This preserves filters when
  navigating between pages for the life of the process. Domain fields update
  naturally on the next tick/query once capture learns a mapping; Settings
  exposes the `captureDomains` switch and shows the Domain capture backend
  status/error from the tick.
- **Data loading:** `hooks/useBackendData.ts` runs an RPC loader whenever its
  dependency array changes (each tick or filter change), ignores stale responses
  via a sequence counter, keeps previous data while refreshing, and exposes
  `reload()` for error retry. Failed initial loads render a retry card; errors
  after data exists do not blank the page.
- **Resizable tables:** `components/ResizableTable.tsx` provides a context
  Provider holding per-column relative widths, a grid-template string and
  pointer-drag handlers. The daily/monthly application table and Remote IPs
  leaderboard render both headers and rows with the same template; the fixed
  `#` row-number track is not draggable. Widths persist in `localStorage`
  (`monnet.table.<key>.columns.v1`), double-click resets a column, and columns
  hidden by the 1240px/1100px breakpoints are removed from the template too.
- **Theme:** stored in config as `light`, `dark` or `system`. `Workspace` toggles
  the `dark` class on `<html>` based on config plus `prefers-color-scheme` (with
  a live media-query listener); Go also calls `WindowSetLightTheme` /
  `WindowSetDarkTheme` / `WindowSetSystemDefaultTheme` so native chrome follows.
  All colors are CSS custom properties, so charts and tables update without
  remounting.
- **Charts:** hand-built SVG components in `components/charts.tsx`. `LiveChart`
  lays samples on a fixed 90-slot timeline, draws download/upload polylines plus
  a faint download area, and renders hover crosshair/dots/tooltip with HTML
  overlays positioned by percentage. `MonthChart` draws stacked top-rounded
  paths for every day of the month, highlights the hovered day column and shows
  a tooltip with date and directional totals. Both use `vector-effect:
  non-scaling-stroke` so strokes remain crisp when the window resizes.
- **Icons/branding:** the brand mark is an inline SVG component using
  `currentColor`-equivalent CSS variables (obsidian square in light, paper
  square in dark, terminal-green endpoint dot) so it inverts automatically. It is
  also the source for `internal/assets/icon.png` and `build/appicon.png`.
- **Formatting:** `lib/format.ts` mirrors the Go decimal byte/rate formatting and
  adds local calendar helpers, percentage formatting, labels and monograms so the
  UI and exports agree.
- **Accessibility:** Radix primitives provide focus management for menus and
  dialogs; search fields, selects, switches and inputs have labels/aria
  attributes; status and cap states are always written as text as well as color.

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
`monnet-Realtime` and enables `Microsoft-Windows-Kernel-Network` with event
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
peers, so remote-IP attribution is unavailable on macOS and the UI says so
explicitly. If nettop cannot start, interface counters are used.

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
threshold per month per cap value. The callback is owned by `internal/desktop`,
which sends the desktop notification and frontend event described above.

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

CREATE TABLE remote_domains (
    remote_ip    TEXT    NOT NULL,
    remote_port  INTEGER NOT NULL DEFAULT 0,   -- 0 + empty protocol = IP-wide DNS mapping
    protocol     TEXT    NOT NULL DEFAULT '',
    domain       TEXT    NOT NULL,
    last_seen    INTEGER NOT NULL DEFAULT 0,   -- Unix seconds
    seen_count   INTEGER NOT NULL DEFAULT 1,
    PRIMARY KEY (remote_ip, remote_port, protocol, domain)
) WITHOUT ROWID;
```

Writes use upserts inside one transaction with WAL mode, `synchronous=NORMAL`
and a five-second busy timeout. A single connection is used; the service and
desktop RPC layer share the same `*store.Store`. Readers run between flush
transactions, so queries never see a half-written batch.

Daily reports query the first table; monthly reports aggregate a date range
(`day >= first AND day < next-month-first`) so the primary-key index is used.
Remote-IP ranking rows come only from the endpoint table; traffic without a
known endpoint still contributes to app totals. Per-IP UI rows are aggregated
across apps, ports and protocols by `internal/report`.

## Data locations

The data directory is the user config directory joined with `monnet`:

- Windows: `%APPDATA%\monnet`
- macOS: `~/Library/Application Support/monnet`
- Linux/BSD: `${XDG_CONFIG_HOME:-~/.config}/monnet`

Override with `--data-dir PATH` or `MONNET_DATA_DIR` (legacy `NETPULSE_DATA_DIR`
is still accepted). It contains `monnet.db` (including the `remote_domains`
domain cache), `config.json` and `monnet.lock`. Wails' WebView2 user data lives
in the toolkit's own per-user location; monnet stores no usage data there.

Releases up to v0.2.0 used a `netpulse` directory and `netpulse.db`. On first
launch, `main.go` copies `config.json`, the database and any WAL/SHM sidecars
from that legacy layout into `monnet` without overwriting existing destination
files; the old files are left untouched as a fallback.

## Build, packaging and generated files

- **Linux:** cgo required; build tag `webkit2_41` selects WebKit2GTK 4.1 +
  libsoup 3.0 (`gcc pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev
  libsoup-3.0-dev`).
- **Windows:** Wails' Windows frontend and the tray library are pure Go; the exe
  builds with `CGO_ENABLED=0 -tags "desktop,production" -ldflags "-H=windowsgui"`.
  `wails build` additionally embeds the icon, manifest and version resource from
  `build/` and `wails.json`. `build/windows/wails.exe.manifest` requests
  `requireAdministrator` so Windows releases show a UAC prompt and ETW
  Kernel-Network + DNS-Client capture run elevated. Direct `go build` without
  the Wails packager omits that manifest; releases use `wails build`.
- **macOS:** cgo required (Cocoa/WebKit); Wails CLI sets the deployment target
  and UniformTypeIdentifiers framework. The release workflow builds a raw
  arm64 binary with `-nopackage` to match the existing asset layout.
- **Embedded assets:** `frontend/dist` is built by Vite and committed so plain Go
  builds work without Node. CI rebuilds it and fails if the committed output is
  stale.
- **Bindings:** `frontend/wailsjs` is generated by `wails generate module` (or
  `wails build`) and committed. Mock-free builds do not need the Wails CLI.

## Failure handling

- **Legacy data:** v0.2.0 and earlier `netpulse` files are copied once into the
  `monnet` layout (default profile directory or an explicit `--data-dir` that
  still contains `netpulse.db`); copy errors are logged and startup continues.
- **Corrupt config:** backed up as `config.json.corrupt-<timestamp>` and defaults
  are used.
- **Second instance:** a cross-process file lock (`gofrs/flock`) prevents double
  counting; a native OS dialog tells the user to use the existing tray icon.
- **Collector permissions:** fallback with explicit limited-mode UI and details.
- **SQLite flush failure:** pending counters stay in memory and retry; errors
  are logged.
- **Pruning:** runs on startup and when retention changes, deleting days strictly
  older than the cutoff; today and the preceding `retentionDays-1` days remain.
- **Notification service unavailable:** logged once; in-app alert toast and
  status still work.
- **Domain capture unavailable/denied:** capture errors are surfaced in
  Settings' Domain capture status and retried every 15 seconds (except
  unsupported platforms, which wait for a config change). Traffic monitoring and
  IP attribution continue unaffected; domains are simply blank.
- **Packet parser safety:** all packet/DNS/TLS/HTTP parsing uses bounds-checked
  slices or explicit length checks, bounded flow counts and 16KB flow buffers;
  malformed traffic is ignored without panicking.
- **Frontend RPC failure:** page-level retry card on initial load; existing data
  is kept during transient refresh errors so the UI does not flash empty.
