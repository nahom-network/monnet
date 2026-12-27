# Contributing to NetPulse

Thanks for helping make NetPulse better! Bug reports, platform testing, docs
fixes and focused pull requests are all welcome.

By participating you agree to follow the [Code of Conduct](CODE_OF_CONDUCT.md).
For security issues, do **not** open a public issue; follow [SECURITY.md](SECURITY.md).

## Good first contributions

- Test a release binary on your OS and report what worked or did not.
- Improve platform collectors (especially macOS endpoint attribution or Linux
  arm64 eBPF).
- Add tests around edge cases in aggregation, timezone/day rollover, or exports.
- Improve accessibility, keyboard navigation, or small-window layouts.
- Fix documentation mistakes.

For a larger feature, open an issue first so the data model and UI fit the
project. The current feature contract is [docs/FEATURES.md](docs/FEATURES.md).

## Development setup

Prerequisites:

- Go **1.27.5** (see `go.mod`)
- Git
- C compiler and Fyne native dependencies:
  - **Linux (Debian/Ubuntu):**
    ```bash
    sudo apt-get install gcc libgl1-mesa-dev xorg-dev libxkbcommon-dev libwayland-dev
    ```
  - **Windows:** MSYS2 with `mingw-w64-x86_64-gcc`; add
    `C:\msys64\mingw64\bin` to `PATH` (Git Bash: `/c/msys64/mingw64/bin`).
  - **macOS:** `xcode-select --install`

Clone and run:

```bash
git clone https://github.com/nahom-network/netpulse.git
cd netpulse
go mod download
go run ./cmd/netpulse --data-dir /tmp/netpulse-dev
```

Use a throwaway `--data-dir` while developing so your real history is untouched.
Linux eBPF needs `sudo` or capabilities; without it the app runs in limited
fallback mode and says so.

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
gofmt -w cmd internal
go vet ./...
go test ./...
make race
```

Also compile collector/autostart packages for other platforms where possible:

```bash
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build ./internal/collector ./internal/autostart
GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build ./internal/collector ./internal/autostart
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build ./internal/collector ./internal/autostart
```

Full GUI builds for Windows and macOS are exercised by the release workflow.

### Manual smoke checklist

When changing UI or platform code, run the app with a test data directory and
check the areas you touched:

- [ ] Overview shows live cards, chart, cap meter, top apps and top IPs.
- [ ] Daily report: Previous/Today/Next, search, sort, top IP per app, export.
- [ ] Monthly usage: previous/this month, chart, cap meter, apps, top IPs, export.
- [ ] Remote IPs: Today/This month toggle, sort, search, export.
- [ ] Settings: preferences persist after restart; cap and retention validation;
      clear-history confirmation; theme rebuild.
- [ ] Pause/Resume from header and tray; closing hides to tray when enabled and
      quits when disabled.
- [ ] Collector status/limited-mode messaging matches your environment.

## Coding guidelines

- **Go style:** `gofmt`, `go vet`, small packages, explicit errors wrapped with
  context, no panics for user-facing failures.
- **Keep core UI-independent:** `collector`, `service`, `store`, `report` and
  `config` must not import Fyne or the UI package. The UI reads through `store`
  and the service's snapshot API.
- **Platform code:** use build tags (`_windows.go`, `_darwin.go`,
  `collector_linux_amd64.go`, etc.) and the shared interfaces. Do not add
  OS-specific code to shared files.
- **Fyne thread safety:** UI mutations from goroutines must go through
  `fyne.Do`.
- **Honest telemetry:** do not present partial/fallback data as full per-app
  data. Update `Collector.Status()` and preserve the limited-mode UI.
- **Tests:** add table-driven unit tests for pure logic. For service tests use
  the fake clock and explicit `App` deltas rather than real processes.
- **Schemas:** bump/add an explicit migration path in `store.go` for schema
  changes; existing user databases must keep working. Add store tests for
  migrations and queries.
- **Dependencies:** prefer the standard library or existing dependencies. New
  dependencies need a clear reason and a cross-platform check.
- **Docs:** update README / docs/FEATURES.md / docs/ARCHITECTURE.md and
  CHANGELOG.md for user-visible changes.
- **Generated files:** commit eBPF generated files together with C changes.

## Commit and pull request conventions

- Use clear, imperative commit subjects (Conventional Commit style welcome,
  e.g. `feat: add remote IP leaderboard`, `fix: handle single-point chart`).
- Keep pull requests focused. Include screenshots for UI changes.
- Describe what changed, why, how you tested it, and any platform limitations.
- Link related issues (`Fixes #123`).
- Do not bump the release version in a normal PR; maintainers tag releases.

## Reporting bugs

Open an issue using the bug report template and include:

- NetPulse version (`netpulse --version`) and OS/architecture/desktop
  environment
- Install method (release asset or source)
- Collector mode shown in Settings (and whether you ran elevated)
- Steps to reproduce, expected vs actual behavior
- Logs if available (`--data-dir` location and relevant stderr)

Do not attach your real `netpulse.db` unless you are comfortable sharing your
app usage and remote IP history. A synthetic reproduction with
`--data-dir /tmp/...` is better.

## License

By contributing, you agree that your contributions are licensed under the
[MIT License](LICENSE).
