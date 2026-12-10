# GravityQuota

Developed by **phohoccode** · Copyright © 2026 phohoccode.

Independent, local-first Antigravity quota monitor. Phiên đăng nhập được quản lý bởi Antigravity CLI chính thức; GravityQuota không thêm telemetry hoặc online license verification.

GravityQuota is an independent quota monitoring tool and is not affiliated with, endorsed by, or sponsored by Google.

**License:** chưa có giấy phép dự án được chủ sở hữu phê duyệt. [LICENSE](LICENSE) ghi trạng thái hiện tại; [đề xuất Freeware Proprietary](docs/legal/LICENSE_PROPOSAL.md) chưa có hiệu lực. Thành phần bên thứ ba giữ nguyên giấy phép trong [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md); còn một thiếu sót văn bản upstream cần xác nhận trước khi kết luận đủ điều kiện phân phối.

Nhấn **F3** để mở About, **Esc** để quay lại. `gq version` và `gq --version` giữ output hiện tại; dùng `gq version --json` cho metadata có schema hoặc `gq version --verbose` cho thông tin sản phẩm/build đầy đủ.

## Quota History & Analytics (0.4.0 preview)

Nhấn **F4** để xem lịch sử cục bộ: Remaining quota, Quota used, Compare accounts (tối đa 3) và Quota resets. **Tab/Shift+Tab** chọn Account / Model group / Quota type / Range / View, **Left/Right** đổi lựa chọn, **1–6** đổi khoảng thời gian, **Enter** đọc lại lịch sử cục bộ, **E** xuất CSV, **C** mở xác nhận clear, **S** mở History Settings. **D** mở Data Details, **?** mở Help; **Esc** trở lại Analytics. Data Details và Help hỗ trợ Up/Down và PgUp/PgDn.

Selector đang chọn có dấu **>**. Range hiển thị 1h/6h/24h/7d/30d/90d. Màn hình ưu tiên quota còn lại, mức giảm quan sát được, thời gian reset, biểu đồ đường, ước tính thời gian còn lại và lần cập nhật cuối. Số mẫu, coverage, gaps và cơ sở tính dự báo nằm trong Data Details. Khi chỉ có một mẫu, màn hình giải thích rằng chưa đủ lịch sử thay vì dựng biểu đồ dễ gây hiểu nhầm.

### Đọc biểu đồ Analytics

Ví dụ: chọn range **1h**, có **14 samples**, quota ở **100%**, Quota used **0.0 pp**, History coverage **24.6%**:

| Thành phần | Cách hiểu |
|---|---|
| Remaining 100.0% | Giá trị quota ở observation cuối còn fresh; chỉ áp dụng cho account/group/bucket đang chọn. |
| Quota used 0.0 pp | Chưa thấy quota giảm giữa các mẫu tương thích. Đây không phải tổng quota tiêu thụ hoặc số token; không suy ra usage trong khoảng chưa được ghi. |
| Samples 14 (D) | Có 14 mẫu trong range; không phải 14 request hay 14 phút. |
| Đường nằm ngang ở 100% | Những điểm đã ghi đều trả quota 100%. Đường nối là trend line giữa các mẫu, không phải giá trị đo liên tục. Chấm làm nổi bật điểm cuối. |
| Phần bên trái trống | Chưa có dữ liệu lịch sử ở những thời điểm đó, chẳng hạn History mới được bật; không coi phần trống là quota 0%. |
| History coverage 24.6% of 1h (D) | Tổng các khoảng quan sát tương thích khoảng 14 phút 46 giây trên cửa sổ 60 phút; không phải 24.6% quota đã dùng. |
| Recording gaps 1 (D) | Có một vùng thiếu continuity, có thể chỉ là phần đầu range trước khi bắt đầu ghi. Không tự kết luận provider bị lỗi. |
| Missing data 0 / Quota resets 0 (D) | Không có mẫu thiếu fraction và chưa thấy bằng chứng reset trong dữ liệu đang xem; không khẳng định điều xảy ra ở vùng trống. |
| Not enough history yet | Dự báo cần ít nhất 3 mẫu trải ≥15 phút trong recent window tương thích và đủ fresh. Nếu quota không giảm thì cũng không có tốc độ để dự báo lúc cạn. |

