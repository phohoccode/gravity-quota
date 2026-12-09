# GravityQuota — Branding and License Report

Date: 2026-12-10 (Asia/Saigon). Workspace: `D:\Project\gravity-quota`.

**Technical implementation: validated, with the limitations below. Legal release approval: PENDING. Custom application icon: PENDING owner-approved asset.** No commit or push was performed. Product version remains 0.2.0; no production-stability label was added.

## 1. Existing implementation audit

The repository was clean at commit `6719bc48279eb19d370ff79ed493ecc5ccc78505` on main. The confirmed origin is https://github.com/phohoccode/gravity-quota. Reviewed the repository structure/source, README, go.mod/go.sum, launch/build/install scripts, dashboard navigation/rendering, refresh scheduler and prior research/audit reports. Prior readiness/soak conclusions are historical evidence, not a certification of this build.

- Version was a separate `cmd/gq` variable, passed into dashboard options. CLI `version` printed `gq 0.2.0`; Cobra `--version` printed `gq version 0.2.0`. There was no JSON version schema or About screen.
- The Windows build wrote directly to dist/gq.exe, with no product VERSIONINFO or icon generation/validation.
- No root LICENSE/COPYRIGHT/third-party notice file was found; the local Git history query for license paths found no prior project license. This is not proof of complete code provenance or absence of out-of-repository grants.
- The existing PNG is a dashboard demonstration screenshot, not an approved application icon. It was preserved. No bundled font files were found.
- Core features already implemented include Adaptive Refresh; no proposed roadmap item is represented as completed by this branding change.

## 2. Implementation summary and architecture

`internal/buildinfo` owns ProductName, ExecutableName/CommandName, Version, Developer, Publisher, CopyrightStartYear, derived Copyright, Description, License status, RepositoryURL, BuildDate, GitCommit, BuildChannel and runtime target OS/architecture. Copyright is derived from the fixed start year 2026, not the application clock. phohoccode casing is preserved. The repository URL comes from the confirmed Git remote, not an invented website.

Version defaults to 0.2.0. Missing optional values become unknown/development; an empty injected Version becomes dev for ordinary development builds. The Windows release generator requires a valid SemVer instead of silently coercing dev into a release version. `-X gravityquota/internal/buildinfo.Version=...`, BuildDate, GitCommit and BuildChannel support linker injection. Supported build channels are development/preview/release; release is not a stability certification.

The dashboard obtains product metadata directly from this package; the previous separate dashboard version option was removed. The existing fixed logo text GQ and Catppuccin styling remain. A muted copyright is added to the header at 80+ columns; very small terminals prioritize functionality. No footer row or quota-grid watermark was added. ANSI/display widths use the existing width helpers. At narrow widths the optional Connected label yields room for copyright; quota refresh status remains in its existing panel/status strip.

F3 opens About from the dashboard, Settings or Help; Esc returns to the prior panel, preserving selection, search, scroll position, rows and scheduling state. About supports scrolling for small terminals. Opening/closing/scrolling About does not dispatch provider work. Existing periodic ticks continue their established scheduling policy independently. About reads no files or network metadata and introduces no timer/animation.

CLI compatibility is preserved: `gq version` and `gq --version` keep their original one-line formats. `gq version --verbose` adds readable product/build details. `gq version --json` emits one JSON object with schema_version=1 and stable snake_case identity/build fields; branding is not added to other JSON commands. JSON/verbose flags are mutually exclusive.

## 3. Copyright and project license status

The application displays `Copyright © 2026 phohoccode.` or the compact `© 2026 phohoccode`; ASCII mode uses `(c)`. Root COPYRIGHT and release COPYRIGHT are generated from the same identity code and explicitly limit the notice to lawfully owned contributions/assets. No registration certificate or blanket ownership of dependency code is claimed.

