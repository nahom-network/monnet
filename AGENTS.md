# AGENTS.md — engineering guide for monnet

This file is for AI coding agents and new contributors working in this
repository. Read it before making changes.

## What this project is

**Naming:** everything user-facing is `monnet`: window title and wordmark,
repository slug, Go module (`github.com/nahom-network/monnet`), binary and
release assets, data directory (`.../monnet`), SQLite database (`monnet.db`) and
lock file (`monnet.lock`). Releases up to v0.2.0 used the legacy `netpulse`
slug. `main.go` (`migrateLegacyData`) copies an existing `netpulse` data
directory/DB into the `monnet` layout on first launch, and
`NETPULSE_DATA_DIR` remains a supported legacy env alias. Do not reintroduce
`netpulse` in new user-facing names; keep migration code clearly marked as
legacy.

monnet is a cross-platform desktop network activity monitor with a **Go
backend** and a **React + Vite frontend** rendered in a native **Wails v2**
webview. The UI uses Tailwind CSS v4, shadcn/ui-style Radix primitives and pnpm.
It runs in the system tray, records download and upload bytes per application
(and, where the OS collector supports it, per remote IP/port/protocol), stores
daily history in local SQLite, and exposes overview, daily, monthly, remote-IP
and settings pages.

The feature contract is [docs/FEATURES.md](docs/FEATURES.md). The architecture
is [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md). The visual rules are
[docs/DESIGN.md](docs/DESIGN.md).

## Golden rules

- **Never commit secrets, tokens, real user data or generated local databases.**
- **Keep the app local-only.** Do not add telemetry, analytics, auto-updaters
  that phone home, remote fonts/scripts/CDNs, or network calls from the app
  itself without an explicit product decision and docs/privacy update. Domain
  attribution is capture-based, never reverse DNS: Windows uses the built-in
  DNS-Client ETW provider (`internal/domains/capture_windows.go`), Linux uses an
  AF_PACKET raw socket for DNS answers, TLS ClientHello SNI and HTTP Host
  (`capture_linux.go`). Packet contents may be inspected transiently to extract
  domains but must never be persisted or transmitted; docs must not claim "no
  packet payload" inspection. Controlled by `capture_domains`.
- **Do not silently degrade.** If a collector cannot start, use the fallback
  and surface the limited mode in `Collector.Status()` and the UI.
- **Cross-platform is required.** Any change under `internal/collector`,
  `internal/autostart`, `internal/desktop` or the root entry point must keep
  `windows`, `linux` and `darwin` builds compiling. Use build tags and shared
  interfaces instead of runtime OS switches for platform code.
- **Respect the layering.** `internal/service`, `store`, `collector`, `report`,
  `config`, `format` and `model` must stay UI-independent (no Wails, no
  desktop imports) and unit-testable. Only `internal/desktop` and root
  `main.go` import Wails. All frontend RPC goes through `frontend/src/lib/api.ts`.
- **Keep generated artifacts in sync.** Run `wails generate module` after
  changing exported RPC methods/DTOs and commit `frontend/wailsjs/`. Run
  `pnpm --dir frontend build` after UI changes and commit `frontend/dist/`
  (CI checks that the committed dist matches a fresh build).
- **Keep checked-in eBPF generated files in sync** with
  `internal/collector/bpf/traffic.bpf.c`. Run `./scripts/gen-ebpf.sh` after any
  BPF C change and commit both `traffic_x86_bpfel.go` and `.o`.
- **Follow the monochrome design system** in `frontend/src/index.css` and
  `docs/DESIGN.md`. Do not add chromatic colors, drop shadows, or heavier
  headline weights.

## Common commands

```bash
pnpm --dir frontend install --frozen-lockfile
pnpm --dir frontend build       # tsc + Vite -> frontend/dist
pnpm --dir frontend dev         # Vite in browser (no RPC)
wails dev -tags webkit2_41      # live-reloading desktop app
wails build -tags webkit2_41    # build/bin/monnet
wails generate module           # regenerate frontend/wailsjs bindings
make build                      # frontend + Linux binary -> bin/monnet
make run                        # frontend + run with /tmp/monnet-dev
go test ./...                   # all unit tests
go test -race ./internal/collector ./internal/config ./internal/format \
  ./internal/model ./internal/report ./internal/service ./internal/store \
  ./internal/desktop ./internal/domains
go vet ./...
./scripts/gen-ebpf.sh           # regenerate eBPF bindings (needs clang/bpftool)
```

