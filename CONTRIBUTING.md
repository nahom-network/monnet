# Contributing to monnet

Thanks for helping make monnet better! Bug reports, platform testing, docs
fixes and focused pull requests are all welcome.

By participating you agree to follow the [Code of Conduct](CODE_OF_CONDUCT.md).
For security issues, do **not** open a public issue; follow [SECURITY.md](SECURITY.md).

## Good first contributions

- Test a release binary on your OS and report what worked or did not.
- Improve platform collectors (especially macOS endpoint attribution or Linux
  arm64 eBPF).
- Add tests around edge cases in aggregation, timezone/day rollover, exports or
  the desktop view models.
- Improve accessibility, keyboard navigation, or small-window layouts.
- Fix documentation mistakes.

For a larger feature, open an issue first so the data model and UI fit the
project. The current feature contract is [docs/FEATURES.md](docs/FEATURES.md) and
the visual rules are in [docs/DESIGN.md](docs/DESIGN.md).

## Development setup

Prerequisites:

- Go **1.27.5** (see `go.mod`)
- Node.js **22+** and pnpm **12+** (`package.json` pins the package manager)
- Wails CLI v2.17+:
  ```bash
  go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.5
  ```
- Native WebView prerequisites:
  - **Linux (Debian/Ubuntu):**
    ```bash
    sudo apt-get install gcc pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev libsoup-3.0-dev
    ```
  - **Windows:** WebView2 Runtime (included with Windows 11 and most Windows 10
    systems). The Wails Windows build is pure Go and does not need MinGW. The
    Windows manifest requests Administrator; run the app elevated (UAC prompt)
    for ETW traffic, remote IPs and DNS-Client domain capture.
  - **macOS:** `xcode-select --install` (Cocoa/WebKit need cgo).

Clone and run:

```bash
git clone https://github.com/nahom-network/monnet.git
cd monnet
pnpm --dir frontend install --frozen-lockfile
pnpm --dir frontend build
wails dev -tags webkit2_41          # live-reloading desktop app (Linux tag)
# or:
make run                            # builds frontend, runs with --data-dir /tmp/monnet-dev
```

`go run` / direct Go builds need `frontend/dist` to exist first, which is why
the frontend build comes before them. `pnpm --dir frontend dev` serves the UI in
a browser for fast styling work, but RPC calls only work inside Wails (`wails
dev`) because browser pages have no `window.go` bindings.

Use a throwaway `--data-dir` while developing so your real history is untouched.
Linux eBPF needs `sudo` or capabilities; without it the app runs in limited
fallback mode and says so.

### Regenerating Wails bindings and frontend assets

After changing an exported method or DTO in `internal/desktop`:

```bash
wails generate module               # rewrites frontend/wailsjs/
```

Commit the regenerated `frontend/wailsjs/` files. If you add an event-only
payload (not part of a method signature), declare its TypeScript interface in
`frontend/src/lib/api.ts`. Keep `src/lib/api.ts` as the only place the UI
imports generated bindings from.

After any UI change, rebuild the embedded production assets and commit the
refreshed output (CI checks it is in sync):

```bash
pnpm --dir frontend build           # rewrites frontend/dist/
```

### Regenerating eBPF bindings

Only needed if you edit `internal/collector/bpf/traffic.bpf.c`:

```bash
sudo apt-get install clang llvm libbpf-dev bpftool
./scripts/gen-ebpf.sh
git add internal/collector/traffic_x86_bpfel.go internal/collector/traffic_x86_bpfel.o
```

The generated Go and object files are committed so users and release builds do
not need clang.

## Checks before opening a PR

```bash
gofmt -w main.go already_*.go internal
go vet ./...
go test ./...
make race
pnpm --dir frontend build           # TypeScript + Vite production build
make build                          # full Linux binary with embedded dist
```

Also compile platform-independent packages for other platforms where possible:

```bash
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build ./internal/collector ./internal/autostart
GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build ./internal/collector ./internal/autostart
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build ./internal/collector ./internal/autostart
```

Full desktop builds for Windows and macOS are exercised by the release
workflow. The Windows exe can also be cross-compiled from Linux with
`CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -tags "desktop,production" .`

### Manual smoke checklist

When changing UI or platform code, run the app with a test data directory
(`wails dev -tags webkit2_41` or a built binary) and check the areas you touched:

- [ ] Overview shows live cards, hovering the 90-second chart shows the crosshair
      and tooltip, cap card, top apps and top IPs; observed domains appear
      beside IPs when domain capture is active and have been learned.
- [ ] Daily report: Previous/Today/Next, search, sort dropdown, top IP (and
      domains) per app, export (native save dialog writes CSV), empty states.
- [ ] Monthly usage: previous/this month, chart hover tooltip, cap card, top
      IPs (with domains), apps, export, empty states.
