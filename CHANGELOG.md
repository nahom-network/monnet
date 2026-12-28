# Changelog

All notable changes to monnet are documented in this file. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses
[Semantic Versioning](https://semver.org/).

## [Unreleased]

## [0.5.0] - 2026-12-28

### Fixed

- **Windows domain capture actually receives DNS queries.** The DNS-Client ETW
  provider was subscribed with MatchAnyKeyword `0x400000000000`, but events
  3008/3018 declare no keyword bits in the provider manifest, so those events
  were filtered out. The provider now uses MatchAnyKeyword `0` and consumes both
  3008 (network query completed) and 3018 (cached query completed) with the
  correct status field, so learned domains populate the UI.
- **Domains are shown in their own columns.** The Remote IPs leaderboard and
  daily/monthly application tables now have a dedicated Domain column instead of
  combining domain with remote IP. Overview/Monthly ranking rows and top-IP stat
  cards also label the domain separately, and show `—` when none is known.

### Added

- **Resizable table columns.** Drag the hairline handle on any column edge in
  the daily/monthly application tables and the Remote IPs leaderboard to resize
  that column; the `#` row-number column stays fixed. Widths persist locally per
  table, double-clicking a handle resets the column, and responsive breakpoints
  drop hidden columns from the grid template.

### Changed

- Updated documentation, design notes and feature contract for separate domain
  columns and resizable tables.

## [0.4.2] - 2026-12-28

### Fixed

- **Windows tray clicks and window restore.** The Windows tray now runs its
  hidden window and message loop on one dedicated, locked OS thread, so clicking
  the tray icon, double-clicking it or choosing "Open monnet" actually restores
  the window after starting minimized or closing to the tray.
- **Relaunching monnet** while a hidden instance is already running now brings
  its window to the foreground instead of only showing an "already running"
  message box.

## [0.4.1] - 2026-12-28

### Fixed

- **Windows tray icon.** The tray now loads an embedded ICO asset instead of
  PNG data, which Windows cannot load as a tray icon. Previously, when monnet
  started minimized or was closed to the tray, the icon could fail to appear
  and the hidden window was hard to reopen.

## [0.4.0] - 2026-12-28

### Added

- **Passive domain attribution (no reverse DNS).** Remote IPs now show domains
  learned from actual traffic:
  - **Windows:** a built-in `Microsoft-Windows-DNS-Client` ETW consumer
    (`monnet-Domains` session) reads event 3008 (query completed) and maps the
    queried `QueryName` to the IPv4/IPv6 answers in `QueryResults`.
  - **Linux:** an `AF_PACKET` raw-socket capture backend extracts DNS A/AAAA
    answers, TLS ClientHello SNI and HTTP `Host` headers via a bounded TCP
    flow-reassembly/parser pipeline.
- `internal/domains`: domain manager/cache, pure packet parsers for DNS, TLS
  ClientHello SNI, HTTP Host and IPv4/IPv6/Ethernet/VLAN, Windows ETW and Linux
  packet-capture backends, capture status reporting, and unit tests with
  synthetic packets.
- New SQLite `remote_domains` cache (IP/port/protocol/domain/last_seen/
  seen_count) with `SaveDomain` and `DomainCache`.
- Domain names are displayed beside remote IPs in the Remote IPs leaderboard,
  daily/monthly app rows, Overview/Monthly top-remote lists and top-IP stat
  cards (`+N` for multiple domains, full list in tooltip), are searchable, and
  the remote-IP CSV export gains a semicolon-separated `domains` column.
- New **Capture domain names** toggle (`capture_domains`, default enabled,
  RPC `SetCaptureDomains`) and a Domain capture status/error row in Settings'
  Collector health panel.
- Windows manifest now requests **Administrator** (`requireAdministrator`), so
  ETW traffic, remote IPs and DNS-Client ETW domain capture work after the UAC
  prompt.
- Tests for domain normalization, Windows QueryResults parsing, manager
  persistence/toggle/preload/clear, synthetic TLS/HTTP/DNS packet capture, and
  TCP segmentation reassembly.

### Changed

- Removed all reverse-DNS behavior and documentation. `internal/hostnames`,
  `resolve_domains`, `SetResolveDomains`, `remote_hosts`, and PTR lookups are
  gone; legacy configs default `capture_domains` to enabled and the old
  `remote_hosts` table is dropped on open.
- Privacy documentation now states that domain attribution is capture-based:
  Windows reads DNS Client ETW events; Linux inspects packet frames transiently
  for DNS answers, TLS SNI and HTTP Host and never persists/transmits payload
  contents. The previous "no packet payloads" claim has been removed.
- `Clear all history` now clears cached domains too.
- Windows builds require the WebView2 Runtime and run elevated; Linux domain
  capture requires root or `CAP_NET_RAW`.

## [0.3.0] - 2026-12-28

### Added

- **Reverse-DNS hostnames beside remote IPs.** A new `internal/hostnames`
  resolver looks up PTR hostnames through the system DNS resolver for distinct
  remote IPs observed in the last 60 days (2s per-query timeout, 4 concurrent
  lookups, 7-day success / 1-hour failure cache in the new `remote_hosts`
  SQLite table) and wakes every five UI ticks so newly seen endpoints resolve
  quickly without blocking RPC calls.
- Hostnames now appear alongside IPs in the Remote IPs leaderboard (and are
  searchable), in the Top remote IP column of daily/monthly application rows,
  in Overview and Monthly top-remote lists, and in the Top remote IP stat card
  captions (falling back to bytes when no PTR name exists).
- Remote-IP CSV exports now include a `hostname` column after `remote_ip`.
- New **Resolve domain names** switch in Settings (`resolve_domains`, default
  enabled). Turning it off hides cached hostnames immediately and skips all
  reverse-DNS lookups.
- New RPC method `SetResolveDomains`; DTOs gain `hostname`, `topIpHostname` and
  `resolveDomains` fields.
- Tests for the resolver TTL/retry behavior, failed lookups, disabled mode,
  history cutoff, cache preload, SQLite hostname cache, hostname-filtering and
  hostname-enriched RPC views; `main_test.go` covers legacy data migration and
  env/flag precedence.

### Changed

- **Complete `monnet` naming.** The GitHub repository and Go module are now
  `github.com/nahom-network/monnet`; release assets are
  `monnet-windows-amd64.exe`, `monnet-linux-amd64` and `monnet-macos-arm64`;
  the binary/command is `monnet`; the default data directory is `monnet`, with
  `monnet.db` and `monnet.lock`; CSV export filenames and Wails output names
  follow the same name. Releases up to v0.2.0 used the legacy `netpulse` slug.
- On first launch monnet copies an existing `netpulse` data directory
  (`netpulse.db`, WAL/SHM files and `config.json`) into the new `monnet`
  directory without overwriting existing files. `NETPULSE_DATA_DIR` remains a
  legacy fallback after the new `MONNET_DATA_DIR`.
- Documentation, privacy notes and the Settings privacy text explain that
  reverse-DNS lookups are the only outbound network request and can be disabled.
- CI race tests now include `internal/hostnames`.

## [0.2.0] - 2026-12-28

### Changed

- Replaced the Fyne desktop UI with a **Wails v2** desktop shell and a **React
  19 + Vite + TypeScript** frontend managed with pnpm.
- Rebuilt the interface with **Tailwind CSS v4** and **shadcn/ui-style**
  Radix + CVA primitives: sidebar navigation, sticky page header, bordered stat
  cards, row tables, searchable/sortable lists, select menus, switches,
  segmented pill controls, AlertDialog confirmation, inline validation feedback
  and Sonner toasts.
- Adopted a Vercel-inspired **typeset-terminal monochrome** design system:
  `#fafafa` paper canvas, white hairline cards, `#171717` ink, Geist Sans/Mono
  variable fonts, mono uppercase eyebrows, tight headline tracking, 6px radii,
  full-radius pills, terminal-green functional accent, a 2px spectrum strip at
  the top of the content area, and a deep obsidian dark mode. Warnings and
  destructive states use monochrome inversion rather than chromatic colors.
- Rewrote live throughput and monthly daily charts as custom responsive SVG
  components with fixed 90-slot live timelines, top-rounded stacked month bars,
  and hover crosshair/tooltips.
- Reworked the cap card with threshold chips (80% and 100%), remaining/overage
  copy and monochrome state pills; reworked Settings into a two-column panel
  layout with inline success/error feedback.
- Moved the Go entry point to the repository root (`main.go`) so the Wails CLI,
  embedded `frontend/dist` assets and generated `frontend/wailsjs` bindings work
  with standard Wails workflows.
- Release workflow now builds with Wails-compatible tags: Linux uses
  WebKit2GTK 4.1 (`webkit2_41`), Windows packages icon/manifest/version
  resources through Wails, and macOS builds an arm64 binary with Cocoa/WebKit
  frameworks. Actions are upgraded to their current major versions.
- README, AGENTS.md, CONTRIBUTING, architecture, design, feature spec, security
  and third-party documentation updated for the Wails/React stack.
- Refreshed the monochrome app/tray icon and all documentation screenshots.

### Added

- `internal/desktop`: Wails lifecycle hooks, exported RPC methods, camelCase
  JSON DTOs, native save-dialog CSV exports, desktop notifications, native
  window theme syncing and an energye/systray tray integration
  (`RunWithExternalLoop`; Cocoa main-queue dispatch on macOS).
- `monnet:tick` and `monnet:alert` Wails events with a one-second live ticker;
  the frontend ignores ticks while hidden to the tray.
- Unit tests for desktop cap states, sort-order clamping, status labels, row
  views and SQLite-backed RPC queries.
- Dependabot coverage for the frontend pnpm workspace alongside Go modules and
  GitHub Actions.
- CI now type-checks/builds the frontend, verifies the committed `frontend/dist`
  is in sync, runs desktop tests, builds the Linux binary with Wails tags, and
  cross-compiles the Windows desktop binary.

### Removed

- Fyne (`fyne.io/fyne/v2`) UI package (`internal/ui`), Fyne asset font embedding
  and the `cmd/netpulse` entry-point directory.
- Custom Fyne canvas charts, widgets and theme implementation.

## [0.1.0] - 2026-12-27

First public release.

### Added

- Native Fyne desktop app with Overview, Daily report, Monthly usage, Remote IPs
  and Settings pages.
- System tray integration: close-to-tray, start minimized, tray quick stats
  (today's total and top remote IP), Pause/Resume and Quit.
- Per-application download/upload/combined byte tracking with daily ranking
  (most-used and least-used) and search/sort.
- Monthly filter with totals, daily average, per-day download/upload chart,
  top remote IPs and per-app monthly totals.
- Remote IP attribution: top remote IP cards, per-app top IP on daily/monthly
  rows, and a Today/This month remote-IP leaderboard with contributing apps,
  ports/protocols, share, search, sort and CSV export.
- Windows real-time ETW collector (`Microsoft-Windows-Kernel-Network`) for TCP
  and UDP IPv4/IPv6 send/receive bytes, PIDs and remote endpoints.
- Linux amd64 eBPF collector using kprobes/kretprobes and CO-RE socket reads,
  with checked-in generated bindings.
- macOS `nettop` per-process collector with a CSV parser tolerant of first-block
  noise.
- Automatic system-wide interface-counter fallback with explicit limited-mode
  status in the UI.
- Local SQLite persistence (pure-Go `modernc.org/sqlite`, WAL mode) and batched
  transactional flushes.
- Live throughput meter and 90-second sparkline.
- Monthly data cap in decimal GB with 80% and 100% desktop notifications.
- Configurable retention pruning and clear-history confirmation.
- CSV export for daily apps, monthly apps and remote IPs via native save dialog.
- Launch at login on Windows (HKCU Run), Linux/BSD (XDG autostart) and macOS
  (LaunchAgent).
- Single-instance guard, corrupt-config recovery, system/dark/light themes.
- Paper/obsidian visual design with bundled Geist Sans/Mono typography.
- Visible app title and wordmark are lowercase **monnet**; the repository,
  Go module, binary assets and data filenames kept the legacy `netpulse` slug
  until the v0.3.0 rename.
- GitHub Actions CI and tag-driven release workflow publishing Windows amd64,
  Linux amd64 and macOS arm64 binaries with `SHA256SUMS`.
- Documentation: README, feature specification, architecture, AGENTS.md,
  CONTRIBUTING, Code of Conduct, Security policy, changelog, issue/PR templates.

[Unreleased]: https://github.com/nahom-network/monnet/compare/v0.5.0...HEAD
[0.5.0]: https://github.com/nahom-network/monnet/releases/tag/v0.5.0
[0.4.2]: https://github.com/nahom-network/monnet/releases/tag/v0.4.2
[0.4.1]: https://github.com/nahom-network/monnet/releases/tag/v0.4.1
[0.4.0]: https://github.com/nahom-network/monnet/releases/tag/v0.4.0
[0.3.0]: https://github.com/nahom-network/monnet/releases/tag/v0.3.0
[0.2.0]: https://github.com/nahom-network/monnet/releases/tag/v0.2.0
[0.1.0]: https://github.com/nahom-network/monnet/releases/tag/v0.1.0