Linux build prerequisites (Debian/Ubuntu):
`gcc pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev libsoup-3.0-dev`, plus Go
1.27.5, Node 22+, pnpm 12+ and the Wails CLI (`go install
github.com/wailsapp/wails/v2/cmd/wails@v2.17.5`). Linux cgo builds must use the
`webkit2_41` tag together with `desktop,production`. Windows Wails builds are
pure Go (`CGO_ENABLED=0 -tags "desktop,production"`); no MinGW is required.
macOS needs Xcode Command Line Tools (Cocoa/WebKit cgo).

## Architecture at a glance

```
main.go (CLI, flock, config/store/service bootstrap, //go:embed frontend/dist)
   └─ desktop.Run(opts, webAssets) -> wails.Run(...)
internal/desktop
   ├─ Wails lifecycle hooks, tray (energye/systray), notifications, native theme
   ├─ exported RPC methods (bindings.go) + JSON DTOs/view builders (view.go)
   └─ one-second ticker -> monnet:tick event; cap alerts -> notify + monnet:alert
frontend (React 19 + Vite + TS + Tailwind v4 + shadcn/ui + Radix + sonner)
   ├─ App.tsx / Workspace: bootstrap, config, tick state, theme, page state
   ├─ hooks/useBackendData.ts: refetch on tick/filter change, ignore stale replies
   ├─ pages: Overview, Daily, Monthly, Remotes, Settings
   └─ components: Sidebar, PageHeader, charts (custom SVG), rows, CapCard, ui/*
collector (ETW / eBPF / nettop / interface fallback)
   └─ emits []model.Delta every sample interval
service
   ├─ resolves PID → app name/path (gopsutil, 30s cache)
   ├─ aggregates in memory by (local day, app) and (local day, app, IP, port, proto)
   ├─ 1s tick: live rates + 90-point history → Flush() → checkAlerts()
   └─ writes batches via store.AddUsage() (one SQLite transaction)
store (pure-Go modernc SQLite, WAL; usage tables + remote_domains cache)
report (pure functions: sorting/filtering, remote-IP aggregation, CSV)
internal/domains (passive DNS + SNI/Host capture, parsers, domain cache)
```

Key types:

- `model.Delta` — collector output; either a resolved `App`/`Path` (fallback,
  `System (unattributed)`) or a `PID` for the service to resolve, plus optional
  remote endpoint and upload/download bytes.
- `service.Service` — owns all in-memory pending counters and live rates.
  `Process` is safe to call from collector goroutines. Pause drops deltas.
- `store.Store` — owns schema and queries. Day format is local `YYYY-MM-DD`;
  month format is `YYYY-MM`. Table schemas are in `store.go` and
  `docs/ARCHITECTURE.md`.
- `collector.Collector` — `Start(ctx, emit) error` blocks until cancellation or
  fatal failure; `Status()` reports current mode, detail, limitation and error.
- `desktop.App` — owns Wails lifecycle, config mutations, tray, notifications and
  RPC methods. DTOs in `view.go` use camelCase JSON tags; frontend types mirror
  them in `frontend/src/lib/api.ts`. It also owns a `domains.Manager`, which
  attaches cached domains to remote rows/top-IP fields when
  `config.CaptureDomains` is enabled and exposes capture status in
  `Bootstrap`/`TickView`/`SettingsData`.
- `domains.Manager` (`internal/domains/domain.go`) — in-memory IP→domains cache
  preloaded from `store.DomainCache()`, persisted through `store.SaveDomain()`
  into `remote_domains`, and a `Run(ctx)` loop that starts/retries the platform
  capture backend and cancels it when disabled. `DomainsForIP(ip)` returns unique
  domains newest-first. `Clear()` drops memory after `ClearAll`. Observations
  with port 0/protocol `""` are IP-wide DNS mappings; SNI/Host observations use
  the remote destination IP/port and protocol `TCP`.
- `domains.PacketInspector` (`internal/domains/packet.go`) — pure packet parsing
  used by the Linux backend and unit tests: Ethernet/VLAN/raw-IP decoding,
  IPv4/IPv6 (+ extension headers), UDP DNS response parsing (A/AAAA,
  compression pointers), TCP first-payload reassembly with bounded buffers and
  flow table, TLS ClientHello SNI parser (multi-record handshake) and HTTP
  request `Host` parser. Malformed input must be ignored safely. `NormalizeDomain`
  strips ports/trailing dots, lowercases, rejects IP literals/single labels and
  validates DNS labels. `ExtractIPsFromText` parses Windows DNS QueryResults
  strings (semicolon/space-separated, tolerating `type: 5 name:` tokens).
