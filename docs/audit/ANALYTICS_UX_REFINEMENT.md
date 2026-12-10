# Analytics UX refinement — 0.4.0, 2026-12-10

Implemented in the existing Bubble Tea / Lip Gloss UI. Catppuccin Mocha, four chart views, exports, history settings, clear confirmation and existing provider scheduling are retained. No dependency, authentication, storage schema, raw observation or forecast calculation was changed.

## Audit and before / after

| Finding before | Implemented behavior |
|---|---|
| Four filter rows, lengthy labels, global account counts competing with the selected series | Two filter rows on wide screens; three on narrower screens. Remove the global Accounts summary from Analytics only. Full selected names remain in D. |
| Observation count occupied a primary KPI | Remaining quota, Quota used and Resets in are the three primary metrics. |
| Coverage, gaps, resets, extrema and long forecast reasons crowded the main screen | Main view ends with a short estimate and Last updated / history status. D opens scrollable Data Details. |
| A legend explained implementation terms on every chart | ? opens short, scrollable Help with pp, observed decreases, trend lines, resets, Live/Cached and forecast limitations. |
| Dense dots, five bright grid levels and a dim trend guide | Strong blue line, restrained dotted grid at 100/50/0 when rows permit, latest-point emphasis, sparse or boundary markers only. |
| Missing intervals used full-height dotted columns | Gaps remain blank. Uncertain boundaries break the line. R is explained as a boundary/increase, not proof of a confirmed reset. |
| Fraction formatting could round a value below 100% to 100.0% | Reuse Accounts' percentage formatter, including >99.9% and <0.1%. Exact fractions stay unchanged. |
| Binned chart timestamps used the start of the aggregation interval | Keep actual first/last/min/max observation timestamps, map both axes consistently to width minus one. |
| A reset/missing interval inside a bin could be drawn as a vertical min/max envelope | Boundary bins draw separate observed values; never connect that envelope through the boundary. |
| A loaded report stayed visually fresh until another DB load | Check freshness against the existing TUI clock when rendering; stale current quota becomes N/A and estimates wait for fresh data. |
| An old series remained visible temporarily under newly selected filter labels | Discard displayed reports when filters change, while loading the selected series asynchronously. |
| Pending loads could overwrite navigation changes | Preserve focused filter, disclosure page, scroll offset and notices when a query completes. |
| A local refresh notice could shrink the chart; a cached estimate could survive a reset deadline | Reuse the history-status row during refresh. Wait for fresh data once a reported reset time passes. |

Three primary values have stronger weight than their labels. The chart uses available height up to 15 rows. Small terminals keep numeric information and show a resize hint when a meaningful chart cannot fit. Help and Details wrap and paginate rather than clipping content. Comparison legends shorten display names; Details retains full names. Long export destinations move to Details.

Synthetic before/after console renders are in `dist/validation/analytics-before/` and `dist/validation/analytics-after/`, including the same dense 120×34 example. These are test renderings, not screenshots of real accounts. They are generated artifacts excluded from Git.

## Terminology

| Previous UI wording | Current UI wording |
|---|---|
| Observed decrease | Quota used |
| Observations | Samples |
| Recorded | History coverage |
| Gaps | Recording gaps |
| Missing | Missing data |
| Resets | Quota resets |
| Latest sample | Last updated |
| R boundary | Quota reset / Reset time changed / Quota increased, according to evidence |
| Visual guide | Trend line |
| Forecast | Estimated time left |
| Recent compatible window | Recent usage |
| Group / Bucket | Model group / Quota type |

Quota used means the sum of observed decreases between compatible samples, in percentage points. It does not measure total consumption, tokens, prompts or requests. Drops across gaps, resets and identity/window boundaries are excluded. Help gives the example 80% → 65% = 15 pp. Public CLI JSON/CSV field names and technical forecast reason strings remain compatible; reasons are available in Details.

User-facing estimate states cover insufficient history, no decrease, exhausted quota, stale data, variable usage, the 24-hour horizon and a possible reset before depletion. Existing eligibility checks and rate calculations are retained. Successful estimates say “about”; no confidence promise appears on the main screen.

## Quota accuracy verification

Audited `internal/agy/client.go`, `internal/profiles/service.go` and cached/history integration, `internal/history/types.go` and SQLite queries, `internal/analytics/engine.go`, Accounts' quota formatter, Analytics selectors and both chart axes.

| Stage | Evidence |
|---|---|
| Official provider and parser | `agy usage --json` still runs through the existing verified account flow. Parser tests retain provider group/bucket IDs, fraction units, reset timestamp and collection timestamp. Missing stays nil; percentages outside 0–1 are rejected. |
| Profile and cache | Existing binding/session validation and Live-only collection remain. Cached, stale and failed refreshes do not manufacture observations. No Analytics provider request path was added. |
| Normalization | Snapshot fraction, bucket/window identity and reset metadata are copied. Provider IDs are hashed independently of labels; duplicate visible labels do not merge series. |
| SQLite | Exact profile/group/bucket filters with UTC timestamp bounds; NULL fractions survive round trips. A decoy account containing 100% does not contaminate another account's query. |
| Analytics | Synthetic 0%, 42%, 90%, 100%, near-zero, near-100%, missing and disabled cases check exact fractions and current eligibility. Existing reset/gap/forecast tests remain. |
| Accounts versus Analytics | Both use the same percentage formatter for the same snapshot. Exact fraction and observation time are asserted before rendering. |
| Chart | Actual first/last/extreme timestamps retained. A test asserts the latest glyph at the exact expected time/percentage cell. Boundary extrema remain disconnected. 5,000 samples retain an observed low and high and a bounded 200-bin chart. |
| Live check | `TestLiveAnalyticsPipeline`: PASS with agy 1.5.27, one existing authenticated account, two groups. One explicit verified refresh used the normal service path. Production recording was already enabled; all current Live series were found at the same timestamp with matching current fractions in actual local history. The same snapshot also passed normalization → temporary SQLite → Accounts/Analytics/chart checks. |

