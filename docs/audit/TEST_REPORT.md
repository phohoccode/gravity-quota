# GravityQuota — Test Report

## Adaptive refresh validation — 2026-12-10

Windows amd64, Go 1.27.5. Các test quota/OAuth trong lượt này dùng mock; live tests không được cấu hình, không dùng Google accounts để stress. Các phần bên dưới giữ kết quả audit trước thay đổi scheduler.

| Lệnh / phép thử | Kết quả của mã cuối |
|---|---|
| `go vet ./...` | PASS |
| `go test -count=1 ./...` | PASS: cmd/gq 3.296s, agy 18.293s, dashboard 22.092s, profiles 3.496s |
| `go test -shuffle=on -count=1 ./...` | PASS: cmd/gq 3.381s, agy 32.182s, dashboard 23.299s, profiles 3.565s |
| `go test -race -count=1 ./...` | PASS với CGO_ENABLED=1 và LLVM portable: cmd/gq 5.204s, agy 38.914s, dashboard 168.447s, profiles 5.016s |
| `go mod verify` | PASS: all modules verified |
| `go mod tidy -diff` | PASS: không có diff |
| `staticcheck ./...` | PASS; cảnh báo SA4006 ở fixture test mới đã được sửa trước lần chạy cuối |
| `govulncheck ./...` | PASS: No vulnerabilities found |
| Fake clock + mock calls/hour | PASS: 1/6/20/50/100/500 profiles, Fixed 15s/30s/60s/300s và Adaptive |
| Windows scheduler worker integration | PASS: profile store thật với mock sessions; 2 worker cùng chạy, manual overlap không tạo thêm worker, shutdown hủy cả hai |
| Build Windows amd64 + version | PASS: `scripts/build-windows.ps1`, CGO_ENABLED=0; `dist/gq.exe version` → gq 0.2.0 |

Scheduler tests bao phủ selected/background, fixed/manual/initial, selected/all khi filter đang bật, cooldown, auth/backoff, jitter bound, priority/aging, reset verification và expired timestamp, focus policy, selection, rename/removal/generation, settings transitions, fake clock jumps/sleep-resume và cancellation. Profile tests kiểm tra TTL 15s với fake clock, cache timestamp, stable ID qua rename, replacement rejection, rate limit cache retention và forced request không vượt backoff. Bộ regression cũ tiếp tục kiểm tra timeout/network/auth, isolation, PATH protection, OAuth mock restoration, cache corruption, Job Object cleanup, handle/goroutine cleanup và alignment.

**Lần thất bại được giữ lại:** một lượt full suite trước lượt cuối thất bại ở `TestRepeatedHungRequestsReleaseGoroutines`. Sau warm-up 153→159→159→159 handles, ba lô xác minh tăng 159→165→171→178, goroutine giữ 3, heap mỗi lô tăng dưới 14KB. Không thay code/tests của agy và không hạ assertion để bỏ qua lỗi này. Lượt full suite/shuffle chạy lại và hai lượt full race sau đó đều đạt. Đây vẫn là test handle nhạy với Windows runtime/môi trường; kết quả PASS sau đó không chứng minh zero-leak dài hạn. Lần race đầu chưa chạy do CGO tắt; đã cấu hình compiler và chạy lại thành công.

**Chưa thực hiện trong lượt này:** live Google quota/OAuth, natural token renewal, OS sleep/resume hoặc system-clock mutation thật, xác minh mọi terminal focus protocol, soak mới nhiều giờ. Các ca tương ứng dùng fake clock/mock không được gọi là live PASS.

SHA-256 binary 9,742,336 bytes: `38928874A58007197156C128B76C65B8FD5A01715D93BA8204D6721E857B0CF7`. Xem [REFRESH_SCHEDULER.md](REFRESH_SCHEDULER.md) cho frequency benchmark và thiết kế.

**Ngày chạy:** 2026-12-09 · **OS/arch:** Windows 11 Home Single Language build 26300, amd64 · **Go:** 1.27.5 · **agy:** 1.5.27 · **Staticcheck:** 2026.2.2 · **govulncheck:** 1.10.0 · **Gitleaks:** 8.30.1. Các kết quả mock không thay thế các kiểm tra live được đánh dấu riêng.