- Windows domain backend (`capture_windows.go`) — real-time ETW session
  `monnet-Domains`, provider `Microsoft-Windows-DNS-Client` level `0xff`,
  MatchAnyKeyword `0` (events 3008/3018 have no keyword bits in the manifest;
  a non-zero keyword filter suppresses them), filters provider GUID
  `{1C95126E-7EEA-49A9-A3FE-A378B03DDB4D}` + events 3008 (network query
  completed) and 3018 (cached query completed), checks QueryStatus/Status==0,
  emits QueryResults IPs for QueryName. No third-party driver. The Windows
  manifest (`build/windows/wails.exe.manifest`) requests `requireAdministrator`,
  so release builds trigger UAC and ETW has privileges.
- Linux domain backend (`capture_linux.go`) — `AF_PACKET`/`SOCK_RAW` bound to all
  interfaces (`ETH_P_ALL`, 300ms receive timeout), requires root or
  `CAP_NET_RAW`; feeds captured frames into `PacketInspector`. macOS/other
  platforms return `ErrUnsupported` (nettop does not expose remote peers or
  payloads).

## Platform collector notes

### Windows (`collector_windows.go`)

- Real-time ETW session `monnet-Realtime`, provider
  `Microsoft-Windows-Kernel-Network`, IDs 10/11 (TCPv4), 26/27 (TCPv6),
  42/43 (UDPv4), 58/59 (UDPv6). Fields are strings formatted by TDH; parse
  `PID`, `size`, `daddr`, `saddr`, `dport`, `sport`.
- Remote endpoint: outbound = `daddr:dport`, inbound = `saddr:sport`.
- Retransmit IDs 14/30 are intentionally not counted.
- Design uses `golang-etw`; keep cross-compilation working with
  `GOOS=windows CGO_ENABLED=0 go build ./internal/collector`.
- If ETW fails (usually access denied), `runWithFallback` reports limited mode.

### Linux amd64 (`collector_linux_amd64.go` + `bpf/traffic.bpf.c`)

- eBPF kprobes capture socket remote endpoint on entry; kretprobes add the
  positive `int` return value (cast to `int` before checking `<= 0` — kernel
  functions return `int`, upper 32 bits of RAX are not a sign extension).
- Maps: `pending_flow` (HASH, pid_tgid → flow info), `rx_flows`, `tx_flows`
  (LRU_PERCPU_HASH, 32-byte key). Key includes `pid_tgid`, 16-byte address,
  big-endian port bytes, family, IP protocol (6 TCP / 17 UDP) and padding.
- Userspace diffs cumulative map values against the previous snapshot. On
  iteration error, discard that map's sample and do NOT advance its snapshot.
- IPv4 addresses are decoded low-byte-first from the u32 as stored in BPF memory;
  IPv6 words are serialized little-endian back to 16 bytes.
- `skc_dport` is network byte order; convert with `bits.ReverseBytes16` after
  reading the BPF key on little-endian hosts before displaying ports.
- Unconnected UDP and family 0 keys are still counted for the PID without an
  endpoint.
- Requires root or `CAP_BPF`+`CAP_PERFMON` and kernel BTF; otherwise fallback.
- `traffic_x86_bpfel.go` has build constraint `386 || amd64`; the collector
  implementation is `linux && amd64`, and `collector_linux_other.go` uses the
  fallback for other Linux arches.
- BPF C lives in `internal/collector/bpf/` (not directly in the Go package, so
  `go build` does not treat it as a cgo file). `vmlinux_min.h` is only for
  compile-time BTF generation when host BTF is unavailable; CO-RE resolves real
  offsets at load time.

### macOS (`collector_darwin.go`, `nettop_parse.go`)

- Runs `/usr/bin/nettop -P -d -L 0 -x -n -t external -s 1 -J bytes_in,bytes_out`
  and parses CSV blocks, skipping the noisy first block.
- PID is the suffix after the last `.` in the first column. The service resolves
  the PID to an app name.
- nettop does not expose stable remote peers; remote IPs are not attributed on
  macOS. Keep the UI/docs honest about this.
- `parseNettopCSV` is platform-independent and tested on Linux.

