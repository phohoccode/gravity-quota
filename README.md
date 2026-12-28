<div align="center">

<img src="site/public/favicon.svg" alt="GravityQuota logo" width="72" height="72" />

# GravityQuota

**Local-first Windows quota monitor for Google Antigravity.**

Track remaining AI model limits, reset countdowns, desktop alerts, and local usage history across multiple accounts from one lightweight terminal dashboard or system tray icon.

<p>
  <a href="https://github.com/phohoccode/gravity-quota/releases/latest"><img src="https://img.shields.io/github/v/release/phohoccode/gravity-quota?label=release" alt="Latest Release" /></a>
  <a href="https://github.com/phohoccode/gravity-quota/actions/workflows/release.yml"><img src="https://github.com/phohoccode/gravity-quota/actions/workflows/release.yml/badge.svg" alt="Release Windows workflow" /></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-7c3aed" alt="MIT License" /></a>
  <a href="#system-requirements"><img src="https://img.shields.io/badge/platform-Windows%20x64-0078D4" alt="Windows x64" /></a>
  <a href="go.mod"><img src="https://img.shields.io/badge/Go-1.26%2B-00ADD8?logo=go&logoColor=white" alt="Go 1.26+" /></a>
</p>

<p>
  <strong>English</strong> · <a href="README.vi.md">Tiếng Việt</a>
</p>

<p>
  <a href="https://gq.phodev.xyz/">Website</a> ·
  <a href="https://github.com/phohoccode/gravity-quota/releases/latest">Download</a> ·
  <a href="#quick-start">Quick Start</a> ·
  <a href="docs/CLI_REFERENCE.md">CLI Reference</a> ·
  <a href="docs/ARCHITECTURE.md">Architecture</a>
</p>

<br />

<img src="docs/assets/dashboard-windows-terminal.png" alt="GravityQuota v0.5.0 dashboard in Windows Terminal showing multiple account profiles, quota bars, alert status, and compact key hints" width="900" />

<sub><em>GravityQuota v0.5.0 running in Windows Terminal (illustrative demo data).</em></sub>

</div>

---

## Overview

When working with multiple **Google Antigravity** accounts, checking remaining limits and reset times usually means switching contexts repeatedly. **GravityQuota** (`gq`) solves this with a single, quiet Windows CLI/TUI utility and system tray companion that shows every connected profile in one place—while keeping OAuth, credentials, and quota storage strictly local on your machine.

> **Important scope note:** GravityQuota only **monitors and displays** quotas reported by the official Google Antigravity CLI (`agy`). It does **not** bypass or increase limits, count raw API tokens, send telemetry, or automatically switch accounts inside your IDE.

## Key Features

- **Isolated multi-account profiles** — Keep work and personal Antigravity sessions separated under `%LOCALAPPDATA%\GravityQuota` with Windows NTFS private ACLs.
- **Interactive terminal dashboard (TUI)** — View remaining limits by model group, progress bars, reset countdowns, multi-account **Overview (`O`)**, and compact **Actions (`M`)** / **Settings (`S`)** dialogs.
- **Adaptive refresh scheduling** — Supports **Adaptive** (30s selected / 120s background with jitter), **Fixed Interval**, and **Manual Only** modes with clear freshness labels (`Live`, `Cached`, `Stale`, `Unavailable`).
- **Windows System Tray & Toast alerts** — Minimize with `T` (or `gq tray -d`) to a dynamic color-coded `GQ` tray icon with a 2-line tooltip, **Focus account** switcher, anti-spam alerts (once per reset cycle), and suggestions for the backup account with the most remaining quota.
- **Local quota history & analytics (`F4`)** — Store snapshots locally in SQLite (`modernc.org/sqlite`), inspect trends from `1h` to `90d`, view reset markers (`R`), compare up to 3 accounts, see rough depletion estimates, and export CSV/JSON safely.
- **Scriptable CLI & JSON output** — Integrate checks into PowerShell or automation workflows with `gq quota --json`, `gq refresh`, `gq watch`, `gq history`, `gq analytics`, `gq alerts`, `gq tray`, `gq doctor`, and `gq version --json`.

## Screenshots

