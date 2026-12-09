# GravityQuota — Performance Report

## Refresh scheduler update — 2026-12-10

Dashboard mới dùng Adaptive selected 30s/background 120s (jitter cộng tối đa 5%), cache TTL 15s và manual cooldown riêng từng profile 10s. Cấu hình interval cũ được giữ thành Fixed Interval. [Báo cáo scheduler](REFRESH_SCHEDULER.md) ghi workload, entry points, state và cách tái tạo phép đo.

Fake clock 1 giờ/6 profile: Fixed 15s/30s/60s/300s đo được 1350/684/346/66 mock provider calls; Adaptive 259 so với baseline lý thuyết 270. Initial calls không tính; jitter dương và tick 1s giải thích chênh lệch. Không đồng nhất số này với HTTP requests. Harness kiểm tra đủ 1/6/20/50/100/500 profile.

Scheduler due-check 500 profile: 70.41µs/tick, 12KB/tick. Render với scheduler 500 profile tại 120×40: 1.247ms/frame, 165,227 B/frame (`-benchtime=200ms`, Go 1.27.5, i5-11400H, Windows amd64). Đây là số đo mock ngắn; chưa có soak mới nhiều giờ hoặc OS Sleep/Resume thật. Các phần bên dưới giữ bằng chứng audit trước thay đổi này.

**Ngày:** 2026-12-09 · **Môi trường:** Windows 11 Home Single Language build 26300, amd64; Go 1.27.5; Intel Core i5-11400H @ 2.70 GHz. Benchmarks sử dụng mock quota/cache cục bộ, không tạo hàng trăm account và không gửi stress traffic đến Google.

## Kết quả đo

### TUI render, terminal giả lập 120×40

`BenchmarkManagerViewProfileScales`; mỗi profile có cùng snapshot tổng hợp, mixed Live/Cached/Stale/Unavailable.

| Profiles | ns/op | B/op | allocs/op |
|---:|---:|---:|---:|
| 1 | 597,275 | 123,651 | 3,085 |
| 5 | 573,861 | 128,058 | 3,284 |
| 10 | 603,480 | 133,631 | 3,531 |
| 20 | 655,185 | 145,077 | 4,023 |
| 50 | 716,991 | 159,102 | 4,611 |
| 100 | 705,172 | 159,574 | 4,611 |
| 500 | 759,233 | 162,811 | 4,614 |

Tham chiếu cũ trong `docs/research.md`: khoảng 0.72 ms/frame ở 32 profiles, 120×40. Lượt audit này đo 32 profile 0.772 ms/frame và 500 profile 0.759 ms/frame. Cùng nhóm `View`, nhưng workload tổng hợp không thay thế kiểm tra tương tác TUI thực tế. Benchmark chạy với `-benchtime=200ms`; sub-benchmark 50–500 profile có một iteration do lượt render/query vượt thời gian đo tối thiểu.

### Đọc cache với profile store và mock client

`BenchmarkCachedQueryProfileScales`; gồm NTFS/profile locks, state/session check và cache JSON; không gọi provider.

| Profiles | ns/op | B/op | allocs/op |
|---:|---:|---:|---:|
| 1 | 940,783 | 11,947 | 87 |
| 5 | 3,071,603 | 58,860 | 417 |
| 10 | 6,177,089 | 118,402 | 831 |
| 20 | 15,237,036 | 237,837 | 1,662 |
| 50 | 205,474,200 | 601,536 | 4,188 |
| 100 | 382,647,100 | 1,200,896 | 8,365 |
| 500 | 2,033,605,300 | 5,993,616 | 41,633 |

Các phép đo là thời gian trung bình mỗi lượt query toàn batch; Windows filesystem/ACL/locks khiến chi phí tăng theo số profile. Mốc 500 profile là workload lớn khác thường và mất khoảng 2.03 giây cho cached batch; TUI render vẫn dưới 1 ms. Các sub-benchmark 50–500 profile chỉ có một iteration vì operation dài hơn thời gian đo tối thiểu. Không suy ra thời gian refresh live từ benchmark cache.

### Khởi động process và TUI nhàn rỗi

