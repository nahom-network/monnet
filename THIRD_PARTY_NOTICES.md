# Third-party notices

monnet is distributed under the MIT License (see [LICENSE](LICENSE)). It
depends on the following third-party software and assets:

## Bundled fonts and icon

- **Geist Sans** and **Geist Mono** (variable WOFF2)
  - Copyright The Geist Project Authors (https://github.com/vercel/geist-font)
  - Licensed under the **SIL Open Font License, Version 1.1**
  - License text: [`frontend/src/assets/fonts/OFL.txt`](frontend/src/assets/fonts/OFL.txt)
  - Embedded files: `Geist-Variable.woff2`, `GeistMono-Variable.woff2`
- The monnet pulse mark and generated application icon are original project
  assets (MIT).

## Go dependencies

The application links Go modules listed in [`go.mod`](go.mod) / [`go.sum`](go.sum),
including Wails, energye/systray, `modernc.org/sqlite`, `gopsutil`,
`golang-etw`, `cilium/ebpf`, `gofrs/flock`, `golang.org/x/sys` and the
transitive modules pulled in by those libraries. Each module retains its own
license; run `go list -m -json all` or inspect the module cache for full license
texts.

Notable licenses:

- **Wails** (`github.com/wailsapp/wails/v2`) — MIT
- **energye/systray** (`github.com/energye/systray`) — Apache-2.0
- **modernc.org/sqlite** — BSD-3-Clause
- **gopsutil** — BSD-3-Clause
- **golang-etw** — MIT
- **cilium/ebpf** — MIT / BSD-2-Clause
- **gofrs/flock** — BSD-3-Clause
- **golang.org/x/sys** — BSD-3-Clause

## Frontend dependencies

The React/Vite frontend bundles packages installed with pnpm; exact resolved
versions are in [`frontend/pnpm-lock.yaml`](frontend/pnpm-lock.yaml). Notable
packages and their licenses:

- **React**, **React DOM** — MIT
- **Vite** — MIT
- **TypeScript** — Apache-2.0
- **Tailwind CSS** and **@tailwindcss/vite** — MIT
- **shadcn/ui** component patterns / **class-variance-authority** — MIT / Apache-2.0
- **Radix UI** primitives (`@radix-ui/react-*`) — MIT
- **lucide-react** — ISC
- **sonner** — MIT
- **clsx** — MIT
- **tailwind-merge** — MIT
- **tw-animate-css** — MIT

## Runtime platform components

- **Windows:** ETW (`Microsoft-Windows-Kernel-Network` and
  `Microsoft-Windows-DNS-Client`), Win32 APIs and the WebView2 Runtime are
  provided by the operating system. Wails' pure-Go WebView2 loader
  downloads/uses Microsoft's WebView2 bootstrapper if the runtime is missing.
  Domain extraction on Windows uses the built-in DNS Client ETW provider and
  does not bundle a packet-capture driver.
- **Linux:** WebKit2GTK 4.1, GTK 3 and libsoup 3 provide the embedded webview
  and are linked dynamically at build time. eBPF tracing uses kernel kprobes and
  is built with clang + libbpf headers; generated BPF object code is derived
  from the C source in `internal/collector/bpf/`. Domain capture uses the
  kernel's `AF_PACKET` socket interface (no bundled driver).
- **macOS:** WKWebView/WebKit and Cocoa are system frameworks. monnet invokes
  Apple's `/usr/bin/nettop` with its standard command line interface. monnet is
  not affiliated with or endorsed by Apple.

## Design references

The visual language is inspired by Vercel's public design system (monochrome
surfaces, Geist typography, hairline borders, mono metadata stamps). No Vercel
source code, logos or brand assets are included. Design tokens are implemented
in [`frontend/src/index.css`](frontend/src/index.css) and documented in
[docs/DESIGN.md](docs/DESIGN.md).
