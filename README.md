<p align="center">
  <img src="internal/assets/icon.png" width="96" alt="monnet icon">
</p>

<h1 align="center">monnet</h1>

<p align="center"><strong>Know which app — and which remote IP — is using your connection.</strong></p>

<p align="center">
  <a href="https://github.com/nahom-network/netpulse/actions/workflows/ci.yml"><img src="https://github.com/nahom-network/netpulse/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://github.com/nahom-network/netpulse/actions/workflows/release.yml"><img src="https://github.com/nahom-network/netpulse/actions/workflows/release.yml/badge.svg" alt="Release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-297a3a.svg" alt="MIT License"></a>
  <img src="https://img.shields.io/badge/platform-Windows%20%7C%20Linux%20%7C%20macOS-171717.svg" alt="Platforms">
</p>

monnet is a native desktop network activity monitor built with **Go**, **Wails**,
**React**, **Vite**, **Tailwind CSS** and **shadcn/ui**. It lives in the system
tray, records download and upload bytes per application, keeps persistent daily
history in local SQLite, ranks apps from most-used to least-used, exposes a
monthly filter with daily charts and a data-cap meter, and shows which **remote
IP addresses** carried the most traffic.

It is local-only: no telemetry, no cloud, no packet payloads.

> **Name note:** the visible app title and wordmark are **monnet**. The GitHub
> repository, Go module path, CLI/binary asset names and data filenames keep the
> `netpulse` slug for continuity with the first release and release URLs.

![monnet overview](docs/screenshots/overview.png)

## Screenshots

| Daily report — apps and their top remote IP | Monthly filter — chart, cap and app totals |
|---|---|
| ![Daily report](docs/screenshots/daily.png) | ![Monthly usage](docs/screenshots/monthly.png) |

| Remote IP leaderboard | Settings and collector diagnostics |
|---|---|
| ![Remote IPs](docs/screenshots/remote-ips.png) | ![Settings](docs/screenshots/settings.png) |

*Screenshots use seeded demo data. Limited mode is visible because the capture
environment had no eBPF privileges, which also exercises the fallback UI.*

## Design

The interface is a **typeset terminal on white paper**: a near-white `#fafafa`
canvas, `#ffffff` cards, `#ebebeb` hairline borders, `#171717` ink and primary
actions, and a monochrome type hierarchy carried by **Geist Sans** and **Geist
Mono** (variable fonts, SIL OFL 1.1, bundled locally).

- Display and headings use Geist Sans at weight 400–450 with tight tracking
  (`-0.04em` on metrics and page titles).
- Labels, metadata, identifiers, IPs, byte totals and eyebrows are set in Geist
  Mono; eyebrows are uppercase 11px with `0.071em` tracking.
- Cards, inputs and buttons use a sharp 6px radius; status and filter controls
  are full-radius pills. Depth comes from hairlines, never drop shadows.
- **Terminal green `#297a3a`** (lighter in dark mode) is the only functional
  accent — live status, upload series, success confirmations. Warnings and
  destructive states are expressed in black/white inversion instead of traffic-
  light colors.
- A 2px five-stop **spectrum strip** runs across the top of the content area as
  the single decorative color flourish.
- Light (paper) is the default. Settings also offers **Dark** (obsidian
  inversion) and **System**. Tokens live in
  [`frontend/src/index.css`](frontend/src/index.css); the full component guide is
  [docs/DESIGN.md](docs/DESIGN.md).

![monnet dark mode](docs/screenshots/overview-dark.png)

## Features

The full feature specification is in [docs/FEATURES.md](docs/FEATURES.md).

**Requested features**

- Native desktop app with a **Go backend and React/Vite frontend rendered by Wails**
- Runs in the background / system tray when the window is closed
- Continuous network **input (download)** and **output (upload)** monitoring
- Per-application grouping with **combined download + upload totals**
- **Daily report**: applications ranked most-used → least-used, day navigation,
  search, sort, per-app share, and each app's top remote IP
- **Monthly usage filter**: per-month totals, daily average, per-day download /
  upload chart, top remote IPs, and per-app monthly totals
- **Remote IP attribution**: a "Remote IPs" leaderboard for Today / This month
  with top IP, contributing apps, ports/protocols, bytes and share; top-IP cards
  on Overview and Monthly; top IP shown in every daily/monthly app row
- Cross-platform collectors for Windows, Linux and macOS with a visible fallback
- Version-tag GitHub Actions release workflow that builds binaries for Windows,
  Linux and macOS and publishes them with checksums

