# Third-party notices

NetPulse is distributed under the MIT License (see [LICENSE](LICENSE)). It
depends on the following third-party software and assets:

## Bundled fonts

- **Geist Sans** and **Geist Mono**
  - Copyright 2026 The Geist Project Authors (https://github.com/vercel/geist-font)
  - Licensed under the **SIL Open Font License, Version 1.1**
  - The full license text is included at
    [`internal/assets/fonts/OFL.txt`](internal/assets/fonts/OFL.txt).
  - Embedded files: `Geist-Regular.ttf`, `Geist-SemiBold.ttf`,
    `GeistMono-Regular.ttf`.

## Go dependencies

The application links Go modules listed in [`go.mod`](go.mod) / [`go.sum`](go.sum),
including Fyne, `modernc.org/sqlite`, `gopsutil`, `golang-etw`, `cilium/ebpf`,
`gofrs/flock` and `golang.org/x/sys`. Each module retains its own license; run
`go list -m -json all` or inspect the module cache for full license texts.

Notable licenses:

- **Fyne** (`fyne.io/fyne/v2`) — BSD-3-Clause
- **modernc.org/sqlite** — BSD-3-Clause
- **gopsutil** — BSD-3-Clause
- **golang-etw** — MIT
- **cilium/ebpf** — MIT / BSD-2-Clause
- **gofrs/flock** — BSD-3-Clause
- **golang.org/x/sys** — BSD-3-Clause

## Runtime platform components

- Windows: ETW (`Microsoft-Windows-Kernel-Network`) and Win32 APIs are provided
  by the operating system.
- Linux: eBPF tracing uses kernel kprobes and is built with clang + libbpf
  headers; generated BPF object code is derived from the C source in
  `internal/collector/bpf/`.
- macOS: NetPulse invokes Apple's `/usr/bin/nettop` with its standard command
  line interface. NetPulse is not affiliated with or endorsed by Apple.

## Design tokens

The interface uses a paper/obsidian design system with hairline surfaces,
terminal-green accents and a five-stop spectrum gradient. The tokens live in
`internal/ui/theme.go`.
