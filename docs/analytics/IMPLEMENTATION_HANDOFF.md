# GravityQuota Quota History & Analytics — bàn giao công việc đang dở

> **Đã tiếp tục theo yêu cầu người dùng ngày 2026-12-10.** Phần từ trạng thái “ĐÃ DỪNG” bên dưới là snapshot lịch sử tại lúc bàn giao, không phải trạng thái mới nhất. Implementation hiện đã nâng version 0.4.0 và tiếp tục sửa/kiểm chứng. Xem [báo cáo hiện tại](../audit/QUOTA_HISTORY_ANALYTICS_REPORT.md), [audit](../audit/ANALYTICS_AUDIT.md) và [performance](../audit/ANALYTICS_PERFORMANCE_REPORT.md). Không tự commit/push; các mục live/soak dài và license/icon/signing chưa được kiểm chứng không được đổi thành PASS.

**Trạng thái: ĐÃ DỪNG theo yêu cầu người dùng ngày 2026-12-10. Chưa hoàn thành tính năng, chưa đủ điều kiện phát hành.**

Người dùng yêu cầu: “stop tiến trình và lưu tiến trình đang làm dở vào file md để sáng triển khai tiếp những gì chưa làm”. Không tiếp tục sửa implementation, chạy test/benchmark/build sau yêu cầu này; chỉ kiểm tra trạng thái và ghi file bàn giao. Các command session đã kết thúc; không có command session đang chạy tại thời điểm lưu. Không khởi tạo server, automation, scheduled task hoặc background service cho công việc này.

## 1. Mục tiêu và các quyết định đã được xác nhận

- Hoàn thành yêu cầu Quota History & Analytics của GravityQuota: SQLite local, collector bất đồng bộ, analytics/reset/forecast, TUI, CLI, export, retention, privacy, benchmark, kiểm thử, build và báo cáo.
- Người dùng **đã phê duyệt đổi product version sang 0.4.0** qua câu trả lời: “Phê duyệt version 0.4.0”. **Chưa sửa version trong code**: `internal/buildinfo/info.go` vẫn là `0.2.0`. Cần thực hiện đổi version sau khi tiếp tục.
- Không tự commit hoặc push. Chưa commit/push thay đổi của nhiệm vụ Analytics.
- Không thay license. License dự án vẫn chờ chủ sở hữu phê duyệt; icon chính thức vẫn chưa có asset được duyệt; executable trước đó chưa ký Authenticode.
- Không thêm provider calls cho Analytics, không thêm scheduler thu thập riêng, không telemetry/cloud/inference/account rotation/quota bypass.
- Chỉ thu thập sau refresh Live đã xác minh identity/session và lưu cache thành công. Không thu từ cache, stale, failure, render, countdown hoặc migration staging.
- Cài đặt cũ mặc định **History disabled**. Chỉ root mới được tạo có default enabled. Retention 30 ngày; lựa chọn 7/30/90/180/365 và unlimited phải được chủ động chọn.

## 2. Repository và artifact tại thời điểm dừng

- Workspace: `D:\Project\gravity-quota`.
- Nhánh: `main`, theo dõi `origin/main`.
- HEAD gốc của công việc này: `a31aae0` — `Add centralized branding and Windows release metadata`.
- Working tree có thay đổi tracked và nhiều file mới **chưa stage**. Không reset/checkout đè các thay đổi này.
- `git diff --stat` chưa tính các file untracked, nên không dùng riêng số đó để kết luận phạm vi.
- **Chưa build lại main executable cho Analytics**. `dist/gq.exe` vẫn là artifact branding trước đó, version 0.2.0, không phải bản Analytics mới.
- Baseline executable được copy vào `dist/gq-before-analytics.exe`.
- SHA-256 của artifact branding trước Analytics: `E57565A95D080A1AFEBAEC319D22815E2005D6221CA0F24256C47DB66FB4DAD3`; size 9,762,816 bytes. Kiểm tra lại bằng Get-FileHash trước khi dùng làm baseline.
- SQLite probe độc lập ở `dist/sqlite-evaluation/` (module và executable thử riêng). Không đưa dữ liệu thử vào database production.
- Chưa chủ động chạy live Google/OAuth trong nhiệm vụ này. Các test mới dùng mock và thư mục tạm.

