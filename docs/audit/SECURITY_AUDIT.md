# GravityQuota — Security Audit

## Refresh scheduler update — 2026-12-10

Phạm vi mới chỉ là lịch refresh, cache freshness và UI; không đổi runtime OAuth, provider command `agy usage --json`, executable lookup, PATH protection, profile isolation hoặc Windows ACL. Không chạy live Google trong lượt này.

- Stable profile ID ngẫu nhiên lưu trong state bằng atomic private write hiện hữu, giữ qua rename/sign-in/fetch. Worker xác minh ID dưới profile lock trước khi gọi provider. ID chỉ là metadata nội bộ, không phải danh tính Google hay token.
- Generation và context cancellation ngăn kết quả cũ được áp dụng sau re-auth/mutation. Hai worker refresh dùng read barrier; sign-in/mutation dùng write barrier; shutdown hủy context rồi chờ barrier.
- Scheduler không gọi provider cho NeedsLogin; service tiếp tục kiểm tra session/binding và persisted backoff dưới lock. Manual không vượt auth/backoff. Transient failure không xóa snapshot cùng binding/session.
- Không thêm HTTP client, token parsing, inference request, entitlement aggregation hoặc lớp retry thứ hai. Backoff vẫn do service sở hữu, có jitter dương nhưng không vượt 5 phút. Retry-After HTTP chưa được agy cung cấp nên không giả định có header.
- Windows integration dùng mock profile/session fixtures để xác nhận concurrency=2 và cancellation; regression suite bao phủ isolation, cache, PATH lookup, lifecycle OAuth mock và subprocess cleanup. Không suy ra live OAuth hoặc zero-leak từ mock tests.

Kết quả kiểm thử và lần handle test không ổn định được ghi trong [TEST_REPORT.md](TEST_REPORT.md); thiết kế/giới hạn trong [REFRESH_SCHEDULER.md](REFRESH_SCHEDULER.md). Các phần dưới là audit trước thay đổi scheduler.

**Ngày:** 2026-12-09 · **Môi trường:** Windows 11 Home Single Language build 26300 amd64, Go 1.27.5, GravityQuota 0.2.0, agy 1.5.27 · **Công cụ:** govulncheck 1.10.0, Staticcheck 2026.2.2, Gitleaks 8.30.1 · **Trạng thái tổng:** không phát hiện CRITICAL/HIGH đang mở; còn một giới hạn MEDIUM về tín hiệu xác minh identity chưa được Google cam kết ổn định.

## Findings

### GQ-SEC-001 — Windows PATH có thể thay thế Antigravity CLI

- **Severity / trạng thái:** HIGH — **RESOLVED**.
- **Affected code:** `internal/agy/client.go`, `Open`, `Ready`, `candidates`.
- **Nguyên nhân:** trước audit, tìm `agy` theo PATH có thể chọn executable khác trước bản cài của Google. Process đó được chạy với thư mục/biến môi trường chứa session profile.
- **Tác động:** executable bị đặt trước trong PATH có thể nhận dữ liệu session và giả mạo quota/identity.
- **Tái hiện:** đặt `agy.exe` giả ở thư mục PATH đứng trước bản thật; khởi chạy GravityQuota không có `--agy`.
- **Sửa:** trên Windows mặc định chỉ tìm `%LOCALAPPDATA%\agy\bin\agy.exe`; bản custom chỉ chạy khi người dùng chỉ định đường dẫn tuyệt đối `--agy`. Không dùng shell để tạo lệnh.
- **Regression / xác minh:** `TestDefaultWindowsLookupDoesNotTrustPATH`; full unit/race tests và live query với bản agy 1.5.27 đạt.

### GQ-SEC-002 — URL tải artifact và redirect chưa bị ràng buộc

- **Severity / trạng thái:** MEDIUM — **RESOLVED**.
- **Affected code:** `internal/agy/install_windows.go`, tải và kiểm tra manifest/artifact.
- **Nguyên nhân:** chỉ kiểm tra HTTPS chưa giới hạn host redirect.
- **Tác động:** manifest hoặc redirect sai cấu hình có thể đưa binary từ host khác vào đường cài.
- **Sửa:** chỉ chấp nhận HTTPS `storage.googleapis.com`, không userinfo/port khác 443; redirect phải giữ host; xác minh SHA-512 và version trước cài.
- **Bằng chứng:** manifest live ngày audit trỏ tới host cho phép, agy 1.5.27; executable cài sẵn có Authenticode hợp lệ do Google LLC ký.
- **Regression:** `TestReleaseAssetURL` bao gồm HTTP, userinfo, host giả, port lạ và HTTPS hợp lệ; đạt.

### GQ-SEC-003 — Dependency advisory trong phiên bản cũ

- **Severity / trạng thái:** MEDIUM — **RESOLVED**.
- **Affected modules:** `golang.org/x/sys` v0.36.0 và `golang.org/x/text` v0.18.0.
- **Nguyên nhân / bằng chứng:** govulncheck trước nâng cấp báo GO-2026-5024, GO-2026-6629 và GO-2026-5970; không có đường gọi bị ảnh hưởng được báo trong ứng dụng.
- **Sửa:** nâng lên `x/sys` v0.44.0 và `x/text` v0.41.0, nâng minimum Go lên 1.25.
- **Regression:** `go mod verify`, `go mod tidy -diff`, Staticcheck, `govulncheck ./...` đạt; lần scan cuối: `No vulnerabilities found`.

