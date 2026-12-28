# Contributing to GravityQuota

Thank you for considering contributing to **GravityQuota**! Contributions to code, tests, documentation, and the landing site (`site/`) are welcome.

Before participating, please review our [Code of Conduct](CODE_OF_CONDUCT.md).

## Development Environment

- **Operating System:** Windows 10/11 (`x64`) on a local NTFS drive for full native ACL, System Tray, and Toast testing.
- **Go:** `1.26+` (matches `go.mod`; `CGO_ENABLED=0` works for builds since SQLite uses `modernc.org/sqlite`).
- **Antigravity CLI (optional):** Required only when verifying live quota or sign-in behavior. Most tests use local mocks.
- **Node.js (only for `site/`):** Node `22+` and `npm` when working on the Astro landing site.

## Repository Setup

```powershell
git clone https://github.com/phohoccode/gravity-quota.git
cd gravity-quota
```

Verify the Go toolchain and build the CLI:

```powershell
go build -o gq.exe ./cmd/gq
go vet ./...
go test ./...
```

## Coding & Authentication Guidelines

- Follow standard Go formatting (`go fmt ./...`) and keep packages small with descriptive names.
- Pass Cobra's context (`cmd.Context()`) through to subprocesses and keep CLI `stdout` machine-readable (especially for `--json` commands).
- **Authentication & secrets:** Delegate all OAuth and credential storage to the official Antigravity CLI (`agy`). Never implement custom OAuth token parsing or storage.
- **No sensitive data in the repository:** Never commit email addresses, OAuth tokens, raw provider outputs, credential files, or local profile directories.
- **Experimental settings:** Keep experimental `agy` settings inside research scripts until compatibility and storage behavior are verified.
- **Website copy (`site/`):** Follow [docs/CONTENT_GOVERNANCE.md](docs/CONTENT_GOVERNANCE.md) — keep surface copy plain and benefit-first for customers, keep verified technical details accessible for developers, and synchronize `site/src/data/release-fallback.json` and `site/src/i18n/` (`en.ts`, `vi.ts`) when features or versions change.

## Testing & Verification

Run relevant checks before opening a pull request:

```powershell
# Go checks
go fmt ./...
go vet ./...
go test ./...

# Windows isolation script (requires authorized Antigravity sessions)
.\scripts\test-windows-isolation.ps1

# Landing site checks (when modifying site/)
cd site
npm run build
```

Place focused unit tests alongside their implementation in `*_test.go` files. When updating `docs/research.md` or audit notes, record the `agy` and `gq` versions and clearly state whether each result came from a live run, mock test, or cross-compilation.

## Branching, Commits & Pull Requests

1. Create a focused branch from `main` (for example: `fix/tray-tooltip`, `docs/cli-examples`).
2. Use concise, imperative commit subjects (for example: `Add alert mute duration validation`).
3. Keep changes minimal and scoped to one issue or improvement.
4. Open a pull request using the [PR template](.github/PULL_REQUEST_TEMPLATE.md):
   - Describe the behavior change and link any relevant issue.
   - Include the exact verification commands you ran and their results.
   - Update `README.md`, `README.vi.md`, `docs/CLI_REFERENCE.md`, or `docs/research.md` when behavior changes rely on new CLI flags or live evidence.

## Reporting Bugs & Requesting Features

- **Bugs:** Use the [Bug Report template](.github/ISSUE_TEMPLATE/bug_report.yml). Redact any account emails, profile paths containing personal usernames, and raw provider outputs.
- **Features:** Use the [Feature Request template](.github/ISSUE_TEMPLATE/feature_request.yml). Note that GravityQuota will not accept features that bypass provider limits, scrape private APIs, or send telemetry.
- **Security vulnerabilities:** Do **not** open a public issue. Follow [SECURITY.md](SECURITY.md).