**R** đánh dấu reset boundary hoặc quota tăng, không tự khẳng định mọi lần tăng đều là reset. Data Details có evidence. Khoảng trống thể hiện thiếu dữ liệu; không nối đường qua missing, gap, reset hoặc thay đổi generation/window. Mốc giờ dùng timezone máy và timestamp quan sát thực. Khi nhiều mẫu rơi vào cùng cột, renderer giữ các cực trị; vị trí được làm tròn theo ô terminal, còn KPI giữ phần trăm chính xác như Accounts. Quota quá 10 phút chưa cập nhật hiển thị N/A và Waiting for fresh data. Cached không ghi thêm mẫu; Analytics đọc lịch sử Live đã lưu nên timestamp có thể khác Accounts.

Xem [báo cáo cải tiến Analytics UX và kiểm chứng quota](docs/audit/ANALYTICS_UX_REFINEMENT.md).

### Bật History và quản lý dữ liệu

Cài đặt cũ mặc định **History disabled**; chỉ private root mới tạo có mặc định enabled. Retention 30 ngày, có thể chủ động chọn 7/30/90/180/365 hoặc unlimited. Dữ liệu chỉ được ghi sau Live refresh đã xác minh phiên và lưu cache thành công. Không ghi từ cache/stale/failure/countdown; không có provider call hoặc scheduler thu thập riêng cho Analytics.

```powershell
gq history settings --enabled=true --retention 30
gq history work --range 7d --json
gq history series work --json
gq analytics work --range 24h --json
gq history stats --json
gq history export work --range 7d --format csv --out work-history.csv
gq history clear work --yes
gq history settings --enabled=false
```

Database nằm trong `<data-dir>/data/history.db`, exports trong `<data-dir>/exports`; không hỗ trợ xuất vào thư mục tùy ý. Overwrite phải có `--overwrite`. `--profile-id` xem được archived history; `gq remove work --yes --retain-history` chủ động giữ dữ liệu sau khi xóa profile. Mặc định remove xóa lịch sử liên quan.

Quota giảm được tính bằng **percentage points**, không suy ra tokens, prompts hoặc requests. Gaps/missing/generation/window boundaries cắt trend; không nội suy reset từ đồng hồ. Forecast là ước lượng dựa trên recent observations, có thể N/A và không phải bảo đảm. History không mã hóa database; clear là logical deletion, không forensic erase. Disable từ session khác được kiểm tra trước commit tiếp theo; commit đã qua kiểm tra có thể hoàn tất, mở lại TUI để bật lại collector đã dừng.

Xem [kiến trúc](docs/analytics/ARCHITECTURE.md), [metrics](docs/analytics/ANALYTICS_METRICS.md), [retention](docs/analytics/DATA_RETENTION.md), [privacy](docs/analytics/PRIVACY.md) và [báo cáo kiểm chứng](docs/audit/QUOTA_HISTORY_ANALYTICS_REPORT.md). Với database lớn, explicit cleanup/check có thể cần `--timeout 10m`; maintenance có thể trả lỗi sau khi đã dọn một phần và chạy lại sẽ tiếp tục.

## Refresh quota