## 3. Toolchain và cách chạy tiếp trên máy này

Go không nằm sẵn trong PATH của shell. Toolchain portable đã dùng:

```powershell
$go = Join-Path $env:TEMP 'gravityquota-go-f83f6f1e-74fc-4d26-9058-97cb972eac2c\go\bin\go.exe'
Test-Path -LiteralPath $go
& $go version
$env:PATH = (Split-Path $go) + ';' + $env:PATH
```

Go đang dùng: **go1.27.5 windows/amd64**. Kiểm tra đường dẫn còn tồn tại sau khi mở phiên mới/reboot; không giả định Temp luôn tồn tại.

Tools audit hiện có:

```powershell
& "$env:TEMP\gq-audit-tools\staticcheck.exe" ./...
& "$env:TEMP\gq-audit-tools\govulncheck.exe" ./...
```

Chạy race trên máy này cần CGO/compiler được cấu hình trong shell chạy race:

```powershell
$compiler = Join-Path $env:TEMP 'gravityquota-race-llvm-20261202\llvm-mingw-20261202-ucrt-x86_64\bin'
$env:PATH = (Split-Path $go) + ';' + $compiler + ';' + $env:PATH
$env:CGO_ENABLED = '1'
$env:CC = Join-Path $compiler 'clang.exe'
& $go test -race -count=1 ./...
```

Build phát hành tiếp tục dùng CGO_ENABLED=0 qua `scripts/build-windows.ps1`. Không để cấu hình race làm thay đổi build pipeline.

Nếu dùng Python để sửa/kiểm tra file, đặt `$env:PYTHONUTF8='1'` và dùng UTF-8 rõ ràng. Python có tại `C:\Users\Pho\AppData\Local\Programs\Python\Python312\python.exe`. PowerShell Get-Content mặc định có thể hiển thị mojibake với file UTF-8; dùng `-Encoding UTF8`, không “sửa” file chỉ vì lỗi hiển thị console.

## 4. Audit và baseline đã làm

- Đọc cấu trúc, AGENTS.md, go.mod, profile service/store/security, quota parser, scheduler, dashboard, CLI và pipeline branding; tham khảo các báo cáo audit trước.
- Adaptive Refresh và branding đã được triển khai ở các commit trước; các test scheduler/profile baseline chạy đạt. Không tìm thấy blocker xác nhận về quota accuracy trước tích hợp.
- Provider vẫn dùng runtime chính thức `agy usage --json`; không có Analytics provider client mới.
- Baseline `go test -count=1 ./internal/dashboard ./internal/profiles`: PASS (dashboard 18.962s, profiles 3.848s).
- Baseline benchmark `-benchtime=100ms`:

| Profiles | Scheduler due-check | Scheduled dashboard View |
|---:|---:|---:|
| 1 | 206.8 ns/op | 0.625 ms/frame |
| 6 | 748.9 ns/op | 0.692 ms/frame |
| 20 | 2.525 µs/op | 0.728 ms/frame |
| 50 | 6.315 µs/op | 0.929 ms/frame |
| 100 | 12.603 µs/op | 0.805 ms/frame |
| 500 | 70.493 µs/op | 0.750 ms/frame |

- Đây là số đo ngắn trên i5-11400H, chưa phải benchmark Analytics hoặc soak.

## 5. SQLite đã đánh giá và dependency đã thêm

Đã tải/đánh giá `modernc.org/sqlite v1.64.0` trong module thử độc lập trước khi thêm dependency chính. Bản này yêu cầu **Go 1.26.0**, có Windows amd64 và pure Go; SQLite runtime probe báo **3.54.1**.