### Fallback (`fallback.go`)

- Uses gopsutil interface counters, sums non-loopback interfaces, emits
  `System (unattributed)`. Counter resets are ignored for that tick.
- Never remove the fallback or hide limited mode; it is a core reliability and
  honesty feature.

## Desktop and frontend notes

- **Entry point:** `main.go` resolves the data dir, takes the `gofrs/flock` lock,
  loads/recover config, opens SQLite, creates the service, prunes, then calls
  `desktop.Run`. `already_windows.go` / `already_darwin.go` /
  `already_other.go` show the native second-instance message.
- **Wails lifecycle (`internal/desktop/app.go`):** `startup` stores the Wails
  context, initializes notifications, applies the native theme, starts the tray,
  and starts the service + ticker. `beforeClose` hides and returns `true` when
  `close_to_tray` is enabled and not quitting; the first hide sends the "still
  running" notification. `shutdown` cancels the run context, waits up to 8s for
  the service flush, stops the tray and cleans up notifications. Tray quit sets
  `quitting` then calls `runtime.Quit`; note Wails calls `OnBeforeClose` again
  from `Quit`, so `quitting` must stay true.
- **Tray:** energye/systray with `RunWithExternalLoop`; `onReady` adds menu
  items and callbacks, `refreshTray` updates labels every five ticks. On macOS
  `dispatchTrayStart` (`tray_darwin.go` + `tray_darwin.c`) schedules setup on
  the Cocoa main queue via `dispatch_async_f`; do not start AppKit setup on a
  plain goroutine. Left click on macOS opens the menu; Windows/Linux restore the
  window.
- **RPC:** exported methods on `App` in `internal/desktop/bindings.go` return
  DTOs from `view.go`. Validate config/input and return `ActionResult` for
  expected validation failures rather than panicking. Keep JSON tags camelCase.
  Regenerate `frontend/wailsjs` and commit; `wails generate module` compiles
  with the `bindings` tag and needs `frontend/dist` to exist.
- **Passive domain capture:** `capture_domains` defaults to true (legacy configs
  without it stay true; the old v0.3.0 `resolve_domains` field is ignored).
  `GetOverview`/`GetDaily`/`GetMonthly`/`GetRemotes` attach domains via
  `aggregateRemoteIPs`/`topEndpointByApp`; `SetCaptureDomains` persists the
  toggle, starts/stops the backend (`domains.SetEnabled`/`Wake`) and hides
  cached domains immediately when off. `ExportRemotesCSV` writes a `domains`
  column (semicolon-separated) after `remote_ip`. `report.FilterRemoteIPs`
  matches domains too. RPC handlers only read the in-memory cache; capture runs
  in `domains.Manager.Run`. `ClearHistory` calls `domains.Clear()` and store
  `ClearAll` deletes `remote_domains`.
- **Events:** `monnet:tick` every second carries `{live, status, paused, capture}`;
  `monnet:alert` carries cap alert text/bytes. Event-only payload types are not
  generated by Wails; declare them manually in `frontend/src/lib/api.ts`
  (`TickView`, `AlertView`). Frontend ignores ticks while
  `document.visibilityState === "hidden"` so a hidden-to-tray window does not
  hammer IPC; the next visible tick refreshes.
- **Frontend data flow:** `App.tsx` loads `GetBootstrap` once then mounts
  `Workspace`; Workspace owns page, config, tick, system-dark state, and
  per-page filters/date selection. Pages call `useBackendData` with `[tick,
  filters...]`; the hook ignores stale responses via a sequence counter and
  keeps old data during refresh. Mutations call backend methods and update
  config via `onConfigChange`; Sonner toasts report exports/alerts/errors.
- **Export & dialogs:** CSV export is a Go RPC that opens
  `runtime.SaveFileDialog` and writes the file; the frontend shows toasts for
  complete/cancel/error. Clear history is confirmed with a Radix AlertDialog
  before calling `ClearHistory`. Empty/error states and skeletons live in
  `EmptyState.tsx` / `PageError.tsx` / `Skeleton.tsx`.
- **Charts:** hand-built SVG in `components/charts.tsx` — `LiveChart` (fixed
  90-slot timeline, 1.75px lines, hover crosshair/tooltip, empty-state text) and
  `MonthChart` (stacked daily bars with top-rounded paths, hover tooltip).
  Guard single/empty series; use `vector-effect: non-scaling-stroke`.