- **R** (phím `r`): refresh account đang chọn. **Shift+R**: refresh toàn bộ account đã nạp, kể cả account bị bộ lọc ẩn.
- **Settings → Automatic refresh**: Adaptive (mặc định cho cấu hình mới), Fixed Interval hoặc Manual Only. Fixed có 15s, 30s, 1m, 2m, 5m, 10m và 15m. Initial refresh có thể bật/tắt riêng.
- Adaptive: selected 30s, background 120s, gần reset trong 2 phút 30s; khi nhận focus event mất focus từ terminal thì dùng 300s. Terminal không gửi focus event tiếp tục lịch bình thường. Jitter cộng tối đa 5% và tick 1 giây có thể làm lần gọi muộn hơn một chút.
- Cache freshness mặc định 15s, manual cooldown 10s/account, concurrency mặc định 2. Manual refresh bỏ qua TTL nhưng vẫn tôn trọng backoff và trạng thái cần đăng nhập. Lỗi tạm thời giữ quota hợp lệ trước đó.
- Last updated là lần provider trả quota thành công; Next refresh thuộc từng account. Countdown reset chỉ chạy cục bộ, không suy đoán quota đã trở về 100%.
- Settings cũ chỉ có interval được đọc thành Fixed Interval, giữ nguyên interval đã lưu. `gq watch --interval` tiếp tục dùng fixed interval; `gq refresh <profile-name>` giữ cách dùng hiện tại.

Các interval này là chính sách của GravityQuota, không phải mức tần suất được Google bảo đảm. Xem [báo cáo scheduler](docs/audit/REFRESH_SCHEDULER.md) để biết số đo mock và giới hạn kiểm chứng.

GravityQuota (`gq`) là ứng dụng terminal trên Windows để theo dõi quota còn lại và thời điểm reset của nhiều tài khoản Google Antigravity. Dashboard gom hạn mức theo nhóm model và hiển thị trạng thái dữ liệu của từng profile. Antigravity CLI quản lý đăng nhập Google và phiên của từng tài khoản.

![Dashboard GravityQuota hiển thị danh sách tài khoản, thanh quota và giờ reset trong Windows Terminal](docs/assets/dashboard-windows-terminal.png)

*Ảnh chụp GravityQuota trong Windows Terminal ở 120 × 40 với dữ liệu quota minh họa.*

## Build và chạy trên Windows

Cần Windows x64 và ổ NTFS cục bộ. Nếu đã có `gq.exe`, nhấp đúp để mở dashboard.

Để build từ mã nguồn, cài Go 1.26 trở lên rồi chạy từ thư mục gốc của dự án trong PowerShell.

```powershell
.\scripts\build-windows.ps1
.\dist\gq.exe version
.\dist\gq.exe
```

Script tạo `dist\gq.exe` cho `windows/amd64`. Nếu dùng Go portable, truyền đường dẫn đầy đủ bằng `-Go`.

Sau khi cập nhật, đóng cửa sổ GravityQuota cũ và mở lại `dist\gq.exe`; giao diện đang chạy không tự nạp mã mới. Thư mục `dist/` là output local, được Git bỏ qua. Bản build đã dọn chỉ giữ các tệp phân phối hiện tại:

```text
dist/
├── gq.exe
├── gq.exe.sha256
├── GravityQuota-windows-amd64.zip
├── buildinfo.json
├── COPYRIGHT
├── LICENSE
├── LICENSE_PROPOSAL.md
└── THIRD_PARTY_NOTICES.md
```

Staging, preview, executable thử và baseline cũ có thể được dọn sau khi bản mới đã qua kiểm tra metadata/checksum. Build script có thể tạo thêm staging cho từng lượt; các file này không phải dữ liệu History. Profile, credentials và `history.db` nằm trong data directory riêng, không thuộc lần dọn `dist/`.

```powershell
.\scripts\clean-dist.ps1 -WhatIf  # Xem danh sách sẽ dọn
.\scripts\clean-dist.ps1          # Dọn artifact đã biết, giữ bộ phân phối hiện tại
```

Script kiểm tra checksum executable trước khi dọn và từ chối directory/file không nhận diện hoặc reparse point; không xóa cả thư mục `dist/`.