- [ ] Remote IPs: Today/This month pill toggle, search by IP/domain/app/port,
      domains shown beside IPs, sort, export CSV includes the `domains` column.
- [ ] Settings: switches persist after restart; appearance Light/Dark/System
      updates the UI and native window; Capture domain names toggles capture/
      domain display off/on (off hides cached domains immediately and stops the
      backend; Domain capture status reflects Active/Unavailable/Off); cap and
      retention validation feedback; launch-at-login registers/unregisters;
      clear-history AlertDialog requires confirmation and clears usage rows plus
      cached domains.
- [ ] Domain capture: on Windows (Administrator/UAC prompt) passive DNS names
      appear after a DNS lookup; on Linux (root/CAP_NET_RAW) DNS answers and TLS
      SNI/HTTP Host domains appear; capture errors surface in Settings.
- [ ] Upgrading from a v0.2.0 `netpulse` data directory copies the old DB and
      config into the new `monnet` directory without overwriting existing files.
- [ ] Pause/Resume from header and tray; closing hides to tray when enabled and
      quits when disabled (including on restart with persisted preference).
- [ ] Collector status/limited-mode messaging matches your environment.
- [ ] Window at minimum size (1040×700) has no horizontal overflow or clipped
      controls.

## Coding guidelines

- **Go style:** `gofmt`, `go vet`, small packages, explicit errors wrapped with
  context, no panics for user-facing failures.
- **Keep core UI-independent:** `collector`, `service`, `store`, `report`,
  `config`, `format` and `model` must not import Wails, `internal/desktop` or
  any frontend concept. `internal/desktop` reads through `store` and the
  service's snapshot API.
- **Desktop boundary:** Wails runtime calls and exported RPC methods live in
  `internal/desktop`. Keep methods small: validate inputs, mutate config/service,
  and return DTOs from `view.go`. Do not expose raw internal structs with
  unexported state to bindings.
- **Platform code:** use build tags (`_windows.go`, `_darwin.go`,
  `collector_linux_amd64.go`, etc.) and shared interfaces. Do not add OS-specific
  code to shared files except where build-tagged files are impractical.
- **Frontend:** TypeScript strict mode; React function components and hooks; all
  backend access through `src/lib/api.ts`; shadcn-style primitives live in
  `src/components/ui`; Tailwind utilities + CSS tokens rather than inline color
  literals. Keep UI interactions keyboard-accessible and label icon-only controls.
- **Visual system:** follow [docs/DESIGN.md](docs/DESIGN.md) — no drop shadows,
  no extra chromatic colors, grain-free monochrome surfaces, Geist Sans for
  reading, Geist Mono for labels/metadata, 6px radii, full pills, spectrum strip
  only at the top of the main column.
- **Honest telemetry:** do not present partial/fallback data as full per-app
  data. Update `Collector.Status()` and preserve the limited-mode UI.
- **Tests:** add table-driven unit tests for pure logic. For service tests use
  the fake clock and explicit `App` deltas rather than real processes. Desktop
  view/query tests live in `internal/desktop/view_test.go` and use a temporary
  SQLite store plus a fake collector.
- **Schemas:** bump/add an explicit migration path in `store.go` for schema
  changes; existing user databases must keep working. Add store tests for
  migrations and queries.
- **Dependencies:** prefer the standard library or existing dependencies. New
  dependencies need a clear reason and a cross-platform check; pnpm is the only
  JS package manager.
- **Docs:** update README / docs/FEATURES.md / docs/ARCHITECTURE.md /
  docs/DESIGN.md and CHANGELOG.md for user-visible changes.
- **Generated files:** commit eBPF generated files with C changes; commit
  `frontend/wailsjs` after binding changes and `frontend/dist` after UI changes.

## Commit and pull request conventions

- Use clear, imperative commit subjects (Conventional Commit style welcome,
  e.g. `feat: add remote IP leaderboard`, `fix: handle single-point chart`).
- Keep pull requests focused. Include screenshots for UI changes.
- Describe what changed, why, how you tested it, and any platform limitations.
- Link related issues (`Fixes #123`).
- Do not bump the release version in a normal PR; maintainers tag releases.

## Reporting bugs

Open an issue using the bug report template and include:

- monnet version (`monnet --version`) and OS/architecture/desktop
  environment
- Install method (release asset or source)
- Collector mode shown in Settings (and whether you ran elevated)
- Steps to reproduce, expected vs actual behavior
- Logs if available (`--data-dir` location and relevant stderr)

Do not attach your real `monnet.db` unless you are comfortable sharing your
app usage and remote IP history. A synthetic reproduction with
`--data-dir /tmp/...` is better.

## License

By contributing, you agree that your contributions are licensed under the
[MIT License](LICENSE).
