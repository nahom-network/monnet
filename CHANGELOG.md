# Changelog

All notable changes to monnet are documented in this file. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses
[Semantic Versioning](https://semver.org/).

## [Unreleased]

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
  Go module, binary assets and data filenames keep the `netpulse` slug.
- GitHub Actions CI and tag-driven release workflow publishing Windows amd64,
  Linux amd64 and macOS arm64 binaries with `SHA256SUMS`.
- Documentation: README, feature specification, architecture, AGENTS.md,
  CONTRIBUTING, Code of Conduct, Security policy, changelog, issue/PR templates.

[Unreleased]: https://github.com/nahom-network/netpulse/compare/v0.2.0...HEAD
[0.2.0]: https://github.com/nahom-network/netpulse/releases/tag/v0.2.0
[0.1.0]: https://github.com/nahom-network/netpulse/releases/tag/v0.1.0