LICENSE records the **unapproved** status. `docs/legal/LICENSE_PROPOSAL.md` is a clearly marked Freeware Proprietary draft, not effective terms. It proposes free binary use, preserves mandatory legal rights and third-party grants, does not automatically grant redistribution/sale/brand rights, and introduces no activation/telemetry/DRM. It requires explicit owner approval and provenance/jurisdiction review. No existing license was replaced or revoked. All rights reserved was not added as a new product claim.

## 4. Third-party compliance audit

`cmd/notices` inspects the exact selected module graph and the actual Windows-linked dependency graph. It also audits three checksum-only historical versions from go.sum and the isolated, pinned resource-tool graph. It preserves full supplied LICENSE/COPYING/NOTICE/PATENTS texts and applicable source-header attribution; license classifications are tied to the included evidence. Public upstream contact addresses are retained where they form part of required attribution, not as user/account data.

THIRD_PARTY_NOTICES.md contains versions, scopes, license identification, attribution evidence and complete upstream texts. Bubble Tea, Lip Gloss, Bubbles, Huh and Catppuccin have supplied MIT texts; Cobra and mousetrap have Apache-2.0 texts; other components include BSD and ISC/ISC-style permissive texts. Source/test/build-tool graph entries are distinguished from linked runtime components. Go toolchain/standard-library license text is included. No runtime dependency was added; go.mod/go.sum remain unchanged. `go version -m dist/gq.exe` confirms resource-tool modules are not linked into the application.

**Unresolved:** go-localereader v0.0.1 declares MIT and author Yasuhiro Matsumoto in README but lacks a complete LICENSE file in that pinned module. Its README evidence is included; no missing year, copyright line or license text is fabricated. Obtain upstream confirmation/full applicable notice before claiming complete redistribution compliance. Some support/test module attribution is not explicitly named in its supplied license; no owner is inferred from a repository handle. Screenshot provenance and ownership of original project contributions also require owner confirmation.

The permissive texts have not been overwritten by the proposed proprietary license. Final compatibility/legal distribution approval remains PENDING until the project terms and provenance are approved and the notice gap is resolved. This report is an engineering inventory, not a legal clearance certificate. [GitHub licensing guidance](https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/customizing-your-repository/licensing-a-repository) is a reference for selecting and documenting a project license.

## 5. Windows resources and release pipeline

