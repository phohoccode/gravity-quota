# Changelog

All notable changes to **GravityQuota** are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html)
for tagged releases (`vMAJOR.MINOR.PATCH`).

## [Unreleased]

### Added

- Bilingual static landing site and PWA under `site/` (Astro 5 + Tailwind CSS v4) with English (`/`) and Vietnamese (`/vi/`) pages, Graphite & Violet theme, dark/light toggle, Orbital Quota Arc SVG mark, offline page, and Cloudflare Pages deployment configuration (`site/wrangler.jsonc`).
- Separate `1119×632` screenshots for Actions (`docs/assets/actions-windows-terminal.png`) and Settings (`docs/assets/settings-windows-terminal.png`).
- Product feature registry and website content governance guide (`docs/CONTENT_GOVERNANCE.md`).
- Standardized international documentation: English `README.md`, Vietnamese `README.vi.md`, `CHANGELOG.md`, `CONTRIBUTING.md`, `SECURITY.md`, `CODE_OF_CONDUCT.md`, `SUPPORT.md`, `docs/CLI_REFERENCE.md`, `docs/ARCHITECTURE.md`, and GitHub issue/PR templates.

### Changed

- Removed redundant `.github/workflows/deploy-pages.yml` workflow (deployments run automatically via Cloudflare Pages Git integration on `main`).
- Updated `site/src/i18n/en.ts` and `site/src/i18n/vi.ts` CLI reference links to point to `docs/CLI_REFERENCE.md`.
- Updated `AGENTS.md` with website content governance guidelines.

## [0.5.0] - 2026-12-14

### Added

- Windows Toast desktop alerts (`internal/alerts`, `gq alerts` subcommands: `status`, `test`, `enable`, `disable`, `mute`, `unmute`, `config`) with low-quota threshold warnings, reset alerts, sign-in alerts, anti-spam cooldown (once per reset cycle), alert batching, and backup account suggestions.
- Windows System Tray companion (`internal/tray`, `gq tray -d [--account <profile>]`) with a dynamic color-coded `GQ` icon (green, amber, red, gray), 2-line tooltip, right-click **Focus account** menu, two-way Dashboard synchronization, and `T` shortcut to minimize.
- Compact **Actions (`M`)** menu dialog and refreshed v0.5.0 Windows Terminal screenshots (`dashboard-windows-terminal.png`, `tray-and-alerts.png`, `analytics-windows-terminal.png`, `actions-and-settings.png`).

### Changed

- Streamlined the dashboard footer action bar to a single clean line with live **Alerts** status display.
- Updated `scripts/clean-dist.ps1` and centralized version metadata (`internal/buildinfo/info.go`) to `0.5.0`.

## [0.4.0] - 2026-12-14

First tagged GitHub Release after baseline development commits (`2026-12-09` to `2026-12-14`).

### Added

- Isolated multi-account Google Antigravity profile management under `%LOCALAPPDATA%\GravityQuota` with Windows NTFS private ACLs, path/reparse/hardlink guards, and official `agy` CLI subprocess integration.
- Interactive Bubble Tea terminal dashboard (TUI) with responsive quota grid, **Overview (`O`)**, **Settings (`S`)**, **About (`F3`)**, account search (`/`), and automatic restoration after Google OAuth sign-in.
- Adaptive per-profile refresh scheduler (`Adaptive` 30s selected / 120s background with jitter, `Fixed Interval`, `Manual Only`), cache TTL (`15s` default), and exponential backoff.
- Local quota history and analytics (`F4`, `gq history`, `gq analytics`) backed by pure-Go SQLite (`modernc.org/sqlite`), trend charts (`1h`–`90d`), reset markers, account comparison (up to 3), depletion estimates, retention maintenance, and atomic CSV/JSON export inside `exports/`.
- CLI commands: `add`, `remove`, `list`, `login`, `migrate`, `probe`, `quota`, `refresh`, `watch`, `doctor`, and `version` (`--json`, `--verbose`).
- Windows release automation: `scripts/build-windows.ps1`, `scripts/install-windows.ps1`, `scripts/validate-windows-artifact.ps1`, `cmd/release`, `cmd/notices`, `.github/workflows/release.yml`, `MIT` `LICENSE`, `COPYRIGHT`, and `THIRD_PARTY_NOTICES.md`.
- Security, performance, analytics, and research documentation under `docs/`.

### Security

- Restricted default Windows `agy` discovery to `%LOCALAPPDATA%\agy\bin\agy.exe` to prevent `PATH` shadowing (`GQ-SEC-001`).
- Enforced HTTPS `storage.googleapis.com` allowlist, host-bound redirects, and SHA-512 verification for guided `agy` installation (`GQ-SEC-002`).
- Upgraded `golang.org/x/sys` and `golang.org/x/text` to address dependency advisories (`GQ-SEC-003`).
- Filtered `XDG_STATE_HOME` and `XDG_RUNTIME_DIR` from isolated profile subprocess environments (`GQ-SEC-004`).
- Allowed process token owner in elevated Windows ACL checks (`a8da3fb`).

[Unreleased]: https://github.com/phohoccode/gravity-quota/compare/v0.5.0...HEAD
[0.5.0]: https://github.com/phohoccode/gravity-quota/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/phohoccode/gravity-quota/releases/tag/v0.4.0
