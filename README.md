# GravityQuota

GravityQuota (`gq`) là ứng dụng terminal (TUI/CLI) trên Windows giúp theo dõi quota còn lại, thời điểm reset, lịch sử tiêu thụ và nhận cảnh báo desktop cho nhiều tài khoản **Google Antigravity** trên cùng một máy.

![Dashboard GravityQuota v0.5.0 hiển thị danh sách tài khoản, thanh quota, trạng thái Alerts và thanh phím tắt gọn 1 dòng trong Windows Terminal](docs/assets/dashboard-windows-terminal.png)

*Giao diện Dashboard GravityQuota v0.5.0 trong Windows Terminal (dữ liệu minh họa).*

## Tính năng chính

- **Quản lý nhiều tài khoản tách biệt:** Mỗi profile được lưu phiên cục bộ riêng thông qua Antigravity CLI (`agy`) chính thức. GravityQuota hoạt động local-first, không gửi telemetry.
- **Dashboard trực quan & tối giản:** Hiển thị hạn mức theo nhóm model, thanh tiến độ, đồng hồ đếm ngược đến giờ reset, thanh thao tác gọn 1 dòng kèm menu **Actions (`M`)** và màn hình **Overview (`O`)**.
- **Tự động làm mới linh hoạt:** Hỗ trợ 3 chế độ làm mới (**Adaptive**, **Fixed Interval**, **Manual Only**), cấu hình ngay trong **Settings (`S`)**.
- **Cảnh báo Windows Toast & System Tray (`T` / `gq tray`):** Tự động thông báo khi sắp hết/cạn quota (kèm gợi ý tài khoản khác còn nhiều quota nhất), khi vừa reset hoặc phiên hết hạn; thu gọn xuống khay hệ thống với icon `GQ` đổi màu động và submenu **Focus account** theo dõi đúng tài khoản bạn chọn.
- **Lịch sử & Analytics cục bộ (`F4`):** Ghi nhận lịch sử quota vào SQLite trên máy, vẽ biểu đồ xu hướng (1h – 90d), dự báo thời gian còn lại, so sánh tối đa 3 tài khoản và xuất CSV.
- **Hỗ trợ CLI & JSON:** Dễ dàng tích hợp vào script với các lệnh `quota`, `refresh`, `watch`, `history`, `analytics`, `alerts`, `tray`.

## Ảnh minh họa

### Cảnh báo Desktop & Windows System Tray (`T` / `gq tray`)

![Minh họa icon System Tray đổi màu động theo trạng thái quota, tooltip 2 dòng, menu Focus account và thông báo Windows Toast](docs/assets/tray-and-alerts.png)

*Icon `GQ` đổi màu theo trạng thái quota, tooltip 2 dòng theo tài khoản đang ghim, menu chuột phải đổi nhanh tài khoản và Windows Toast tự gợi ý tài khoản dự phòng.*

### Lịch sử & Phân tích cục bộ (`F4`)

![Giao diện Analytics F4 của GravityQuota hiển thị biểu đồ quota còn lại, mốc reset và ước tính thời gian còn lại](docs/assets/analytics-windows-terminal.png)

*Biểu đồ lịch sử 6 giờ kèm mốc reset (`R`), mức tiêu thụ (pp) và dự báo thời gian còn lại.*

### Menu thao tác nhanh (`M`) & Cài đặt (`S`)

![Popup Actions M và màn hình Settings S cấu hình Refresh, History và Desktop Alerts](docs/assets/actions-and-settings.png)

*Menu **Actions (`M`)** gom gọn các thao tác quản lý tài khoản và màn hình **Settings (`S`)** cấu hình làm mới, lịch sử và cảnh báo desktop.*

## Yêu cầu & Cài đặt