No parser/default-value bug generating 100% was reproduced in this Live check. Two presentation defects were confirmed and fixed: rounding near 100% differently from Accounts and shifting binned timestamps. A terminal chart necessarily rounds positions to cells; the numeric KPI gives the precise displayed percentage. This single-account observation does not prove every account, prior timestamp or provider response is correct.

The Live audit logged only version, status and group count. It saved no raw provider output, identities, quota values or credential files in this repository. It did not change settings or authentication. Opening Analytics, Help, Details or exporting does not record history; the audit's explicit refresh used normal collection.

## Validation

Environment: native Windows amd64, Go 1.27.5; race detection uses LLVM MinGW UCRT / Clang. The executable uses CGO_ENABLED=0.

- Full `go test -count=1 ./...`: PASS.
- `go vet ./...`: PASS.
- Focused Analytics tests: PASS, including actual frame bounds and visibility of Last updated, long Unicode labels, comparison, ASCII without ANSI escapes, Help/Details pagination, pending refresh navigation, changing all five filters, and stale reports without a new observation.
- Temporary-storage tests cover account/group/bucket isolation, selected CSV export, export destination disclosure, History Settings navigation, cancel clear, selected-account clear, unchanged other-account history and no samples added by reads/exports.
- Existing suites cover constant quota, gradual decrease, zero, reset, unexpected increases, recording gaps, missing data, one/no samples, identity generation boundaries, time windows and forecast eligibility.
- Full `go test -race -p 1 -count=1 ./...`: PASS in two runs. After final palette-buffer compaction and additional comparison/missing-usage checks, the full regular suite and vet were repeated successfully; focused race tests covering chart boundaries, snapshot/coordinate accuracy, missing versus zero, refresh layout, sparse comparison and Unicode without color also PASS.
- `go fmt ./...` and `git diff --check`: PASS. Unicode with the NO_COLOR renderer profile is tested independently of ASCII glyph fallback.

### Performance

`BenchmarkAnalyticsView`, native Windows, 120×40, `-benchtime=200ms`. Reuse styled glyphs and a compact palette-index canvas; render remains bounded by existing chart bins and terminal size. No provider requests, database reads or history writes occur in View.

| View | Before ms/frame | After ms/frame | Before bytes/frame | After bytes/frame |
|---|---:|---:|---:|---:|
| Remaining quota | 1.577 | 0.411 | 93,054 | 86,458 |
| Quota used | 3.103 | 0.444 | 175,305 | 109,334 |
| Compare accounts | 1.986 | 0.458 | 93,212 | 87,415 |
| Quota resets | 1.031 | 0.283 | 52,458 | 54,830 |

These are short synthetic View microbenchmarks, not real terminal throughput or process-memory guarantees. The updated fixture includes a last-observation timestamp; the new chart can use 15 rows instead of nine. Timeline allocation is about 2.4 kB/frame higher, while render time is lower; it adds no persistent state or I/O. No new large-capacity or long-soak result is claimed.

### Windows executable

Built with `scripts/build-windows.ps1 -Channel preview -ValidateOnly`, native windows/amd64, CGO_ENABLED=0. PE/CLI metadata validation PASS. The existing `dist/gq.exe` was running, so the validated candidate was copied to `dist/gq-analytics.exe`; the running process and existing distribution files were preserved.

- Version: 0.4.0 preview; built 2026-12-10T04:53:25Z.
- Executable: `D:\Project\gravity-quota\dist\gq-analytics.exe` (14,166,528 bytes).
- SHA-256: `6e35f26b9aace0a403063ddc3bd9a3b7aded70b6839adc7685fb9463c0467c91`.
- Companion files: `dist/gq-analytics.exe.sha256`, `dist/gq-analytics.buildinfo.json`.
- Git metadata at build time: `ea5037df16dfee9c1a70b0a7a39f0c276862fb65-dirty`; the executable was built before the subsequent request to commit and push `main`.

Close the old window and open the new executable to use this UI. An already running executable does not reload source changes.

## Files changed

Implementation: `internal/dashboard/analytics.go`, `analytics_view.go`, new `analytics_details.go`, `layout.go`, `manage.go`, `manage_view.go`; `internal/analytics/engine.go` adds chart timestamp metadata and marks a disabled initial bin as discontinuous.

Tests: `internal/agy/quota_accuracy_test.go`, `internal/analytics/chart_test.go`, `internal/dashboard/analytics_test.go`, `analytics_accuracy_test.go`, `analytics_actions_windows_test.go`, `analytics_ux_test.go`, `live_audit_windows_test.go`.

Documentation: `README.md`, `docs/analytics/ANALYTICS_METRICS.md`, this report, `docs/research.md`.

## Limits

The 3–5 second comprehension target informed the hierarchy; it has not been measured in a user study. Visual checks use synthetic console renders and layout assertions; no new interactive Windows Terminal screenshot or human usability session was performed. Terminal resolution can place close percentages on the same row; binned plots retain first/last/extremes rather than every intermediate sample. Raw history is preserved for export. Existing safe aggregation and query limits remain.

No natural token expiry, real outage, real quota reset, OS clock change or new long soak/capacity run was induced. Such cases are covered here with existing and new fixtures; prior production-stability limitations remain. The implementation and validation above preceded the subsequent request to commit and push `main`. No release publication was performed.
