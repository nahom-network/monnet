<p align="center">
  <img src="internal/assets/icon.png" width="96" alt="monnet icon">
</p>

<h1 align="center">monnet</h1>

<p align="center"><strong>Know which app — and which remote IP — is using your connection.</strong></p>

<p align="center">
  <a href="https://github.com/nahom-network/monnet/actions/workflows/ci.yml"><img src="https://github.com/nahom-network/monnet/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://github.com/nahom-network/monnet/actions/workflows/release.yml"><img src="https://github.com/nahom-network/monnet/actions/workflows/release.yml/badge.svg" alt="Release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-297a3a.svg" alt="MIT License"></a>
  <img src="https://img.shields.io/badge/platform-Windows%20%7C%20Linux%20%7C%20macOS-171717.svg" alt="Platforms">
</p>

monnet is a native desktop network activity monitor built with **Go**, **Wails**,
**React**, **Vite**, **Tailwind CSS** and **shadcn/ui**. It lives in the system
tray, records download and upload bytes per application, keeps persistent daily
history in local SQLite, ranks apps from most-used to least-used, exposes a
monthly filter with daily charts and a data-cap meter, and shows which **remote
IP addresses** carried the most traffic.

It is local-only: no telemetry, no cloud, and no packet contents are stored. Domain attribution comes from passive DNS correlation (Windows) and packet-level DNS, TLS SNI and HTTP Host extraction (Linux).

> **Naming:** the app, binary, release assets, repository, Go module and data
> directory are all **monnet**. Releases up to v0.2.0 used the legacy `netpulse`
> slug; on first launch monnet automatically copies any existing `netpulse`
> history and configuration into the new `monnet` data directory.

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
- **Domain columns**: domain names are learned from live traffic — on Windows
  through the built-in DNS Client ETW provider (passive DNS correlation), and on
  Linux through raw packet capture of DNS answers, TLS ClientHello SNI and HTTP
  Host headers. Domains are cached locally, shown in dedicated Domain columns in
  the Remote IPs and daily/monthly application tables, in Overview/Monthly
  ranking rows and top-IP cards, included in search and remote-IP CSV exports,
  and can be disabled in Settings
- **Resizable table columns**: drag any column edge in the application and
  Remote IP tables to resize it; the row-number column stays fixed, widths are
  saved locally, and double-clicking a handle resets that column
- Cross-platform collectors for Windows, Linux and macOS with a visible fallback
- Version-tag GitHub Actions release workflow that builds binaries for Windows,
  Linux and macOS and publishes them with checksums

**Professional additions**

- Live overview with today's download/upload/combined totals, an interactive
  90-second throughput chart (hover crosshair and readout) and rolling rates