Probe đo được: first open/query khoảng **1.7272 ms**, heap sau GC **310,400 bytes**, heap sys **8,192,000 bytes**, 2 goroutines; standalone stripped probe **6,458,368 bytes**. Đây **không phải** mức tăng binary/heap của ứng dụng đầy đủ. Ngân sách binary ứng dụng dự kiến dưới 25 MB cần đo lại, chưa đánh dấu đạt.

`go get modernc.org/sqlite@v1.64.0` đã thay go.mod/go.sum:

- Go directive 1.25.0 → **1.26.0**.
- golang.org/x/sys → v0.49.0.
- go-humanize → v1.1.0; go-isatty → v0.0.24.
- Thêm modernc.org/sqlite, libc v1.80.1, mathutil v1.7.1, memory v1.12.1, google/uuid, go-strftime, bigfft và checksum liên quan.
- sqlite còn đang được đánh dấu `// indirect` trong go.mod: **chưa chạy tidy để chuẩn hóa lần cuối** sau khi thêm import thật.
- Chưa chạy govulncheck, license/notices regeneration hoặc security review đầy đủ cho graph mới.
- README vẫn ghi Go 1.25; cần cập nhật requirement 1.26 sau khi xác nhận lựa chọn cuối.

Tài liệu đã tham khảo: https://pkg.go.dev/modernc.org/sqlite@v1.64.0, https://www.sqlite.org/pragma.html, https://www.sqlite.org/wal.html. Không suy ra tính an toàn hoặc khả năng chịu tải chỉ từ các tài liệu đó.

## 6. Code đã có — đều là WIP, cần review

### Storage / collection

- `internal/history/types.go`: Config, Observation, Sample, Point, Filter, Statistics; normalize/copy quota; hash series keys; redact email-like labels; kiểm tra finite fraction, time 2000–2100, ID, số samples tối đa 4096.
- Stable provider IDs được hash nếu có. Nếu thiếu, fallback gồm label/window/ordinal để tránh gộp nhầm bucket cùng tên. Rename/reorder fallback có thể tách series, phải ghi rõ giới hạn.
- `internal/agy/client.go`: thêm optional ID cho Group/Bucket, giữ lại ID từ usage parser để normalize History. Chưa đổi provider command hoặc OAuth.
- `internal/history/store.go`: SQLite schema v1; metadata/privacy epoch, profiles, observations, series, samples, clear_marks; giao dịch migration/inserts; observation UID unique; nullable fraction; time indexes; WAL, synchronous FULL, busy timeout 2000ms, foreign_keys ON, trusted_schema OFF, 2 connections, cache_size -8192.
- Các query Walk/WalkExport streaming có bounds: Analytics 500,000 rows; export 5,000,000 rows. Không đọc toàn bộ bảng vào RAM cho chart.
- Có Stats, Series, ProfileCatalog, Clear, lifecycle archive/delete, bounded retention cleanup, explicit checkpoint/VACUUM và integrity_check.
- Events/aggregates **chưa có bảng materialized**; analytics tính event từ raw rows có thứ tự. Cần benchmark trước khi thêm aggregation table.
- `internal/history/collector.go`: Manager lazy DB + lazy writer; queue 256; drain batch 32, flush 250ms; hiện transaction từng observation (samples trong observation ghi cùng transaction), chưa batch nhiều observations trong một transaction production. Retry tối đa 3 lần cho BUSY/LOCKED; health counters; close deadline; per-profile/global fences.
- `internal/profiles/history.go`: data/history.db dưới root hiện có; private data directory dùng audited ACL helpers; kiểm tra db/WAL/SHM/journal chống reparse/hardlink bằng các helper hiện hữu.
- Collector callback kiểm tra stable ID/generation/binding/session hiện tại và giữ profile lock đến commit. Có fallback tìm ID sau rename.
- `State.HistoryGeneration` được thêm/lazy migrate. Sign-in thành công tạo generation mới. `Service.fetch` hiện cũng rotate nếu session stamp thay đổi; xem mục rủi ro cần review bên dưới.
- Service ghi History sau successful lookup Live hoặc sau successful SignIn commit. Không ghi tại `fetch` vì migration staging cũng gọi fetch.
- `Service.Rename`, `RemoveWithHistory`, `Remove`, `CloseHistory` thêm lifecycle; mặc định delete associated history, có archive choice.
- `Store.New` dùng phân biệt root vừa tạo. `DashboardSettings.History` và optional `quota_history` JSON đảm bảo config cũ không tự bật history.

