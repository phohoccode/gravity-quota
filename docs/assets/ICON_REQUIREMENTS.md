# Owner-approved application icon

No official GravityQuota icon was found during the branding audit. The existing
dashboard screenshot is preserved. No Google, Gemini or Antigravity logo is used.

Provide an original or appropriately licensed ICO approved by the owner, with
16, 24, 32, 48, 64, 128 and 256 pixel square images. Include its provenance,
license and approval record. Suggested direction: a simple orbital/quota motif,
Catppuccin-compatible dark palette, recognizable at 16 pixels.

`scripts/build-windows.ps1 -Icon <approved.ico>` validates every size, embeds
the icon at build time and verifies the resulting resource group. Without
`-Icon`, VERSIONINFO is embedded and the custom-icon status remains PENDING.
No placeholder icon is represented as an approved product asset.