### GQ-SEC-004 — Môi trường XDG của host có thể lọt vào profile

- **Severity / trạng thái:** LOW — **RESOLVED**.
- **Affected code:** `internal/agy/client.go`, `profileEnv`; `scripts/test-windows-isolation.ps1`.
- **Nguyên nhân:** danh sách loại bỏ đã lọc XDG config/data/cache nhưng chưa lọc state/runtime.
- **Tác động:** nếu agy hoặc thư viện phụ dùng các biến này, profile có thể đọc trạng thái dùng chung của host.
- **Sửa / regression:** lọc `XDG_STATE_HOME`, `XDG_RUNTIME_DIR`; unit test xác minh chúng không kế thừa.

### GQ-SEC-005 — Xác minh identity dựa vào định dạng log chẩn đoán của agy

- **Severity / trạng thái:** MEDIUM — **OPEN / INCONCLUSIVE**.
- **Affected code:** `internal/agy/client.go`, `identityPattern`, `readTrace`, `traceResult.verifiedIdentity`.
- **Nguyên nhân:** ACP cung cấp OAuth chính thức, nhưng agy hiện không trả Google identity trong kết quả ACP; GravityQuota nhận identity từ thông điệp chẩn đoán nội bộ agy, chuẩn hóa rồi băm SHA-256 trước khi lưu binding. Cấu trúc thông điệp này không phải API ổn định được tài liệu hóa.
- **Tác động:** nếu agy đổi format log, sign-in/query fail closed (identity rỗng → ErrIsolation); tương thích và assurance phụ thuộc phiên bản provider. Hash email là pseudonym, không phải ẩn danh hay mã hóa.
- **Mitigation hiện tại:** log truyền qua named pipe ACL chỉ user hiện tại và SYSTEM; GravityQuota không ghi email/raw trace; khi thiếu/conflict identity không chấp nhận session/quota; bản Windows mặc định không lấy executable từ PATH.
- **Khuyến nghị:** chuyển sang identity signal công khai nếu Antigravity bổ sung; tiếp tục kiểm thử trên từng bản agy mới. Không thay bằng API riêng hay tự đọc token.
- **Regression / xác minh:** test mock trace/file-storage, tài khoản live trả về khớp profile binding; không có live test qua token expiry.

## Kiểm soát đã kiểm tra

| Hạng mục | Kết quả | Phạm vi |
|---|---|---|
| Shell/command injection | PASS theo code review | Dùng `exec.CommandContext` với executable path và arguments riêng; không ghép shell command từ profile/provider. |
| PATH/executable substitution | PASS sau fix | Default Windows path cố định; custom path cần absolute path. Không xác minh Authenticode của mọi binary custom do người dùng chỉ định. |
| Credential boundary | PASS có giới hạn | GravityQuota không parse/copy token để sử dụng ngoài agy. agy được cấu hình file token storage trong home profile riêng; mã hóa at-rest của provider không được xác minh độc lập. |
| Windows ACL/path | PASS theo kiểm tra cục bộ, user khác PENDING | NTFS/local fixed drive, DACL protected, owner user hiện tại, SYSTEM/user allowlist, chặn reparse point/hard link ở file. Không có VM/user phụ phù hợp; chưa thử truy cập từ account Windows thứ hai. |
| Output cap/context/process teardown | MOCK PASS | Capped output, `WaitDelay`, context cancel; Job Object Windows. Test terminate parent bất thường xác nhận agy child dừng; handle audit cho thấy runtime worker initialization rồi plateau. Soak dài hạn vẫn pending. |
| Terminal injection | PASS theo unit/fuzz | `cleanLabel` loại control/format runes; profile name giới hạn ASCII lowercase/digit/hyphen; parser/fuzz test kiểm tra. |
| Secret scan | PASS trên phạm vi đã quét | Gitleaks 8.30.1 quét worktree 348,150 bytes và Git history 6 commit tại local clone: không có finding. Remote history chưa fetch/scan thêm. |
| Dependency integrity | PASS | `go mod verify`; `govulncheck`; binary agy cài sẵn có chữ ký Google hợp lệ. `gq.exe` chưa ký Authenticode. |

## Đánh giá dữ liệu và privacy

- GravityQuota tạo file profile/cache/config trong `%LOCALAPPDATA%\GravityQuota`; dữ liệu được ACL hóa chứ không được mã hóa bởi GravityQuota. Email không được lưu dạng rõ trong `State`; binding dùng SHA-256 lowercase email và vẫn có thể dò từ danh sách email dự đoán được nếu ai đó đã đọc file.
- Nội dung token do runtime chính thức agy quản lý. Audit không đọc hoặc xuất token. ACL agy token file kế thừa từ thư mục profile đã bảo vệ; việc bảo vệ/mã hóa bên trong runtime agy không được xác minh ngoài kiểm tra file-mode log.
- Không có bằng chứng GravityQuota gửi token/quota tới dịch vụ ngoài agy; gitleaks không tìm thấy secret trong worktree hoặc 6 commit local.
- Không thể kết luận Google chấp thuận GravityQuota hoặc tài khoản không gặp hạn chế.
