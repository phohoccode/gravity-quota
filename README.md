# GravityQuota

GravityQuota (`gq`) theo dõi quota và thời điểm reset của nhiều tài khoản Google Antigravity trong cùng một Windows user. Mỗi profile dùng phiên Google OAuth riêng do Antigravity CLI quản lý. TUI chỉ đọc quota.

## Mở trên Windows

Cần Windows x64 và ổ NTFS cục bộ. Nhấp đúp vào `gq.exe` hoặc chạy `gq` để mở giao diện quản lý. Nếu máy chưa có Antigravity CLI, chọn **Set up**, dùng phím mũi tên để chọn **Install** rồi nhấn Enter. GravityQuota kiểm tra checksum của bản chính thức từ Google và cài vào thư mục của người dùng Windows. [Hướng dẫn Antigravity CLI của Google](https://antigravity.google/docs/getting-started/?tab=cli)

Chọn **Add account**, đặt tên rồi chọn **Continue with Google**. Hoàn tất đăng nhập trong trình duyệt do Antigravity mở. GravityQuota hiển thị tiến độ, tự xác minh tài khoản, lấy quota và chọn profile vừa đăng nhập trên dashboard. Nhấn Esc hoặc Ctrl+C trong GravityQuota để hủy lúc đang chờ. [Đăng nhập trình duyệt qua Antigravity ACP](https://antigravity.google/docs/ide/extensions/acp/#authentication)

Dùng phím mũi tên hoặc chuột để chọn tài khoản, Tab để đổi vùng thao tác, `/` để tìm profile và `O` để mở bảng tổng quan. Dùng `A` để thêm, `L` để đăng nhập lại, `N` để đổi tên, `D` để xóa và `R` để cập nhật quota. Nhấn `?` để xem phím tắt và Esc để quay lại.

Nhấn `S` để chọn chu kỳ cập nhật, chế độ màu và bộ ký tự. Quota tự cập nhật mỗi phút theo mặc định, còn đồng hồ đếm ngược cập nhật tại chỗ mỗi giây. Quy tắc màu dựa trên phần trăm còn lại. Màu xanh lá từ 70%, xanh dương từ 30%, vàng từ 10%, đỏ dưới 10%. Windows Terminal hỗ trợ màu và Unicode tự động. `NO_COLOR` bật chế độ đơn sắc, còn tùy chọn **Terminal characters** cho phép dùng ASCII. Giao diện nhận dữ liệu theo tên profile và dấu vân tay xác thực của phiên.

Dữ liệu mặc định ở `%LOCALAPPDATA%\GravityQuota`. Bản mới mở các profile đã lưu ở đó, kể cả khi bạn thay `gq.exe`. Có thể chạy `dist\gq.exe` trực tiếp sau khi build. Nếu muốn gọi `gq` bằng tên từ PowerShell, script dưới đây cài theo Windows user hiện tại và tự thêm GravityQuota vào `PATH`.

```powershell
.\scripts\install-windows.ps1
gq version
```

Gỡ chương trình bằng `.\scripts\install-windows.ps1 -Uninstall`. Phiên, cache và profile nằm trong thư mục dữ liệu riêng.

## Thiết lập profile bằng dòng lệnh

```powershell
gq add personal
gq login personal
gq add work
gq login work
gq refresh --json
gq watch
```

Trong `gq login`, hoàn tất Google OAuth trong trình duyệt. Lệnh tự xác minh phiên và cập nhật cache. Nếu đã xác minh được tài khoản nhưng truy vấn quota lỗi, lệnh thông báo riêng về quota.

`gq` xác minh danh tính do `agy` báo trước khi liên kết tài khoản với profile. `agy` quản lý OAuth và tự làm mới access token. Khi phiên đã bị thu hồi hoặc `agy` yêu cầu xác thực lại, chạy `gq login <profile>` với tài khoản ban đầu. Phiên đăng nhập mới được kiểm chứng trước khi thay phiên cũ. Để dùng tài khoản khác, tạo profile tên mới.

## Lệnh

| Lệnh | Hành vi |
| --- | --- |
| `add <profile>` | Tạo profile có ACL riêng. Tên dùng 1–32 chữ thường ASCII, chữ số hoặc dấu gạch nối, bắt đầu bằng chữ hoặc số. |
| `login <profile>` | Mở Google OAuth trong trình duyệt, xác minh phiên và lấy quota. |
| `list` | Liệt kê profile. |
| `migrate <profile> [profile ...] --from <dir>` | Xác minh rồi nhập một lô profile từ thư mục GravityQuota cũ. |
| `quota [profile ...]` | Đọc quota, ưu tiên cache mới còn gắn với phiên đã xác minh. |
| `refresh [profile ...]` | Bỏ qua TTL cache và tuân thủ backoff. |
| `watch [profile ...]` | Dashboard theo dõi quota của các profile được chọn. Dùng Tab để đổi vùng, `r` để làm mới và `q` để thoát. |
| `doctor [--live]` | Kiểm tra phiên bản, ACL và phiên đăng nhập đã lưu. Thêm `--live` để xác minh quota qua nguồn chính thức. |
| `remove <profile> --yes` | Xóa profile, cache và phiên lưu trên máy. |
| `version` | In phiên bản GravityQuota. |
| `probe` | Chẩn đoán schema trên phiên `agy` mặc định của Windows user. |

`quota` và `refresh` hỗ trợ `--json`. Bỏ danh sách tên để đọc mọi profile. CLI trả mã khác 0 khi có profile lỗi, kể cả khi in được cache cũ. Giá trị mặc định là hai truy vấn đồng thời mỗi tiến trình, timeout 30 giây mỗi truy vấn, TTL 45 giây và chu kỳ TUI 60 giây. Dùng `--concurrency`, `--timeout`, `--cache-ttl` và `watch --interval` để điều chỉnh.

| Trạng thái | Ý nghĩa |
| --- | --- |
| `live` | Quota mới từ Antigravity, đã khớp tài khoản của profile. |
| `cached` | Quota trong TTL, khớp metadata của phiên đã xác minh. |
| `stale` | Quota từ lần thành công trước, khi một truy vấn gặp lỗi tạm thời nhưng phiên vẫn khớp. |
| `unavailable` | Phiên cần đăng nhập, profile lỗi hoặc không có cache đủ tin cậy. `needs_login: true` hướng dẫn công cụ gọi CLI yêu cầu người dùng đăng nhập lại. |

`watch` cập nhật countdown mỗi giây ngay tại terminal. Lần tải đầu và các lượt tự động ưu tiên cache, còn `r` yêu cầu dữ liệu mới. Một lượt refresh đang chạy sẽ hoàn tất trước lượt mới. Các lần nhấn `r` cách nhau ít nhất 5 giây. Lỗi tạm thời áp dụng exponential backoff từ 5 giây đến 5 phút cho cả refresh tự động và thủ công.

`gq` tìm `agy` trên PATH hoặc tại `%LOCALAPPDATA%\agy\bin\agy.exe`. Dùng `--agy C:\path\to\agy.exe` để chọn cụ thể. Với `--data-dir`, chỉ định đường dẫn tuyệt đối của một thư mục con trên NTFS. Thư mục cha phải tồn tại.

## Chuyển từ thư mục thử nghiệm

```powershell
$source = 'C:\path\to\mvp\profiles'
gq migrate --from $source alpha beta
gq doctor --live
gq watch alpha beta
```

Lệnh trên dùng thư mục đích mặc định. Có thể chọn đích riêng bằng `--data-dir`. Dừng các lượt `watch` đang dùng thư mục nguồn trước khi chuyển. Migration sao chép file phiên do `agy` quản lý và liên kết tài khoản, sau đó dùng `agy` xác minh quota để tạo cache mới ở đích. Profile chưa đăng nhập được chuyển dưới dạng profile chưa có phiên. Lịch sử chat, log và cache cũ của `agy` nằm ở thư mục nguồn.

CLI chỉ công bố lô mới sau khi toàn bộ profile trong lô đã được xác minh. Nếu ghi đích thất bại, CLI hoàn tác phần đã ghi. Nếu tiến trình bị ngắt giữa khi ghi, chạy lại `gq migrate` ở cùng đích để hoàn tác và thử lại. Chạy lại từ cùng nguồn sẽ giữ các profile đã nhập. Profile có tên trùng từ nguồn khác được bảo toàn và lệnh báo lỗi. Nếu cần thời gian cho lô lớn, tăng `--timeout` để bao phủ toàn bộ lô.

Dùng một thư mục cho mỗi phiên sau khi chuyển. Kiểm tra cả hai profile ở đích qua `gq doctor --live` trước khi cân nhắc xóa từng profile cũ bằng `gq --data-dir $source remove <profile> --yes`. `migrate` giữ nguyên phiên ở nguồn ngay cả khi đích đã sẵn sàng.

## Lưu trữ và kiểm chứng

Mỗi thư mục profile có DACL riêng cấp quyền cho Windows user hiện tại và SYSTEM. `agy` tự đọc và ghi file phiên. `gq` kiểm tra ACL, hard link và metadata của các file quản lý. Chẩn đoán cần đối chiếu danh tính đi qua named pipe riêng rồi được xử lý trong bộ nhớ. Cache lưu quota, metadata phiên và dấu vân tay danh tính. Windows Job Object giới hạn tiến trình con của `agy` trong các truy vấn nền. Các tiến trình chạy dưới cùng Windows user vẫn thuộc cùng một ranh giới tin cậy.

Chi tiết về lưu trữ, giới hạn tương thích và bằng chứng kiểm thử nằm trong [tài liệu MVP](docs/mvp.md). [Tài liệu PoC](docs/research.md) ghi lại các thử nghiệm trước khi xây MVP.

## Build

Cần Go 1.24 trở lên.

```powershell
go test ./...
go vet ./...
.\scripts\build-windows.ps1
```

Nếu dùng Go portable, truyền `-Go C:\path\to\go.exe`. Build tạo `dist\gq.exe` cho `windows/amd64`. Để chạy race detector trên Windows x64, dùng toolchain C tương thích MinGW-w64, đặt `CGO_ENABLED=1` rồi chạy `go test -race ./...`.
