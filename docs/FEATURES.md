# monnet feature specification

This document is the product contract for monnet. The **requested** features came
from the initial brief; the **professional additions** were proposed before
implementation and are part of v0.5.0 rather than future promises.

## Requested

| # | Feature | Behaviour |
|---|---------|-----------|
| R1 | Native desktop app | Go backend with Wails (`github.com/wailsapp/wails/v2`) and a React 19 + Vite + Tailwind CSS + shadcn/ui frontend for Windows, Linux and macOS. |
| R2 | Background / tray operation | Closing the window hides it to the system tray. The collector keeps running. The tray menu can open the window, pause/resume monitoring and quit. |
| R3 | Network input/output monitoring | Track received (download) and sent (upload) bytes continuously; show live rates and a rolling 90-second chart. |
| R4 | Per-application combined usage | Resolve traffic to the owning process/application. Each row shows download, upload and their combined total. |
| R5 | Daily report | Pick a day (with previous/next/today navigation). Apps are ranked from most data used to least, with totals, share, and application count. |
| R6 | Monthly filter | Browse usage by calendar month, including totals, daily averages, a per-day chart and a monthly per-application ranking. |
| R7 | Remote IP attribution | Show which remote IP address received/sent the most data, overall and per selected period, with contributing apps, ports and the observed domain name(s) in a dedicated Domain column. Domains come from passive DNS correlation and, where supported, packet-level TLS SNI / HTTP Host extraction — never reverse DNS. The daily app report also shows each app's top remote IP and a separate Domain column. |
| R8 | Cross-platform | Windows is the primary target; Linux and macOS are supported with platform collectors and graceful fallbacks. |
| R9 | Release automation | GitHub Actions builds binaries for Windows, Linux and macOS on every version tag (`v*`) and attaches them (plus checksums) to a GitHub Release. |

## Professional additions

| # | Feature | Why it belongs in a real monitor |
|---|---------|-----------------------------------|
| P1 | Live overview dashboard | Today's download, upload, combined total, active apps, live speed and 90-second sparkline make the app useful at a glance. |
| P2 | Top remote IPs view + per-app top IP | A byte total is only actionable when you know the destination. The dedicated view ranks IPs most-to-least, supports today/month filtering and search, and shows the top app, port and share. |
| P3 | Search and multiple sort orders | Daily and monthly app tables and the remote-IP table can be sorted most-used first, least-used first, by name, download or upload. Search narrows large lists. |
| P4 | Persistent local history | SQLite (pure-Go driver) stores daily per-app and per-IP counters in WAL mode, surviving restarts with batched transactions. |
| P5 | Tray conveniences and startup options | Close-to-tray, start minimized, and launch at login (Windows registry, Linux XDG autostart, macOS LaunchAgent). A one-time tray notification explains where the window went. |
| P6 | Data cap and quota alerts | Set a monthly cap in GB. The UI shows a progress bar/remaining data; desktop notifications fire at 80% and 100% once per month. |
| P7 | Retention controls | Keep history for a configurable number of days; prune on launch and when the setting changes. |
| P8 | CSV export | Export the selected day, selected month, or remote-IP report with a native save dialog and spreadsheet-friendly columns. |
| P9 | Pause / resume | Temporarily stop collection without quitting; the tray and header reflect the paused state. |
| P10 | Collector status and fallback | A diagnostics card reports the active collector, privilege requirements and errors. If per-process tracing is unavailable, monnet falls back to system-wide interface counters labelled "System (unattributed)" instead of silently showing zero. |
| P11 | Single-instance guard | Prevents two copies from double-counting bytes and racing on the database. |
| P12 | Theme preference | **Light (paper, default)**, obsidian **Dark**, or **System**, persisted in the local config and reflected in both the web UI and native window theme. Uses bundled Geist Sans/Mono variable typography and the monochrome Vercel-inspired tokens: hairline borders, 6px surfaces, obsidian actions, terminal-green functional accent, 2px spectrum strip. |
| P13 | Privacy by design | Local-only storage with no telemetry and no cloud. Packet inspection for domain extraction happens transiently in memory (DNS answers plus TLS ClientHello SNI / HTTP Host on Linux; Windows uses the built-in DNS Client ETW provider) and payload contents are never persisted. All stored data stays in the local data directory. |
| P14 | Data reset with confirmation | Clear all stored history from Settings behind an explicit confirmation dialog. |
| P15 | Open-source project hygiene | README, AGENTS.md, CONTRIBUTING.md, CODE_OF_CONDUCT.md, SECURITY.md, issue/PR templates, CI, tests, license and architecture notes. |
| P16 | Passive domain attribution | Learn domains from real traffic without reverse DNS: Windows uses the built-in DNS-Client ETW provider (events 3008/3018 query names + returned IPs, with MatchAnyKeyword 0); Linux captures packets to parse DNS answers, TLS ClientHello SNI and HTTP Host headers. Cache IP→domain mappings locally in SQLite, show them in dedicated Domain columns in tables, in compact ranking rows and top-IP cards, and in search; include a `domains` column in remote-IP CSV exports, surface capture status/errors in Settings, and expose an on/off switch. The Windows app runs elevated (Administrator manifest) to enable ETW and capture. |
| P17 | Resizable table columns | Every column in the daily/monthly application tables and Remote IPs leaderboard except the row-number column can be resized by dragging its header edge. Widths persist locally per table; double-clicking a handle resets the column; responsive breakpoints remove hidden columns from the grid. |

## Platform collection matrix

| Platform | Per-app collector | Remote IPs | Fallback |
|----------|-------------------|------------|----------|
| Windows 10/11 | ETW real-time session on `Microsoft-Windows-Kernel-Network` (TCP/UDP IPv4/IPv6 send/receive events, resolved to PIDs) | Yes — addresses/ports from ETW events | System-wide interface counters (`System (unattributed)`) |
| Linux (amd64) | eBPF kprobes on TCP/UDP send/receive using CO-RE socket reads, per-PID counters (requires root or `CAP_BPF` + `CAP_PERFMON`) | Yes — remote address/port from the socket, when tracing is permitted | `/proc/net/dev` via gopsutil (`System (unattributed)`) |
| Linux (other architectures) | Not available | Not available | `/proc/net/dev` via gopsutil (`System (unattributed)`) |
| macOS | `nettop` per-process counters (polled each sample interval) | Not attributed on macOS in v0.5.0 (nettop's per-process summary does not include peers) | Interface counters via gopsutil (`System (unattributed)`) |

### Domain capture sources

| Platform | Domain source | Privileges |
|----------|---------------|------------|
| Windows 10/11 | `Microsoft-Windows-DNS-Client` ETW events 3008/3018 (network/cached query completed): query name + returned IPv4/IPv6 answers; requires packet capture privilege/service | App manifest requests Administrator (UAC) |
| Linux (all arches, capture) | `AF_PACKET` raw socket: DNS response answers, TLS ClientHello SNI and HTTP `Host` headers (first TCP client payload, reassembled across segments) | root or `CAP_NET_RAW` |
| macOS | Not available (nettop does not expose peers or payloads) | — |

## Non-goals for v0.5.0

- Storing raw packet captures or payload contents, URL/browsing history, or firewall/blocking controls.
- Router-wide or multi-device monitoring (monnet measures the computer it runs on).
- Cloud sync, user accounts, or a remote dashboard.