Pipeline tạo VERSIONINFO và build metadata từ `internal/buildinfo`, kiểm tra executable trong staging rồi mới thay artifact trước đó. Output kèm SHA-256, `buildinfo.json`, copyright, trạng thái license, bản đề xuất và third-party notices trong `dist/` và ZIP. Version mặc định là `0.4.0`; channel mặc định `development` không chứng nhận độ ổn định. Build tools được tải lúc build, không chạy lúc dùng ứng dụng. Executable chưa được ký Authenticode.

Chưa có icon chính thức được phê duyệt. Khi có asset hợp lệ, dùng `-Icon <approved.ico>`; xem [yêu cầu icon](docs/assets/ICON_REQUIREMENTS.md). Có thể dùng `SOURCE_DATE_EPOCH` để cố định thời gian build. Không sửa tài liệu license thành giấy phép có hiệu lực trước khi chủ sở hữu phê duyệt.

```powershell
.\scripts\build-windows.ps1 -Go 'C:\Go\bin\go.exe'
```

Bạn cũng có thể build trực tiếp bằng Go để tạo `gq.exe` trong thư mục hiện tại.

```powershell
go build -o gq.exe ./cmd/gq
.\gq.exe
```

### Đăng nhập lần đầu

1. Nếu máy chưa có Antigravity CLI, chọn **Set up**, chọn **Install** rồi nhấn Enter.
2. Chọn **Add account**, đặt tên profile rồi chọn **Continue with Google**. Hoàn tất đăng nhập trong trình duyệt mà Antigravity mở.
3. GravityQuota tự xác minh tài khoản, tải quota và chọn profile vừa đăng nhập trên dashboard.

Để dùng dòng lệnh, thêm `--help` sau tên chương trình hoặc lệnh con. Chẳng hạn, với một profile đã đăng nhập, có thể lấy quota dạng JSON hoặc mở màn hình theo dõi.

```powershell
.\dist\gq.exe quota --json
.\dist\gq.exe watch
```

## Cấu trúc dự án

```text
gravity-quota/
├── cmd/gq/              Điểm vào của chương trình gq
├── internal/
│   ├── agy/             Tích hợp Antigravity CLI
│   ├── analytics/       Metrics, reset evidence và forecast từ lịch sử
│   ├── dashboard/       Giao diện terminal và hiển thị quota
│   ├── history/         SQLite observations, collector và export
│   └── profiles/        Quản lý profile, phiên và cache
├── scripts/             Build, cài đặt và kiểm thử trên Windows
└── docs/                Ghi chép kỹ thuật và ảnh giao diện
```

### Thư mục gốc và tài liệu

| Tệp | Chức năng |
| --- | --- |
| [README.md](README.md) | Giới thiệu ứng dụng, cách build và bản đồ mã nguồn. |
| [AGENTS.md](AGENTS.md) | Quy ước phát triển, kiểm thử và xử lý dữ liệu xác thực. |
| [go.mod](go.mod) | Khai báo Go module, phiên bản Go và thư viện phụ thuộc. |
| [go.sum](go.sum) | Lưu checksum dùng để xác minh các Go module phụ thuộc. |
| [.gitignore](.gitignore) | Loại thư mục đầu ra `dist/` khỏi Git. |
| [docs/mvp.md](docs/mvp.md) | Thiết kế lưu phiên riêng, cách dùng bản MVP và kết quả kiểm thử phiên. |
| [docs/research.md](docs/research.md) | Ghi lại thử nghiệm schema quota, OAuth, cách ly phiên và giao diện Windows Terminal. |
| [docs/assets/dashboard-windows-terminal.png](docs/assets/dashboard-windows-terminal.png) | Ảnh dashboard dùng trong README. |

### `cmd/gq/` · Điểm vào CLI

