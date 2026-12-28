# CLI & Configuration Reference

Every command, flag, shortcut, and configuration key in this document is verified against `cmd/gq/*.go`, `internal/`, and `gq.exe v0.5.0 --help`.

## Global Flags

Available on `gq` and its subcommands:

| Flag | Default | Description |
| --- | --- | --- |
| `--agy string` | `%LOCALAPPDATA%\agy\bin\agy.exe` (Windows) | Absolute path to the official Antigravity CLI. |
| `--cache-ttl duration` | `15s` | Maximum age for a cache hit (`>= 0`). |
| `--concurrency int` | `2` | Maximum simultaneous requests per `gq` process (`1`–`32`). |
| `--data-dir string` | `%LOCALAPPDATA%\GravityQuota` | Private local NTFS directory for profiles, cache, settings, and history. |
| `--timeout duration` | `30s` | Timeout per quota request (`> 0`). |
| `-v, --version` | — | Print `gq version <version>` (root command). |
| `-h, --help` | — | Show help for any command. |

Running `gq` with no subcommand opens the interactive terminal dashboard (TUI).

---

## Profile & Session Commands

| Command | Flags | Description |
| --- | --- | --- |
| `gq add <profile>` | Global flags | Create an empty private profile directory (`1–32` lowercase letters, digits, or hyphens, starting with a letter or digit). |
| `gq login <profile>` | `--login-timeout duration` (default `10m`) | Sign in with Google in your browser via the official `agy` CLI and verify session binding. |
| `gq list` | Global flags | List managed profile names. |
| `gq remove <profile>` | `--yes`, `--retain-history` | Delete a profile and its local session/cache. Requires `--yes`. Associated history is deleted unless `--retain-history` is specified. |
| `gq migrate <profile> [profile ...]` | `--from <dir>` | Import and verify profiles from an existing absolute GravityQuota data directory (source profiles are retained). |
| `gq doctor` | `--live` | Check `agy` CLI availability, Windows NTFS ACLs, and session status. `--live` also queries fresh quotas. |

## Quota Monitoring Commands

| Command | Flags | Description |
| --- | --- | --- |
| `gq quota [profile ...]` | `--json` | Display cached or fresh quota snapshots and reset times. |
| `gq refresh [profile ...]` | `--json` | Force a fresh live quota request for selected (or all) profiles. |
| `gq watch [profile ...]` | `--interval duration` (default `5m`, min `5s`) | Monitor profiles continuously inside the terminal. |
| `gq probe` | Global flags | Inspect the JSON schema returned by the active official Antigravity session. |

> **Exit status note:** `gq quota` and `gq refresh` return a non-zero exit code if one or more quota requests fail (`result.Error != ""`). Output on `stdout` stays machine-readable when `--json` is set.

## Local History & Analytics Commands

All `gq history` and `gq analytics` commands read local SQLite data only and **never** invoke `agy`.

Shared history flags (available as persistent flags on `gq history` and flags on `gq analytics`):

| Flag | Default | Description |
| --- | --- | --- |
| `--range string` | `24h` | Local range (`1m–8760h` or `1d–365d`, e.g., `1h`, `6h`, `24h`, `7d`, `30d`, `90d`). |
| `--from string` | — | Custom range start (`RFC3339`; requires `--until`). |
| `--until string` | — | Custom range end (`RFC3339`; requires `--from`). |
| `--profile-id string` | — | Stable profile ID (supports archived history). |
| `--group-id string` | — | Stable quota group key from `gq history series`. |
| `--bucket-id string` | — | Compatible quota bucket key from `gq history series`. |
| `--limit int` | `1000` | Maximum displayed samples (up to `500000`). |
| `--json` | `false` | Machine-readable JSON output. |

Subcommands:

| Command | Extra Flags | Description |
| --- | --- | --- |
| `gq history [profile]` | Shared flags | Print local quota observations. |
| `gq history series [profile]` | Shared flags | List stable profile, group, and bucket identifiers. |
| `gq history stats` | `--json` | Show actual SQLite database/WAL byte sizes and row counts (including archived profiles). |
| `gq history settings` | `--enabled`, `--forecast` (`true`), `--retention` (`7`, `30`, `90`, `180`, `365`, or `0` for unlimited), `--default-range` (`24h`) | Read or update private history settings. |
| `gq history export [profile]` | `--format csv\|json` (`csv`), `--kind samples\|events\|summary` (`samples`), `--out <name>`, `--overwrite` | Atomically export history inside `<data-dir>\exports`. Rejects traversal paths and implicit overwrite; prefixes spreadsheet formula characters in CSV. |
| `gq history clear [profile]` | `--yes`, `--all` | Logically delete local history for one profile or all accounts (profiles/credentials untouched). |
| `gq history maintenance` | `--cleanup`, `--check`, `--vacuum` | Apply retention cleanup, run SQLite `integrity_check`, or reclaim free pages with `VACUUM`. |
| `gq analytics <profile>` | `--forecast` (`true`), `--compare <p1,p2>` (max 2 extra accounts) | Analyze observed percentage-point changes, resets, coverage gaps, and rough depletion estimates. |

