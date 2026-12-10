# Quota History & Analytics — báo cáo triển khai 0.4.0

Ngày 2026-12-10, tiếp tục từ `docs/analytics/IMPLEMENTATION_HANDOFF.md` theo yêu cầu người dùng. Workspace Windows `D:\Project\gravity-quota`, HEAD `a31aae0d45e8c0b7fd2c327f0047c884b5fa20fe`, working tree chưa commit. Version **0.4.0** đã được phê duyệt từ trước và hiện nằm trong single source `internal/buildinfo`.

Đã triển khai SQLite history, bounded asynchronous collector, analytics/reset evidence/forecast, F4 TUI bốn modes, local CLI, private atomic CSV/JSON exports, retention và profile lifecycle. Không thêm provider client, lịch thu thập riêng, telemetry/cloud, account rotation hoặc quota bypass. Không chạy OAuth/quota trên tài khoản thật trong lượt này.

Những sửa đổi tiếp theo bàn giao tập trung vào privacy/correctness: database writer reserve trước profile lease; shared disable và remote clear recovery; bounded close; generation giữ qua verified token metadata refresh; metadata lọc trước render; retention dọn orphan series và explicit clock reset; forecast disabled/past reset/clock rollback; JSON schema; export field đầy đủ và truncation; checkpoint busy; clear selected và error display an toàn.

| Kiểm tra | Trạng thái |
|---|---|
| `go test -count=1 ./...` | MOCK PASS trên Windows, source cuối |
| `go test -shuffle=on -count=1 ./...` | Có lượt FAIL ở kiểm tra Windows handles; rerun toàn bộ với cùng seed và `-p 1` MOCK PASS; giữ finding stability INCONCLUSIVE |
| `go test -race -p 1 -count=1 ./...` | MOCK PASS toàn bộ trên source đã cố định; dashboard 151,357 s, history 12,679 s, profiles 10,147 s |
| `go vet ./...`, Staticcheck | PASS, không diagnostics ở lượt hoàn tất gần nhất |
| `go mod verify`, `go mod tidy -diff` | PASS; notices đã regenerate từ graph mới |
| govulncheck | PASS: `No vulnerabilities found` tại thời điểm chạy, không bảo đảm tương lai |
| Synthetic capacity 10k/100k/1M/5M | MOCK PASS cả trước và sau startup fix |
| CSV formula fuzz 5s | MOCK PASS, 172.518 executions |
| TUI responsive/ASCII/cancel/no-provider navigation | MOCK PASS, snapshots đã review và cập nhật có chủ đích |
| Mock soak 15m có History/query/chart render | MOCK PASS: 900,04 s test, 2 refreshes, 90 frames, 4 mock provider calls, max dashboard View 3,4382 ms |
| Soak Analytics 1h/6h/24h | PENDING; script có sẵn, không suy ra từ 15m |
| Windows build / PE metadata / CLI / checksum / ZIP | PASS: build Windows amd64 native, version 0.4.0 preview, CGO_ENABLED=0, ZIP executable hash khớp binary |
| Live Google quota, natural expiry, user/VM khác | PENDING, không thực hiện trong lượt này |

Lượt race đầu FAIL vì fixture ACP có timeout 2 giây dưới tải. Budget non-hung scenarios đổi thành 5 giây; hung scenario vẫn 2 giây. Lượt kế tiếp FAIL import config vì source test được chỉnh trong lúc Go đang build. Hai lượt này không được tính PASS; kết quả cuối phải dựa trên lần chạy lại với mã nguồn đã cố định.

Lượt shuffle seed `1796873897751675000` FAIL `TestRepeatedHungRequestsReleaseGoroutines`: sau warm-up, handles 159→165→171→172 trong ba cancellation batches; goroutines giữ 3, post-GC heap tăng nhỏ. Rerun test riêng PASS sau bảy warm-up batches, handles 165→165, goroutines 3→3. Không nới assertion hoặc sửa runtime để che kết quả; handle stability vẫn **INCONCLUSIVE** cho production readiness. Trong soak, process handle snapshots tăng khoảng 160→176; không có chuỗi telemetry/type attribution đủ để kết luận leak hoặc plateau. Soak functional PASS không phải resource-leak clearance.

