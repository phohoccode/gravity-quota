# Architecture Overview

GravityQuota is a local-first Windows CLI/TUI utility built in Go with zero backend infrastructure. Authentication and quota retrieval are delegated entirely to Google's official Antigravity CLI (`agy`) running inside isolated subprocesses.

## High-Level System Architecture

```mermaid
flowchart TB
    subgraph User["User Interfaces (Windows x64)"]
        TUI["Bubble Tea TUI (gq)"]
        CLI["Cobra CLI (gq quota / history / alerts / ...)"]
        Tray["Windows System Tray (gq tray)"]
    end

    subgraph Core["Go Application Core (internal/)"]
        Sched["Adaptive Refresh Scheduler"]
        Prof["profiles.Service (locking, cache, ACLs)"]
        Agy["agy.Client (subprocess, env isolation, Job Object)"]
        Alerts["alerts.Engine (transitions, cooldown, Toast)"]
        Hist["history.Manager (bounded queue, SQLite writer)"]
        Analyt["analytics (metrics, resets, forecasts, export)"]
    end

    subgraph Local["Local Windows Storage (%LOCALAPPDATA%\\GravityQuota)"]
        Dirs["p-profile/ (isolated session + gq-state.json)"]
        Cfg["dashboard.json (shared settings)"]
        DB["data/history.db (pure-Go SQLite WAL)"]
        Exp["exports/ (atomic CSV/JSON exports)"]
    end

    Ext["Official agy.exe -> Google OAuth & Antigravity Quota"]

    TUI --> Sched
    Sched --> Prof
    CLI --> Prof
    Tray --> Prof
    Prof --> Agy
    Agy --> Ext
    Prof --> Dirs
    Prof --> Cfg
    Prof --> Hist
    Prof --> Alerts
    Hist --> DB
    Analyt --> DB
    Analyt --> Exp
    Alerts --> Tray
```

## Package Responsibilities

| Package | Role |
| --- | --- |
| `cmd/gq` | Cobra entry point, flag validation, dashboard/watch launch, local history/analytics, alerts, tray, and version commands. |
| `cmd/release` | Build-time generator for Windows `VERSIONINFO`, `buildinfo.json`, `COPYRIGHT`, and resource configuration (`go-winres v0.3.3`). |
| `cmd/notices` | Dependency graph inspector generating `THIRD_PARTY_NOTICES.md`. |
| `internal/agy` | Official `agy` CLI discovery (default `%LOCALAPPDATA%\agy\bin\agy.exe` on Windows), guided installer (HTTPS `storage.googleapis.com` + SHA-512), isolated profile env, named-pipe identity trace capture, capped stdout/stderr, and Windows Job Object teardown. |
| `internal/profiles` | Profile directory lifecycle, protected Windows NTFS DACLs, reparse/hardlink checks, cross-process profile locking, `gq-state.json` persistence, cache TTL (`15s` default), exponential backoff (capped `5m`), and `dashboard.json` settings. |
| `internal/dashboard` | Bubble Tea event loop, single-threaded adaptive refresh scheduler (no per-profile tickers), responsive quota grid, **Overview (`O`)**, **Actions (`M`)**, **Settings (`S`)**, **About (`F3`)**, and **Analytics (`F4`)**. |
| `internal/alerts` | State transition evaluator (low quota, exhausted, reset, sign-in required), anti-spam deduplication (once per reset cycle), multi-alert batching, backup account suggestion, and native Windows Toast dispatch. |
| `internal/tray` | Windows System Tray host, dynamic `GQ` icon color rendering (`Healthy`, `Warning`, `Critical`, `Unknown`), 2-line tooltip, **Focus account** submenu, and two-way focus reload signal with the dashboard. |
| `internal/history` | Pure-Go SQLite (`modernc.org/sqlite v1.64.0`) observation writer with bounded queue (`256`), privacy epochs/tombstones, retention cleanup, and CSV/JSON streaming export. |
| `internal/analytics` | Streaming metrics (percentage-point decreases, coverage, recording gaps), reset event evidence, optional recent-window depletion forecasts, and multi-account comparison (up to 3). |
| `internal/buildinfo` | Single source of truth for product name, version, developer, copyright, license, build channel, and commit metadata. |
| `internal/release` | SemVer validation, PE resource metadata generation, and owner-approved `.ico` size validation. |

