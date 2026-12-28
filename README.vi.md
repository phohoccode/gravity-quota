<div align="center">

<img src="site/public/favicon.svg" alt="Logo GravityQuota" width="72" height="72" />

# GravityQuota

**Công cụ theo dõi hạn mức Google Antigravity chạy cục bộ trên Windows.**

Theo dõi hạn mức còn lại theo nhóm mô hình AI, đồng hồ đếm ngược đến giờ reset, cảnh báo desktop và lịch sử tiêu thụ cho nhiều tài khoản ngay trong một giao diện terminal gọn nhẹ hoặc biểu tượng khay hệ thống.

<p>
  <a href="https://github.com/phohoccode/gravity-quota/releases/latest"><img src="https://img.shields.io/github/v/release/phohoccode/gravity-quota?label=release" alt="Bản phát hành mới nhất" /></a>
  <a href="https://github.com/phohoccode/gravity-quota/actions/workflows/release.yml"><img src="https://github.com/phohoccode/gravity-quota/actions/workflows/release.yml/badge.svg" alt="Trạng thái workflow phát hành Windows" /></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-7c3aed" alt="Giấy phép MIT" /></a>
  <a href="#yêu-cầu-hệ-thống"><img src="https://img.shields.io/badge/platform-Windows%20x64-0078D4" alt="Windows x64" /></a>
  <a href="go.mod"><img src="https://img.shields.io/badge/Go-1.26%2B-00ADD8?logo=go&logoColor=white" alt="Go 1.26+" /></a>
</p>

<p>
  <a href="README.md">English</a> · <strong>Tiếng Việt</strong>
</p>

<p>
  <a href="https://gq.phodev.xyz/vi/">Website</a> ·
  <a href="https://github.com/phohoccode/gravity-quota/releases/latest">Tải về</a> ·
  <a href="#bắt-đầu-nhanh">Bắt đầu nhanh</a> ·
  <a href="docs/CLI_REFERENCE.md">Tham chiếu CLI</a> ·
  <a href="docs/ARCHITECTURE.md">Kiến trúc</a>
</p>

<br />

<img src="docs/assets/dashboard-windows-terminal.png" alt="Dashboard GravityQuota v0.5.0 trong Windows Terminal hiển thị nhiều tài khoản, thanh quota, trạng thái cảnh báo và phím tắt gọn" width="900" />

<sub><em>GravityQuota v0.5.0 trong Windows Terminal (dữ liệu minh họa).</em></sub>

</div>

---

## Tổng quan

Khi dùng nhiều tài khoản **Google Antigravity**, việc kiểm tra hạn mức còn lại và giờ khôi phục thường phải chuyển đổi qua lại khá bất tiện. **GravityQuota** (`gq`) gom tất cả tài khoản vào một công cụ CLI/TUI gọn nhẹ kèm biểu tượng khay hệ thống Windows, đồng thời giữ toàn bộ quá trình đăng nhập và dữ liệu ở máy cục bộ của bạn.

> **Lưu ý phạm vi:** GravityQuota chỉ **theo dõi và hiển thị** hạn mức do Google Antigravity CLI (`agy`) chính thức báo cáo. Ứng dụng **không** vượt hay tăng giới hạn quota, không đếm raw API token, không gửi telemetry và không tự động chuyển tài khoản trong IDE của bạn.

## Tính năng chính