**Yêu cầu:** Windows x64, phân vùng NTFS cục bộ và [Antigravity CLI](https://antigravity.google) (`agy` — có thể cài trực tiếp ngay trong GravityQuota ở lần chạy đầu).

### Tải bản dựng sẵn (Windows x64)

Tải phiên bản mới nhất tại trang [**GitHub Releases**](https://github.com/phohoccode/gravity-quota/releases/latest):

- **Chạy ngay không cần cài đặt:** Tải `gq.exe` và nhấp đúp để mở dashboard (hoặc chạy từ Windows Terminal).
- **Cài vào PATH (khuyên dùng cho CLI):** Tải `GravityQuota-v0.5.0-windows-amd64.zip`, giải nén rồi chạy trong PowerShell tại thư mục vừa giải nén:

```powershell
.\install-windows.ps1            # Cài gq.exe vào %LOCALAPPDATA%\Programs\GravityQuota và thêm vào PATH
.\install-windows.ps1 -Uninstall # Gỡ cài đặt (giữ nguyên dữ liệu profile)
```

> **Lưu ý Windows SmartScreen:** File `gq.exe` hiện chưa được ký chứng chỉ số Authenticode. Khi chạy lần đầu, nếu Windows hiển thị cảnh báo *"Windows protected your PC"*, chọn **More info → Run anyway**.

**Kiểm tra toàn vẹn file (SHA-256):** Đối chiếu mã băm với file `SHA256SUMS.txt` đính kèm trên trang Release:

```powershell
Get-FileHash .\gq.exe -Algorithm SHA256
```

### Build từ mã nguồn

Cần **Go 1.26+** trên Windows x64. Chạy trong PowerShell từ thư mục gốc của dự án:

```powershell
# Build đầy đủ bản phân phối (gq.exe, ZIP và SHA256SUMS.txt) vào dist\
.\scripts\build-windows.ps1
.\dist\gq.exe
```

Hoặc build nhanh trực tiếp bằng Go:

```powershell
go build -o gq.exe ./cmd/gq
.\gq.exe
```

## Hướng dẫn sử dụng

### 1. Khởi chạy và đăng nhập lần đầu

1. Chạy `gq` trong Windows Terminal (hoặc nhấp đúp `gq.exe`).
2. Nếu máy chưa có Antigravity CLI, chọn **Set up → Install** rồi nhấn `Enter`.
3. Chọn **Add account** (phím `A`), nhập tên profile rồi chọn **Continue with Google** và hoàn tất đăng nhập trên trình duyệt.
4. GravityQuota tự xác minh phiên, tải quota và hiển thị profile trên dashboard.

### 2. Phím tắt trên Dashboard

| Phím | Chức năng |
| --- | --- |
| `R` / `Shift+R` | Làm mới tài khoản đang chọn / Làm mới tất cả |
| `M` | Mở menu **Actions** (Refresh All, Find, Add, Sign in, Rename, Remove) |
| `A` / `L` / `N` / `D` | Thêm tài khoản / Đăng nhập lại / Đổi tên / Xóa tài khoản (phím tắt trực tiếp) |
| `/` | Tìm kiếm, lọc tài khoản |
| `O` | Mở màn hình **Overview** (tổng quan nhiều tài khoản) |
| `F4` | Mở màn hình **Analytics** (lịch sử và biểu đồ quota) |
| `T` | Thu gọn xuống **Windows System Tray** theo đúng tài khoản đang chọn |
| `S` | Mở **Settings** (auto-refresh, lịch sử, cảnh báo Toast, hiển thị; nhấn `T` gửi cảnh báo thử) |
| `F3` / `?` / `Q` | Thông tin ứng dụng (About) / Trợ giúp / Thoát |

### 3. System Tray & Cảnh báo Desktop

- Nhấn **`T`** trên Dashboard (hoặc chạy `gq tray -d`) để đẩy GravityQuota xuống khay hệ thống Windows:
  - Icon **`GQ`** đổi màu tự động theo trạng thái của tài khoản đang ghim (**Xanh lá**: `> 20%`, **Vàng**: `≤ 20%`, **Đỏ**: `0%` hoặc cần đăng nhập, **Xám**: chờ dữ liệu).
  - Rê chuột xem tooltip 2 dòng theo từng nhóm model; **nhấp đúp** để mở lại Dashboard; **chuột phải** để chọn **Focus account** (đổi tài khoản theo dõi hoặc chọn **All accounts**), làm mới, tạm tắt cảnh báo (`Mute 1h`), gửi cảnh báo thử hoặc thoát.
- Windows Toast Alerts mặc định bật, chống spam 1 lần/chu kỳ reset, tự gom nhiều cảnh báo cùng lúc thành 1 Toast và tự động gợi ý tài khoản dự phòng còn nhiều quota nhất.

### 4. Lịch sử & Analytics (`F4`)

Nhấn `F4` từ dashboard để xem biểu đồ Remaining quota, Quota used, so sánh tối đa 3 tài khoản và các mốc reset.

- **Điều hướng:** `Tab` / `Shift+Tab` chọn bộ lọc (Account, Model group, Quota type, Range, View); `Left` / `Right` đổi giá trị; `1`–`6` chọn nhanh khoảng thời gian (`1h`, `6h`, `24h`, `7d`, `30d`, `90d`).
- **Tiện ích:** `D` xem chi tiết mẫu (Data Details), `E` xuất CSV, `S` cài đặt History, `C` xóa lịch sử, `?` mở hướng dẫn, `Esc` quay lại.
- **Lưu ý:** Lịch sử chỉ ghi cục bộ khi dashboard hoặc CLI thực hiện Live refresh thành công (không tạo thêm request nền riêng cho Analytics).

### 5. Các lệnh CLI phổ biến

Dùng `gq --help` hoặc `gq <lệnh> --help` để xem đầy đủ cờ tùy chọn.

```powershell
# Quản lý profile & kiểm tra hệ thống
gq list
gq add work
gq login work
gq remove work --yes
gq doctor

# Xem và theo dõi quota
gq quota                  # Xem quota tất cả profile
gq quota --json           # Xuất JSON cho script
gq refresh work           # Làm mới trực tiếp một profile
gq watch                  # Theo dõi liên tục trên terminal

# Lịch sử & phân tích cục bộ (không gọi provider)
gq history settings --enabled=true --retention 30
gq history work --range 7d
gq analytics work --range 24h --json
gq history export work --range 7d --format csv --out work-history.csv
gq history clear work --yes

# Cảnh báo desktop & chạy nền System Tray
gq tray -d                                # Chạy ngầm ở Windows System Tray
gq tray -d --account work                 # Chạy ngầm và ghim theo tài khoản work
gq alerts status                          # Xem cấu hình cảnh báo hiện tại
gq alerts test                            # Gửi thử một thông báo Windows Toast
gq alerts mute 2h                         # Tạm tắt cảnh báo trong 2 giờ
gq alerts unmute                          # Bật lại cảnh báo
gq alerts config --threshold 15           # Đổi ngưỡng cảnh báo thấp (1–99%)

# Kiểm tra phiên bản
gq version
```

## Phát triển

### Cấu trúc dự án

```text
gravity-quota/
├── cmd/gq/              Điểm vào CLI và TUI
├── internal/
│   ├── agy/             Tích hợp Antigravity CLI (OAuth, truy vấn quota)
│   ├── alerts/          Đánh giá chuyển trạng thái, chống spam và Windows Toast
│   ├── analytics/       Tính toán metrics, reset evidence và dự báo
│   ├── buildinfo/       Thông tin phiên bản và bản dựng
│   ├── dashboard/       Giao diện terminal (Bubble Tea) và scheduler
│   ├── history/         Lưu trữ lịch sử SQLite và xuất dữ liệu
│   ├── profiles/        Quản lý profile, cách ly phiên NTFS và cache
│   └── tray/            Windows System Tray và icon trạng thái động
├── scripts/             Script build, cài đặt và kiểm thử trên Windows
└── docs/                Tài liệu kiến trúc, bảo mật, ảnh minh họa và nghiên cứu
```

### Kiểm thử

```powershell
go test ./...
go vet ./...
```

Tài liệu kỹ thuật chi tiết được lưu trong thư mục `docs/` (ví dụ: [kiến trúc Analytics](docs/analytics/ARCHITECTURE.md), [quyền riêng tư](docs/analytics/PRIVACY.md), [ghi chú nghiên cứu](docs/research.md)).

## Lưu ý & Bản quyền

- GravityQuota là công cụ độc lập và **không** liên kết, được xác nhận hay tài trợ bởi Google.
- Phát triển bởi **phohoccode** · Copyright © 2026 phohoccode.
- **Giấy phép:** Phát hành theo giấy phép [MIT License](LICENSE). Các thư viện bên thứ ba tuân theo giấy phép trong [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
