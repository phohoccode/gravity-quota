# Repository Guidelines

## Project Structure

GravityQuota is a Go CLI for inspecting Google Antigravity quota. The `gq` Cobra entry point is in `cmd/gq/`. The subprocess integration and JSON schema probe are in `internal/agy/`. Windows isolation experiments live in `scripts/`. Record versions, commands, observations, and limitations in `docs/research.md`.

## Build and Development

- `go build -o gq.exe ./cmd/gq` builds the Windows CLI. Use `-o gq` on Linux or macOS.
- `go run ./cmd/gq probe` checks the quota schema using the active Antigravity session. Install and sign in to Google’s `agy` CLI first. Use `--agy` with an absolute path for a portable binary.
- `go fmt ./...` formats Go source and `go vet ./...` checks for common mistakes.

## Coding and Authentication

Use standard Go formatting, small packages, and descriptive names. Pass Cobra’s context through to subprocesses and keep stdout machine-readable. Delegate OAuth and credential storage to the official Antigravity runtime. Keep email addresses, raw command output, and credential files out of the repository. Keep experimental settings inside research scripts until their compatibility and storage behavior are verified.

## Testing

Run `go test ./...` for package checks. Place focused Go tests beside their implementation in `*_test.go` files. Use an authorized Antigravity session to verify live quota behavior. Use `scripts/test-windows-isolation.ps1` to compare Windows sessions. Record the CLI version and whether each result comes from a live run or cross-compilation.

## Changes and Review

Use concise, imperative commit subjects. Explain behavior changes and include verification commands in pull requests. Link the relevant issue when one exists and update the research notes whenever a change relies on new live evidence.

## Website Content & Governance (`site/`)

Keep `site/` aligned with the **Simple for Customers. Powerful for Developers.** standard in [docs/CONTENT_GOVERNANCE.md](docs/CONTENT_GOVERNANCE.md):
- **Customer layer first:** Use plain, benefit-first language in Hero, Capabilities, Use Cases, and Privacy summaries. Avoid raw implementation jargon (`OAuth`, `JSON`, `Cache`, `Token`, `API`) in surface customer copy.
- **Developer depth intact:** Keep verified CLI commands, JSON output details, and links to technical/security docs (`docs/analytics/PRIVACY.md`, `docs/audit/SECURITY_AUDIT.md`, `docs/audit/THREAT_MODEL.md`, `docs/analytics/ARCHITECTURE.md`) accessible in developer tabs, `<details>`, and documentation links.
- **Strict truthfulness:** Never advertise unsupported features, unverified security absolutes, raw token counting, real-time streaming, auto-switching, or quota-limit evasion. Verify every CLI example and state (`Live`, `Cached`, `Stale`, `Unavailable`) against `cmd/gq/` and `internal/`.
- **Release synchronization:** Keep `site/src/data/release-fallback.json` and `site/src/i18n/` (`en.ts`, `vi.ts`) synchronized whenever features or release versions change, and verify with `npm run build` inside `site/`.