- **Quản lý nhiều tài khoản tách biệt** — Lưu phiên công việc và cá nhân tách riêng tại `%LOCALAPPDATA%\GravityQuota` với quyền Windows NTFS ACL riêng tư.
- **Dashboard terminal tương tác (TUI)** — Hiển thị hạn mức theo nhóm mô hình, thanh tiến độ, đồng hồ đếm ngược, màn hình **Overview (`O`)** và hộp thoại **Actions (`M`)** / **Settings (`S`)** gọn gàng.
- **Làm mới thông minh (Adaptive)** — Hỗ trợ 3 chế độ **Adaptive** (30s tài khoản đang chọn / 120s tài khoản nền kèm jitter), **Fixed Interval** và **Manual Only** cùng nhãn trạng thái rõ ràng (`Live`, `Cached`, `Stale`, `Unavailable`).
- **System Tray & Cảnh báo Windows Toast** — Nhấn `T` (hoặc chạy `gq tray -d`) để thu gọn xuống khay hệ thống với icon `GQ` đổi màu động, tooltip 2 dòng, menu **Focus account**, cảnh báo chống spam (1 lần/chu kỳ reset) và gợi ý tài khoản dự phòng còn nhiều quota nhất.
- **Lịch sử & phân tích cục bộ (`F4`)** — Lưu vào SQLite trên máy (`modernc.org/sqlite`), xem xu hướng từ `1h` đến `90d`, mốc reset (`R`), so sánh tối đa 3 tài khoản, ước tính thời gian còn lại và xuất CSV/JSON an toàn.
- **Lệnh CLI & xuất JSON** — Tích hợp dễ dàng vào PowerShell/script với `gq quota --json`, `gq refresh`, `gq watch`, `gq history`, `gq analytics`, `gq alerts`, `gq tray`, `gq doctor` và `gq version --json`.

## Ảnh minh họa

| System Tray & Cảnh báo Windows Toast (`T` / `gq tray`) | Lịch sử & Phân tích cục bộ (`F4`) |
| :---: | :---: |
| <img src="docs/assets/tray-and-alerts.png" alt="Trạng thái icon System Tray đổi màu động, menu Focus account và thông báo Windows Toast" width="460" /> | <img src="docs/assets/analytics-windows-terminal.png" alt="Biểu đồ Analytics F4 hiển thị lịch sử quota 6 giờ, mốc reset và ước tính thời gian còn lại" width="460" /> |
| <sub>Icon `GQ` đổi màu, tooltip 2 dòng, menu chuột phải và cảnh báo thông minh.</sub> | <sub>Biểu đồ `1h`–`90d`, mốc reset (`R`) và mức tiêu thụ theo điểm phần trăm.</sub> |

| Menu thao tác nhanh (`M`) | Màn hình cài đặt (`S`) |
| :---: | :---: |
| <img src="docs/assets/actions-windows-terminal.png" alt="Menu Actions M của GravityQuota trong Windows Terminal" width="460" /> | <img src="docs/assets/settings-windows-terminal.png" alt="Màn hình Settings S cấu hình làm mới, lịch sử và cảnh báo desktop" width="460" /> |
| <sub>Làm mới tất cả, lọc, thêm, đăng nhập lại, đổi tên hoặc xóa hồ sơ.</sub> | <sub>Cấu hình chế độ làm mới, thời gian lưu lịch sử và ngưỡng cảnh báo Toast.</sub> |

<sub>*Tất cả ảnh chụp đều sử dụng dữ liệu minh họa.*</sub>

## Yêu cầu hệ thống

