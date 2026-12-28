# Security Policy

## Supported versions

| Version | Supported |
|---------|-----------|
| 0.2.x   | Yes       |
| < 0.2   | No        |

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
- Wails binding/IPC exposure, unexpected webview navigation, or unsafe handling of RPC inputs
- Frontend dependency or embedded-asset supply-chain issues
- SQLite injection, path traversal, or unsafe file handling in exports/imports
- Accidental collection or exfiltration of packet payloads, URLs, DNS history,
  credentials, or telemetry
- Release workflow or supply-chain weaknesses (for example, secrets exposed to
  pull request builds)
- Denial of service from crafted local data/config files

The following are generally out of scope:

- Missing code signing / notarization on release binaries (known limitation in
  v0.2.0; verify downloads using `SHA256SUMS`)
- The need for Administrator/root/CAP_BPF to obtain full per-app attribution
- Attack scenarios that already require local code execution as the same user
  or administrator
- Vulnerabilities in third-party dependencies without a demonstrated impact on
  monnet (please also report those upstream)

## Privacy design notes

monnet intentionally collects only:

- application display name and executable path
- download/upload byte counts per local day
- optional remote IP address, remote port and transport protocol per app/day
- preferences (tray, startup, theme, cap and retention)

It does not capture payloads, page URLs, DNS queries, or screenshots, and it
does not make outbound network connections of its own. The database is stored
locally in the user config directory.

## Release integrity

Every tagged release publishes `SHA256SUMS` alongside the binaries. Verify a
download before running it:

```bash
sha256sum -c SHA256SUMS --ignore-missing
```

Release builds are built by GitHub Actions from tagged commits. If you find a
way to tamper with that pipeline or its artifacts, report it privately.
