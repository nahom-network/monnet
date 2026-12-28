# Security Policy

## Supported versions

| Version | Supported |
|---------|-----------|
| 0.4.x   | Yes       |
| < 0.4   | No        |

## Reporting a vulnerability

Please do **not** open a public issue for a security problem. Use GitHub's
private vulnerability reporting:

1. Go to the repository's **Security** tab.
2. Click **Report a vulnerability**.
3. Include affected version, platform, reproduction steps and impact.

If private reporting is unavailable, contact the maintainer
[@nahom-network](https://github.com/nahom-network) through GitHub and ask for a
private channel before sharing details.

You can expect an initial acknowledgement within a few days. Please give the
maintainer a reasonable window to investigate and release a fix before any
public disclosure. Credit will be given in the advisory/release notes unless
you prefer otherwise.

## Scope

monnet is a local desktop app. Areas of particular interest:

- Local privilege/permission mistakes in platform collectors
- Domain capture vulnerabilities: packet/DNS/TLS/HTTP parser memory safety, unbounded flow-buffer or packet-capture resource use, ETW session abuse, or exposure of captured domains to other local users
- Wails binding/IPC exposure, unexpected webview navigation, or unsafe handling of RPC inputs
- Frontend dependency or embedded-asset supply-chain issues
- SQLite injection, path traversal, or unsafe file handling in exports/imports
- Accidental storage or exfiltration of packet payloads, page content/URLs,
  credentials, browsing history, or telemetry (extracted domains and counters
  are intentionally stored locally)
- Release workflow or supply-chain weaknesses (for example, secrets exposed to
  pull request builds)
- Denial of service from crafted local data/config files

The following are generally out of scope:

- Missing code signing / notarization on release binaries (known limitation in
  v0.4.0; verify downloads using `SHA256SUMS`)
- The need for Administrator/root/CAP_BPF/CAP_NET_RAW to obtain full per-app, remote-IP and domain attribution (the Windows manifest requests Administrator)
- Attack scenarios that already require local code execution as the same user
  or administrator
- Vulnerabilities in third-party dependencies without a demonstrated impact on
  monnet (please also report those upstream)

## Privacy and packet-handling notes

monnet intentionally stores only:

- application display name and executable path
- download/upload byte counts per local day
- remote IP address, remote port and transport protocol per app/day
- domain names learned for remote IPs (cached locally)
- preferences (tray, startup, theme, cap, retention and domain-capture toggle)

Domain capture works locally and differs by platform:

- **Windows:** the app runs elevated (manifest `requireAdministrator`) and reads
  DNS Client ETW events (query name, status and returned IPv4/IPv6 answers) from
  the built-in `Microsoft-Windows-DNS-Client` provider. It does not install a
  kernel driver or read TLS/HTTP packet payloads on Windows.
- **Linux:** the app opens an `AF_PACKET` raw socket (root or `CAP_NET_RAW`) and
  transiently inspects captured frames: DNS responses, TLS ClientHello SNI and
  HTTP `Host` headers are parsed in memory to extract domains; packet payload
  bytes are not persisted.
- **macOS:** remote-IP and domain attribution are unavailable via `nettop`.

monnet does not store packet payloads, page content, URLs or screenshots and
sends no telemetry. **Capture domain names** can be disabled in Settings, which
stops capture and hides cached domains; **Clear all history** also removes cached
domains. The database is stored locally in the user config directory (`monnet`;
legacy v0.2.0 `netpulse` data is copied once on first launch).

## Release integrity

Every tagged release publishes `SHA256SUMS` alongside the binaries. Verify a
download before running it:

```bash
sha256sum -c SHA256SUMS --ignore-missing
```

Release builds are built by GitHub Actions from tagged commits. If you find a
way to tamper with that pipeline or its artifacts, report it privately.