**Professional additions**

- Live overview with today's download/upload/combined totals, an interactive
  90-second throughput chart (hover crosshair and readout) and rolling rates
- Close-to-tray, start-minimized and launch-at-login
- Native tray menu: Open, today's total, top remote IP, Pause/Resume and Quit
- Persistent local SQLite history with configurable retention
- Monthly data cap in decimal GB with a threshold card and 80% / 100% desktop
  notifications
- CSV export for daily, monthly and remote-IP reports through the native save
  dialog
- Search and multiple sort orders (most/least used, name, download, upload)
- Pause / resume without losing data
- Collector health card and limited-mode banner; fallback records system-wide
  totals as `System (unattributed)` instead of silently showing zero
- Single-instance guard with a native "already running" dialog on each OS
- Light / dark / system theme, persisted and applied to both the web UI and the
  native window theme
- Clear-history confirmation dialog, corrupt-config recovery, atomic config writes
- Privacy-by-design data model
- Open-source project hygiene: README, AGENTS.md, CONTRIBUTING, Code of
  Conduct, Security policy, changelog, architecture and design notes, templates,
  CI and release automation

## Download

Grab the latest binary for your OS from the
[Releases page](https://github.com/nahom-network/netpulse/releases/latest):

| OS | Asset | Notes |
|----|-------|-------|
| Windows 10/11 (amd64) | `netpulse-windows-amd64.exe` | Uses the WebView2 Runtime (included with Windows 11 and most Windows 10 systems). For per-app and remote-IP data, run as **Administrator** (or grant the account "Performance Log Users"). Without that, monnet falls back to system-wide interface totals. |
| Linux (amd64) | `netpulse-linux-amd64` | Needs GTK 3 and WebKit2GTK 4.1 runtime libraries (`libgtk-3-0`, `libwebkit2gtk-4.1-0`, `libsoup-3.0-0` on Debian/Ubuntu) and a tray host that implements StatusNotifier/AppIndicator (KDE, XFCE, Cinnamon, or a GNOME AppIndicator extension). eBPF needs root or `CAP_BPF`+`CAP_PERFMON`. |
| macOS (arm64) | `netpulse-macos-arm64` | Uses the system WebKit view and Apple's `nettop` for per-app totals. Remote-IP attribution is not available on macOS. |

`SHA256SUMS` is attached to every release. Release builds are unsigned; verify
them with the checksum file. On macOS you may need to allow the binary in
System Settings → Privacy & Security. On Windows, double-click or run
`netpulse-windows-amd64.exe` from a terminal.

On Linux and macOS, mark the downloaded binary executable and verify it:

```bash
chmod +x netpulse-linux-amd64   # or: chmod +x netpulse-macos-arm64
./netpulse-linux-amd64 --version
```

(The binary is named `netpulse-*` because the release artifact slug is kept for
link stability; the app title and wordmark are `monnet`.)

## How collection works

| Platform | Per-app collector | Remote IPs | Automatic fallback |
|----------|-------------------|------------|--------------------|
| Windows 10/11 | Real-time ETW session on `Microsoft-Windows-Kernel-Network` (TCP/UDP IPv4/IPv6 send/receive events resolved to PIDs) | Yes — address and port from each ETW event | System-wide interface counters as `System (unattributed)` |
| Linux amd64 | eBPF k(ret)probes on TCP/UDP send/receive (`tcp_sendmsg`, `tcp_recvmsg`, `udp_sendmsg`, `udp_recvmsg`) with CO-RE socket reads, per-PID/per-endpoint counters | Yes — remote address and port read from the socket (connected sockets) | `/proc/net/dev` interface totals |
| Linux other arches | Not available in v0.2.0 | Not available | Interface counters |
| macOS | `/usr/bin/nettop` in delta CSV mode, parsed per process | Not available in v0.2.0 | Interface counters |

Fallbacks are never silent: the header shows **Limited mode**, the overview
explains why, and Settings shows the exact collector mode, permission hint and
error. During limited mode all non-loopback interface traffic is recorded under
one synthetic app, `System (unattributed)`.

More detail, schemas and failure handling: [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

## Using monnet

- **Overview** — today's downloaded, uploaded and combined totals, live
  throughput, interactive 90-second chart, monthly cap card, top applications
  and top remote IPs.
- **Daily report** — step through days with Previous / Today / Next; search by
  app or executable path; sort most-used first, least-used first, name, download
  or upload; export CSV. Each row includes its top remote IP and that IP's bytes.
- **Monthly usage** — step through calendar months; see combined/download/upload
  totals, daily average, a day-by-day bar chart, cap progress, top remote IPs and
  all applications ranked for that month; export CSV.
- **Remote IPs** — switch between Today and This month; find the IP address with
  the most communication, its top app, other contributing apps, ports/protocols,
  bytes and share. Sort either direction, search, and export CSV.
- **Settings** — close-to-tray, start minimized, launch at login, appearance,
  monthly data cap, retention days, local database location, clear history,
  collector diagnostics and privacy notes.

**Tray:** closing the window hides it while collection continues. The tray menu
has Open, Today's total, Top IP, Pause/Resume and Quit. With "Close window to
the system tray" disabled, closing the window quits monnet completely.

**Data cap:** set a monthly cap in Settings (GB, decimal, supports decimals).
Free-tier and metered users get a desktop notification at 80% and 100% once per
threshold per cap. Overview and Monthly show a monochrome cap card with the
used amount, percentage, 80%/100% thresholds and remaining headroom.

**Where is my data?** Under the user config directory:

| OS | Directory |
|----|-----------|
| Windows | `%APPDATA%\netpulse` |
| Linux/BSD | `${XDG_CONFIG_HOME:-~/.config}/netpulse` |
| macOS | `~/Library/Application Support/netpulse` |

It contains `netpulse.db` (SQLite, WAL mode), `config.json` and
`netpulse.lock`. Override with `--data-dir PATH` or `NETPULSE_DATA_DIR`.

## Privacy

monnet stores only byte counts, application names, executable paths, remote IP
addresses, remote ports and protocols. It does **not** capture packet contents,
URLs, DNS queries or screenshots. The frontend loads no remote fonts, scripts or
analytics; everything is embedded in the binary. It opens no network connections
of its own and sends no telemetry. CSV exports are written only where you
choose.

## Build from source

Requirements:

- Go (the version in `go.mod`, currently 1.27.5)
- Node.js 22+ and pnpm 12+ (the frontend uses pnpm; `package.json` pins the
  package manager)
- Wails CLI v2.17+ for the standard build/dev workflow:
  ```bash
  go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.5
  ```
- Native WebView prerequisites:
  - **Linux (Debian/Ubuntu):** `gcc pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev libsoup-3.0-dev`
  - **Windows:** WebView2 Runtime (built into Windows 11 / most Windows 10);
    no C compiler is needed for the Wails Windows build.
  - **macOS:** Xcode Command Line Tools (`xcode-select --install`)

```bash
git clone https://github.com/nahom-network/netpulse.git
cd netpulse

# Frontend dependencies + production assets
pnpm --dir frontend install --frozen-lockfile
pnpm --dir frontend build

# Build (Linux/macOS)
make build                                    # -> bin/netpulse
# or with the Wails CLI:
wails build -tags webkit2_41                  # -> build/bin/netpulse

# Run
./bin/netpulse
./bin/netpulse --minimized                    # start in tray
./bin/netpulse --data-dir /tmp/netpulse-demo  # isolated demo data
./bin/netpulse --version
```

Direct Go build without Wails CLI packaging (Linux, after the frontend build):

```bash
CGO_ENABLED=1 go build -tags "desktop,production,webkit2_41" \
  -trimpath -ldflags "-s -w" -o netpulse .
```

Cross-compiling the Windows binary from Linux (pure-Go WebView2 binding):

```bash
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -tags "desktop,production" \
  -trimpath -ldflags "-H=windowsgui -s -w" -o netpulse.exe .
```

Use `wails build` when you want the app icon, Windows manifest/version metadata
and platform packaging generated from `build/appicon.png` and `wails.json`.

### Dev workflow

```bash
# Live-reloading Wails dev server (Vite HMR in the WebView)
wails dev -tags webkit2_41

# Frontend-only typecheck/build
pnpm --dir frontend build
```

Bound Go methods appear in `frontend/wailsjs/go/desktop/App.{js,d.ts}`. After
changing the exported RPC methods in `internal/desktop/bindings.go`, regenerate
the bindings and commit them:

```bash
wails generate module
```

`frontend/dist` is also committed so a plain `go build` works without Node; run
`pnpm --dir frontend build` after UI changes and commit the refreshed output.

### Tests and checks

```bash
go test ./...
go vet ./...
make race
CGO_ENABLED=1 go build -tags "desktop,production,webkit2_41" -o /tmp/netpulse .
```

The test suite covers byte/rate formatting, config round-trips and normalization,
SQLite aggregation/month filtering/pruning/clearing, nettop CSV parsing, the
service aggregation/rate/pause/day-rollover/cap-alert/shutdown behavior, remote
IP aggregation and sorting, CSV export, the desktop view models/RPC queries, and
the embedded eBPF object shape.

### Regenerating the embedded eBPF bindings

Normal builds use checked-in generated files and do not need clang. After
editing `internal/collector/bpf/traffic.bpf.c`:

```bash
# Debian/Ubuntu prerequisites:
sudo apt-get install clang llvm libbpf-dev bpftool
./scripts/gen-ebpf.sh
```

The script dumps the running kernel's BTF to a temporary `vmlinux.h`. In
containers without `/sys/kernel/btf/vmlinux` it falls back to
`internal/collector/bpf/vmlinux_min.h` for compilation.

## Project layout

```
main.go                     CLI flags, single-instance lock, Wails entry point
already_*.go                native "monnet is already running" dialog per OS
frontend/                   React 19 + Vite + TypeScript + Tailwind v4 + shadcn/ui
  src/components/ui/        shadcn-style Radix + CVA primitives
  src/components/           sidebar, header, charts, rows, cap card, empty states
  src/pages/                Overview, Daily, Monthly, Remotes, Settings
  src/lib/                  typed API wrapper, formatters, nav metadata
  wailsjs/                  generated Wails JS bindings + runtime
  dist/                     built assets embedded into the Go binary
internal/desktop/           Wails lifecycle, tray, notifications, bound RPC methods
internal/assets/            embedded app/tray icon
internal/autostart/         per-OS launch at login
internal/collector/         collectors, fallback, eBPF source/bindings
internal/config/            JSON config
internal/format/            byte/rate/date formatting
internal/model/             shared delta & app naming
internal/report/            sorting, remote-IP aggregation, CSV
internal/service/           aggregation, live rates, cap alerts, flushing
internal/store/             SQLite schema and queries
build/                      Wails app icon + Windows resource templates
docs/                       feature spec, design system, architecture, screenshots
```

See [AGENTS.md](AGENTS.md) for a concise engineering guide and
[docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) for the detailed design.

## Known limitations (v0.2.0)

- On macOS, remote IPs are not attributed by nettop; ETW/eBPF are the complete
  endpoint collectors. macOS releases are raw unsigned binaries (not a notarized
  `.app` bundle); allow them in System Settings → Privacy & Security.
- Windows per-app tracing needs elevation (Administrator or Performance Log
  Users); the app deliberately does not force a UAC prompt on every launch.
  Windows builds require the WebView2 Runtime.
- Linux releases target amd64 and require WebKit2GTK 4.1 runtime libraries.
- Linux eBPF is implemented for amd64 and needs privileges and kernel BTF; other
  Linux architectures use interface totals.
- Linux tray icons rely on a StatusNotifier/AppIndicator host. On a desktop
  without one (for example stock GNOME without an extension), the window can
  still be used, but closing to tray should be turned off in Settings because
  there may be no tray icon to reopen it.
- Release binaries are not code-signed; verify downloads with `SHA256SUMS`.
- Counters include all non-loopback interfaces. VPN/tunnel interfaces can be
  counted alongside their physical interface in systems that expose both; the
  Windows ETW and Linux eBPF collectors attribute per socket and avoid this
  double count for per-app rows.

## Roadmap

- Per-connection live view and DNS/SNI names (without payload capture)
- macOS network extension collector with remote endpoint attribution
- Linux arm64 eBPF build and signed/notarized release artifacts
- Notification controls per threshold, weekly reports, and JSON export
- Import/merge history and scheduled exports

Ideas and bug reports are welcome — see [CONTRIBUTING.md](CONTRIBUTING.md).

## Contributing

Contributions are welcome! Read [CONTRIBUTING.md](CONTRIBUTING.md), follow the
[Code of Conduct](CODE_OF_CONDUCT.md), and run `go test ./...`, `go vet ./...`
and `pnpm --dir frontend build` before opening a pull request. Security reports
should follow [SECURITY.md](SECURITY.md) instead of opening a public issue.

## License

[MIT](LICENSE) © 2026 Nahom. Bundled Geist fonts are under the SIL Open Font
License 1.1; see [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
