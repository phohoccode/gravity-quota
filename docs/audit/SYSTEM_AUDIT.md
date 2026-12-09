# GravityQuota — System Audit

**Ngày:** 2026-12-09  
**Repository:** `D:\Project\gravity-quota`, nhánh `main`, HEAD gốc `d032546`  
**Phạm vi chạy:** Windows 11 Home Single Language build 26300 amd64, Go 1.27.5, GravityQuota 0.2.0, Bubble Tea 1.3.10, Antigravity CLI 1.5.27; govulncheck 1.10.0, Staticcheck 2026.2.2, Gitleaks 8.30.1.  
**Kết luận:** **READY WITH LIMITATIONS** — quota live và OAuth/TUI đã có bằng chứng chạy thật; mock soak 15 phút đạt, nhưng soak 1–24 giờ, token renewal sau hết hạn và kiểm thử trên các cấu hình Windows khác vẫn chưa được xác minh.

## Kết quả theo hệ thống

| Khu vực | Trạng thái | Bằng chứng / giới hạn |
|---|---|---|
| Cấu trúc Go và vòng đời ứng dụng | PASS | `cmd/gq` điều phối CLI/TUI; `internal/agy` giao tiếp với CLI chính thức; `internal/profiles` sở hữu profile/cache/khóa; `internal/dashboard` sở hữu Bubble Tea. `go test`, `go vet`, Staticcheck đạt; Go không cho phép package import cycle khi biên dịch. |
| Lấy quota | LIVE PASS | Dùng `agy usage --json` chính thức qua home/env riêng. `probe` live 1.5.27 ghi nhận 2 nhóm, 4 bucket; test live qua `Service.Query` xác minh account binding, parse snapshot và render đúng phần trăm. |
| Phân loại cache | MOCK PASS + LIVE PASS | Unit test phân biệt Live, Cached, Stale, Unavailable; live refresh vừa chạy trả Live và ghi cache qua đường ứng dụng. |
| OAuth và TUI | LIVE PASS (người dùng xác nhận trong phiên trước) | Đăng nhập mới và đăng nhập lại cùng tài khoản đều trở về dashboard, chọn profile và hiển thị Live. Thay đổi lần này chỉ thay lệnh quota; đã chạy lại live refresh sau thay đổi. Token renewal sau khi hết hạn chưa được xác minh. |
| Cô lập nhiều profile | LIVE PASS có giới hạn | `TestLiveMultiAccountIsolation` vừa refresh đồng thời hai profile có binding khác nhau bằng agy thật; cả hai trả Live, binding và snapshot giữ đúng profile. Không đưa tên/email vào log. Đây là một lượt trên hai profile sẵn có. |
| ACL và lưu trữ | PASS qua kiểm tra cục bộ | Store yêu cầu ổ NTFS cục bộ, thư mục không junction/symlink, DACL bảo vệ chỉ user hiện tại và SYSTEM; `doctor` mở và kiểm tra profile hiện có. Chưa kiểm tra bằng một Windows user thứ hai. |
| Subprocess và Windows handles | MOCK PASS trong phạm vi ngắn | Timeout/cancel, output cap, Job Object; `TestAbnormalGravityQuotaExitCleansUpAgy` xác nhận child agy kết thúc khi parent GravityQuota bị kill. Handle audit phân loại được worker handles tăng lúc Windows runtime khởi tạo rồi plateau; ba lô kiểm chứng sau warm-up không tăng. Soak dài hạn vẫn chạy. |
| UI quota | PASS | Screenshot Windows Terminal trước đó tại 80×24, 100×30, 120×40, 160×50; unit tests kiểm tra cột, Unicode, reset thiếu, resize, ASCII/monochrome. Chưa có kiểm tra thủ công mọi tổ hợp terminal color mode. |
| Hiệu suất và soak | PASS một phần / PENDING | CLI version startup median 29.47 ms, p95 50.80 ms (30 lần); TUI rỗng working set 19.6–20.9 MB, peak 20.0 MiB, CPU 0.625–0.859 s mỗi cửa sổ 60 s. Mock soak 15 phút PASS; tại phút 38: 7 refreshes, 228 frames, 2 goroutines, cache 364 bytes, handles ổn định ở 154 từ phút 16. Mốc 1h/6h/24h và outage mock 1h còn chạy. |
| Windows binary | PASS | `dist/gq.exe`, `gq 0.2.0`, Windows x64, build lặp lại cùng SHA-256. Hash cuối cùng: `304D5E2C88F88193743A75B475CF1BDC8464033984A8483F2B3AB9A53DB61069`. |

## Kiến trúc và luồng dữ liệu

```text
cmd/gq
  ├─ internal/agy: tìm/kiểm tra agy, ACP OAuth, usage JSON, subprocess
  ├─ internal/profiles: profile riêng, ACL, khóa, binding, session stamp, cache, retry
  └─ internal/dashboard: Bubble Tea, Huh, Bubbles, Lip Gloss, hiển thị

agy usage --json → parseQuota → account identity check → State/cache → Result → quotaGrid/TUI
```

