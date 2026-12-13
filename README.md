# GravityQuota

GravityQuota (`gq`) là ứng dụng terminal (TUI/CLI) trên Windows giúp theo dõi quota còn lại, thời điểm reset và lịch sử sử dụng của nhiều tài khoản **Google Antigravity** trên cùng một máy.

![Dashboard GravityQuota hiển thị danh sách tài khoản, thanh quota và giờ reset trong Windows Terminal](docs/assets/dashboard-windows-terminal.png)

*Giao diện dashboard GravityQuota trong Windows Terminal.*

## Tính năng chính

- **Quản lý nhiều tài khoản tách biệt:** Mỗi profile được lưu phiên cục bộ riêng thông qua Antigravity CLI (`agy`) chính thức. GravityQuota hoạt động local-first, không gửi telemetry.
- **Dashboard trực quan:** Hiển thị hạn mức theo nhóm model, thanh tiến độ, đồng hồ đếm ngược đến giờ reset và màn hình **Overview** để theo dõi nhanh nhiều tài khoản.
- **Tự động làm mới linh hoạt:** Hỗ trợ 3 chế độ làm mới (**Adaptive**, **Fixed Interval**, **Manual Only**), có thể cấu hình ngay trong ứng dụng.
- **Lịch sử & Analytics cục bộ:** Ghi nhận lịch sử quota vào SQLite trên máy, vẽ biểu đồ xu hướng (1h – 90d), so sánh tối đa 3 tài khoản và xuất dữ liệu CSV.
- **Hỗ trợ CLI & JSON:** Tích hợp dễ dàng vào script hoặc công cụ khác với các lệnh `quota`, `refresh`, `watch`, `history`, `analytics`.

## Yêu cầu & Cài đặt

**Yêu cầu:** Windows x64, phân vùng NTFS cục bộ và [Antigravity CLI](https://antigravity.google) (`agy` — có thể cài trực tiếp ngay trong GravityQuota ở lần chạy đầu). Nếu build từ mã nguồn, cần **Go 1.26+**.

### Build từ mã nguồn

Chạy trong PowerShell từ thư mục gốc của dự án:

```powershell
# Build bản phân phối vào dist\gq.exe
.\scripts\build-windows.ps1
.\dist\gq.exe
```

Hoặc build nhanh trực tiếp bằng Go:

```powershell
go build -o gq.exe ./cmd/gq
.\gq.exe
```

*(Tùy chọn)* Cài `gq.exe` vào PATH của người dùng hiện tại để gọi `gq` từ mọi thư mục:

```powershell
.\scripts\install-windows.ps1            # Cài đặt
.\scripts\install-windows.ps1 -Uninstall # Gỡ cài đặt (giữ lại dữ liệu profile)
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
| `A` / `L` / `N` / `D` | Thêm tài khoản / Đăng nhập lại / Đổi tên / Xóa tài khoản |
| `/` | Tìm kiếm, lọc tài khoản |
| `R` / `Shift+R` | Làm mới tài khoản đang chọn / Làm mới tất cả |
| `O` | Mở màn hình **Overview** (tổng quan nhiều tài khoản) |
| `F4` | Mở màn hình **Analytics** (lịch sử và biểu đồ quota) |
| `S` | Mở **Settings** (chế độ auto-refresh, lịch sử, hiển thị) |
| `F3` / `?` / `Q` | Thông tin ứng dụng (About) / Trợ giúp / Thoát |

### 3. Lịch sử & Analytics (`F4`)

Nhấn `F4` từ dashboard để xem biểu đồ Remaining quota, Quota used, so sánh tối đa 3 tài khoản và các mốc reset.

- **Điều hướng:** `Tab` / `Shift+Tab` chọn bộ lọc (Account, Model group, Quota type, Range, View); `Left` / `Right` đổi giá trị; `1`–`6` chọn nhanh khoảng thời gian (`1h`, `6h`, `24h`, `7d`, `30d`, `90d`).
- **Tiện ích:** `D` xem chi tiết mẫu (Data Details), `E` xuất CSV, `S` cài đặt History, `C` xóa lịch sử, `?` mở hướng dẫn, `Esc` quay lại.
- **Lưu ý:** Lịch sử chỉ ghi cục bộ khi dashboard hoặc CLI thực hiện Live refresh thành công (không tạo thêm request nền riêng cho Analytics).

### 4. Các lệnh CLI phổ biến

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
│   ├── analytics/       Tính toán metrics, reset evidence và dự báo
│   ├── buildinfo/       Thông tin phiên bản và bản dựng
│   ├── dashboard/       Giao diện terminal (Bubble Tea) và scheduler
│   ├── history/         Lưu trữ lịch sử SQLite và xuất dữ liệu
│   └── profiles/        Quản lý profile, cách ly phiên NTFS và cache
├── scripts/             Script build, cài đặt và kiểm thử trên Windows
└── docs/                Tài liệu kiến trúc, bảo mật và nghiên cứu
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
- **Giấy phép:** Hiện chưa có giấy phép dự án chính thức được phê duyệt — xem [LICENSE](LICENSE) và đề xuất tại [docs/legal/LICENSE_PROPOSAL.md](docs/legal/LICENSE_PROPOSAL.md). Các thư viện bên thứ ba tuân theo giấy phép trong [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