## Automated checks

| Lệnh | Kết quả | Ghi chú |
|---|---|---|
| `go test -count=1 ./...` | PASS | Lượt xác nhận cuối đạt cả 4 packages; `internal/agy` 47.545s, gồm hủy subprocess và test thoát parent bất thường. |
| `go test -shuffle=on -count=1 ./...` | PASS, chạy riêng | Đạt toàn bộ packages; `internal/agy` 25.475s. Một lượt chạy đồng thời với full suite không tìm được handle plateau trong 8 warm-up batches; cùng seed chạy riêng đạt sau 6 batches. |
| `go test -race -count=1 ./...` | PASS | Windows race build với LLVM MinGW clang; không có race report; `internal/agy` 23.879s. |
| `go vet ./...` | PASS | Không output lỗi. |
| `staticcheck ./...` | PASS | Staticcheck 2026.2.2. |
| `go mod verify` | PASS | Tất cả module verified. |
| `go mod tidy -diff` | PASS | Không còn diff tidy. |
| `govulncheck ./...` | PASS | govulncheck 1.10.0: `No vulnerabilities found`. |
| `go test -coverprofile=... ./...` | PASS | Tổng coverage 64.6%; cmd/gq 30.8%, agy 61.9%, dashboard 64.3%, profiles 77.2%. Profile ở `%TEMP%`, không commit. |

### Điều tra Windows handle

`TestRepeatedHungRequestsReleaseGoroutines` ban đầu thấy handle tăng theo lô. Đo riêng tiến trình test đang dừng, bằng PowerShell ngoài tiến trình, cho thấy sau 40 lần làm nóng: 153 handles → 159 sau lô 1 → 171 sau lô 2 → 171 sau lô 3. Loại object tăng là `WaitCompletionPacket`, `Thread`, `Event` và `IRTimer`; goroutine giữ ở 3. Đây là khởi tạo tăng dần của I/O completion/thread-pool worker của Go trên Windows, không phải mỗi lần hủy để lại handle. Regression nay tiếp tục làm nóng theo lô đến khi hai lô liên tiếp ổn định, rồi đo ba lô mới. Lượt cuối: 166 → 166 handles, 3 → 3 goroutines, heap sau GC tăng 5,072 bytes.

Một lượt shuffle chạy đồng thời với full suite vượt giới hạn 8 warm-up batches; chạy lại cùng seed riêng lẻ đạt sau 6 batches, và lượt shuffle riêng tiếp theo cũng đạt. Chưa có bằng chứng leak lặp lại sau khi worker pool ổn định; theo dõi dài hạn vẫn thuộc soak test đang chạy và không được xem là đã PASS.

## Fuzzing

Đã chạy mỗi target 20 giây, Go native fuzzing trên Windows:

| Target | Executions | Kết quả |
|---|---:|---|
| `FuzzParseQuota` | 837,810 | PASS |
| `FuzzCleanLabel` | 993,073 | PASS |
| `FuzzProfileName` | 1,041,519 | PASS |

Các target kiểm tra JSON envelope/range, provider labels và terminal control, profile name/path normalization. Đây không phải proof fuzz không tìm thấy lỗi cho mọi input.

## Live integration

| Test | Kết quả | Phạm vi |
|---|---|---|
| `gq probe --agy <official agy>` | LIVE PASS | agy 1.5.27; `agy usage --json`; 3,403 ms; 2 groups, 4 buckets. Chỉ schema/type/count lưu lại. |
| `TestLiveEmptyProfile` | LIVE PASS | Profile tạm; file token mode và không mượn host session. Không sửa profile thật. |
| `TestLiveQuotaRendersProviderFractions` | LIVE PASS sau chuyển command | Refresh một profile đã bind bằng `profiles.Service`; identity match; status Live; 2 nhóm/4 bucket; percent render đúng; cache cập nhật. Không ghi email/tên/giá trị quota ra output. |
| `TestLiveMultiAccountIsolation` | LIVE PASS | Refresh đồng thời hai profile hiện hữu có binding khác nhau qua `Service.Query`; cả hai trả Live, binding không đổi, cache/snapshot vẫn thuộc đúng profile. Chỉ gọi quota, không tạo nội dung. |
| Final `dist/gq.exe` live refresh | LIVE PASS | Binary phát hành vừa build gọi `refresh` trên một profile đã bind; status Live, 2 nhóm/4 bucket; profile name và raw quota giữ trong PowerShell, không in vào log audit. |
| OAuth account mới và re-auth | LIVE PASS do người dùng xác nhận trước audit | Cả hai lượt quay lại dashboard, chọn profile và hiện Live. Không thực hiện lại Google sign-in trong lượt này. |
| Token renewal sau expiry/revocation | PENDING | Không ép token hết hạn, không sửa token. |

