# Adaptive refresh validation — 2026-12-10

## Cơ chế trước và sau

Trước thay đổi: dashboard có một deadline chung, default 5 phút, `r` refresh toàn bộ, cache TTL 45 giây, manual cooldown chung 5 giây, concurrency 2. Tick 1 giây chỉ cập nhật countdown. Service sở hữu backoff 5 giây đến 5 phút và profile lock; forced requests chồng lấn dùng snapshot vừa hoàn tất. Provider là `agy usage --json`.

Sau thay đổi: một scheduler thuộc Bubble Tea event loop, không có goroutine/ticker cho từng profile. Tick chung 1 giây và completion messages cấp tối đa 2 worker (hoặc concurrency người dùng chọn). `View`, resize và spinner không cấp công việc. Những profile ẩn bởi tìm kiếm vẫn nằm trong scheduler.

| Chính sách | Interval |
|---|---:|
| Adaptive selected | 30s |
| Adaptive background | 120s |
| Adaptive reset còn ≤2 phút | 30s và một lần xác minh lúc reset |
| Adaptive nhận terminal blur | 300s |
| Fixed | 15s/30s/60s/120s/300s/600s/900s |
| Manual Only | Không periodic; initial refresh bật/tắt riêng |

Jitter dương `[0,5%)` cho lịch thường; backoff của service thêm tối đa 10% nhưng tổng không vượt 5 phút. Scheduler không thêm lớp retry. Auth failure dừng lịch account đó. RetryAfter lấy từ service; agy hiện không expose HTTP Retry-After, không bịa ra header. Manual không bỏ qua auth, backoff, in-flight hoặc cooldown 10 giây/account.

Thứ tự hàng đợi: manual selected, reset verification, scheduled selected, manual background, scheduled background. Account đã chờ 5 phút được nâng ưu tiên để tránh starvation. Không replay những chu kỳ bị bỏ lỡ sau sleep/resume. Timestamp reset đã được xác minh không gây loop dù provider còn trả timestamp cũ; quota chỉ thay đổi theo response provider.

## Entry points

- Dashboard setup / watch startup: đọc cache và stable ID trước, initial request thông thường có thể dùng cache mới.
- Tick: cấp request đến hạn theo từng ID.
- `r` / `R` (Shift+R): enqueue selected / toàn bộ danh sách đã nạp.
- Focus và thay đổi selection: điều chỉnh deadline/priority, không ép gọi mỗi lần chuyển.
- Completion: cấp slot cho công việc tiếp theo.
- Settings: thay policy hiện tại; không tạo scheduler thứ hai.
- Rename/remove: sửa danh sách, hủy công việc của profile bị tác động; rename giữ stable ID và lịch.
- Sign-in: vẫn dùng lifecycle hiện có; generation vô hiệu hóa kết quả cũ, quota thành công đặt lại lịch account đó.
- CLI quota/refresh, `doctor --live`, login và probe giữ entry points hiện có. Migration cũng gọi `Service.fetch` để xác minh quota trên staging trước publish; đường này giữ nguyên và không chạy scheduler dashboard. Probe chỉ kiểm tra schema qua runtime hiện hữu.

## State và cache

Stable ID ngẫu nhiên được thêm vào gq-state.json khi state cũ chưa có ID, bằng atomic write và ACL hiện hữu dưới profile lock. ID được giữ qua fetch/sign-in/rename. Queued request kiểm tra ID bên trong lock trước khi gọi provider. Generation và cancellation chặn completion cũ sau mutation/re-auth. Refresh dùng read lock của job barrier để hai worker chạy đồng thời; mutation/sign-in dùng write lock; thoát hủy context rồi đợi barrier.

`Snapshot.FetchedAt`, `Failures`, `RetryAfter`, `NeedsLogin` tiếp tục là các trường service hiện hữu. Scheduler giữ LastAttemptAt, deadline, interval, queue priority, in-flight, cooldown, reset verification và generation. UI đọc last successful update từ snapshot; đọc cache không sửa timestamp hoặc gắn Live. TTL mặc định 15s khác với interval, cooldown 10s và ngưỡng UI Stale 5 phút. Transient errors giữ snapshot cùng session/binding; auth/isolation vẫn fail closed.

