# GravityQuota — Known Issues and Validation Gaps

**Ngày:** 2026-12-09 · **Môi trường:** Windows 11 Home Single Language build 26300 amd64, Go 1.27.5, agy 1.5.27, GravityQuota 0.2.0; Gitleaks 8.30.1, govulncheck 1.10.0. Trạng thái dưới đây phản ánh bằng chứng hiện có. **PENDING** nghĩa là chưa kiểm tra, không phải đã đạt.

| ID | Mức | Trạng thái | Ảnh hưởng / bước tiếp theo |
|---|---|---|---|
| GQ-AUD-001 | MEDIUM | OPEN | Identity binding hiện đọc định dạng chẩn đoán nội bộ của agy vì ACP chưa trả email/identity công khai. Thay đổi log có thể làm sign-in/query fail closed. Kiểm tra với mỗi bản agy mới; dùng API identity công khai nếu provider cung cấp. Chi tiết GQ-SEC-005. |
| GQ-AUD-002 | MEDIUM | PENDING | Chưa kiểm tra automatic token renewal sau khi access/refresh token thật hết hạn; không sửa token để ép tình huống. Cần môi trường account được phép và test tự nhiên/được provider hỗ trợ. |
| GQ-AUD-003 | MEDIUM | PENDING — RUNNING | Mock soak 24h đang chạy bằng profile tạm; runner ghi heap/goroutine/cache/CPU/RAM/handles mỗi phút, refresh mock 5 phút/lần, render 10 giây/lần, và mô phỏng outage từ giờ 1 đến giờ 2. Lượt đầu bị timeout harness sau 10 phút; lượt thứ hai chạy với `go test -timeout=25h`. Mốc 15m MOCK PASS lúc 16:19:20Z, trạng thái Live, 3 refreshes và 90 frames. Tại phút 38: 39 mẫu, 7 refreshes, 228 frames, 2 goroutines, cache 364 bytes; handles ổn định ở 154 từ phút 16. Mốc 1h/6h/24h và outage còn pending. |
| GQ-AUD-004 | MEDIUM | RESOLVED IN TESTED ENVIRONMENT | Staged audit ngoài tiến trình thấy 153→159→171→171 handles qua ba lô 24 lần hủy. Phần tăng là `WaitCompletionPacket`, `Thread`, `Event`, `IRTimer` của Windows Go runtime; goroutines giữ 3. Sau warm-up động đến hai lô ổn định, ba lô kiểm chứng giữ 166→166 handles và heap sau GC tăng 5,072 bytes. Một lượt shuffle đồng thời với full suite không plateau trong 8 batches; cùng seed và lượt shuffle chạy riêng đều đạt. Soak/cross-machine vẫn thuộc GQ-AUD-003. |
| GQ-AUD-005 | LOW | PENDING | ACL đọc được xác minh bằng user hiện tại và SYSTEM trong code/doctor, chưa thử truy cập từ Windows account thứ hai hoặc domain policy khác. |
| GQ-AUD-006 | LOW | PARTIAL | Đã đo CLI `version` startup (30 lần, median 29.47 ms, p95 50.80 ms) và TUI rỗng (working set 19.6–20.9 MB; CPU 0.625–0.859 s/60 s; peak 20.0 MiB). Mô phỏng timezone/system-clock bằng test đạt. TUI cold start chính xác, Sleep/Resume, clock/timezone hệ thống thật, network reconnect thật và soak cache growth còn PENDING. |
| GQ-AUD-007 | LOW | PENDING | Screenshot Windows Terminal trước đó dùng cấu hình mặc định; True Color/256 color/monochrome/NO_COLOR và accessibility được unit tested một phần, chưa chụp toàn bộ tổ hợp thực tế. |
| GQ-AUD-008 | LOW | LIMITATION | Gitleaks kiểm tra 6 commit local và worktree, không tải remote history; secret trong remote history cũ hơn chưa được xác minh. Không tự push hoặc rewrite history. |
| GQ-AUD-009 | INFO | LIMITATION | GravityQuota bảo vệ data-at-rest bằng ACL, không tự mã hóa profile/cache. Token persistence thuộc agy; trạng thái mã hóa nội bộ của agy chưa được xác minh. |
| GQ-AUD-010 | INFO | LIMITATION | Live quota proof là một profile/thời điểm, không xác nhận mọi account/model/provider rollout hoặc semantics reset qua nhiều chu kỳ. |
| GQ-AUD-011 | LOW | LIMITATION | `agy usage` không chuyển `Retry-After` header ra cho GravityQuota; ứng dụng dùng exponential backoff có trần 5 phút. Chưa xác minh agy tự tuân thủ header trong mọi phiên bản. |

## Không còn finding đã biết

- PATH shadowing mặc định trên Windows đã đóng bằng canonical user-local agy lookup; custom `--agy` vẫn là trust decision explicit.
- Installer redirect/host allowlist đã giới hạn về HTTPS Google Storage, có kiểm tra hash/version.
- Dependency advisories được nêu trong lần scan trước đã được sửa; scan cuối không báo lỗ hổng.
- Không tìm thấy secret bằng Gitleaks trên phạm vi local scan.