| System Tray & Windows Toast Alerts (`T` / `gq tray`) | Local History & Analytics (`F4`) |
| :---: | :---: |
| <img src="docs/assets/tray-and-alerts.png" alt="GravityQuota dynamic tray icon states, Focus account menu, and native Windows Toast notifications" width="460" /> | <img src="docs/assets/analytics-windows-terminal.png" alt="GravityQuota F4 analytics chart showing 6-hour quota history, reset markers, and remaining time estimate" width="460" /> |
| <sub>Color-coded `GQ` icon, 2-line tooltip, right-click switcher, and smart alerts.</sub> | <sub>Trend chart (`1h`–`90d`), reset markers (`R`), and percentage-point usage.</sub> |

| Quick Actions Menu (`M`) | Settings (`S`) |
| :---: | :---: |
| <img src="docs/assets/actions-windows-terminal.png" alt="GravityQuota M Actions popup menu for managing accounts" width="460" /> | <img src="docs/assets/settings-windows-terminal.png" alt="GravityQuota S Settings view for refresh, history, and alert configuration" width="460" /> |
| <sub>Refresh all, filter, add, re-authenticate, rename, or remove profiles.</sub> | <sub>Configure Adaptive/Fixed/Manual refresh, history retention, and Toast alerts.</sub> |

<sub>*All screenshots use illustrative demo data.*</sub>

## System Requirements