| Yêu cầu | Chi tiết |
| --- | --- |
| **Hệ điều hành** | Windows 10 hoặc Windows 11 (`x64` / `amd64`) |
| **Hệ thống tệp** | Phân vùng **NTFS** cục bộ (bắt buộc để tách quyền ACL; chưa hỗ trợ ổ mạng/FAT32) |
| **Phụ thuộc** | [Google Antigravity CLI](https://antigravity.google) chính thức (`agy` — có thể cài ngay trong GravityQuota ở lần chạy đầu) |
| **Build từ mã nguồn** | Go `1.26+` trên Windows `x64` (không cần CGO) |

## Cài đặt

### Tải bản dựng sẵn (Windows x64)

Tải phiên bản mới nhất tại [**GitHub Releases**](https://github.com/phohoccode/gravity-quota/releases/latest):

1. **Khuyên dùng — Gói ZIP + cài vào PATH:** Tải `GravityQuota-v<version>-windows-amd64.zip`, giải nén rồi chạy trong PowerShell:

   ```powershell
   .\install-windows.ps1            # Cài gq.exe vào %LOCALAPPDATA%\Programs\GravityQuota và thêm vào PATH người dùng
   .\install-windows.ps1 -Uninstall # Gỡ gq.exe và PATH (giữ nguyên dữ liệu profile)
   ```

2. **Chạy ngay không cần cài đặt:** Tải `gq.exe` và nhấp đúp để mở dashboard (hoặc chạy từ Windows Terminal).

> **Lưu ý Windows SmartScreen:** Tệp `gq.exe` hiện chưa được ký chứng chỉ Authenticode (`NotSigned`). Ở lần chạy đầu, Windows có thể hiển thị *"Windows protected your PC"*. Hãy kiểm tra mã băm SHA-256 bên dưới trước khi chọn **More info → Run anyway**.

### Kiểm tra toàn vẹn tệp (SHA-256)

Đối chiếu với tệp `SHA256SUMS.txt` đính kèm trên trang GitHub Release:

```powershell
Get-FileHash .\gq.exe -Algorithm SHA256
```

### Build từ mã nguồn

Cần **Go 1.26+** trên Windows `x64`:

```powershell
# Build nhanh
go build -o gq.exe ./cmd/gq
.\gq.exe

# Đóng gói đầy đủ (dist\gq.exe, ZIP, notices, SHA256SUMS.txt)
.\scripts\build-windows.ps1
```

## Bắt đầu nhanh

1. Chạy `gq` trong Windows Terminal (hoặc nhấp đúp `gq.exe`).
2. Nếu máy chưa có `agy`, chọn **Set up → Install** rồi nhấn `Enter`.
3. Nhấn `A` để thêm profile, nhập tên viết thường (ví dụ `work`), chọn **Continue with Google** và hoàn tất đăng nhập trên trình duyệt.
4. GravityQuota xác minh phiên tách biệt và tự động tải thông tin quota.
5. Nhấn `T` để thu gọn xuống **Windows System Tray**, hoặc `F4` để xem biểu đồ lịch sử cục bộ.

### Phím tắt chính trên Dashboard

| Phím | Chức năng |
| --- | --- |
| `R` / `Shift+R` | Làm mới tài khoản đang chọn / Làm mới tất cả |
| `M` | Mở menu **Actions** (Refresh All, Find, Add, Sign in, Rename, Remove) |
| `A` / `L` / `N` / `D` | Phím tắt Thêm / Đăng nhập lại / Đổi tên / Xóa profile |
| `/` | Tìm kiếm, lọc theo tên tài khoản |
| `O` | Mở màn hình tổng quan **Overview** |
| `F4` | Mở màn hình **Analytics** & biểu đồ sử dụng |
| `T` | Thu gọn xuống **Windows System Tray** theo tài khoản đang chọn |
| `S` | Mở **Settings** (Làm mới, Lịch sử, Cảnh báo Toast; nhấn `T` gửi thử) |
| `F3` / `?` / `Q` | Thông tin ứng dụng (About) / Trợ giúp / Thoát |

## Sử dụng CLI

Chạy `gq --help` hoặc xem đầy đủ tại [docs/CLI_REFERENCE.md](docs/CLI_REFERENCE.md) để tra cứu mọi lệnh, cờ và cấu hình.

```powershell
# Quản lý profile & kiểm tra hệ thống
gq add work
gq login work
gq list
gq doctor

# Xem và theo dõi quota
gq quota                        # Xem tất cả profile
gq quota --json                 # Xuất JSON ra stdout cho script
gq refresh work                 # Làm mới trực tiếp một profile
gq watch --interval 5m          # Theo dõi liên tục trong terminal

# Lịch sử & phân tích cục bộ (không gọi agy)
gq history settings --enabled=true --retention 30
gq history work --range 7d
gq analytics work --range 24h --json
gq history export work --range 7d --format csv --out work-history.csv

# System Tray & cảnh báo desktop
gq tray -d --account work       # Chạy ngầm ở khay Windows và ghim tài khoản work
gq alerts status                # Xem cấu hình cảnh báo hiện tại
gq alerts test                  # Gửi thử một thông báo Windows Toast
gq alerts config --threshold 15 # Cảnh báo khi còn dưới 15%

# Thông tin phiên bản & bản dựng
gq version --json
```

### Các trạng thái dữ liệu

| Trạng thái | Ý nghĩa |
| --- | --- |
| `Live` | Dữ liệu mới nhất vừa được lấy trực tiếp từ Antigravity. |
| `Cached` | Snapshot gần đây được dùng lại trong `--cache-ttl` (mặc định `15s`) để tránh gọi lặp. |
| `Stale` | Dữ liệu cũ được giữ lại khi lượt làm mới bị lỗi hoặc đang chờ thử lại (`>= 5m` trên TUI). |
| `Unavailable` | Chưa có dữ liệu hoặc tài khoản cần đăng nhập Google lại. |

## Kiến trúc tổng quan

GravityQuota giao toàn bộ việc đăng nhập và đọc quota cho `agy` chính thức chạy trong subprocess tách biệt — không có server backend, proxy hay telemetry của GravityQuota.

```mermaid
flowchart LR
    U[Người dùng · TUI / CLI / Tray] --> GQ[GravityQuota gq.exe]
    GQ --> P[Profile Store · NTFS cục bộ + ACL]
    GQ --> A[Subprocess agy CLI chính thức]
    A --> G[Google OAuth & Antigravity Quota]
    P --> H[SQLite History cục bộ & Export]
    GQ --> T[Windows System Tray & Toast Alerts]
```

Xem [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) để biết chi tiết từng package, bộ lập lịch làm mới và quy trình build website `site/`.

## Số liệu hiệu suất đo kiểm

Đo cục bộ trên Windows 11 (`x64`), Intel Core i5-11400H, Go `1.27.5` (kịch bản mock/nhàn rỗi — không phải cam kết SLO từ nhà cung cấp):

| Hạng mục | Kết quả ghi nhận | Phạm vi |
| --- | --- | --- |
| RAM khi TUI nhàn rỗi | `19.6–20.9 MB` working set | Store rỗng, 3 cửa sổ quan sát 60s |
| Dựng khung TUI (500 profile) | `0.76 ms/frame` | Stress test giả lập, terminal `120×40` |
| Khởi động CLI (`gq version`) | `29.5 ms` trung vị (`p95 50.8 ms`) | 30 lần chạy trực tiếp, redirect stdout/stderr |
| Kiểm tra lịch (500 profile) | `70.41 µs/tick` | `12 KB/tick`, mock scheduler harness |

Chi tiết phương pháp đo và giới hạn xem tại [docs/audit/PERFORMANCE_REPORT.md](docs/audit/PERFORMANCE_REPORT.md) và [docs/audit/ANALYTICS_PERFORMANCE_REPORT.md](docs/audit/ANALYTICS_PERFORMANCE_REPORT.md).

## Cấu trúc dự án

```text
gravity-quota/
├── cmd/
│   ├── gq/                 Điểm vào CLI và TUI
│   ├── notices/            Công cụ sinh thông báo giấy phép bên thứ ba
│   └── release/            Công cụ sinh metadata và Windows VERSIONINFO
├── internal/
│   ├── agy/                Tích hợp Antigravity CLI chính thức (OAuth, probe, Job Object)
│   ├── alerts/             Đánh giá chuyển trạng thái, chống spam, Windows Toast
│   ├── analytics/          Tính metrics, mốc reset, dự báo và xuất CSV/JSON
│   ├── buildinfo/          Thông tin định danh sản phẩm và bản dựng tập trung
│   ├── dashboard/          Giao diện Bubble Tea TUI và bộ lập lịch Adaptive
│   ├── history/            Lưu trữ SQLite cục bộ và helper xuất tệp
│   ├── profiles/           Quản lý profile, cách ly NTFS ACL, khóa và cache
│   ├── release/            Metadata bản phát hành và kiểm tra icon
│   └── tray/               Windows System Tray và icon trạng thái động
├── scripts/                Script build, cài đặt, xác minh và kiểm thử Windows
├── site/                   Website song ngữ Astro + Tailwind & PWA (gq.phodev.xyz)
└── docs/                   Kiến trúc, tham chiếu CLI, analytics, audit và tài nguyên
```

## Tài liệu

- **Người dùng & Developer:** [Tham chiếu CLI](docs/CLI_REFERENCE.md) · [Kiến trúc](docs/ARCHITECTURE.md) · [Quản trị nội dung website](docs/CONTENT_GOVERNANCE.md)
- **Analytics & Lưu trữ:** [Kiến trúc Analytics](docs/analytics/ARCHITECTURE.md) · [Chỉ số](docs/analytics/ANALYTICS_METRICS.md) · [Schema DB](docs/analytics/DATABASE_SCHEMA.md) · [Retention](docs/analytics/DATA_RETENTION.md) · [Quyền riêng tư](docs/analytics/PRIVACY.md)
- **Audit & Nghiên cứu:** [Security Audit](docs/audit/SECURITY_AUDIT.md) · [Threat Model](docs/audit/THREAT_MODEL.md) · [Performance Report](docs/audit/PERFORMANCE_REPORT.md) · [Known Issues](docs/audit/KNOWN_ISSUES.md) · [Research Notes](docs/research.md)
- **Cộng đồng:** [Changelog](CHANGELOG.md) · [Đóng góp](CONTRIBUTING.md) · [Bảo mật](SECURITY.md) · [Quy tắc ứng xử](CODE_OF_CONDUCT.md) · [Hỗ trợ](SUPPORT.md)

## Giới hạn hiện tại

- **Chỉ hỗ trợ Windows x64:** Cơ chế tách phiên, System Tray và Toast gắn với Windows; chưa hỗ trợ macOS/Linux.
- **File thực thi chưa ký số:** `gq.exe` chưa có chứng chỉ Authenticode, và icon `.ico` riêng cho `.exe` vẫn chờ chủ dự án phê duyệt ([ICON_REQUIREMENTS.md](docs/assets/ICON_REQUIREMENTS.md)).
- **Tín hiệu định danh từ provider (`GQ-SEC-005`):** Ràng buộc tài khoản hiện đọc từ thông điệp log nội bộ của `agy` (fail-closed nếu bản `agy` mới đổi định dạng).
- **Đơn vị & dự báo Analytics:** Lịch sử chỉ ghi khi làm mới trực tiếp thành công và đo theo **điểm phần trăm (pp)**, không phải số token; dự báo chỉ mang tính tham khảo.
- **Phạm vi cách ly hệ thống tệp:** NTFS ACL bảo vệ ở ranh giới tài khoản Windows, không phải mã hóa toàn ổ đĩa chống quản trị viên máy hoặc malware chạy cùng user.

## Đóng góp & Hỗ trợ

Chào đón mọi đóng góp, báo lỗi và cải thiện tài liệu! Vui lòng xem [CONTRIBUTING.md](CONTRIBUTING.md) và [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md) trước khi mở pull request. Khi cần trợ giúp, xem [SUPPORT.md](SUPPORT.md).

## Bảo mật

Vui lòng báo cáo lỗ hổng bảo mật riêng tư thay vì mở issue công khai. Xem chi tiết tại [SECURITY.md](SECURITY.md).

## Ghi nhận

GravityQuota sử dụng các thư viện mã nguồn mở gồm [Cobra](https://github.com/spf13/cobra), [Bubble Tea](https://github.com/charmbracelet/bubbletea), [Lip Gloss](https://github.com/charmbracelet/lipgloss), [Bubbles](https://github.com/charmbracelet/bubbles), [Catppuccin](https://github.com/catppuccin/go) và [modernc.org/sqlite](https://gitlab.com/cznic/sqlite). Xem đầy đủ tại [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).

## Giấy phép

Phát hành theo [Giấy phép MIT](LICENSE) · Copyright © 2026 **phohoccode**.

GravityQuota là dự án mã nguồn mở độc lập và **không** liên kết, được xác nhận hay tài trợ bởi Google.