| Phép đo | Kết quả | Phạm vi |
|---|---:|---|
| `dist/gq.exe version`, 30 lần direct process start/wait | median 29.47 ms; p95 50.80 ms; min 24.79 ms; max 60.70 ms | Cobra command startup/exit, stdout/stderr redirect; không gồm khởi động TUI. |
| TUI working set sau khi vào dashboard | 19.6–20.9 MB; peak 20.0 MiB | Windows PTY, store tạm rỗng, 0 account; 3 cửa sổ quan sát 60 giây, không thao tác bàn phím. |
| TUI CPU trong ba cửa sổ đầu | 0.625 s, 0.859 s, 0.734 s CPU / 60 s | Khoảng 1.23% của một logical CPU trung bình; gồm Bubble Tea và terminal PTY. Không suy rộng sang mọi máy. |
| TUI handle/thread | handles 165→172→182→182; threads 13→15 trong cửa sổ cuối | Handle count không tăng ở cửa sổ 60 giây thứ ba; thread count tăng hai ở cửa sổ đó. Xem điều tra handle trong [TEST_REPORT.md](TEST_REPORT.md). |

TUI đạt dashboard trong phiên PTY thử nghiệm sau khi kiểm tra dependency, nhưng độ trễ từ CreateProcess đến frame đầu chưa được instrument riêng; số 29.47 ms là lệnh `version`, không đại diện TUI cold start.

## Request/resource controls đã xác minh trong code/test

- Refresh mặc định 5 phút cho profile mới; lựa chọn interval đã lưu vẫn giữ nguyên. UI countdown dùng clock cục bộ.
- Cache TTL mặc định CLI 45 giây; retry exponential 5 giây đến tối đa 5 phút; lỗi authorization không retry như lỗi mạng.
- Concurrency mặc định 2, CLI giới hạn 1–32; profile lock gộp truy cập cùng profile liên tiến trình. Forced refresh trùng lặp đang chờ lock dùng snapshot vừa cập nhật nếu snapshot được lấy sau khi request bắt đầu; regression test xác nhận chỉ một provider call.
- Dashboard đặt cooldown manual refresh 5 giây. Người dùng có thể chọn interval dashboard 15/30 giây; `gq watch --interval` cho phép từ 5 giây. Các giá trị ngắn là cấu hình explicit, không phải default.
- Subprocess có context/timeout, capped stdout/stderr, `WaitDelay`, Windows Job Object; test hang/cancel và process descendant.
- `agy usage --json` live chạy trong 3,403 ms trên mẫu audit. Đây là một lần gọi, không phải phân phối latency.
- Quota CLI không cung cấp `Retry-After` header cho GravityQuota; ứng dụng dùng exponential backoff bounded. Chưa xác minh agy nội bộ có tôn trọng header ở mọi phiên bản hay không.

## Đang đo / PENDING

Mock soak 24 giờ đang chạy bằng `scripts/run-mock-soak.ps1` với profile tạm, refresh mỗi 5 phút, render mỗi 10 giây, outage mô phỏng từ giờ thứ nhất đến giờ thứ hai. Lượt đầu bị Go test timeout mặc định sau 10 phút nên bị loại; lượt mới có `-timeout=25h`. **15m MOCK PASS** lúc `2026-12-09T16:19:20Z`, status Live, 3 refreshes và 90 frames.

Tại elapsed 38 phút, test harness process (không phải `gq.exe`) có 39 mẫu: heap 0.75–3.30 MiB, heap sys tối đa 11.59 MiB, 2 goroutines, 7 refreshes, 228 frames, cache 364 bytes và max render 3.86 ms. Sau phút đầu, Windows working set dao động 32.9–55.4 MiB (peak 55.5 MiB); mức thấp phản ánh Windows trim working set, không phải RAM cố định. CPU tăng từ 0.062 lên 0.359 s; handles đạt 154 và giữ nguyên từ khoảng phút 16 đến phút 38. Đây vẫn là dữ liệu sớm của mock soak, chưa chứng minh độ ổn định dài hạn. Heap/goroutines/cache/CPU/RAM/handles tiếp tục ghi mỗi phút ra `%TEMP%`.

**PENDING:** cold/warm TUI startup chính xác, soak 1h/6h/24h và outage mock 1h–2h, handle/cache drift dài hạn, Sleep/Resume, mạng thật chậm hoặc mất mạng, cold disk, search/scroll latency dưới thao tác, và resource profile ở máy khác. Không có số liệu ước lượng thay thế.
