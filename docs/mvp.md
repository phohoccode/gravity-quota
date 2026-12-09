# GravityQuota MVP

## Cách ly trên một Windows user

Mỗi profile có một home và `GEMINI_HOME` riêng. `gq` chạy `agy` với chế độ file đã xác minh ở PoC, bỏ các biến có thể chọn API key, ADC, SSH hoặc cấu hình Gemini của phiên khác. Thư mục dữ liệu và thư mục profile được tạo với DACL từ lúc tạo, cấp quyền cho SID của chủ và SYSTEM rồi kế thừa xuống file. `gq` từ chối ổ không phải NTFS, thư mục profile có reparse point hoặc DACL cấp quyền cho principal khác. Khóa Windows theo profile ngăn hai tiến trình `gq` cùng sửa hoặc xóa một phiên. Trình quản lý chỉ truy vấn quota, không điều phối model giữa các tài khoản.

`agy -p /usage --output-format json` là dạng tương đương được Google tài liệu hóa. Cờ `--log-file` đưa chẩn đoán của tiến trình vào Windows named pipe có DACL riêng và từ chối client từ xa. `gq` chỉ giữ dấu vân tay SHA-256 của danh tính đã chuẩn hóa, dấu hiệu storage dạng file và các trường quota được chọn. Nếu trace thiếu, danh tính thay đổi hoặc ACL phiên không hợp lệ, `gq` dừng truy vấn thay vì dùng quota của tài khoản khác. Trước khi mở đăng nhập tương tác, nó xác minh phiên bản `agy` thực sự chọn storage dạng file. [Tài liệu quota](https://antigravity.google/docs/cli/commands/usage/) · [Tài liệu xác thực](https://antigravity.google/docs/cli/install/)

Windows ACL bảo vệ phiên khỏi người dùng thường khác. Nó không cung cấp biên cách ly chống tiến trình chạy dưới cùng Windows user hoặc quản trị viên có khả năng giành lại quyền sở hữu. DPAPI theo user ràng buộc việc giải mã với Windows user/máy, nhưng `agy` cần file phiên định dạng riêng để đọc và làm mới trực tiếp. Bọc file bằng DPAPI sẽ buộc `gq` tạo lại bản rõ cho `agy` và quản lý chính credential đó. MVP chọn ACL, để `agy` quản lý toàn bộ file phiên. Bảo vệ trước việc đọc đĩa ngoại tuyến thuộc về mã hóa ổ đĩa. [Microsoft CryptProtectData](https://learn.microsoft.com/en-us/windows/win32/api/dpapi/nf-dpapi-cryptprotectdata)

`AGY_CLI_FORCE_FILE_TOKEN_STORAGE`, cờ headless nội bộ và marker chẩn đoán là các điểm tương thích theo phiên bản. Giữ bản `agy` đã kiểm thử khi dùng thường xuyên. Sau khi nâng cấp, chạy `gq doctor --live` để kiểm chứng trên từng profile.

## Kiểm thử và khởi động lại

`internal/agy/live_windows_test.go` có bài kiểm thử opt-in cho hai phiên được cấp phép. Đặt `GQ_TEST_AGY`, `GQ_TEST_PROFILE_A` và `GQ_TEST_PROFILE_B` thành đường dẫn tuyệt đối rồi chạy `go test -count=1 -run TestLiveIsolatedAccounts -v ./internal/agy`. Bài kiểm thử chạy hai truy vấn song song và truy vấn lại A, xác nhận hai danh tính khác nhau mà không in chúng.

Trên Windows với `agy` 1.5.27, hai phiên đã lưu từ PoC trả hai nhóm quota mỗi phiên trong lần truy vấn song song. Lần đọc lại A giữ đúng danh tính. Profile trống xác nhận được storage dạng file và trả trạng thái cần đăng nhập. `go test ./...` và `go vet ./...` đạt. Các bài kiểm thử store dùng ACL và khóa Windows thật. Bài kiểm thử cache/backoff dùng dữ liệu kiểm soát để kiểm tra từ chối sai danh tính. Bản `gq.exe` đã chạy `add`, `list`, `remove`, `doctor`, `probe` và TUI `watch`.

Ngày 2026-12-09, `gq 0.1.0` với `agy 1.5.27` hoàn tất OAuth qua `gq login` cho hai profile mới `alpha` và `beta`. Cả hai đọc được hai nhóm quota với `gq refresh --json` và có trạng thái `live`. Lệnh `gq quota --json` trong tiến trình mới trả `cached` cho cả hai. `TestLiveIsolatedAccounts` chạy trên chính hai profile này xác nhận hai lượt truy vấn song song dùng hai danh tính khác nhau và lần đọc lại `alpha` giữ đúng danh tính ban đầu.

Kiểm tra qua lần khởi động Windows cần xác nhận hai boot khác nhau. Trước và sau reboot, ghi thời điểm boot bằng `(Get-CimInstance Win32_OperatingSystem).LastBootUpTime` và chạy `gq --data-dir <cùng-thư-mục> doctor --live`. Kết quả cần có quota mới từ cả hai tài khoản mà không qua đăng nhập lại. Một lần thoát rồi mở lại `gq` chỉ xác minh persistence qua tiến trình.

Ngày 2026-12-09, `gq doctor --live` xác nhận `alpha` và `beta` vẫn lấy được quota mới sau khi Windows khởi động lại, dùng hai phiên đã lưu. [Mốc khởi động và kết quả kiểm tra](research.md#phiên-mvp-sau-khi-khởi-động-lại-windows)

Phiên bản 0.2.0 bổ sung migration theo lô, xử lý lỗi phiên và theo dõi quota trong terminal. [Kết quả kiểm chứng trên Windows](research.md#kiểm-chứng-gravityquota-020-trên-windows)
