# Nghiên cứu quota và tách phiên Antigravity

## Nguồn quota đã kiểm chứng

Windows x64, NT `10.0.26300.0`, PowerShell `5.1.26100.10068`. Đọc, ghi và xóa tệp kiểm tra trong workspace thành công. Tải `agy` 1.5.27 và Go 1.27.5 vào thư mục tạm, xác minh SHA-512 của bản phát hành Antigravity và SHA-256 của Go. [Trình cài Windows của Google](https://antigravity.google/cli/install.ps1)

`agy usage --json` chạy trực tiếp trên tài khoản đang đăng nhập và trả mã thoát `0`, `status: SUCCESS`, hai nhóm và bốn bucket. `command.data.groups[]` có `name`, `description` và `buckets[]`. Bucket quan sát có `id`, `name`, `description`, `window`, `remaining_fraction` và `reset_time`. `remaining_fraction` là số. Hai trong bốn bucket có chuỗi reset dạng timestamp ISO 8601 trong lần lấy mẫu. TUI cần xử lý reset vắng mặt hoặc rỗng. Google cũng mô tả quota theo số đếm cho một số giới hạn. [Tài liệu quota](https://antigravity.google/docs/cli/commands/usage/)

`gq probe` thực thi cùng lệnh qua subprocess và báo schema từ stdout thật. Google OAuth và vòng đời credential thuộc về `agy`. Điều khoản cho phép dùng runtime nguyên bản qua giao diện được hỗ trợ. [Xác thực CLI](https://antigravity.google/docs/cli/install/) · [Điều khoản Antigravity](https://antigravity.google/terms/)

## Đối chiếu mã nguồn

| Dự án và commit | Cơ chế quan sát trong mã |
| --- | --- |
| Cockpit Tools `91381e18` | Dùng `agy usage --json` với thư mục tạm riêng và chỉ định storage dạng file. Mã ghi phiên đã có vào profile, kiểm tra danh tính từ log của `agy`, và đọc lại phiên đã được làm mới. Luồng chuyển tài khoản desktop/CLI dùng Windows Credential Manager và cập nhật mục dùng chung. [Truy vấn quota](https://github.com/jlcodes99/cockpit-tools/blob/91381e18f275ca2177691a193f7d8a3712e8a6a7/src-tauri/src/modules/antigravity_cli_quota.rs) · [Credential](https://github.com/jlcodes99/cockpit-tools/blob/91381e18f275ca2177691a193f7d8a3712e8a6a7/src-tauri/src/modules/antigravity_credential.rs) |
| Antigravity Accounts Monitor `e2677eb8` | Lưu credential theo ID tài khoản trong VS Code SecretStorage, thực hiện OAuth và làm mới token trong extension. Đường quota từ xa gọi một API nội bộ; đường cục bộ truy vấn language server. Đây là tách credential thuộc extension, không chứng minh Windows Credential Manager có thể tách phiên stock `agy`. [OAuth và lưu trữ](https://github.com/BasemNasr/antigravity-accounts-monitor/blob/e2677eb875b6385c9c4cfcfb4c26cbcbd8b94bf3/src/services/authService.ts) · [Quota](https://github.com/BasemNasr/antigravity-accounts-monitor/blob/e2677eb875b6385c9c4cfcfb4c26cbcbd8b94bf3/src/services/quotaService.ts) |

## Thử nghiệm trên cùng Windows user

Chạy `scripts/test-windows-isolation.ps1 -Agy <đường-dẫn-agy.exe>`. Script loại các biến có khả năng chuyển sang API key, ADC và SSH khỏi tiến trình con. Nó so sánh danh tính trong bộ nhớ từ log của từng lượt chạy và chỉ in kết quả trùng/khác.

| Thử nghiệm | Quan sát |
| --- | --- |
| Phiên mặc định, trước và sau phép thử profile trống | Keyring, cùng danh tính, mã thoát `0`, hai nhóm quota. |
| Hai thư mục `HOME`/`USERPROFILE`/`GEMINI_HOME` riêng ở chế độ mặc định | Cả hai dùng keyring và trả về danh tính của phiên mặc định, mã thoát `0`. Đổi thư mục riêng không cô lập keyring. |
| Hai thư mục trống chạy với `AGY_CLI_FORCE_FILE_TOKEN_STORAGE=1` | Cả hai dùng storage dạng file, thiếu phiên xác thực, mã thoát `1` và không có nhóm quota. Không tự rơi về phiên keyring đang hoạt động. |
| Người dùng đăng nhập A và B bằng OAuth trong hai tiến trình `agy` | Trong cùng Windows user, các lượt A → B → A đều dùng storage dạng file, trả mã thoát `0` và hai nhóm quota mỗi lượt. B có danh tính khác A. Lần đọc lại A trả đúng danh tính A. |
| Đọc lại phiên keyring sau phép thử A → B → A | Mã thoát `0`, hai nhóm quota, cùng danh tính với phiên keyring trước phép thử. |

Biến môi trường chọn storage dạng file được đối chiếu từ mã nguồn Cockpit Tools. Tài liệu Google mô tả keyring mặc định và chưa mô tả biến này như giao diện tương thích công khai. [Hằng số trong Cockpit Tools](https://github.com/jlcodes99/cockpit-tools/blob/91381e18f275ca2177691a193f7d8a3712e8a6a7/src-tauri/src/modules/t3code_antigravity_identity.rs#L10) · [Xác thực CLI](https://antigravity.google/docs/cli/install/)

Để lặp lại phép thử hai tài khoản, chuẩn bị thư mục riêng `A` và `B` dưới cùng một thư mục gốc ngoài repository. Với mỗi thư mục, dùng một tiến trình PowerShell riêng, đặt `HOME` và `USERPROFILE` thành đường dẫn của profile, `GEMINI_HOME` thành thư mục `.gemini` bên trong profile và `AGY_CLI_FORCE_FILE_TOKEN_STORAGE=1`. Khởi chạy `agy` nguyên bản và đăng nhập bằng tài khoản tương ứng. Sau đó chạy từ PowerShell thông thường.

```powershell
.\scripts\test-windows-isolation.ps1 -Agy $agy -SignedInProfileRoot $profileRoot
```

## Quyết định triển khai

PoC xác minh được hai tài khoản trong cùng Windows user bằng storage dạng file. Keyring mặc định vẫn dùng một phiên chung. Sau PoC, dự án chọn storage dạng file do `agy` quản lý và ACL NTFS cho MVP. Với `agy` 1.5.27, hai profile mới đã hoàn tất `gq login` và lấy quota riêng trong các tiến trình mới. [Kiến trúc và kết quả kiểm thử MVP](mvp.md)

## Kiểm thử PoC

`gq probe` ghi nhận hai nhóm, bốn bucket và thời gian truy vấn 2,732 giây trong một lần chạy. `go test ./...`, `go vet ./...` và build cho `windows/amd64`, `linux/amd64`, `darwin/amd64` đã chạy thành công. Phép thử quota và OAuth chạy trên Windows. Hai đích còn lại mới được kiểm tra biên dịch.

## Phiên MVP sau khi khởi động lại Windows

Ngày 2026-12-09, mốc khởi động Windows trước và sau khi reboot lần lượt là `09:23:42.500` và `13:58:49.500` (UTC+7), theo `(Get-CimInstance Win32_OperatingSystem).LastBootUpTime`. Giữ nguyên thư mục dữ liệu của phép thử MVP và chạy `gq --data-dir <thư-mục-profile-MVP> --agy <đường-dẫn-agy.exe> doctor --live` với `gq` 0.1.0 và `agy` 1.5.27.

Cả `alpha` và `beta` qua kiểm tra ACL và liên kết tài khoản đã lưu. Lúc `14:02:06` (UTC+7), cả hai trả trạng thái `live`, mỗi profile có hai nhóm quota, và lệnh thoát với mã `0`. Hai profile lấy quota bằng phiên có sẵn, không cần đăng nhập lại.

`go test -count=1 -run '^TestLiveIsolatedAccounts$' -v ./internal/agy` cũng đạt trên chính hai profile này. Hai truy vấn song song xác nhận hai danh tính khác nhau, và lần truy vấn tiếp theo của `alpha` giữ đúng danh tính. Thư mục dữ liệu của phép thử nằm trong `%TEMP%`. Lần chạy này chưa kiểm chứng riêng việc `agy` tự làm mới access token sau khi hết hạn.

## Kiểm chứng GravityQuota 0.2.0 trên Windows

Ngày 2026-12-09, kiểm thử trên Windows amd64 với Go 1.27.5 và `agy` 1.5.27. Race detector dùng Clang 23.1.7 từ LLVM-MinGW UCRT. [Bản phát hành LLVM-MinGW](https://github.com/mstorsjo/llvm-mingw/releases/tag/20261202)

| Loại | Kết quả | Bằng chứng |
| --- | --- | --- |
| LIVE TEST | PASS | `go test -count=1 -run '^TestLiveEmptyProfile$' -v ./internal/agy` với `GQ_TEST_AGY` trỏ tới `agy` 1.5.27. Profile trống xác nhận storage dạng file và yêu cầu đăng nhập. |
| LIVE TEST | PENDING | `scripts/test-token-refresh.ps1 -Gq <gq.exe> -Agy <agy.exe> -DataDir <nguồn-MVP> -Go <go.exe>` quan sát metadata lúc `14:25:24` (UTC+7). Access token của `alpha` hết hạn lúc `14:52:15`, của `beta` lúc `14:54:36`. Tiến trình nền chờ qua cả hai mốc, yêu cầu quota mới, kiểm chứng expiry được kéo dài rồi chạy `TestLiveIsolatedAccounts`. Tệp kết quả `%TEMP%\gravityquota-refresh-evidence-20261209142523\result.txt` ghi trạng thái, timestamp và số nhóm quota. |
| LIVE TEST | PENDING | `alpha` và `beta` trong thư mục MVP vẫn là hai phiên nguồn. Migration vào thư mục dữ liệu hằng ngày sẽ được kiểm chứng riêng sau phép thử hết hạn tự nhiên. |
| MOCK TEST | PASS | `go test -count=1 ./...` và `go test -race -count=1 -v ./...`. Kiểm thử nhiều profile, giới hạn worker, hủy truy vấn, cache hỏng, profile thiếu, mất mạng, 429, access token hết hạn, refresh token hết hạn hoặc bị thu hồi, phiên sai tài khoản và exponential backoff. |
| MOCK TEST | PASS | `TestMigrationBatchVerificationAndIdempotence`, `TestInterruptedMigrationHidesPartialBatchAndRecovers` và `TestPublishFailureRollsBackWithoutOverwritingConflict`. Chạy trên NTFS thật với `agy` giả lập, kiểm tra giữ nguyên nguồn, tạo cache xác minh ở đích, rollback, khôi phục sau khi công bố dở và chạy lại. |
| MOCK TEST | PASS | Chạy `dist\gq.exe` với `agy` giả lập cho `version`, `add`, `login`, `list`, `probe`, `migrate`, `quota`, `refresh`, `doctor`, `remove`. Kiểm tra JSON, mã thoát lỗi và phạm vi xóa theo thư mục dữ liệu. Trong terminal Windows, `watch` hiển thị hai profile, countdown tự giảm, kỳ tự động dùng `cached`, phím `r` trả `live` mới và `q` thoát mã `0`. |
| MOCK TEST | PASS | `TestHungAgyCleansUpDescendants` kiểm tra tiến trình con đã kết thúc qua Windows API. Lô cuối của bài kiểm tra 24 lần hủy dưới race detector giữ `3` goroutine và `167` handle, heap sau GC tăng khoảng `86 KiB`. Đây là phép thử ngắn trên tải giả lập. |
| MOCK BENCHMARK | PASS | `go test -run '^$' -bench . -benchmem ./internal/dashboard ./internal/profiles` trên Intel Core i5-11400H. Render 32 profile mất `0,291 ms/op`, `49.555 B/op`. Đọc cache của 16 profile qua hai worker mất `9,34 ms/op`, `179.991 B/op`. |
| WINDOWS BUILD | PASS | `go vet ./...`, `scripts/build-windows.ps1`, `dist\gq.exe version`. Cài, cài lại và gỡ bằng `scripts/install-windows.ps1` trên Windows. Kiểm tra PowerShell tìm đúng `gq.exe` qua `PATH`, số mục cài bằng `1`, và `PATH` user được khôi phục đúng giá trị và kiểu registry sau khi gỡ. |

Lần kiểm tra cài lại đầu tiên trả `FAIL` do PowerShell chuyển giá trị backup rỗng thành đường dẫn không hợp lệ. Sau khi chuyển sang `[NullString]::Value`, cài lại và gỡ đạt. Lần kiểm tra tài nguyên đầu tiên ghi nhận handle tăng trong lúc Windows I/O tạo worker. Bài kiểm tra sau làm nóng I/O và đo độ ổn định qua các lô hủy. Race detector đạt ở lần chạy cuối.

### Rà soát dữ liệu xác thực

- `agy` tiếp tục quản lý OAuth và file phiên. CLI chỉ sao chép byte phiên vào thư mục tạm có ACL riêng trong migration, rồi xác minh qua `agy`. Phiên mới khi đăng nhập lại cũng được kiểm chứng trước khi thay file phiên đang dùng.
- `TestSessionRejectsHardLinksAndOpenACL` đạt trên NTFS với file phiên giả lập. Nó tạo hard link và ACL cấp quyền cho Everyone, rồi kiểm tra CLI từ chối cả hai. Thư mục dữ liệu và profile bảo vệ quyền cho Windows user hiện tại và SYSTEM. Thư mục staging ở bên trong ranh giới này.
- Chẩn đoán của `agy` qua named pipe riêng. CLI chỉ dùng fingerprint và tín hiệu xác thực, lọc lỗi nền thành thông báo có kiểm soát. Kiểm thử mock đưa dữ liệu đánh dấu riêng vào chẩn đoán và xác nhận lỗi trả về đã được lọc. Kiểm tra đặc biệt về expiry chỉ xuất metadata, giữ nguyên access token và refresh token trước phép thử.
- File phiên vẫn dùng định dạng lưu trữ nguyên bản của `agy`. Windows ACL bảo vệ trước người dùng thường khác. Tiến trình chạy cùng Windows user và quản trị viên có quyền lấy lại sở hữu nằm trong ranh giới tin cậy. Migration giữ thêm một bản phiên ở nguồn cho đến khi người dùng xác nhận đích, vì vậy chỉ dùng một bản để truy vấn sau khi chuyển.

## Kiểm chứng TUI Charm trên Windows

Ngày 2026-12-09, kiểm tra bản Windows amd64 với Go 1.27.5, Antigravity CLI 1.5.27 và Windows Terminal 1.25.3131.0. TUI dùng Bubble Tea v1.3.10, Lip Gloss v1.1.0, Bubbles v0.21.0 và Huh v0.6.0 trong cùng một vòng lặp Bubble Tea. Model điều phối màn hình và gửi tác vụ bất đồng bộ đến các dịch vụ hiện có. View dựng khung từ model. Bubbles cung cấp ô nhập, spinner, thanh quota và bảng tổng quan. Huh cung cấp trường xác nhận, mặc định chọn hủy. Khi đăng nhập, Bubble Tea nhường terminal cho Antigravity rồi nhận lại terminal sau khi lệnh kết thúc.

Khung đơn sắc được tái hiện trong Windows Terminal khi phiên thử nghiệm kế thừa `NO_COLOR=1` và `TERM=dumb`. Phép đo xác nhận console đã bật VT. Hai biến này vắng mặt trong môi trường Windows lưu ở cấp user và machine. Windows Terminal mở với môi trường được nạp lại và lệnh Open của Explorer dùng môi trường sạch đều hiển thị màu Mocha và Unicode. Renderer dùng stdout thật và áp dụng profile màu nhận diện được. Chế độ Unicode và màu có tùy chọn riêng.

- Windows Terminal chạy bản thật ở 80 × 24, 100 × 30, 120 × 40, 160 × 44 và 156 × 41 khi phóng tối đa. Màn hình thử nghiệm giới hạn yêu cầu 160 × 50 xuống 44 dòng. Test bố cục và độ rộng Unicode đạt tại đúng 160 × 50.
- Kiểm chứng bảng tổng quan, tìm kiếm, thao tác chuột, cấu hình và các trạng thái tải, trống, lỗi, thiếu Antigravity. Trên thư mục kiểm thử riêng, xác nhận tạo, đổi tên, xóa profile và lưu tùy chọn đơn sắc. Luồng đăng nhập mở menu Google OAuth thật của Antigravity.
- `dist\gq.exe refresh --json` trả trạng thái `live` và hai nhóm quota cho mỗi profile hiện có. Dữ liệu dùng để thao tác TUI trong cửa sổ kiểm thử nằm trong thư mục riêng.
- `go vet ./...` và `go test -race -count=1 ./...` đạt. Benchmark 32 profile tại 120 × 40 đạt khoảng 0,72 ms mỗi khung và 153 kB cấp phát mỗi lượt trên Intel Core i5-11400H. Countdown chạy cục bộ mỗi giây và chu kỳ truy vấn mặc định là 60 giây.

## Vòng đời Google OAuth trong dashboard

Ngày 2026-12-09, kiểm tra `gq 0.2.0` trên Windows amd64 với `agy 1.5.27`, Go 1.27.5 và Bubble Tea v1.3.10.

- Luồng cũ dùng `tea.Exec` với một wrapper bỏ qua ba stream do Bubble Tea cấp. Wrapper chạy `agy` trần với `os.Stdin`, `os.Stdout` và `os.Stderr`. Runtime mở onboarding và tiếp tục chạy phiên coding agent sau callback Google. GravityQuota đợi `cmd.Run()` kết thúc rồi mới xác minh phiên và trả kết quả cho Bubble Tea. Callback OAuth vì thế không kích hoạt khôi phục dashboard.
- Bubble Tea v1.3.10 dừng renderer và input reader, rời alternate screen, tắt mouse tracking và trả console mode khi `ReleaseTerminal` chạy. `RestoreTerminal` khởi tạo lại input/raw mode, alternate screen và phát hiện resize sau khi lệnh thoát. Phiên bản này không bật lại mouse tracking trong `RestoreTerminal`. `tea.ExecProcess` dùng cùng cơ chế chờ lệnh thoát. [Mã nguồn Bubble Tea](https://github.com/charmbracelet/bubbletea/tree/v1.3.10)
- `agy --help`, `agy help acp` và handshake `initialize` trên một home thử nghiệm xác nhận ACP v1 quảng bá `oauth-personal`. `agy acp --login` là luồng terminal dùng mã. Luồng dashboard gửi `authenticate` qua ACP stdio và để Antigravity mở trình duyệt, xử lý callback và lưu phiên. Sau phản hồi thành công, GravityQuota đóng stdin và đợi ACP thoát. Tiến trình ACP chạy trong Windows Job Object và có thể hủy từ dashboard hoặc theo timeout. Cách này giữ nguyên một vòng lặp Bubble Tea và quyền điều khiển console suốt phiên đăng nhập. [Antigravity ACP](https://antigravity.google/docs/ide/extensions/acp/#authentication)
- Phiên đăng nhập mới được đặt trong home riêng có ACL. GravityQuota xác minh storage và danh tính qua Antigravity, sau đó lưu phiên cùng kết quả quota. Với profile đã liên kết, tài khoản mới phải khớp danh tính cũ. Khi quota lỗi sau bước xác minh, dashboard giữ snapshot cũ nếu còn tin cậy và báo lỗi quota riêng. Trình duyệt đóng mà không gửi kết quả sẽ để phiên chờ cho đến khi người dùng hủy hoặc quá hạn.
- Windows Terminal tiếp tục chạy dashboard trong tab hiện tại. GravityQuota thử kích hoạt lại cửa sổ console hoặc tab Windows Terminal nhận diện được bằng API foreground chuẩn. Windows có thể giữ trình duyệt ở foreground theo chính sách hệ điều hành. [GetConsoleWindow](https://learn.microsoft.com/en-us/windows/console/getconsolewindow) · [SetForegroundWindow](https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-setforegroundwindow)

| Phép thử | Kết quả |
| --- | --- |
| OAuth trực tiếp từ Explorer | Người dùng nhấp đúp `dist\gq.exe`, thêm profile, hoàn tất OAuth thật trên Google và xác nhận dashboard tự trở về, chọn profile vừa đăng nhập và hiện `Live` ngay. |
| Đăng nhập lại trực tiếp trong cùng dashboard | Người dùng chọn lại tài khoản Google ban đầu và xác nhận dashboard tự trở về, chọn đúng profile và hiện `Live`. |
| `go test -count=1 ./...` và `go vet ./...` | Đạt trên Windows. Fixture kiểm tra ACP thành công, hủy, timeout, thoát bất thường, phương thức thiếu, sai danh tính, giữ quota cũ sau lỗi truy vấn và trạng thái dashboard sau đăng nhập. |
| `go test -race -count=1 ./cmd/... ./internal/...` | Đạt trên Windows với LLVM MinGW. |
| `TestLiveEmptyProfile` với `GQ_TEST_AGY` trỏ tới `agy 1.5.27` | Home mới xác minh được storage riêng và không nhận phiên đăng nhập của host. |
| `go build -trimpath -ldflags '-s -w' -o dist\gq.exe ./cmd/gq` | Build Windows amd64 với `CGO_ENABLED=0`. `dist\gq.exe version` trả `gq 0.2.0`. |
| Linux amd64 và macOS amd64 | Kiểm tra biên dịch. |

## Căn cột quota trên Windows Terminal

Ngày 2026-12-09, kiểm tra `gq 0.2.0` build Windows amd64 bằng Go 1.27.5 trên Windows Terminal 1.25.3131.0. Luồng cũ căn phải cả cụm thanh, phần trăm và reset theo chiều dài nội dung từng hàng. Khi reset thiếu hoặc countdown đổi số chữ số, vị trí bắt đầu của thanh và phần trăm thay đổi.

Quota Panel tính một lưới năm cột từ chiều rộng bên trong khung. Mọi nhóm dùng chung các độ rộng này. Cột Remaining căn phải, hai cột reset căn trái và có dấu gạch ngang khi thiếu thời gian reset. Mỗi thanh chiếm một vùng cố định, với một dòng đệm giữa các hàng quota. Khi vùng quota hẹp, thông tin reset chuyển xuống dòng phụ của mọi hàng. Cắt nhãn và đo cột theo số ô hiển thị Unicode và ANSI.

- `go test -count=1 ./...` và `go vet ./...` đạt trên Windows. Test căn cột kiểm tra nhiều nhóm, nhãn Unicode dài, `2.5%`, `50.0%`, `100.0%`, reset thiếu và countdown đổi độ dài. Test cũng kiểm tra chế độ reset xuống dòng ở 62 × 24.
- Chụp trực tiếp `dist\gq.exe` trong Windows Terminal với dữ liệu quota giả lập. Console báo đúng 80 × 24, 100 × 30, 120 × 40 và 160 × 50. Ảnh lưu cục bộ trong `dist\validation\quota-grid`. Lượt 160 × 50 dùng Windows Terminal Portable cùng phiên bản và phông 10 pt để vừa màn hình. [Windows Terminal Portable](https://learn.microsoft.com/en-us/windows/terminal/distributions#windows-terminal-portable)
