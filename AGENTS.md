# AGENTS.md — engineering guide for monnet

This file is for AI coding agents and new contributors working in this
repository. Read it before making changes.

## What this project is

**Visible app title and wordmark:** `monnet` (window title is exactly `monnet`,
sidebar wordmark is lowercase `monnet`). The repository slug, Go module
(`github.com/nahom-network/netpulse`), binary/asset names, data directory and
database/config filenames intentionally remain `netpulse` so release URLs and
history paths do not break. When changing user-facing branding, update UI
strings, docs and screenshots, but do not rename the module or release assets
without a deliberate migration.

monnet is a cross-platform desktop network activity monitor written in Go
with Fyne (`fyne.io/fyne/v2`). It runs in the system tray, records download and
upload bytes per application (and, where the OS collector supports it, per
remote IP/port/protocol), stores daily history in local SQLite, and exposes
overview, daily, monthly, remote-IP and settings pages.

The feature contract is [docs/FEATURES.md](docs/FEATURES.md). The design is
[docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

## Golden rules

- **Never commit secrets, tokens, real user data or generated local databases.**
- **Keep the app local-only.** Do not add telemetry, analytics, auto-updaters
  that phone home, or network calls from the app itself without an explicit
  product decision and docs/privacy update.
- **Do not silently degrade.** If a collector cannot start, use the fallback
  and surface the limited mode in `Collector.Status()` and the UI.
- **Cross-platform is required.** Any change under `internal/collector`,
  `internal/autostart` or `internal/ui` must keep `windows`, `linux` and
  `darwin` builds compiling. Use build tags and shared interfaces instead of
  runtime OS switches for platform code.
- **Fyne UI must only be mutated on the Fyne main thread.** Background
  goroutines must use `fyne.Do(...)`; only the UI layer imports Fyne (except
  embeddable resources). `internal/service`, `store`, `collector`, `report`
  must stay UI-independent and unit-testable.
- **Keep checked-in eBPF generated files in sync** with
  `internal/collector/bpf/traffic.bpf.c`. Run `./scripts/gen-ebpf.sh` after any
  BPF C change and commit both `traffic_x86_bpfel.go` and `.o`.

## Common commands

```bash
go test ./...                 # all unit tests
go test -race ./internal/collector ./internal/config ./internal/format \
  ./internal/model ./internal/report ./internal/service ./internal/store
go vet ./...
make build                    # bin/netpulse
go run ./cmd/netpulse --data-dir /tmp/netpulse-dev
go run ./cmd/netpulse --version
./scripts/gen-ebpf.sh         # regenerate eBPF bindings (needs clang/bpftool)
```

Linux GUI build prerequisites (Debian/Ubuntu):
`gcc libgl1-mesa-dev xorg-dev libxkbcommon-dev libwayland-dev`.
Windows needs MinGW-w64 GCC on `PATH` (MSYS2). macOS needs Xcode Command Line
Tools.

## Architecture at a glance

```
collector (ETW / eBPF / nettop / interface fallback)
   └─ emits []model.Delta every sample interval
service
   ├─ resolves PID → app name/path (gopsutil, 30s cache)
   ├─ aggregates in memory by (local day, app) and (local day, app, IP, port, proto)
   ├─ 1s tick: live rates + 90-point history → Flush() → checkAlerts()
   └─ writes batches via store.AddUsage() (one SQLite transaction)
store (pure-Go modernc SQLite, WAL)
report (pure functions: sorting/filtering, remote-IP aggregation, CSV)
ui (Fyne pages, custom theme, canvas-based charts, tray, dialogs, alerts)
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

## UI notes

- `internal/ui/app.go`: `Run` creates the Fyne app and blocks; after the event
  loop ends it cancels the service and waits (up to 8s) for the final flush. The
  main package closes the store after `ui.Run` returns.
- `App.rebuild()` reconstructs all pages using the active theme. Theme changes
  defer a rebuild via `time.AfterFunc(40ms, fyne.Do(...))` so the dropdown popup
  has closed.
- Window visibility is tracked manually (`windowVisible`), because
  `fyne.Window` has no `Visible()` method. Update it in Run/showWindow/close
  handling.
- `page` structs hold page-local widgets and a `refresh(now)` closure. The
  one-second ticker updates the header/tray and only refreshes the current page
  while visible.
- Tray menu labels are mutated and refreshed via `Menu.Refresh()`.
- Custom widgets: `rateChart` (canvas.Line segments in a fixed 90-slot timeline)
  and `monthChart` (31-slot bar timeline). `thinBar` is a compact usage/quota
  bar. Be careful with empty/single-point series: there are no line segments for
  fewer than two points.
- Lists rebuilt inside refresh are vertical boxes; search/sort entries are
  persistent so typing keeps focus. Avoid rebuilding the page on each tick.
- Custom palette lives in `theme.go` (paper/obsidian light default, dark
  inversion, system). These are the source of truth:
  `#fafafa` bg, `#ffffff` cards, `#ebebeb` hairline, `#171717` text/primary
  action, `#297a3a` terminal green, 6px cards/rows, 2px bars, full pills,
  Geist Sans/Mono (embedded from `internal/assets/fonts`, OFL 1.1).
  `spectrumStrip` renders the five-stop spectrum gradient at the top of the
  main area. Chart/canvas colours do not auto-adapt, which is why theme change
  rebuilds pages.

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
- CSV writes should stay spreadsheet-friendly: one header, raw byte integers,
  stable column order covered by `internal/report` tests.

## Testing expectations

- Add/extend unit tests for every change to pure logic. `service` tests inject a
  fake clock (`svc.now`, `svc.lastTick`) and explicit `App` names so they do not
  depend on real processes.
- Platform collectors that cannot run on the CI Linux runner must at least
  compile with `GOOS=windows CGO_ENABLED=0 go build ./internal/collector` and
  `GOOS=darwin CGO_ENABLED=0 go build ./internal/collector`, and had their pure
  parsing code tested.
- Do not run GUI tests headlessly in CI unless needed; manual smoke instructions
  are in CONTRIBUTING.md.
- When changing eBPF C, run `./scripts/gen-ebpf.sh`; `TestEmbeddedTrafficObject`
  asserts maps/programs and the 32-byte flow key size.

## Release process

1. Update `CHANGELOG.md` and (if needed) `internal/version/version.go` default.
2. Ensure `go test ./...`, `go vet ./...` pass and commit everything cleanly.
3. Tag the version and push the tag:
   ```bash
   git tag -a vX.Y.Z -m "monnet vX.Y.Z"
   git push origin main
   git push origin vX.Y.Z
   ```
4. `.github/workflows/release.yml` runs on `v*` tags. It builds:
   - `netpulse-windows-amd64.exe` (windows-latest + MSYS2 MinGW)
   - `netpulse-linux-amd64` (ubuntu-latest + Fyne X11/GL deps)
   - `netpulse-macos-arm64` (macos-latest)
   and publishes them with `SHA256SUMS` and generated release notes using
   `GITHUB_TOKEN` (`contents: write`).
5. Watch the workflow (`gh run list`, `gh run watch`) and verify the release
   assets with `gh release view vX.Y.Z`.
6. Never move or delete a published tag; publish a new patch version instead.

Version is injected with:

```
-X github.com/nahom-network/netpulse/internal/version.Version=<no-v semver>
-X github.com/nahom-network/netpulse/internal/version.Commit=<short sha>
-X github.com/nahom-network/netpulse/internal/version.Date=<YYYY-MM-DD>
```

## Current limitations to keep in mind

- Windows ETW per-app tracing needs elevation; no UAC manifest is embedded.
- Linux eBPF is `linux/amd64` only and needs BTF + privileges.
- macOS nettop reports per-app bytes only; no remote IPs.
- No signatures on release binaries; verify with `SHA256SUMS`.
- Linux tray requires a StatusNotifier/AppIndicator host; without it, closing
  to tray can leave no tray icon, so users can disable close-to-tray in Settings.