### Analytics engine

- `internal/analytics/engine.go`: streaming calculation, first/last/min/max/net PP, compatible observed decreases/rates, gaps/coverage, duplicate timestamps, generation/window boundaries, recent-window estimate.
- Reset evidence hiện gồm observed_reset_transition, inferred_replenishment, unexpected_quota_increase, reset_boundary_unknown, observation_gap; không tạo provider-confirmed reset hay quota 100% từ clock.
- Forecast hiện yêu cầu ít nhất 3 points/15 phút, không gap lớn, cùng generation/window/reset, recent 1h, max gap default 10 phút; horizon ≤24h, low/moderate confidence, thông báo reset trước estimate, không token/request conversion.
- Chart bins giữ first/last/min/max, gap/reset/decrease flags; bins bounded 200 mặc định, events giữ tối đa 512 có cờ truncation.
- `internal/analytics/export.go`: CSV/JSON export events/summary, giữ đơn vị PP.

### CLI / export

- `cmd/gq/history.go`: history [profile], series, stats, export, clear, settings, maintenance; analytics [profile] và compare tối đa 2 account bổ sung. Đã đăng ký root commands.
- Các history/analytics command mở local Store, không gọi `settings.open`/agy.Ready. Chưa có bộ CLI integration tests mới để chứng minh toàn bộ parser/flags/exit codes.
- CLI Live commands được thêm defer CloseHistory; warnings đi stderr, không thêm branding vào JSON.
- CLI remove thêm `--retain-history`; dùng Service lifecycle thay Store.Remove trực tiếp.
- `internal/history/export.go`: UTF-8 CSV/JSON samples, null/missing không đổi thành 0; CSV formula prefix protection.
- `internal/profiles/export.go`: output bị giới hạn vào `<root>/exports`, private ACL, simple filename .csv/.json, chống reserved names/path traversal, temp + sync + atomic move, explicit overwrite. Đây là chính sách cố ý; phải document, không tuyên bố hỗ trợ arbitrary output directory.
- Chưa có export/path/formula injection integration/fuzz tests.

### TUI (mới nối, chưa validated đầy đủ)

- `internal/dashboard/analytics.go`: F4 Analytics, account/group/bucket/range/mode selectors, Tab/Shift+Tab, left/right, ranges 1–6, 4 chart modes: Remaining, Decrease, Comparison (≤3), Timeline; async local query/cancel/generation handling.
- Dùng renderer primitives hiện có, không thêm chart dependency/webview. View chỉ vẽ cached report, không query DB.
- Existing tick chỉ kiểm tra written counter để reload local History khi có data mới; vẫn dùng scheduler quota hiện hữu, không thêm scheduler/ticker thu thập.
- `history_actions.go`: async stats, CSV export selected range, confirmed clear.
- Settings mở rộng 5 → 9 lựa chọn: history enabled, retention, default range, forecast; có stats/clear navigation.
- Clear prompt hỗ trợ selected/all, default confirmation âm tính; remove prompt có H toggle archive choice.
- Update không dispatch provider vì key/mouse navigation trên Analytics/About/Settings; các tick periodic cũ tiếp tục chính sách bình thường.
- runManager được sửa để close collector từ final model sau khi cancel/wait refresh jobs. Đã tránh bug cancel nội bộ khiến q trả context.Canceled bằng cách capture contextErr trước cancel.