| Tệp | Chức năng |
| --- | --- |
| [main.go](cmd/gq/main.go) | Khai báo lệnh và cờ bằng Cobra, khởi chạy dashboard và kết nối CLI với các dịch vụ nội bộ. |
| [history.go](cmd/gq/history.go) | Local history/analytics, settings, maintenance và export, không gọi provider. |
| [launch_windows.go](cmd/gq/launch_windows.go) | Thiết lập console khi mở chương trình từ Windows Explorer. |
| [launch_other.go](cmd/gq/launch_other.go) | Cung cấp các hàm khởi chạy tương ứng để biên dịch trên hệ điều hành khác. |

### `internal/agy/` · Tích hợp Antigravity CLI

| Tệp | Chức năng |
| --- | --- |
| [client.go](internal/agy/client.go) | Tìm và kiểm tra `agy`, gọi truy vấn quota, đọc JSON và đối chiếu dấu vân tay tài khoản từ chẩn đoán của `agy`. |
| [login.go](internal/agy/login.go) | Gọi đăng nhập Google qua ACP, chờ kết quả và đóng tiến trình đăng nhập. |
| [probe.go](internal/agy/probe.go) | Kiểm tra schema quota và báo kiểu dữ liệu của các trường quan sát được. |
| [install_windows.go](internal/agy/install_windows.go) | Tải, kiểm tra checksum và cài Antigravity CLI trên Windows. |
| [install_other.go](internal/agy/install_other.go) | Báo giới hạn hỗ trợ của tính năng cài Antigravity CLI ngoài Windows. |
| [process_windows.go](internal/agy/process_windows.go) | Chạy và dọn cây tiến trình `agy` bằng Windows Job Object. |
| [process_other.go](internal/agy/process_other.go) | Dùng cơ chế tiến trình chuẩn của Go ngoài Windows. |
| [trace_windows.go](internal/agy/trace_windows.go) | Tạo named pipe riêng để nhận chẩn đoán từ `agy`. |
| [trace_other.go](internal/agy/trace_other.go) | Báo giới hạn hỗ trợ của kênh chẩn đoán profile ngoài Windows. |
| [probe_test.go](internal/agy/probe_test.go) | Kiểm tra nhận diện schema và từ chối phản hồi sai dạng. |
| [runtime_windows_test.go](internal/agy/runtime_windows_test.go) | Dùng `agy` giả lập để kiểm tra ACP, lỗi quota, timeout và dọn tiến trình. |
| [live_windows_test.go](internal/agy/live_windows_test.go) | Kiểm tra cách ly phiên với `agy` thật khi cấu hình môi trường kiểm thử. |

### `internal/dashboard/` · Giao diện terminal

| Tệp | Chức năng |
| --- | --- |
| [manage.go](internal/dashboard/manage.go) | Điều phối vòng lặp Bubble Tea, trạng thái màn hình và lịch cập nhật quota. |
| [manage_controls.go](internal/dashboard/manage_controls.go) | Xử lý bàn phím, chuột, tìm kiếm và các biểu mẫu thao tác tài khoản. |
| [manage_view.go](internal/dashboard/manage_view.go) | Dựng màn hình dashboard, danh sách tài khoản, hộp thoại và thanh trạng thái. |
| [layout.go](internal/dashboard/layout.go) | Tính kích thước các panel và sắp xếp phím tắt theo chiều rộng terminal. |
| [quota_view.go](internal/dashboard/quota_view.go) | Hiển thị lưới quota năm cột, thanh tiến độ và đồng hồ đếm ngược đến giờ reset. |
| [analytics.go](internal/dashboard/analytics.go) | Điều hướng F4, chọn series/range và nạp report local có thể hủy. |
| [analytics_view.go](internal/dashboard/analytics_view.go) | Summary khi ít dữ liệu, metrics, trục/lưới/chart và chú giải Analytics. |
| [overview.go](internal/dashboard/overview.go) | Dựng bảng tổng quan nhiều tài khoản và mức quota thấp nhất của từng profile. |
| [signin.go](internal/dashboard/signin.go) | Hiển thị tiến độ đăng nhập, xử lý hủy và chọn profile vừa xác minh. |
| [focus_windows.go](internal/dashboard/focus_windows.go) | Yêu cầu Windows đưa cửa sổ terminal trở lại foreground sau đăng nhập. |
| [focus_other.go](internal/dashboard/focus_other.go) | Cung cấp hàm tương ứng ngoài Windows. |
| [theme.go](internal/dashboard/theme.go) | Định nghĩa màu Catppuccin Mocha, khung và chế độ ASCII. |
| [dashboard.go](internal/dashboard/dashboard.go) | In quota dạng văn bản cho lệnh CLI. |
| [dashboard_test.go](internal/dashboard/dashboard_test.go) | Kiểm tra bố cục, màu, tương tác và trạng thái dashboard sau đăng nhập. |
| [quota_view_test.go](internal/dashboard/quota_view_test.go) | Kiểm tra các cột quota thẳng hàng khi đổi kích thước hoặc dữ liệu reset. |
| [testdata/dashboard-80.golden](internal/dashboard/testdata/dashboard-80.golden) | Mẫu đầu ra dùng để đối chiếu giao diện dashboard ở 80 × 24. |