## Windows System Tray & Desktop Alert Commands

| Command | Flags | Description |
| --- | --- | --- |
| `gq tray` | `-d, --background`, `-a, --account <profile>` | Run GravityQuota in the Windows System Tray with dynamic `GQ` icon colors, tooltip, **Focus account** menu, and Toast alerts. `-d` runs detached with no console window. |
| `gq alerts status` | `--json` | Display active, muted, threshold, reset, and sign-in alert settings. |
| `gq alerts test` | — | Send a test Windows Toast notification. |
| `gq alerts enable` | — | Enable desktop quota alerts (clears temporary mute). |
| `gq alerts disable` | — | Disable desktop quota alerts. |
| `gq alerts mute [duration]` | — | Temporarily mute alerts (`1m`–`168h`, default `1h`). |
| `gq alerts unmute` | — | Clear temporary mute. |
| `gq alerts config` | `--threshold int` (`1–99`), `--reset bool`, `--auth bool` | Update alert thresholds and triggers (requires at least one flag). |

## Utility Commands

| Command | Flags | Description |
| --- | --- | --- |
| `gq version` | `--json`, `--verbose` (mutually exclusive) | Print `gq <version>` (default), detailed metadata (`--verbose`), or `schema_version=1` JSON (`--json`). |
| `gq completion` | Shell subcommands (`powershell`, `bash`, `zsh`, `fish`) | Built-in Cobra shell completion generator. |

---

## Local Configuration (`dashboard.json`)

Saved inside `<data-dir>` (`%LOCALAPPDATA%\GravityQuota`). Managed through the TUI **Settings (`S`)**, `gq history settings`, and `gq alerts` commands:

| JSON Key | Type / Values | Default / Notes |
| --- | --- | --- |
| `refresh_mode` | `"adaptive"`, `"fixed"`, `"manual"` | Adaptive: `30s` selected / `120s` background / `300s` unfocused with positive jitter. |
| `refresh_interval` | Go duration string (e.g. `"2m0s"`) | Used in `fixed` mode (`15s`–`15m` presets in UI; `5m` default for new profiles). |
| `skip_initial_refresh` | `bool` | Whether to skip the initial refresh on startup. |
| `ascii` | `bool` | Force ASCII glyphs for limited terminals. |
| `monochrome` | `bool` | Disable terminal colors. |
| `tray_focus` | `string` | Optional profile name pinned to the System Tray icon and tooltip. |
| `quota_history` | `{ enabled, retention_days, default_range, forecast }` | `default_range` is stored as integer nanoseconds (e.g., `24h` = `86400000000000`). Retention defaults to `30` days. |
| `alerts` | `{ enabled, low_threshold_percent, notify_reset, notify_auth, muted_until }` | Enabled by default; `low_threshold_percent` defaults to `20` (valid `1–99`); reset & sign-in alerts default to `true`. |

---

## Interactive TUI Keyboard Shortcuts

### Dashboard (Main View)

| Key | Action |
| --- | --- |
| `Up` / `Down` | Select account or scroll quota pane |
| `R` / `Shift+R` | Refresh selected account / Refresh all accounts |
| `M` | Open **Actions** popup menu |
| `A` / `L` / `N` / `D` | Direct Add / Sign in (re-authenticate) / Rename / Remove |
| `/` | Filter accounts by name |
| `O` | Open multi-account **Overview** |
| `F4` | Open local **Analytics** & charts |
| `T` | Minimize to **Windows System Tray** focused on selected account |
| `S` | Open **Settings** (`T` sends a test alert, `F3` opens About) |
| `F3` / `?` / `Q` | About / Help / Quit |

### Analytics (`F4`)

| Key | Action |
| --- | --- |
| `Tab` / `Shift+Tab` | Switch between Account, Model group, Quota type, Range, and View filters |
| `Left` / `Right` | Change selected filter value |
| `1`–`6` | Quick range select (`1h`, `6h`, `24h`, `7d`, `30d`, `90d`) |
| `D` | Open Data Details disclosure (samples, coverage, gaps, export path) |
| `E` | Export local CSV report into `<data-dir>\exports` |
| `S` / `C` / `?` / `Esc` | History Settings / Clear History / Help / Return to Dashboard |