## 7. Test đã chạy và kết quả thật

| Check trong nhiệm vụ Analytics | Kết quả |
|---|---|
| Baseline dashboard/profile tests | PASS |
| Initial storage + existing agy tests | PASS: history 2.383s, agy 28.783s |
| Expanded history/profile tests | PASS: history 2.781s, profiles 2.953s |
| Collector pressure/shutdown, obsolete/storage failure, SQLite FULL simulation, transactional migration | PASS trong package history |
| New history/profile integration | PASS sau khi sửa mock quota fixture |
| Analytics math/reset/gap/forecast tests | PASS: 1.898s rồi 2.210s |
| Latest cmd/gq package tests | PASS: 1.389s; các test CLI mới cho History chưa được viết |
| Latest history package tests | PASS: 2.575s |
| Latest analytics package tests | PASS: 2.210s |
| Latest dashboard package tests | **FAIL: TestDashboardSnapshot** do footer có thêm F4 Analytics; các test khác không có failure được in trong lượt đó |
| Full ./..., shuffle, race, vet/staticcheck/govulncheck sau Analytics | **CHƯA CHẠY đầy đủ** |
| Large datasets / capacity / throughput | **CHƯA CHẠY** |
| Soak 15m/1h/6h/24h | **CHƯA CHẠY** |
| New application build / PE validation / checksum | **CHƯA CHẠY** |

Lượt test cuối:

```powershell
& $go test -count=1 ./cmd/gq ./internal/history ./internal/analytics ./internal/dashboard
```

Dashboard FAIL là golden snapshot cũ chưa có F4. **Không được coi đây là full PASS.** Khi version 0.4.0 đã đổi và layout mới được review, cập nhật golden có chủ đích:

```powershell
$env:UPDATE_GRAVITYQUOTA_GOLDEN='1'
& $go test -run '^TestDashboardSnapshot$' -count=1 ./internal/dashboard
Remove-Item Env:\UPDATE_GRAVITYQUOTA_GOLDEN
```

Lỗi fixture đã sửa: `testClient.Usage` cũ trả groups rỗng, nên collector đúng khi từ chối missing quota; test kỳ vọng 2 observations bị sai. Đã thêm `historyQuotaClient` trả bucket hợp lệ và test chạy đạt. Lần fail đó cũng lộ việc test bỏ qua cleanup khi t.Fatal; nên thêm t.Cleanup đóng manager ngay sau khi tạo trong các test mới, tránh lỗi TempDir cleanup nếu test fail lần sau.

## 8. Các điểm cần review/sửa trước khi coi là tin cậy

Danh sách này là hướng điều tra, **không phải toàn bộ finding đã được tái hiện**:

1. **Profile lease và DB latency:** writer giữ profile lock trong lúc InsertBatch. Nếu SQLite busy (timeout hiện 2s), refresh sau đó trên cùng profile có thể bị chặn. Đo và thiết kế giới hạn/retry/coordination để đáp ứng nonblocking refresh; đừng đổi bảo vệ identity lấy benchmark.
2. **Collector shutdown:** nhánh chưa start writer nhưng đã lazy-open repo có thể gọi db.Close mà không thực thi timeout Close một cách rõ ràng. Test outstanding/canceled queries, bounded shutdown và handle/goroutine cleanup.
3. **Remote clear-all:** Store privacy epoch mismatch hiện khiến writer session đang mở tiếp tục lỗi đến khi reopen. Cần thiết kế recovery bounded cho các observation tương lai mà không resurrect queue trước clear. Clear selected đã chỉ increment profile fence/clear mark, không tăng global DB epoch.
4. **Retained empty metadata:** Cleanup xóa observations/samples nhưng chưa dọn orphan series sau retention. Đánh giá growth và bounded cleanup. Tombstone/archive profiles phải giữ đúng privacy policy.
5. **Integrity startup cost:** Open chạy quick_check(1) toàn DB, collector open/write context 3s. Dataset triệu samples có thể quá chậm dù DB lành; benchmark rồi điều chỉnh kiểm tra/lazy maintenance và health classification. Không gọi healthy DB là corrupt chỉ vì timeout.
6. **Malformed DB labels:** Walk sanitize point labels nhưng Series/ProfileCatalog/Stats cần review sanitize/bounds/ID validity trước render/export. Không để ANSI/OSC/control từ database lỗi đi thẳng vào TUI.
7. **Identity generation policy:** hiện rotate generation khi session file stamp đổi. Official runtime có thể cập nhật token metadata hợp lệ trong refresh; việc rotate quá thường có thể làm mất khả năng tính trend. Review policy dựa trên verified identity, explicit re-auth và stale-result fencing; không giả định stamp change luôn là account change.
8. **Cross-process disable:** CLI settings thay file nhưng TUI đang chạy chưa có cơ chế reload config rõ ràng. Review privacy khi disable từ một session khác; không tuyên bố dừng collection toàn máy ngay nếu code chỉ áp dụng sau restart.
9. **Analytics edge semantics:** next provider reset đang có thể là timestamp quá khứ; data age có thể âm sau clock rollback; disabled quota chưa có policy forecast rõ. Bổ sung tests và N/A/reason phù hợp.
10. **JSON schema:** một số fields như Report.From/Until và Bin.First/Last/Min/Max còn dùng default Go JSON names; chuẩn hóa schema trước khi công bố automation contract. Empty arrays/null cũng cần thống nhất.
11. **UI ambiguity:** groups/buckets khác ID nhưng cùng display label không bị merge, nhưng selector labels có thể khó phân biệt; thêm short ID/safe disambiguation.
12. **TUI safety:** chưa có Analytics responsive tests ở 80×24/100×30/120×40/160×50/smaller, resize, ASCII/NO_COLOR, cancellation, no-provider-call checks. Chart gap/min/max/reset rendering cần kiểm tra bằng dữ liệu thật từ test.
13. **Context nil trong tests:** clear/export actions dùng m.ctx; production đã có context nhưng testManager có thể nil. Test/fallback tránh panic.
14. **Event export:** report giữ tối đa 512 events với truncation flag; CSV event export hiện cần review cách thông báo truncation, không được âm thầm cho rằng đó là tất cả events.
15. **Lifecycle failures:** history delete/archive xảy ra trước physical profile removal. Nếu bước remove file fail, history có thể đã thay đổi; cần thông báo partial operation chính xác. Không làm mất credential ngoài thao tác xóa đã được xác nhận.
16. **Stats/performance:** Stats có count/join lớn; phải benchmark và giữ ngoài render/tick. Có bound kết quả nhưng chưa chứng minh latency với 5M samples.
17. **Concurrency/sanitization/input bounds:** cần race/fuzz/property tests và xem lại mọi API SQLite/exports. Chưa có security clearance cho graph mới hoặc thông tin quyền truy cập từ Windows user khác.

## 9. Thứ tự triển khai tiếp được đề xuất

### A. Chốt correctness và APIs

1. Đọc lại code hiện tại và danh sách review trên; `git status` trước khi sửa.
2. Bổ sung cleanup cho test managers; review generation/current-profile lease và clear/disable cross-session.
3. Chốt schema/nullable metrics/reset evidence/forecast edge cases; thêm tests cho out-of-order insert vào DB (SQL ordering), duplicate times, re-auth/rename/delete khi queue đang chờ.
4. Thêm tests integration export atomicity, overwrite, path traversal, private ACL, formula injection; CLI args/JSON/no-provider-call.
5. Kiểm tra UI selectors/4 charts/clear/settings/navigation cancellation và responsive layouts; cập nhật golden sau khi thực sự review.

### B. Performance/security và dữ liệu lớn

