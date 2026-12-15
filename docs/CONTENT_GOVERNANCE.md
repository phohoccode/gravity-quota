# GravityQuota — Product Feature Registry & Website Content Governance

**Official Product Name:** `GravityQuota` (CLI command: `gq`, Windows binary: `gq.exe`)  
**Repository:** `https://github.com/phohoccode/gravity-quota`  
**Verified Baseline Version:** `0.5.0` (`internal/buildinfo/info.go`)  
**Positioning:** **Simple for Customers. Powerful for Developers.**

---

## 1. Product Feature Registry

Every claim on the website (`site/`) MUST match one of the verified statuses below. Never advertise unverified, experimental, or unsupported features as released capabilities.

### A. Released & Verified Features (`v0.5.0`)
| Feature | Source Evidence | Customer-First Framing | Developer Framing |
| --- | --- | --- | --- |
| Multi-account quota monitoring | `internal/profiles/store.go`, `service.go` | Track separate Google Antigravity accounts in one view | Isolated per-profile directories under `%LOCALAPPDATA%\GravityQuota` (`p-<name>`) on local NTFS with private Windows ACLs |
| Terminal Dashboard (TUI) | `internal/dashboard/manage_view.go`, `quota_view.go` | See remaining quota bars, model groups, and reset countdowns clearly | Bubble Tea TUI with `O` Overview, `M` Actions, `S` Settings, `F4` Analytics, `F3` About, `/` search/filter |
| Refresh scheduler | `internal/dashboard/scheduler.go` | Updates active account automatically or when you click Refresh | Three modes: Adaptive (30s selected / 120s background with jitter), Fixed Interval, or Manual Only; `--cache-ttl` (15s default) |
| Quota freshness states | `internal/profiles/service.go`, `manage_view.go` | Clear status showing whether numbers are fresh, saved, or need attention | Four explicit states: `Live`, `Cached`, `Stale`, `Unavailable` (+ `Need Sign-in` / `Rate Limited`) |
| Desktop alerts & System Tray | `internal/alerts/`, `internal/tray/`, `cmd/gq/tray.go` | Minimize to the Windows tray and get alerted before limits run low, with backup account suggestions | `gq tray -d [-a <profile>]`, dynamic `GQ` icon colors, Windows Toast alerts (1 per reset cycle, `gq alerts` subcommands) |
| Local history & analytics | `internal/history/`, `internal/analytics/`, `cmd/gq/history.go` | View quota changes over time (1h–90d) and export CSV reports | Local SQLite storage; `gq history`, `gq analytics --compare`, CSV/JSON atomic export inside `exports/` |
| Scriptable CLI & JSON output | `cmd/gq/main.go`, `history.go`, `alerts.go` | Run quick terminal checks or integrate into personal automation | `gq quota --json`, `gq refresh`, `gq watch`, `gq doctor`, `gq probe`, `gq version --json` |
| Official browser sign-in | `internal/agy/login.go` | Sign in with Google in your browser without giving GravityQuota your password | Delegates OAuth and credential storage to official Google Antigravity CLI (`agy`) |

### B. Supported with Explicit Scope & Limitations
- **Operating System:** Windows 10 / 11 (`x64`) only; requires a local **NTFS** drive for profile isolation.
- **Required Dependency:** Official Google Antigravity CLI (`agy`); GravityQuota can assist installation on first run (`Set up → Install`).
- **Executable Signing:** `gq.exe` is currently unsigned (`Authenticode: NotSigned`); Windows SmartScreen may show a warning on first run. Users should verify `SHA256SUMS.txt`.
- **Analytics Scope:** Records snapshots only when live refreshes succeed; quota changes are measured in **percentage points (pp)**, not raw token counts, and depletion forecasts are estimates, not guarantees.
- **Security Boundary:** Filesystem isolation uses Windows NTFS private ACLs and reparse/hardlink checks — it is not full-disk encryption against local administrators.

### C. Explicitly Unsupported / Non-Goals (Never Advertise)
- **Does NOT** bypass, unlock, or increase Google Antigravity quota limits.
- **Does NOT** automatically switch active accounts inside your IDE/editor.
- **Does NOT** support macOS or Linux in current releases.
- **Does NOT** count raw API tokens or stream real-time server pushes (uses periodic/on-demand refresh).
- **Does NOT** send telemetry, run cloud sync, or associate/endorse with Google.

---

## 2. Dual-Audience Content Mapping

| Section | Level 1 — Customer Layer | Level 2/3 — Power User & Developer Layer |
| --- | --- | --- |
| **Hero** | Clear 4–10 word headline, 20–35 word plain summary, zero jargon (`OAuth`/`JSON`/`Cache`/`Token`/`API`), primary download CTA | Subtle direct links to `#gallery` (CLI tab) & GitHub Docs |
| **Capabilities (`#capabilities`)** | 6 short benefit cards (`2–7` word title + 1 sentence `12–25` words) | Conditions noted cleanly at card footer; links to gallery/CLI |
| **Gallery & Dev Showcase (`#gallery`)** | Real product screenshots showing quota bars, resets, tray & charts (labeled as illustrative captures) | Dedicated `CLI Mode` tab with verified `gq` commands + copy buttons + GitHub CLI reference link |
| **Use Cases (`#use-cases`)** | Real daily workflows (checking multiple accounts, avoiding interruptions, model choice, session planning) | Local PowerShell script integration without marketing limit evasion |
| **Privacy & Trust (`#trust`)** | Plain-language answers on sign-in, local storage, zero external telemetry, account removal, read-only behavior + `Live`/`Cached`/`Stale`/`Unavailable` explained | Verified benchmark metrics with test conditions, `<details>` benchmark table, and direct links to `PRIVACY.md`, `DATA_RETENTION.md`, `SECURITY_AUDIT.md`, `THREAT_MODEL.md`, `ARCHITECTURE.md` |
| **Getting Started (`#getting-started`)** | 3 simple steps + minimum requirements | Compatibility & keyboard shortcuts `<dialog>` |
| **FAQ (`#faq`)** | Direct 1–3 sentence answers covering free status, models, multi-account, non-evasion, auto-switch, storage, SmartScreen | CLI/JSON usage Q&A |
| **Download (`#download`)** | Primary ZIP + installer package synced from GitHub Releases | Portable `gq.exe`, `go build` from source, SHA-256 verification, release notes |

---

## 3. Release Synchronization & Verification Checklist

1. Website release metadata fetches dynamically at build time from `phohoccode/gravity-quota` (`site/src/lib/release.ts`) with fallback in `site/src/data/release-fallback.json`.
2. Before updating any website copy or publishing a release:
   - Verify all CLI commands against `cmd/gq/*.go`.
   - Verify status names (`Live`, `Cached`, `Stale`, `Unavailable`) and limits against `internal/`.
   - Confirm `site/src/i18n/en.ts` and `site/src/i18n/vi.ts` match in meaning, scope disclosures, and balanced length.
   - Run `cd site && npm run build` (`astro check && astro build`) and test responsive views (`375px` mobile and `1280px` desktop) with 0 console errors and 0 horizontal overflow.
