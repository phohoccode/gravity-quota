# Support

Need help installing, configuring, or using **GravityQuota**? Use the options below so your question reaches the right place quickly.

## Documentation First

- [README](README.md) ([Tiếng Việt](README.vi.md)) — Overview, installation, quick start, and common shortcuts.
- [CLI Reference](docs/CLI_REFERENCE.md) — Every verified command, flag, configuration field, and shortcut.
- [Architecture](docs/ARCHITECTURE.md) — How GravityQuota interacts with `agy`, local storage, alerts, and history.
- [Known Issues](docs/audit/KNOWN_ISSUES.md) — Current limitations and validation gaps.
- [Official Website](https://gq.phodev.xyz/) ([Tiếng Việt](https://gq.phodev.xyz/vi/)) — Visual overview, real screenshots, and FAQ.

## Quick Diagnostics

Before opening an issue, run the built-in health check in PowerShell:

```powershell
gq version --verbose
gq doctor
```

Common quick fixes:

- **Windows SmartScreen warning:** `gq.exe` is currently unsigned. Verify its SHA-256 hash against `SHA256SUMS.txt` on the GitHub Release page before selecting **More info → Run anyway**.
- **`agy` CLI not found:** Launch `gq` and select **Set up → Install**, or pass an explicit absolute path with `--agy "C:\path\to\agy.exe"`.
- **Stale or Unavailable quota:** Press `R` to refresh or `L` to re-authenticate with Google in your browser.
- **NTFS / ACL error:** Ensure `--data-dir` (default `%LOCALAPPDATA%\GravityQuota`) points to a local **NTFS** volume without junctions or symbolic links in its parent path.

## Where to Ask

- **Bug reports:** Open a [Bug Report](.github/ISSUE_TEMPLATE/bug_report.yml) on GitHub Issues. Never attach credentials, OAuth tokens, email addresses, or raw provider outputs.
- **Feature requests:** Open a [Feature Request](.github/ISSUE_TEMPLATE/feature_request.yml) on GitHub Issues.
- **Security issues:** Do **not** post publicly — follow [SECURITY.md](SECURITY.md).
- **General usage questions:** Open an issue on [GitHub Issues](https://github.com/phohoccode/gravity-quota/issues) and describe what you tried and what you expected.
