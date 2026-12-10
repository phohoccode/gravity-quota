# Analytics audit — Windows, 2026-12-10

Scope: code trong working tree 0.4.0 preview trên HEAD `a31aae0`; chưa commit/push. Go 1.27.5 windows/amd64, modernc SQLite v1.64.0, production build CGO_ENABLED=0. Các kết quả sau dùng mocks/temporary directories trừ mục được ghi rõ. Không chạy OAuth hoặc quota trên tài khoản Google thật trong lượt triển khai này.

| Area | Kết quả / bằng chứng |
|---|---|
| Eligibility / provider calls | MOCK PASS: profile integration kiểm tra Live-only, cache/stale/failure không ghi và không thêm Usage calls |
| Identity / generations | MOCK PASS: binding/session check dưới profile lease; verified token metadata giữ generation, explicit sign-in đổi generation |
| SQLite busy coordination | MOCK PASS: database writer được reserve trước profile lease; busy test không vào lease |
| Clear / disable | MOCK PASS: remote epoch recovery, queue fences, persisted cutoffs, shared setting kiểm tra trước commit |
| Lifecycle | MOCK PASS: rename giữ stable ID; archive giữ observations; deleted profile tombstone chặn writes; partial removal có thông báo riêng |
| Retention | MOCK PASS: old observations và orphan series bị dọn; clock bất định pause, explicit cleanup cập nhật marker |
| Storage failures | MOCK PASS: SQLITE_FULL bằng max_page_count, guard permission-denied simulation, corruption/newer schema preservation, migration rollback |
| Crash | MOCK PASS: helper process thoát khi transaction chưa commit; reopen giữ committed data và integrity check đạt |
| Shutdown | MOCK PASS: queue pressure/drain, deadline và repository-only close; close không hứa flush thành công sau timeout |
| Metadata / terminal | MOCK PASS: Series/Catalog/Stats/Walk lọc labels, validate IDs; TUI không đưa raw database errors ra màn hình |
| Export | MOCK PASS: traversal/reserved path/overwrite, private ACL, atomic failure/cancel, NULL, formula protection, explicit event truncation |
| CLI | MOCK PASS: parser/flags/JSON/exit validation; local History/Analytics hoạt động khi `--agy` trỏ tới file không tồn tại |
| TUI | MOCK PASS: 4 modes, 80×24/100×30/120×40/160×50/32×12, ASCII, cancellation/stale results, navigation không dispatch provider |
| Formula fuzz | MOCK PASS: 5 giây, 172.518 executions, không failure; không phải fuzz mọi SQLite/API đầu vào |
| Capacity | Xem [performance report](ANALYTICS_PERFORMANCE_REPORT.md); source synthetic, 10k/100k/1M/5M samples |
| Live Google quota / natural expiry | PENDING: không thực hiện trong scope này |
| Other Windows user / VM | PENDING: chưa chạy access-denied test từ user khác, không đổi OS clock/network/credentials thật |

Fixes quan trọng so với bàn giao: remote clear không làm collector lỗi vĩnh viễn; database busy wait không giữ profile lock; close read-only có deadline; metadata được lọc; orphan series được dọn; forecast xử lý disabled/past reset/clock rollback; JSON snake_case; CSV events không âm thầm truncate; empty selected clear không biến thành clear-all; full integrity scan chuyển sang explicit maintenance sau số đo 5M vượt context startup; checkpoint busy không báo thành công giả.

Full regression, shuffle, race, vet, Staticcheck, module verify/tidy và govulncheck được ghi ở [báo cáo tổng](QUOTA_HISTORY_ANALYTICS_REPORT.md). Lượt race đầu có timeout fixture ACP 2 giây dưới tải; tăng budget của các scenario không treo lên 5 giây, giữ scenario hung 2 giây. Không có race detector finding trong lượt đó; không coi lượt FAIL là PASS. Lượt chạy lại phải được báo riêng.

Giới hạn: profile lease vẫn bao gồm transaction/flush đĩa; queue có thể mất khi đầy hoặc crash; startup không quét mọi page; Stats có thể tốn nhiều giây ở dataset lớn; batch32 throughput không mô tả collector production; export toàn bộ 5M rows và Cartesian matrix mọi size×profile chưa được benchmark. Reparse/ACL guards không bảo vệ khỏi administrator/malware cùng user. Chưa có security clearance tổng quát hoặc chứng nhận Production Stable.

License dự án, official icon và Authenticode vẫn giữ trạng thái cũ. Notices tái tạo từ graph thực có SQLite/transitives; known gap `go-localereader v0.0.1` thiếu full upstream license text vẫn tồn tại. Không thay LICENSE hoặc tự kết luận đủ điều kiện phân phối.