- Close-to-tray, start-minimized and launch-at-login
- Native tray menu: Open, today's total, top remote IP, Pause/Resume and Quit
- Persistent local SQLite history with configurable retention
- Passive domain-capture engine with SQLite caching, bounded flow reassembly,
  TLS ClientHello / HTTP Host / DNS parsers, a Windows DNS-Client ETW backend, a
  Linux AF_PACKET backend, and an on/off preference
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
[Releases page](https://github.com/nahom-network/monnet/releases/latest):

| OS | Asset | Notes |
|----|-------|-------|
| Windows 10/11 (amd64) | `monnet-windows-amd64.exe` | The manifest requests **Administrator** (UAC prompt) so ETW per-app traffic, remote IPs and the DNS-Client passive-DNS provider work. Uses the WebView2 Runtime (included with Windows 11 and most Windows 10 systems). Without elevation it falls back to system-wide interface totals. |
| Linux (amd64) | `monnet-linux-amd64` | Needs GTK 3 and WebKit2GTK 4.1 runtime libraries (`libgtk-3-0`, `libwebkit2gtk-4.1-0`, `libsoup-3.0-0` on Debian/Ubuntu) and a tray host that implements StatusNotifier/AppIndicator (KDE, XFCE, Cinnamon, or a GNOME AppIndicator extension). For per-app/remote-IP data and domain capture, run as root (or grant `CAP_BPF`, `CAP_PERFMON` and `CAP_NET_RAW`). |
| macOS (arm64) | `monnet-macos-arm64` | Uses the system WebKit view and Apple's `nettop` for per-app totals. Remote-IP and domain attribution are not available on macOS. |

`SHA256SUMS` is attached to every release. Release builds are unsigned; verify
them with the checksum file. On macOS you may need to allow the binary in
System Settings → Privacy & Security. On Windows, double-click or run
`monnet-windows-amd64.exe` from a terminal.

On Linux and macOS, mark the downloaded binary executable and verify it:

```bash
chmod +x monnet-linux-amd64   # or: chmod +x monnet-macos-arm64
./monnet-linux-amd64 --version
```

## How collection works

| Platform | Per-app collector | Remote IPs | Automatic fallback |
|----------|-------------------|------------|--------------------|
| Windows 10/11 | Real-time ETW session on `Microsoft-Windows-Kernel-Network` (TCP/UDP IPv4/IPv6 send/receive events resolved to PIDs) | Yes — address and port from each ETW event | System-wide interface counters as `System (unattributed)` |
| Linux amd64 | eBPF k(ret)probes on TCP/UDP send/receive (`tcp_sendmsg`, `tcp_recvmsg`, `udp_sendmsg`, `udp_recvmsg`) with CO-RE socket reads, per-PID/per-endpoint counters | Yes — remote address and port read from the socket (connected sockets) | `/proc/net/dev` interface totals |
| Linux other arches | Not available in v0.5.0 | Not available | Interface counters |
| macOS | `/usr/bin/nettop` in delta CSV mode, parsed per process | Not available in v0.5.0 | Interface counters |

Fallbacks are never silent: the header shows **Limited mode**, the overview
explains why, and Settings shows the exact collector mode, permission hint and
error. During limited mode all non-loopback interface traffic is recorded under
one synthetic app, `System (unattributed)`.

**Domain attribution is capture-based, not reverse DNS.** On Windows, monnet
subscribes to the built-in `Microsoft-Windows-DNS-Client` ETW provider (events
3008 and 3018, network and cached query completed) and correlates each queried
name with its returned IPv4/IPv6 addresses (passive DNS correlation). On Linux, monnet opens an
`AF_PACKET` raw socket and parses DNS answers plus the first client payload of
TCP flows for TLS ClientHello SNI and HTTP `Host` headers. Domain capture can be
disabled in Settings. More detail, schemas and failure handling:
[docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

## Using monnet

- **Overview** — today's downloaded, uploaded and combined totals, live
  throughput, interactive 90-second chart, monthly cap card, top applications
  and top remote IPs.
- **Daily report** — step through days with Previous / Today / Next; search by
  app or executable path; sort most-used first, least-used first, name, download
  or upload; export CSV. Each row includes its top remote IP, a dedicated Domain
  column for the observed domain(s), and the top IP's bytes. Drag column edges
  to resize columns (row number stays fixed; double-click resets a column).
- **Monthly usage** — step through calendar months; see combined/download/upload
  totals, daily average, a day-by-day bar chart, cap progress, top remote IPs and
  all applications ranked for that month with separate Domain columns; export
  CSV.
- **Remote IPs** — switch between Today and This month; find the IP address with
  the most communication, its observed domains in a dedicated Domain column, top
  app, other contributing apps, ports/protocols, bytes and share. Drag column
  edges to resize columns, sort either direction, search by IP, domain, app, port
  or protocol, and export CSV (the CSV includes a `domains` column).
- **Settings** — close-to-tray, start minimized, launch at login, capture domain
  names toggle and capture status, appearance, monthly data cap, retention days,
  local database location, clear history, collector diagnostics and privacy
  notes.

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
| Windows | `%APPDATA%\monnet` |
| Linux/BSD | `${XDG_CONFIG_HOME:-~/.config}/monnet` |
| macOS | `~/Library/Application Support/monnet` |

It contains `monnet.db` (SQLite, WAL mode), `config.json` and `monnet.lock`.
Override with `--data-dir PATH` or `MONNET_DATA_DIR` (the legacy
`NETPULSE_DATA_DIR` variable is still honored). On first launch after upgrading
from v0.2.0 or earlier, `netpulse.db`, its WAL files and `config.json` are copied
from the old `netpulse` directory into the `monnet` directory without
overwriting newer files.

## Privacy and packet handling

monnet stores byte counts, application names, executable paths, remote IP
addresses, domain names, remote ports and protocols. It does **not** store
packet payloads, page content, URLs or screenshots, and it sends no telemetry.
The frontend loads no remote fonts, scripts or analytics; everything is embedded
in the binary. CSV exports are written only where you choose.

**Domain capture inspects traffic locally:**

- On **Windows**, monnet runs elevated (manifest `requireAdministrator`) and
  enables the built-in `Microsoft-Windows-DNS-Client` ETW provider to read DNS
  query names and returned IP addresses. It does not install a packet driver and
  does not read TLS/HTTP packet payloads on Windows.
- On **Linux**, monnet opens a raw `AF_PACKET` socket (root or `CAP_NET_RAW`) and
  reads packet headers/payloads transiently to extract DNS answers, TLS
  ClientHello SNI names and HTTP `Host` headers. Extracted domains and endpoint
  IPs are cached in SQLite; payload contents are discarded and never saved or
  transmitted.
- **macOS** does not attribute remote IPs with `nettop`, so domain capture is
  not available there.

Disable **Capture domain names** in Settings to stop the capture backend and hide
cached domains; **Clear all history** also deletes the cached domain mappings.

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
    no C compiler is needed for the Wails Windows build. `build/windows/wails.exe.manifest`
    requests **Administrator** (`requireAdministrator`); launching the app shows
    a UAC prompt so ETW and DNS-Client domain capture work. Direct `go build`
    does not embed that manifest — use `wails build` for Windows releases.
  - **macOS:** Xcode Command Line Tools (`xcode-select --install`)

```bash
git clone https://github.com/nahom-network/monnet.git
cd monnet

# Frontend dependencies + production assets
pnpm --dir frontend install --frozen-lockfile
pnpm --dir frontend build

# Build (Linux/macOS)
make build                                    # -> bin/monnet
# or with the Wails CLI:
wails build -tags webkit2_41                  # -> build/bin/monnet

# Run
./bin/monnet
./bin/monnet --minimized                    # start in tray
./bin/monnet --data-dir /tmp/monnet-demo  # isolated demo data
./bin/monnet --version
```

Direct Go build without Wails CLI packaging (Linux, after the frontend build):

```bash
CGO_ENABLED=1 go build -tags "desktop,production,webkit2_41" \
  -trimpath -ldflags "-s -w" -o monnet .
```

Cross-compiling the Windows binary from Linux (pure-Go WebView2 binding):

```bash
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -tags "desktop,production" \
  -trimpath -ldflags "-H=windowsgui -s -w" -o monnet.exe .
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
CGO_ENABLED=1 go build -tags "desktop,production,webkit2_41" -o /tmp/monnet .
```

The test suite covers byte/rate formatting, config round-trips and normalization,
SQLite aggregation/month filtering/pruning/clearing and domain caching, nettop
CSV parsing, the service aggregation/rate/pause/day-rollover/cap-alert/shutdown
behavior, remote IP aggregation/sorting/domain filtering, CSV export with the
domains column, DNS/TLS-SNI/HTTP-Host parsers, TCP flow reassembly, domain cache
manager behavior, desktop view models/RPC queries, legacy `netpulse` data
migration, and the embedded eBPF object shape.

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
internal/domains/           passive DNS + SNI/Host capture, parsers, domain cache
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

## Known limitations (v0.5.0)

- On macOS, remote IPs are not attributed by nettop; ETW/eBPF are the complete
  endpoint collectors. macOS releases are raw unsigned binaries (not a notarized
  `.app` bundle); allow them in System Settings → Privacy & Security.
- Domain attribution depends on the platform capture backend: Windows requires
  the app to run elevated and apps to resolve through the Windows DNS Client
  (DNS-Client ETW also misses some built-in browser DoH resolvers); Linux
  requires root or `CAP_NET_RAW` and sees DNS answers / SNI / HTTP Host only
  when packets traverse the captured interfaces; QUIC without observable SNI,
  ECH and macOS nettop do not provide domains. Shared CDN IPs can map to
  multiple domains, and all observed domains are listed. Disable **Capture
  domain names** in Settings to stop capture and hide cached domains.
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

- Per-connection live domain attribution and QUIC Initial SNI decryption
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