## Authentication & Quota Refresh Flow

```mermaid
sequenceDiagram
    participant U as User
    participant GQ as GravityQuota
    participant P as Profile Store (NTFS ACL)
    participant A as Official agy CLI
    participant G as Google OAuth / Quota

    U->>GQ: Add & sign in (A / gq login)
    GQ->>P: Lock profile & create staging folder
    GQ->>A: Run isolated login subprocess
    A->>G: Browser OAuth sign-in
    G-->>A: Session stored inside profile home
    A-->>GQ: Identity trace via ACL-protected named pipe
    GQ->>A: Verify with agy usage --json
    A-->>GQ: Quota groups, buckets & reset timestamps
    GQ->>P: Save SHA-256 identity binding, cache & live history observation
    GQ-->>U: Display Live quota status
```

## Adaptive Refresh Scheduler

The dashboard runs a single scheduler inside the Bubble Tea event loop (`internal/dashboard/scheduler.go`):

- **Adaptive (default):** `30s` for the selected profile, `120s` for background profiles, `30s` when a reset is within `2` minutes (plus one reset verification), `300s` when the terminal loses focus. Positive jitter `[0, 5%)` avoids bursty polls.
- **Fixed Interval:** User-selected constant interval (`15s`–`900s` in Settings).
- **Manual Only:** No periodic polling (optional initial refresh on launch).
- **Safety bounds:** Manual refreshes respect a `10s` per-profile cooldown, auth-required stops polling, and transient errors follow service-level exponential backoff capped at `5m`.

## Data Freshness & Analytics Lifecycle

- **`Live`:** Successful direct refresh from `agy`.
- **`Cached`:** Snapshot reused within `--cache-ttl` (default `15s`).
- **`Stale`:** Retained snapshot after a refresh failure/backoff, or `>= 5m` old in the dashboard.
- **`Unavailable`:** No snapshot yet or sign-in required.

Only successful `Live` refreshes enqueue observations into `data/history.db` — navigation, cache hits, and failed requests never write duplicate samples. See [docs/analytics/ARCHITECTURE.md](analytics/ARCHITECTURE.md) and [docs/analytics/DATABASE_SCHEMA.md](analytics/DATABASE_SCHEMA.md) for SQLite locking and schema details.

## Companion Landing Site (`site/`)

The repository includes a static bilingual Astro 5 + Tailwind CSS v4 website deployed on Cloudflare Pages (`https://gq.phodev.xyz/` and `/vi/`):

- Fetches latest release tag, asset sizes, and `SHA256SUMS.txt` at build time from GitHub Releases (`site/src/lib/release.ts`) with fallback metadata in `site/src/data/release-fallback.json`.
- Includes lightweight PWA support (`manifest.webmanifest`, generated `sw.js`, `/offline/` fallback, and Orbital Quota Arc icons).
- Deployment is handled via Cloudflare Pages Git integration (`site/` root, `npm run build` -> `dist/`). An optional GitHub Actions workflow also exists at `.github/workflows/deploy-pages.yml`.

## Related Technical Documents

- [Analytics Architecture](analytics/ARCHITECTURE.md)
- [Database Schema v1](analytics/DATABASE_SCHEMA.md)
- [Analytics Metrics](analytics/ANALYTICS_METRICS.md)
- [Data Retention & Lifecycle](analytics/DATA_RETENTION.md)
- [Privacy Boundaries](analytics/PRIVACY.md)
- [Security Audit](audit/SECURITY_AUDIT.md)
- [Threat Model](audit/THREAT_MODEL.md)
- [Refresh Scheduler Validation](audit/REFRESH_SCHEDULER.md)