6. Tạo synthetic generator/benchmark **chỉ trong test/temp directories**, có Source synthetic rõ ràng; không dùng tài khoản Google thật.
7. Đo 10k / 100k / 1M / 5M samples và 1/6/20/50/100/500 profiles: size, indexes, WAL, insert/query/aggregation/export/cleanup, heap, handles, startup/shutdown. Dự trù disk; lần kiểm tra đầu D còn khoảng 22 GB trống, phải kiểm tra lại.
8. Đo provider call count trước/sau bằng mock/fake clock. Không đồng nhất agy calls với HTTP requests.
9. Tối ưu inserts/indexes/query bounds/quick_check/lazy loading theo số đo, không thêm destructive downsampling hoặc aggregation table khi chưa có bằng chứng cần.
10. Chạy failure recovery: busy/locked, SQLite FULL simulation đã có nhưng còn readonly/permission denied, corruption, migration rollback, crash/pending writes, clock/sleep, canceled reads. Phân biệt simulation với live OS tests.
11. Viết/run soak 15m nếu thời gian cho phép; 1h/6h/24h phải đánh dấu PENDING nếu chưa chạy và cung cấp script/hướng dẫn. Không giả lập PASS.

### C. Release/documentation

12. Áp dụng version **0.4.0 đã được phê duyệt** trong single source `internal/buildinfo`; không sửa license hay gắn nhãn Production Stable.
13. Cập nhật README (Go 1.26+, History privacy/defaults/commands/exports/gaps/forecast/retention), docs/research.md và các tài liệu người dùng yêu cầu.
14. Các tài liệu **chưa được tạo**: `docs/analytics/ARCHITECTURE.md`, `DATABASE_SCHEMA.md`, `ANALYTICS_METRICS.md`, `DATA_RETENTION.md`, `PRIVACY.md`; `docs/audit/ANALYTICS_AUDIT.md`, `ANALYTICS_PERFORMANCE_REPORT.md`, `QUOTA_HISTORY_ANALYTICS_REPORT.md`.
15. `go mod tidy`, verify, security check; regenerate THIRD_PARTY_NOTICES.md bằng `cmd/notices`, kiểm tra các license mới (modernc/SQLite và transitive). Không thay LICENSE/đề xuất pháp lý hiện có.
16. Chạy full regression, shuffle, race, vet, Staticcheck, govulncheck và controlled benchmarks. Không che lỗi handle Windows từng không ổn định ở audit trước.
17. Build qua pipeline staging hiện có, xác minh CLI/PE version 0.4.0, About/copyright/license metadata, resources/icon status, checksum và ZIP. Giữ artifact cũ đến khi candidate được xác minh.
18. Viết báo cáo cuối với LIVE PASS / MOCK PASS / FAIL / PENDING / INCONCLUSIVE / N/A; nêu chính xác phần chưa làm. Không tự commit/push.

## 10. Lệnh khởi động lại công việc

```powershell
Set-Location 'D:\Project\gravity-quota'
git status --short --branch
Get-Content -LiteralPath docs/analytics/IMPLEMENTATION_HANDOFF.md -Encoding UTF8

# Sau khi đọc code và sửa correctness/test gaps:
& $go fmt ./...
& $go test -count=1 ./internal/history ./internal/analytics ./internal/profiles ./cmd/gq ./internal/dashboard

# Chạy full checks khi các test cục bộ đã đạt:
& $go test -count=1 ./...
& $go test -shuffle=on -count=1 ./...
# Cấu hình CGO/CC riêng như mục toolchain trước race.
& $go test -race -count=1 ./...
& $go vet ./...
& $go mod verify
& $go mod tidy -diff
& "$env:TEMP\gq-audit-tools\staticcheck.exe" ./...
& "$env:TEMP\gq-audit-tools\govulncheck.exe" ./...
```

**Không chạy build/release, clear, cleanup hoặc stress test lên data directory thật chỉ để kiểm tra code.** Các thao tác dữ liệu production phải đúng yêu cầu/ủy quyền hiện hành; toàn bộ scale/failure datasets tiếp tục dùng thư mục thử riêng.