| Requirement | Details |
| --- | --- |
| **Operating System** | Windows 10 or Windows 11 (`x64` / `amd64`) |
| **Filesystem** | Local **NTFS** volume (required for protected ACL profile isolation; network/FAT32 drives are unsupported) |
| **Dependency** | Official [Google Antigravity CLI](https://antigravity.google) (`agy` — can be installed from inside GravityQuota on first launch) |
| **Build from Source** | Go `1.26+` on Windows `x64` (no CGO required) |

## Installation

### Download pre-built release (Windows x64)

Download the latest release from [**GitHub Releases**](https://github.com/phohoccode/gravity-quota/releases/latest):

1. **Recommended — ZIP + PATH installer:** Download `GravityQuota-v<version>-windows-amd64.zip`, extract it, and run in PowerShell:

   ```powershell
   .\install-windows.ps1            # Installs gq.exe to %LOCALAPPDATA%\Programs\GravityQuota and adds it to user PATH
   .\install-windows.ps1 -Uninstall # Removes gq.exe and PATH entry (retains profile data)
   ```

2. **Portable single executable:** Download `gq.exe` and double-click it to open the dashboard (or run it directly from Windows Terminal).

> **Windows SmartScreen notice:** `gq.exe` is currently unsigned (`Authenticode: NotSigned`). On first launch, Windows may display *"Windows protected your PC"*. Verify the SHA-256 hash below first, then select **More info → Run anyway** if you choose to proceed.

### Verify checksum (SHA-256)

Compare your downloaded file against `SHA256SUMS.txt` attached to the GitHub Release:

```powershell
Get-FileHash .\gq.exe -Algorithm SHA256
```

### Build from source

Requires **Go 1.26+** on Windows `x64`:

```powershell
# Quick build
go build -o gq.exe ./cmd/gq
.\gq.exe

# Full release-style package (dist\gq.exe, ZIP, notices, SHA256SUMS.txt)
.\scripts\build-windows.ps1
```

## Quick Start

1. Run `gq` in Windows Terminal (or double-click `gq.exe`).
2. If `agy` is not installed yet, select **Set up → Install** and press `Enter`.
3. Press `A` to add a profile, enter a lowercase name (e.g., `work`), select **Continue with Google**, and finish sign-in in your browser.
4. GravityQuota verifies the isolated session and displays your quotas automatically.
5. Press `T` anytime to minimize to the **Windows System Tray**, or `F4` to inspect local history charts.

### Essential Dashboard Shortcuts

| Key | Action |
| --- | --- |
| `R` / `Shift+R` | Refresh selected account / Refresh all accounts |
| `M` | Open **Actions** menu (Refresh All, Find, Add, Sign in, Rename, Remove) |
| `A` / `L` / `N` / `D` | Direct Add / Re-login / Rename / Remove profile |
| `/` | Filter accounts by profile name |
| `O` | Open multi-account **Overview** |
| `F4` | Open local **Analytics** & usage charts |
| `T` | Minimize to **Windows System Tray** focused on selected account |
| `S` | Open **Settings** (Refresh mode, History, Toast alerts; `T` sends a test alert) |
| `F3` / `?` / `Q` | About / Help / Quit |

## CLI Usage

Run `gq --help` or see the complete [CLI Reference](docs/CLI_REFERENCE.md) for every command, flag, and configuration field.

```powershell
# Manage profiles & verify environment
gq add work
gq login work
gq list
gq doctor

# Inspect and monitor quotas
gq quota                        # Show all profiles
gq quota --json                 # Machine-readable JSON output on stdout
gq refresh work                 # Request a fresh live snapshot for one profile
gq watch --interval 5m          # Monitor continuously in the terminal

# Local history & analytics (never calls agy)
gq history settings --enabled=true --retention 30
gq history work --range 7d
gq analytics work --range 24h --json
gq history export work --range 7d --format csv --out work-history.csv

# System tray & desktop alerts
gq tray -d --account work       # Start tray monitor in the background focused on work
gq alerts status                # Show current alert settings
gq alerts test                  # Send a test Windows Toast notification
gq alerts config --threshold 15 # Warn below 15% remaining quota

# Product & build metadata
gq version --json
```

### Data Freshness States

| Status | Meaning |
| --- | --- |
| `Live` | Fresh quota snapshot fetched directly from Antigravity. |
| `Cached` | Recent snapshot reused within `--cache-ttl` (default `15s`) to avoid redundant calls. |
| `Stale` | Older saved snapshot retained after a failed refresh or pending retry (`>= 5m` in TUI). |
| `Unavailable` | No snapshot available yet, or the profile requires a new Google sign-in. |

## Architecture Overview

GravityQuota delegates authentication and quota retrieval to the official `agy` binary in isolated subprocesses—there is no GravityQuota backend server, proxy, or telemetry endpoint.

```mermaid
flowchart LR
    U[User · TUI / CLI / Tray] --> GQ[GravityQuota gq.exe]
    GQ --> P[Profile Store · Local NTFS + ACL]
    GQ --> A[Official agy CLI Subprocess]
    A --> G[Google OAuth & Antigravity Quota]
    P --> H[Local SQLite History & Exports]
    GQ --> T[Windows System Tray & Toast Alerts]
```

See [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) for package responsibilities, scheduler design, and the static landing site pipeline (`site/`).

## Measured Performance Highlights

Controlled local checks on Windows 11 (`x64`), Intel Core i5-11400H, Go `1.27.5` (mock/idle harnesses — not provider SLOs):

| Metric | Observed Result | Scope |
| --- | --- | --- |
| Idle TUI memory | `19.6–20.9 MB` working set | Empty store, 3 × 60s idle windows |
| TUI render (500 profiles) | `0.76 ms/frame` | Synthetic stress view, `120×40` terminal |
| CLI startup (`gq version`) | `29.5 ms` median (`p95 50.8 ms`) | 30 direct starts, stdout/stderr redirected |
| Scheduler due-check (500 profiles) | `70.41 µs/tick` | `12 KB/tick`, mock scheduler harness |

Full methodology, caveats, and analytics scale runs are documented in [docs/audit/PERFORMANCE_REPORT.md](docs/audit/PERFORMANCE_REPORT.md) and [docs/audit/ANALYTICS_PERFORMANCE_REPORT.md](docs/audit/ANALYTICS_PERFORMANCE_REPORT.md).

## Project Structure

```text
gravity-quota/
├── cmd/
│   ├── gq/                 CLI and TUI entry point
│   ├── notices/            Third-party license notice generator
│   └── release/            Windows build metadata & resource generator
├── internal/
│   ├── agy/                Official Antigravity CLI integration (OAuth, quota probe, Job Object)
│   ├── alerts/             Transition evaluation, anti-spam cooldown, Windows Toast alerts
│   ├── analytics/          Metrics, reset evidence, forecasts, CSV/JSON report export
│   ├── buildinfo/          Centralized product identity and build metadata
│   ├── dashboard/          Bubble Tea TUI, views, and adaptive refresh scheduler
│   ├── history/            Local SQLite observation storage and export helpers
│   ├── profiles/           Profile store, NTFS ACL isolation, locking, and cache
│   ├── release/            Release metadata and icon validation
│   └── tray/               Windows System Tray and dynamic status icon rendering
├── scripts/                Windows build, install, validation, and isolation scripts
├── site/                   Bilingual Astro + Tailwind landing site & PWA (gq.phodev.xyz)
└── docs/                   Architecture, CLI reference, analytics, audit, legal, and assets
```

## Documentation

- **Users & Developers:** [CLI Reference](docs/CLI_REFERENCE.md) · [Architecture](docs/ARCHITECTURE.md) · [Content Governance](docs/CONTENT_GOVERNANCE.md)
- **Analytics & Storage:** [Analytics Architecture](docs/analytics/ARCHITECTURE.md) · [Metrics](docs/analytics/ANALYTICS_METRICS.md) · [Database Schema](docs/analytics/DATABASE_SCHEMA.md) · [Data Retention](docs/analytics/DATA_RETENTION.md) · [Privacy Notes](docs/analytics/PRIVACY.md)
- **Audits & Engineering:** [Security Audit](docs/audit/SECURITY_AUDIT.md) · [Threat Model](docs/audit/THREAT_MODEL.md) · [Performance Report](docs/audit/PERFORMANCE_REPORT.md) · [Known Issues](docs/audit/KNOWN_ISSUES.md) · [Research Notes](docs/research.md)
- **Community & Governance:** [Changelog](CHANGELOG.md) · [Contributing](CONTRIBUTING.md) · [Security Policy](SECURITY.md) · [Code of Conduct](CODE_OF_CONDUCT.md) · [Support](SUPPORT.md)

## Known Limitations

- **Windows x64 only:** Profile isolation, Windows System Tray, and Toast notifications target native Windows features; macOS and Linux are not currently supported.
- **Unsigned binary:** `gq.exe` is not yet signed with an Authenticode certificate, and a custom embedded `.ico` asset is pending owner approval ([ICON_REQUIREMENTS.md](docs/assets/ICON_REQUIREMENTS.md)).
- **Provider identity signal (`GQ-SEC-005`):** Account binding currently reads an internal `agy` diagnostic log message (fail-closed if changed by a future `agy` release).
- **Analytics units & estimates:** History records snapshots only during successful live refreshes and measures changes in **percentage points (pp)**—not raw token counts. Forecasts are estimates, not guarantees.
- **Filesystem isolation boundary:** Windows NTFS ACLs protect profile folders at the OS user boundary; they are not full-disk encryption against local administrators or malware running under the same user.

See [docs/audit/KNOWN_ISSUES.md](docs/audit/KNOWN_ISSUES.md) for the complete list of validation gaps.

## Contributing & Support

Contributions, bug reports, and documentation improvements are welcome! Please read [CONTRIBUTING.md](CONTRIBUTING.md) and our [Code of Conduct](CODE_OF_CONDUCT.md) before opening a pull request. For questions or troubleshooting, see [SUPPORT.md](SUPPORT.md).

## Security

Please report potential vulnerabilities privately instead of opening public issues. See [SECURITY.md](SECURITY.md) for supported versions, disclosure guidance, and security boundaries.

## Acknowledgements

GravityQuota is built with open-source packages including [Cobra](https://github.com/spf13/cobra), [Bubble Tea](https://github.com/charmbracelet/bubbletea), [Lip Gloss](https://github.com/charmbracelet/lipgloss), [Bubbles](https://github.com/charmbracelet/bubbles), [Catppuccin](https://github.com/catppuccin/go), and [modernc.org/sqlite](https://gitlab.com/cznic/sqlite). See [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) for complete attribution and upstream license texts.

## License

Released under the [MIT License](LICENSE) · Copyright © 2026 **phohoccode**.

GravityQuota is an independent open-source project and is **not** affiliated with, endorsed by, or sponsored by Google.