Luồng truy vấn hiện tại gọi `agy usage --json`, lệnh được Google tài liệu hóa từ agy 1.5.22 trở lên. GravityQuota không tự gọi API quota nội bộ. Parser giữ nguyên nhóm/bucket provider trả về, không hardcode tên model; schema không nhận dạng, timestamp sai định dạng, fraction ngoài `[0,1]`, count âm hoặc output vượt giới hạn sẽ báo lỗi thay vì tự dựng quota.

Mỗi profile chạy agy trong thư mục và biến môi trường riêng. Session được xác minh trước khi publish; cache chỉ được tin cậy khi session stamp khớp. Lỗi mạng/rate limit giữ snapshot hợp lệ ở trạng thái Stale và áp dụng backoff có trần; lỗi xác thực hoặc identity mismatch không dùng cache như quota hiện hành. Lock profile liên tiến trình ngăn refresh/ghi cùng profile đồng thời.

OAuth dùng ACP stdio với phương thức `oauth-personal` của agy; Bubble Tea giữ một event loop. State hiển thị gồm Authenticating, Verifying, Refreshing, Success, Cancelled, Timeout và Failed. Sign-in mới chạy trong profile staging; profile đang có session chỉ được thay khi phiên mới đã được xác minh. Sau đó ứng dụng lấy quota và đưa dashboard trở lại; lỗi quota được báo riêng với thành công đăng nhập.

### Root cause của lỗi dashboard không trở lại

Luồng cũ suspend Bubble Tea rồi chạy `agy` tương tác như coding agent. Sau OAuth, agy vẫn giữ phiên CLI/onboarding mở; GravityQuota đợi `cmd.Run()` kết thúc mới kiểm tra session và phát kết quả cho model. Vì process chưa exit nên Bubble Tea không nhận completion event để khôi phục dashboard. Đây là lỗi vòng đời subprocess, không phải OAuth callback chậm. Bubble Tea v1.3.10 phục hồi terminal khi external command kết thúc; thêm delay không tạo được tín hiệu xác thực.

Luồng mới gửi `initialize` rồi `authenticate(oauth-personal)` qua ACP chính thức. Sau acknowledgment, GravityQuota đóng stdin, đợi ACP thoát có giới hạn, xác minh identity/session và quota rồi gửi một event về model đang chạy. Không tạo event loop Bubble Tea thứ hai và không chạy coding-agent TUI nên không vào onboarding theme. Timeout/Ctrl+C/cancel/error đều đi qua trạng thái kết thúc và đưa model về màn hình accounts. Windows giữ nguyên terminal/tab hiện tại; trả focus là best-effort theo API console/Windows Terminal và chính sách foreground của Windows, không cưỡng ép cướp focus.

## Thay đổi triển khai trong audit

- Chuyển quota fetch của ứng dụng từ `agy -p "/usage" --output-format json` sang lệnh chính thức `agy usage --json`; giữ pipe chẩn đoán riêng và ngữ cảnh profile. Probe trước và live parser-to-dashboard sau thay đổi đều đạt.
- Trên Windows, bỏ tìm `agy` mặc định qua PATH để tránh executable không tin cậy nhận quyền đọc session profile; cài đặt chính thức tại `%LOCALAPPDATA%\agy\bin\agy.exe` được ưu tiên. Bản cài tùy chỉnh vẫn cần đường dẫn tuyệt đối `--agy`.
- Giới hạn host và redirect của artifact installer về HTTPS `storage.googleapis.com`, xác minh phiên bản và SHA-512.
- Loại `XDG_STATE_HOME` và `XDG_RUNTIME_DIR` khỏi môi trường kế thừa của profile để giảm khả năng chia sẻ trạng thái host.
- Default refresh chuyển từ 1 phút sang 5 phút cho profile mới; giá trị người dùng đã lưu được giữ nguyên. Countdown cập nhật cục bộ; retry có giới hạn.
- Hai forced refresh cùng profile nếu chồng lấn được gộp sau profile lock: request đang đợi dùng snapshot mới do request trước vừa lấy thay vì gọi agy lần nữa. Có regression test xác nhận chỉ một provider call.
- Nâng `golang.org/x/sys` lên v0.44.0 và `golang.org/x/text` lên v0.41.0; Go tối thiểu là 1.25.
- Bổ sung kiểm tra profile/path, installer URL, CLI lifecycle, live quota rendering, fuzz parser/label/path và benchmark nhiều quy mô.

## Kết luận ổn định

Các luồng thường dùng có regression test và quota đã chạy với provider thật trên hai profile có binding khác nhau. Không có bằng chứng credential leakage trong quét hoặc race trong các lệnh đã chạy. Handle tăng ban đầu được phân loại là Windows Go runtime worker initialization và dừng sau warm-up; chưa có kết quả soak dài hạn. Không thể kết luận về token renewal sau expiry tự nhiên, Windows sleep/resume hoặc ACL từ Windows user khác. Chi tiết còn thiếu nằm trong [KNOWN_ISSUES.md](KNOWN_ISSUES.md) và [RELEASE_READINESS.md](KNOWN_ISSUES.md).

## Nguồn provider

- [Antigravity CLI — quota và `agy usage --json`](https://antigravity.google/docs/cli/commands/usage/)
- [Antigravity ACP — xác thực](https://antigravity.google/docs/ide/extensions/acp/)
- [Antigravity CLI — cài đặt](https://antigravity.google/docs/cli-getting-started)