### `internal/profiles/` · Profile, phiên và cache

| Tệp | Chức năng |
| --- | --- |
| [store.go](internal/profiles/store.go) | Quản lý thư mục profile, trạng thái lưu trên đĩa và thiết lập dashboard. |
| [service.go](internal/profiles/service.go) | Xác minh danh tính khi đăng nhập, truy vấn quota, cập nhật cache và lên lịch thử lại khi có lỗi. |
| [security_windows.go](internal/profiles/security_windows.go) | Kiểm tra quyền NTFS, metadata tệp và khóa giữa các tiến trình. |
| [security_other.go](internal/profiles/security_other.go) | Cung cấp các hàm thay thế báo rằng kho profile yêu cầu Windows. |
| [migration.go](internal/profiles/migration.go) | Nhập và xác minh profile từ thư mục dữ liệu GravityQuota khác. |
| [migration_journal.go](internal/profiles/migration_journal.go) | Ghi nhận tiến độ nhập profile để hoàn tất hoặc phục hồi khi bị gián đoạn. |
| [store_windows_test.go](internal/profiles/store_windows_test.go) | Kiểm tra ACL, khóa liên tiến trình, đổi tên profile và phát hiện hard link. |
| [service_windows_test.go](internal/profiles/service_windows_test.go) | Kiểm tra cache, đối chiếu tài khoản, giới hạn truy vấn đồng thời và xử lý lỗi. |
| [migration_windows_test.go](internal/profiles/migration_windows_test.go) | Kiểm tra nhập profile, phục hồi và hoàn tác khi có lỗi. |

### `scripts/` · Build và kiểm thử trên Windows

| Tệp | Chức năng |
| --- | --- |
| [build-windows.ps1](scripts/build-windows.ps1) | Build `dist\gq.exe` cho Windows x64. |
| [clean-dist.ps1](scripts/clean-dist.ps1) | Kiểm tra checksum và dọn artifact đã biết trong `dist/`, hỗ trợ `-WhatIf`. |
| [install-windows.ps1](scripts/install-windows.ps1) | Cài hoặc gỡ GravityQuota và cập nhật PATH cho người dùng hiện tại. |
| [test-windows-isolation.ps1](scripts/test-windows-isolation.ps1) | So sánh các phiên `agy` với thư mục home và cách lưu phiên khác nhau. |
| [test-token-refresh.ps1](scripts/test-token-refresh.ps1) | Theo dõi hạn phiên và kiểm tra việc Antigravity làm mới phiên khi truy vấn quota. |

Chạy bộ kiểm thử và kiểm tra tĩnh từ thư mục gốc của dự án.

```powershell
go test ./...
go vet ./...
```