Chosen build-only tool: [go-winres](https://github.com/tc-hib/go-winres), pinned to v0.3.3 in `internal/release`. It generates Go-linkable Windows resources; no runtime service/dependency is added. Only VERSIONINFO and an explicitly supplied approved icon are generated. No new execution manifest, elevation request, GUI subsystem or installer/updater is introduced.

Build sequence: reserve a build lock → generate buildinfo/resources/COPYRIGHT in a unique dist staging directory → generate an amd64 syso → temporarily add it to cmd/gq → link the executable with the same metadata → generate notices/package license status and proposal → execute CLI validation → inspect actual PE properties and extracted resources → generate SHA-256 and ZIP → replace the previous executable only after validation. The prior executable is retained as a staging backup. Temporary syso and build lock are removed in finally. Failed staging directories remain inspectable.

SOURCE_DATE_EPOCH can fix build time; otherwise UTC is captured at build time. Git commit includes -dirty for this uncommitted implementation. `-ValidateOnly` validates a candidate without publishing it. A rejected non-SemVer build was tested to leave the existing executable checksum unchanged. A private `0.2.0-rc.1+metadata-test` candidate was validated in preview channel without changing the main 0.2.0 artifact.

SemVer major/minor/patch must fit uint16; numeric PE tuples are major.minor.patch.0. Complete prerelease/build strings remain in FileVersion/ProductVersion, and prerelease sets the corresponding PE flag. Invalid versions are rejected. Numeric and string product/file versions are checked against CLI JSON.

Actual Properties → Details validation using `(Get-Item .\dist\gq.exe).VersionInfo | Format-List *`:

| Property | Actual value |
|---|---|
| FileDescription | GravityQuota - Antigravity Quota Monitor |
| ProductName | GravityQuota |
| CompanyName | phohoccode |
| FileVersion / ProductVersion | 0.2.0 |
| Numeric versions | 0.2.0.0 |
| LegalCopyright | © 2026 phohoccode |
| OriginalFilename | gq.exe |
| InternalName | GravityQuota |
| Authenticode | NotSigned |

The PE32+ amd64 header and Windows console subsystem (3) were also read from the actual binary and validated. These editable product properties are not proof of verified publisher identity. No certificate or digital signature was created or claimed.

## 6. Icon and visual validation

Custom icon is PENDING because no approved asset exists. `-Icon <approved.ico>` checks the ICO directory, square image sizes 16/24/32/48/64/128/256, and image byte ranges; the resource compiler decodes the supplied images. Artifact validation extracts and revalidates the embedded icon group. Without an icon parameter, the generated executable is checked to contain no unapproved icon group. The icon path is not silently defaulted to the resource tool's sample icon. Required provenance/license/approval details are documented in docs/assets/ICON_REQUIREMENTS.md. Actual approved-icon embedding is N/A in this build.

Responsive rendering was tested at 80×24, 100×30, 120×40 and 160×50, plus 32×12, Unicode/ASCII and NO_COLOR. The existing quota alignment tests passed. ANSI/plain mock previews are in dist/branding-previews for the four requested sizes, for both dashboard and About. These are deterministic render artifacts, **not screenshots of a live terminal**. The prior PNG remains unchanged; this environment has no connected desktop screenshot tool, so a new before/after Windows Terminal screenshot comparison is N/A.

## 7. Test results

Windows amd64, Go 1.27.5. Existing live account tests were not configured; no live Google stress/OAuth operation was performed.

| Check | Result / evidence |
|---|---|
| Identity, fallbacks, injected metadata | PASS |
| CLI JSON, verbose and legacy version formats | PASS |
| Responsive/ASCII/NO_COLOR/About state and zero-dispatch navigation | PASS |
| SemVer/resource metadata and ICO validation | PASS |
| `go test -count=1 ./...` | PASS on rerun; dashboard 24.782s, agy 18.139s |
| `go test -shuffle=on -count=1 ./...` | PASS; dashboard 24.469s, agy 28.723s |
| `go test -race -count=1 ./...` | PASS with CGO_ENABLED=1/portable LLVM; dashboard 178.679s, agy 44.088s |
| Additional race test for final branding/NO_COLOR/About/identity/version edits | PASS; dashboard 4.460s |
| `go vet ./...` | PASS |
| `staticcheck ./...` | PASS |
| `go mod verify` | PASS: all modules verified |
| `go mod tidy -diff` | PASS: empty diff |
| `govulncheck ./...` | PASS: No vulnerabilities found |
| Build, CLI/PE consistency, prerelease candidate, failed-build preservation | PASS |
| PowerShell and CMD version launch | PASS |
| Linux amd64 / macOS amd64 | PASS cross-compilation only |
| Interactive Explorer double-click / Windows Terminal desktop launch | PENDING manual verification; launch code not changed |
| Approved icon group / signed publisher verification | N/A: no approved icon or signing certificate |
| License approval / full redistribution clearance | PENDING |

**Recorded failure:** the first full suite hit the pre-existing `TestRepeatedHungRequestsReleaseGoroutines` instability. Warm-up reached 159 handles, then verification batches rose 159→165→171→172 with 3 goroutines and per-batch post-GC heap changes below 17KB. No agy implementation/test or cleanup assertion was changed to hide it. Subsequent full suite, shuffle and full race passed. Long-term zero-leak is not established by those reruns. An initial Staticcheck invocation could not find Go in PATH; this was corrected by using the explicit portable Go path/PATH; failed attempts are not marked PASS.

## 8. Performance and security impact

Short benchmark on i5-11400H, Windows amd64, `-benchtime=200ms`: scheduled dashboard render at 1/6/20/50/100/500 profiles measured 0.712/0.692/0.742/0.907/0.936/0.931 ms/frame. At 500 profiles: 165,956 B/frame and 4,786 allocations. Previous scheduler audit used a different observation window; no percentage improvement is inferred.

30 direct `version` process start/wait samples: old executable median 29.62ms/p95 33.82ms, branded interim executable median 31.21ms/p95 53.96ms. The old run had a 1595.97ms outlier. Shared-host/race workloads and cache effects make this an observation, not causal proof; it measures command startup, not first TUI frame. Results are saved in dist/branding-startup.json. Final binary grows from 9,742,336 to 9762816 bytes (about 0.2%). No new goroutine, timer, image decoding or license check runs in the application. Long-term CPU/RAM profiling is INCONCLUSIVE/not separately measured.

No production changes were made to internal/agy, internal/profiles or internal/dashboard/scheduler.go. OAuth, ACLs, executable validation, session/identity binding, quota parsing/cache, scheduler/backoff/concurrency, profile persistence and migration retain their existing paths. The only scheduling integration change is suppressing dispatch caused by About navigation keys, tested with overdue/initial work queued. Existing ticks and provider behavior remain intact. No telemetry, DRM, online license verification, direct Google API or background request was added. Dependency/module/resource downloads occur only in build/audit commands.

## 9. Artifacts and metadata

- Executable: `D:\Project\gravity-quota\dist\gq.exe`.
- Product version: **0.2.0**; build channel **development**.
- Target: **windows/amd64**, CGO_ENABLED=0.
- Git: `6719bc48279eb19d370ff79ed493ecc5ccc78505-dirty`.
- Build date: 2026-12-09T17:49:02Z.
- Size: 9762816 bytes.
- SHA-256: `E57565A95D080A1AFEBAEC319D22815E2005D6221CA0F24256C47DB66FB4DAD3`.
- Sidecars: gq.exe.sha256, buildinfo.json, COPYRIGHT, LICENSE, LICENSE_PROPOSAL.md, THIRD_PARTY_NOTICES.md.
- ZIP: dist/GravityQuota-windows-amd64.zip; inspected to contain seven entries: the executable and its six metadata/license/checksum sidecars.
- No installer/updater/service was added. dist remains gitignored.

## 10. File inventory

Created: COPYRIGHT, LICENSE, THIRD_PARTY_NOTICES.md; cmd/gq/version.go and version_test.go; cmd/notices/main.go; cmd/release/main.go; internal/buildinfo/info.go and info_test.go; internal/release/metadata.go and metadata_test.go; internal/dashboard/about.go and branding_test.go; scripts/validate-windows-artifact.ps1; docs/legal/LICENSE_PROPOSAL.md; docs/assets/ICON_REQUIREMENTS.md; this report.

Modified: .gitignore, README.md, cmd/gq/main.go, cmd/gq/main_windows_test.go; internal/dashboard/manage.go, manage_controls.go, manage_view.go, layout.go, dashboard_test.go, soak_test.go and testdata/dashboard-80.golden; scripts/build-windows.ps1; docs/research.md. Runtime go.mod/go.sum are unchanged.

## 11. Remaining owner decisions and recommendations

1. Review/approve or amend the draft license and verify authority/provenance of covered original code/assets. Only then replace status text with effective terms and update buildinfo.License.
2. Obtain the complete applicable go-localereader license notice and resolve the attribution/provenance items above. Preserve third-party terms in any distribution.
3. Supply an approved original/licensed multi-size ICO with a provenance record, then run the optional embedding path and manually inspect Explorer at small/large sizes.
4. Manually verify Explorer double-click and Windows Terminal with the final artifact; capture real before/after screenshots if needed.
5. If verified publisher identity is required, obtain an appropriate signing certificate and add a separately reviewed signing step. VERSIONINFO alone does not provide it.

The release script is a native Windows pipeline; the Linux/macOS checks above concern compilation of the application. After an abrupt build-host termination, a leftover build lock/syso should be inspected before a new build; it is deliberately not overwritten automatically.