- **Domain display:** Remote IP leaderboard rows and daily/monthly app rows have
  a dedicated Domain column (`+N` for additional domains, full list in the
  title, `—` when none). Compact Overview/Monthly rows and top-IP stat cards
  label Domain separately from IP/bytes. Remote IP CSV export includes the
  semicolon-separated `domains` column. Settings shows the Domain capture
  status/error from `TickView.capture`.
- **Resizable tables:** `components/ResizableTable.tsx` supplies the shared
  column-width context and header drag handles. Every table column except `#`
  is resizable; widths persist in `localStorage`, double-click resets a column,
  and responsive breakpoints remove hidden columns from both DOM and grid
  template.
- **Design tokens:** CSS variables in `frontend/src/index.css` for light/dark:
  canvas `#fafafa` / `#111111`, cards `#ffffff` / `#1b1b1b`, hairline `#ebebeb` /
  `#2f2f2f`, foreground `#171717` / `#fafafa`, terminal green `#297a3a` /
  `#5fd17a`. The 2px `.spectrum-strip` gradient sits at the top of the main
  column. No shadows; hairline borders and surface shifts only. `Segmented`
  pill controls are used for theme and Remote IP periods. Dark mode is applied
  by toggling `.dark` on `<html>` from config + `prefers-color-scheme`.
- **Typography:** Geist Sans variable + Geist Mono variable WOFF2 fonts in
  `frontend/src/assets/fonts` (OFL 1.1). Headings/metrics use weight 400–450
  with tight tracking; `.eyebrow`/`.mono` utilities in `index.css` carry mono
  labels and tabular figures.
- **shadcn/ui:** `components/ui/*` are local shadcn-style components (Radix +
  CVA + `cn()` utility), configured by `frontend/components.json`. Prefer adding
  new primitives there via `pnpm dlx shadcn@latest add ...` or consistent manual
  files, and keep color classes token-based.
- **Responsive layout:** `.app-grid` and `.remote-grid` in `index.css` hide
  secondary columns at 1240px and 1100px; min window is 1040×700. Sidebar is
  fixed 232px; page content max-width is 1320px. Keep controls from overflowing
  at minimum size.

## Storage and data semantics

- Results are local-day buckets. `Process` uses `s.now()` (injectable for
  tests). A tick flushes all pending days; there is no cross-midnight loss.
- `store.AddUsage` is an upsert that ADDS bytes; failed flushes keep pending
  maps intact and retry the same data, so no double count on success.
- `PruneBefore(cutoff)` deletes days strictly older than cutoff. `Service.Prune`
  computes cutoff as `now - (retentionDays-1)` days; today and previous
  `retentionDays-1` days remain.
- Endpoint rows only exist for valid IP + port > 0; app totals still include
  traffic with unknown/unconnected endpoints.
- Remote IP UI rows aggregate endpoint rows by IP across apps, ports and
  protocols (`report.AggregateRemoteIPs`). Top IP per app uses
  `report.TopEndpointByApp`.
- CSV writes stay spreadsheet-friendly: one header, raw byte integers, stable
  column order covered by `internal/report` tests. Export functions sort all
  rows for the period by the selected order (search filter is a view filter).
- Config is normalized in `config.Config.Normalize`; writes are atomic
  (`config.Save`). Keep defaults backward compatible: `capture_domains` defaults
  true, and loading a config that predates the field keeps true.
- Domain cache rows (`remote_domains(remote_ip, remote_port, protocol, domain,
  last_seen, seen_count)`) are upserted on each observation; port 0 + empty
  protocol marks an IP-wide DNS mapping. `SaveDomain` ignores empty IP/domain;
  `ClearAll` deletes `remote_domains`; the old `remote_hosts` table is dropped
  when the schema is ensured. A missing/failed capture must leave UI domains
  blank, never invent a domain.

## Testing expectations

- Add/extend unit tests for every change to pure logic. `service` tests inject a
  fake clock (`svc.now`, `svc.lastTick`) and explicit `App` names so they do not
  depend on real processes. Desktop tests in `internal/desktop/view_test.go`
  cover DTO/view builders and query methods with a temp SQLite store and fake
  collector.
- Platform collectors that cannot run on the CI Linux runner must at least
  compile with `GOOS=windows CGO_ENABLED=0 go build ./internal/collector` and
  `GOOS=darwin CGO_ENABLED=0 go build ./internal/collector`, and had their pure
  parsing code tested.