## Functional/security regression covered

- Quota percent/missing/reset/Unicode/layout tại 80×24, 100×30, 120×40, 160×50 và 62×24 narrow mode.
- CLI `version`, validation, add/list/remove confirmation; profile add/rename/remove/migration/cache/binding, retry/backoff/concurrency và migration recovery qua unit tests.
- ACP authenticate success/cancel/unsupported/timeout/abnormal exit bằng mock; TUI transition/error presentation bằng Bubble Tea model tests.
- Quota failure modes network, rate limit, revoked/expired auth, schema, output cap, hang/cancel bằng mock.
- Forced refresh đồng thời cho cùng profile được gộp thành một provider call; request đang đợi nhận Cached snapshot mới (`TestConcurrentForcedQueriesCoalesce`).
- `TestAbnormalGravityQuotaExitCleansUpAgy` chạy parent cô lập, chấm dứt parent khi mock agy đang treo và xác nhận Windows Job Object đóng child process.
- `TestResetCountdownWithTimezoneAndClockChanges` mô phỏng UTC, UTC+9, UTC-8 và clock jump; đây là MOCK PASS, không thay đổi timezone hoặc system clock của máy.
- Windows screenshot thực tế trước đó tại bốn kích thước terminal; ảnh validation nằm dưới `dist/validation` (dist bị ignore, không commit).
- Linux amd64 và macOS amd64 cross-build đạt trong lượt trước; binary phát hành được build/kiểm tra riêng trên Windows amd64.

## Secret/build checks

- Gitleaks v8.30.1: local history 6 commit, khoảng 283,390 bytes, 0 finding; current worktree 348,150 bytes, 0 finding (quét cuối sau khi cập nhật test/report).
- `dist/gq.exe` final build: Windows amd64, 9,698,304 bytes, `gq 0.2.0`, SHA-256 `304D5E2C88F88193743A75B475CF1BDC8464033984A8483F2B3AB9A53DB61069`.
- Build lại hai lần từ cùng source/flags cho cùng SHA-256. `go mod verify`, vulnerability scan và static analysis đạt.

## Không chạy / PENDING

Mock soak 24h đang chạy tại `%TEMP%\gravityquota-mock-soak-retry-20261209`; runner dùng `go test -timeout=25h`, refresh mock mỗi 5 phút, render mỗi 10 giây và ghi memory/goroutines/cache/process handles. Lượt đầu dừng ở timeout mặc định 10 phút trước mốc 15 phút và bị loại. **15m MOCK PASS** lúc `2026-12-09T16:19:20Z`: status Live, 3 refreshes, 90 frames. Tại elapsed 38m có 39 mẫu, 7 refreshes, 228 frames, 2 goroutines, 9 provider calls, cache 364 bytes và render tối đa 3.86 ms. Heap cấp phát dao động 0.75–3.30 MiB; handles giữ ở 154 từ khoảng phút 16. Mốc 1h, 6h, 24h và outage mock kéo dài 1h–2h còn PENDING cho đến khi runner ghi nhận đủ thời gian và phục hồi.

Windows Sleep/Resume/hibernate, đổi timezone/system clock thật, mất mạng thật kéo dài, ACL từ user Windows khác, token renewal sau expiry tự nhiên, provider live 401/403/429/500, 500 profile và toàn bộ tổ hợp terminal color/accessibility còn PENDING. Không thực hiện các thay đổi hệ thống hoặc tạo user phụ trên máy chính.
