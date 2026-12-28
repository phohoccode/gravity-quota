# Security Policy

## Supported Versions

Security fixes target the latest tagged release line only:

| Version | Supported |
| --- | --- |
| `0.5.x` | Yes |
| `0.4.x` | Upgrade recommended |
| `< 0.4.0` | No |

## Reporting a Vulnerability

Please do **not** report security vulnerabilities through public GitHub issues, discussions, or pull requests.

Use GitHub's private reporting channel instead:

- **GitHub Security Advisories:** Open a private draft advisory at `https://github.com/phohoccode/gravity-quota/security/advisories/new` (if Private Vulnerability Reporting is enabled on the repository).

> **Contact note:** No dedicated security email address or response-time SLA is currently published in this repository. Maintainer confirmation is required before adding an external contact address or formal SLA.

When reporting an issue, please include:

- GravityQuota version (`gq version --verbose`) and Windows build.
- Official `agy` CLI version (if applicable).
- Steps to reproduce or proof of concept.
- Potential impact and suggested mitigation (if known).

**Do not include** real OAuth tokens, Google credentials, email addresses, or unredacted raw provider output in reports.

## Security Model & Boundaries

GravityQuota is a local-first Windows utility that delegates OAuth and quota requests to the official Google Antigravity CLI (`agy`). There is no GravityQuota backend server, API proxy, or telemetry service.

Key controls currently implemented (see [docs/audit/SECURITY_AUDIT.md](docs/audit/SECURITY_AUDIT.md) and [docs/audit/THREAT_MODEL.md](docs/audit/THREAT_MODEL.md)):

- **Default executable lookup (`GQ-SEC-001`):** On Windows, default `agy` lookup checks `%LOCALAPPDATA%\agy\bin\agy.exe` directly rather than trusting arbitrary `PATH` entries. Custom binaries require an explicit absolute path via `--agy`.
- **Guided installer allowlist (`GQ-SEC-002`):** Installer downloads enforce HTTPS `storage.googleapis.com`, host-bound redirects, and SHA-512 verification.
- **Process & environment isolation (`GQ-SEC-004`):** Each profile runs with a separate home/config environment (filtering host `XDG_STATE_HOME` / `XDG_RUNTIME_DIR` and credential vars), capped stdout/stderr, context timeouts, and Windows Job Object cleanup (`KILL_ON_JOB_CLOSE`).
- **Local storage permissions:** Profile folders, cache, and SQLite history live under `%LOCALAPPDATA%\GravityQuota` with protected Windows NTFS DACLs and reparse/hardlink checks.
- **History privacy:** Local history stores filtered display labels, stable profile IDs, and quota snapshots — never OAuth tokens, passwords, or email addresses. Exports are written atomically strictly inside `<root>/exports` with formula-prefix protection for CSV.

## Known Security Limitations

- **Unsigned release binary:** `gq.exe` is currently not signed with an Authenticode certificate. Always verify downloads against `SHA256SUMS.txt` on GitHub Releases before bypassing Windows SmartScreen.
- **Filesystem ACLs vs. encryption:** Windows NTFS ACLs isolate files at the OS user boundary. GravityQuota does **not** encrypt profile, cache, or history files at rest against local administrators or malware running under the same Windows user.
- **Provider identity binding (`GQ-SEC-005`):** Account identity verification currently relies on an internal `agy` diagnostic log message (hashed with SHA-256 and fail-closed if missing or changed).
- **Logical deletion:** Clearing history or removing a profile deletes database rows logically; SQLite `DELETE` and `VACUUM` are not forensic secure erasure.