- Frontend checks: `pnpm --dir frontend build` runs `tsc -b` and Vite; CI also
  verifies `frontend/dist` is in sync with the committed source. There is no
  browser unit test suite; manual smoke instructions are in CONTRIBUTING.md.
- Do not run GUI tests headlessly in CI unless needed. For local headless smoke,
  Wails Linux runs under Xvfb with `WEBKIT_DISABLE_COMPOSITING_MODE=1` inside
  `dbus-run-session`; `xdotool key alt+F4` sends a real window-manager close
  (xdotool `windowclose` destroys the X window without firing WM_DELETE and is
  not a valid close-to-tray test).
- Domain tests in `internal/domains/domains_test.go` cover domain
  normalization, Windows QueryResults extraction, manager persistence/toggle/
  preload/clear, synthetic TLS ClientHello SNI across TCP segments, HTTP Host,
  DNS responses and non-domain traffic. `store_test.go` covers `SaveDomain`/
  `DomainCache`/`ClearAll`. `main_test.go` covers legacy data migration and
  env/flag precedence. Packet parsers must stay bounds-safe and unit-tested
  against truncated/malformed frames when changed.
- When changing eBPF C, run `./scripts/gen-ebpf.sh`; `TestEmbeddedTrafficObject`
  asserts maps/programs and the 32-byte flow key size.

## Release process

1. Update `CHANGELOG.md`, `internal/version/version.go` default,
   `frontend/package.json` version and `wails.json` `info.productVersion`.
2. Run `pnpm --dir frontend build`, `wails generate module` if bindings changed,
   then `go test ./...`, `go vet ./...`, `make build`, and cross-compile the
   Windows and core package checks.
3. Commit everything (including `frontend/dist` and `frontend/wailsjs`) and push.
4. Tag the version and push the tag:
   ```bash
   git tag -a vX.Y.Z -m "monnet vX.Y.Z"
   git push origin main
   git push origin vX.Y.Z
   ```
5. `.github/workflows/release.yml` runs on `v*` tags. It builds:
   - `monnet-windows-amd64.exe` (Windows runner, Wails/Pure Go; manifest requests Administrator for ETW + DNS-Client domain capture)
   - `monnet-linux-amd64` (Ubuntu runner, WebKit2GTK 4.1 + `webkit2_41`)
   - `monnet-macos-arm64` (macOS runner, cgo, raw `-nopackage` binary)
   and publishes them with `SHA256SUMS` and generated release notes using
   `GITHUB_TOKEN` (`contents: write`).
6. Watch the workflow (`gh run list`, `gh run watch`) and verify the release
   assets with `gh release view vX.Y.Z`; download and check `SHA256SUMS` and
   `--version`.
7. Never move or delete a published tag; publish a new patch version instead.

Version is injected with:

```
-X github.com/nahom-network/monnet/internal/version.Version=<no-v semver>
-X github.com/nahom-network/monnet/internal/version.Commit=<short sha>
-X github.com/nahom-network/monnet/internal/version.Date=<YYYY-MM-DD>
```

## Current limitations to keep in mind

- Windows ETW per-app tracing needs elevation; no UAC manifest is embedded.
  Windows requires the WebView2 Runtime.
- Linux eBPF is `linux/amd64` only and needs BTF + privileges. Linux binaries
  require WebKit2GTK 4.1 runtime libraries and use the `webkit2_41` build tag.
- macOS nettop reports per-app bytes only; no remote IPs. macOS release is a
  raw unsigned binary, not a notarized `.app` bundle.
- No signatures on release binaries; verify with `SHA256SUMS`.
- Linux tray requires a StatusNotifier/AppIndicator host; without it, closing
  to tray can leave no tray icon, so users can disable close-to-tray in Settings.
- Domain attribution is capture-based: Windows needs elevation (manifest
  requests Administrator) and sees only queries that go through the Windows DNS
  Client (some browser DoH resolvers bypass it); Linux needs root/CAP_NET_RAW
  and observes DNS answers plus TLS SNI/HTTP Host on captured interfaces; QUIC
  without observable SNI, ECH and macOS (nettop) yield no domains. Shared CDN IPs
  can list multiple domains. Disabling Capture domain names stops capture and
  hides cached domains.
- Wails `wails generate module` compiles the app with the `bindings` tag; it
  requires `frontend/dist` to exist (run `pnpm --dir frontend build` first if
  the directory is missing).
