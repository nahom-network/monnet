# Changelog

All notable changes to monnet are documented in this file. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses
[Semantic Versioning](https://semver.org/).

## [Unreleased]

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
- Monthly data cap in decimal GB with 80% and 100% desktop notifications and a
  colored cap meter.
- Configurable retention pruning and clear-history confirmation.
- CSV export for daily apps, monthly apps and remote IPs via native save dialog.
- Launch at login on Windows (HKCU Run), Linux/BSD (XDG autostart) and macOS
  (LaunchAgent).
- Single-instance guard, corrupt-config recovery, system/dark/light themes.
- Paper/obsidian visual design: `#fafafa` canvas, white hairline cards,
  `#171717` type and primary actions, terminal-green live/upload accents,
  6px radii, full-radius pills, five-stop spectrum gradient top strip, Geist
  Sans/Mono typography (SIL OFL 1.1), and obsidian dark mode.
- Visible app title and wordmark are lowercase **monnet**; the repository,
  Go module, binary assets and data filenames keep the `netpulse` slug.
- GitHub Actions CI and tag-driven release workflow publishing Windows amd64,
  Linux amd64 and macOS arm64 binaries with `SHA256SUMS`.
- Documentation: README, feature specification, architecture, AGENTS.md,
  CONTRIBUTING, Code of Conduct, Security policy, changelog, issue/PR templates.

[Unreleased]: https://github.com/nahom-network/netpulse/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/nahom-network/netpulse/releases/tag/v0.1.0
