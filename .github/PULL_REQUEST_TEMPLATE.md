## Summary

<!-- Briefly describe what changed and why. -->

## Related Issue

<!-- e.g., Fixes #123 -->

## Checklist

- [ ] Changes stay focused and follow repository conventions (`AGENTS.md`).
- [ ] No email addresses, OAuth tokens, credential files, or raw provider outputs are included.
- [ ] Authentication and credential storage remain delegated to the official `agy` CLI.
- [ ] Documentation updated if CLI flags, behavior, or website claims changed (`README.md`, `README.vi.md`, `docs/CLI_REFERENCE.md`, `site/src/i18n/`).
- [ ] New live evidence recorded in `docs/research.md` (when applicable).

## Verification

<!-- List the exact commands you ran and their results (mark clearly whether live, mock, or cross-compiled). -->

- [ ] `go fmt ./...`
- [ ] `go vet ./...`
- [ ] `go test ./...`
- [ ] `cd site && npm run build` (if `site/` changed)
