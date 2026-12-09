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