## Số lần gọi đo bằng mock

Windows amd64, Go 1.27.5; fake clock một giờ, 6 profile, selected cố định, không reset/error/manual/focus changes; initial 6 calls loại khỏi số đo. Mock provider thực sự đếm mỗi invocation trong harness. Worker completion tức thời; jitter dương và tick 1s được bật.

| Mode | Baseline lý thuyết | Mock calls/hour |
|---|---:|---:|
| Fixed 15s | 1440 | 1350 |
| Fixed 30s | 720 | 684 |
| Fixed 60s | 360 | 346 |
| Adaptive | 270 | 259 |
| Fixed 300s | 72 | 66 |

Sai lệch do jitter và làm tròn deadline lên tick kế tiếp; cửa sổ một giờ hữu hạn cũng bỏ các request nằm ngay sau biên cuối. Đây không phải số HTTP requests đến Google, không phải stress test tài khoản thật, cũng không phải số đo latency của agy.

Tái tạo: `go test -run 'TestSchedulerFrequencyAndScales/6/' -v ./internal/dashboard`. Cùng harness chạy 1/6/20/50/100/500 profile cho mọi mode trong bảng. Integration test Windows dùng profile store thật và mock client bị block để xác nhận hai worker đồng thời, chống duplicate và hủy context khi shutdown.

## Hiệu năng

Intel Core i5-11400H, Windows amd64, `-benchtime=200ms`, mock, 120×40. Scheduler idle due-check: 1 profile 226ns, 6 profile 924ns, 20 profile 3.01µs, 50 profile 7.20µs, 100 profile 14.66µs, 500 profile 70.41µs. 500 profile dùng 12,000 B/500 allocs mỗi tick; đây chỉ là due-check, chưa bao gồm đồng bộ danh sách/UI.

Render có scheduler: 1/6/20/50/100/500 profile lần lượt 0.586/0.640/0.750/0.839/0.979/1.247 ms/frame. 500 profile 165,227 B/frame. Lượt benchmark audit trước có workload/iteration khác nên không suy ra phần trăm cải thiện. Countdown không gọi provider; không có per-profile timer.

## Giới hạn

- Fake sleep/resume và clock jumps được kiểm thử; chưa thao tác OS sleep/clock thật trong lượt này.
- Focus events dựa vào terminal gửi giao thức focus reporting; chưa xác nhận mọi terminal/multiplexer. Không có events thì giữ Adaptive bình thường.
- Chưa chạy live Google/OAuth trong lượt này; regression OAuth dùng mock. Không chạy stress với Google.
- Chưa có soak mới nhiều giờ hoặc kiểm chứng handle dài hạn. Kết quả full suite/race và lần handle test thất bại được ghi riêng trong TEST_REPORT.md; không được suy ra zero-leak từ unit tests.

## Tệp thay đổi

- Entry point / cache default: `cmd/gq/main.go`.
- Scheduler và UI: `internal/dashboard/scheduler.go`, `manage.go`, `manage_controls.go`, `manage_view.go`, `layout.go`, `quota_view.go`, `signin.go`.
- Service, cache metadata và settings/ID migration: `internal/profiles/service.go`, `store.go`, `cached.go`.
- Tests: `internal/dashboard/scheduler_test.go`, `scheduler_windows_test.go`, `dashboard_test.go`, `testdata/dashboard-80.golden`; `internal/profiles/refresh_windows_test.go`.
- Tài liệu: `README.md`, `docs/research.md`, `docs/audit/REFRESH_SCHEDULER.md`, `PERFORMANCE_REPORT.md`, `SECURITY_AUDIT.md`, `TEST_REPORT.md`.
- Artifact được build lại (dist bị gitignore): `dist/gq.exe`, `dist/gq.exe.sha256`.