Rerun `go test -shuffle=1796873897751675000 -count=1 -p 1 ./...` **MOCK PASS toàn bộ** (agy 25,118 s, dashboard 14,508 s, history 3,077 s). `-p 1` tuần tự hóa packages, không thay shuffle seed hoặc assertion. Full normal suite và full race trên source cuối cũng PASS. Vet/Staticcheck/module verify/tidy/govulncheck cuối PASS. Các lượt FAIL vẫn được giữ trong đánh giá phía trên; không khẳng định đã tìm được nguyên nhân gốc của handle growth.

Artifact cuối: `dist/gq.exe`, **14.077.440 bytes**, SHA-256 `8426dbc4c9090a0cac642f036204d6b9dadfe0b5ca691aba12b126fe2cf30be9`, build date `2026-12-10T03:41:17Z`, channel `preview`, commit metadata `a31aae0d45e8c0b7fd2c327f0047c884b5fa20fe-dirty`. `dist/GravityQuota-windows-amd64.zip` chứa executable có cùng hash, checksum file, buildinfo, copyright, license/proposal và notices. Baseline giữ tại `dist/gq-before-analytics.exe`, hash `E57565A95D080A1AFEBAEC319D22815E2005D6221CA0F24256C47DB66FB4DAD3`. Binary tăng 4.314.624 bytes, dưới ngân sách 25 MB.

Artifact cuối chạy local `history --json`, `analytics --profile-id synthetic --json` và `history settings --json` thành công trong private root thử riêng dưới Temp, với `--agy` cố ý trỏ tới file không tồn tại. Empty arrays/schema đúng và root mới có History enabled/30 days. Không đọc data directory thật hoặc gọi provider.

30 lần chạy local `gq.exe version`: median 17,72 ms, p95 20,79 ms, min 15,16 ms, max 21,29 ms. Đây là CLI startup với cache OS hiện tại, không phải TUI/database startup hay so sánh có kiểm soát với baseline. Các preview text 4 modes × 4 sizes nằm trong `dist/validation/analytics/`; logs capacity/race trong `dist/validation/`. `git diff --check` báo một trailing space từ upstream license text trong notices; giữ nguyên văn bản upstream thay vì chỉnh nội dung notice.

Số đo chính: database 5M synthetic samples 445.890.560 bytes. Open trước fix 3,212 s vượt collector context; sau fix 3,81 ms dưới context 3 giây. Stats toàn dataset có thể 6,05 s, vượt context 5 giây của UI stats; CLI có thể tăng timeout. View dùng cached report, khoảng 0,31–0,42 ms/frame trong fixture. Xem [performance report](ANALYTICS_PERFORMANCE_REPORT.md) để phân biệt SQL bulk load, InsertBatch(32), một-series query và collector production.

Tài liệu sử dụng/thiết kế:

- [Architecture](../analytics/ARCHITECTURE.md)
- [Database schema](../analytics/DATABASE_SCHEMA.md)
- [Analytics metrics](../analytics/ANALYTICS_METRICS.md)
- [Data retention](../analytics/DATA_RETENTION.md)
- [Privacy](../analytics/PRIVACY.md)
- [Audit chi tiết](ANALYTICS_AUDIT.md)
- [Performance và lệnh chạy lại](ANALYTICS_PERFORMANCE_REPORT.md)

Release status là **preview**, không phải Production Stable. LICENSE không đổi; license dự án vẫn pending owner approval; official icon chưa có asset được phê duyệt; executable chưa ký Authenticode. Known upstream notice gap `go-localereader v0.0.1` vẫn tồn tại. Không commit/push hoặc phát hành lên dịch vụ bên ngoài.

Các phần còn cần kiểm chứng trước khi kết luận production readiness: live collection với runtime hiện dùng; token renewal tự nhiên; access từ Windows user khác; long soak 1h/6h/24h và attribution handle growth; peak resource/WAL và export toàn bộ 5M rows; Stats latency/SLO cho database lớn. Không thay dữ liệu, credentials hoặc đồng hồ hệ điều hành thật để ép các tình huống này.
