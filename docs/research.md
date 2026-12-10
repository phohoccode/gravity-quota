# Nghiên cứu quota và tách phiên Antigravity

## Branding, metadata và license — 2026-12-10

Windows amd64, Go 1.27.5; giữ product version 0.2.0. Metadata tập trung trong internal/buildinfo; CLI giữ version một dòng và thêm JSON/verbose, TUI thêm copyright và About F3/Esc. Build dùng go-winres v0.3.3 để nhúng VERSIONINFO từ cùng metadata, kiểm chứng CLI/PE trong staging rồi mới thay dist/gq.exe; kèm checksum, JSON và hồ sơ license/notices. Không thay OAuth, isolation, quota/cache hoặc scheduler.

LICENSE chỉ ghi trạng thái chưa được duyệt; bản Freeware Proprietary là đề xuất chưa có hiệu lực. Third-party notices giữ nguyên license/attribution của dependency thật và build tools. go-localereader v0.0.1 thiếu LICENSE đầy đủ dù README ghi MIT; cần xác nhận upstream. Chưa có icon được chủ sở hữu duyệt nên pipeline không nhúng icon mặc định. Executable chưa ký Authenticode. Không chạy live Google trong lượt này.

Xem [BRANDING_AND_LICENSE_REPORT.md](audit/BRANDING_AND_LICENSE_REPORT.md) cho metadata thực tế, checksum, kết quả kiểm thử, số đo performance và các mục PENDING/N/A; các báo cáo trước là bằng chứng lịch sử.

## Adaptive refresh — 2026-12-10

Windows amd64, Go 1.27.5, GravityQuota 0.2.0. Thay lịch chung 5 phút bằng scheduler tập trung theo stable profile ID; Adaptive mới dùng selected 30s/background 120s/near-reset 30s/blur 300s, có jitter. Cấu hình cũ giữ Fixed Interval; thêm Manual Only và lựa chọn initial refresh. Cache TTL 15s, manual cooldown 10s/account, concurrency 2, persisted backoff 5s–5m tiếp tục do service sở hữu. Không thay runtime OAuth, isolation, ACL hoặc `agy usage --json`.

Đã audit entry points setup/watch, tick, manual selected/all, focus, selection, completion, settings, rename/remove và sign-in; scheduler chung cũ đã được gỡ. [REFRESH_SCHEDULER.md](audit/REFRESH_SCHEDULER.md) ghi chính sách và trạng thái độc lập từng profile.

MOCK: fake clock 1h/6 profiles đo Adaptive 259 calls/hour so với baseline 270; Fixed 15s/30s/60s/300s đo 1350/684/346/66. Initial calls loại khỏi phép đo; jitter/tick làm giảm tần suất. Kiểm tra scale 1/6/20/50/100/500 profile; không gọi Google để stress. Fake sleep/resume/clock jumps đạt, chưa thao tác OS thật. Windows profile-store integration kiểm tra worker concurrency/dedup/cancellation bằng mock session fixtures.

Build Windows amd64 (không phải cross-compilation), `CGO_ENABLED=0`, `scripts/build-windows.ps1`, binary `dist/gq.exe`, 9,742,336 bytes, `gq 0.2.0`. SHA-256: `38928874A58007197156C128B76C65B8FD5A01715D93BA8204D6721E857B0CF7`. Không chạy live quota/OAuth trong lượt này. Test outcomes và lần handle test thất bại có trong [TEST_REPORT.md](audit/TEST_REPORT.md).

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
| MOCK TEST | PASS | `TestHungAgyCleansUpDescendants` xác nhận descendant kết thúc qua Windows API. Handle audit sau đó phân loại được phần tăng ban đầu là Windows Go I/O completion/thread-pool worker initialization; sau warm-up, ba lô 24 lần hủy giữ nguyên handles/goroutines. Heap sau GC ở lô đo cuối tăng `5,072` bytes. |
| MOCK BENCHMARK | PASS | `go test -run '^$' -bench . -benchmem ./internal/dashboard ./internal/profiles` trên Intel Core i5-11400H. Render 32 profile mất `0,291 ms/op`, `49.555 B/op`. Đọc cache của 16 profile qua hai worker mất `9,34 ms/op`, `179.991 B/op`. |
| WINDOWS BUILD | PASS | `go vet ./...`, `scripts/build-windows.ps1`, `dist\gq.exe version`. Cài, cài lại và gỡ bằng `scripts/install-windows.ps1` trên Windows. Kiểm tra PowerShell tìm đúng `gq.exe` qua `PATH`, số mục cài bằng `1`, và `PATH` user được khôi phục đúng giá trị và kiểu registry sau khi gỡ. |

Lần kiểm tra cài lại đầu tiên trả `FAIL` do PowerShell chuyển giá trị backup rỗng thành đường dẫn không hợp lệ. Sau khi chuyển sang `[NullString]::Value`, cài lại và gỡ đạt. Điều tra handle dùng snapshot loại object từ PowerShell ngoài tiến trình, tránh làm nhiễu process đang đo: 153→159→171→171 handles qua ba lô hủy; phần tăng gồm `WaitCompletionPacket`, `Thread`, `Event`, `IRTimer`, rồi plateau. Regression làm nóng dựa trên hai lô ổn định thay cho tăng thời gian chờ. `go test`, shuffle chạy riêng và race đều đạt; một lượt shuffle chạy đồng thời với full suite không plateau trong 8 lô và được ghi nhận là lần thất bại, không bỏ qua.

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
- `go vet ./...` và `go test -race -count=1 ./...` đạt. Benchmark 32 profile tại 120 × 40 đạt khoảng 0,72 ms mỗi khung và 153 kB cấp phát mỗi lượt trên Intel Core i5-11400H. Countdown chạy cục bộ mỗi giây. Sau audit ngày 2026-12-09, chu kỳ truy vấn mặc định là 5 phút; các giá trị người dùng đã lưu được giữ nguyên.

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

## Bằng chứng live cho system audit 2026-12-09

- Windows amd64 manifest từ endpoint cập nhật Antigravity hiện trả `agy` 1.5.27, URL tải qua HTTPS trên `storage.googleapis.com` và SHA-512 dạng 128 ký tự hex. Bản cài `agy.exe` trên máy có Authenticode hợp lệ do Google LLC ký. Installer GravityQuota chỉ chấp nhận artifact host này và xác minh SHA-512 cùng phiên bản trước khi cài.
- `dist/gq.exe probe --agy <official agy.exe>` gọi `agy usage --json` thành công trong 3,403 ms, quan sát 2 nhóm, 4 bucket, `remaining_fraction` dạng number và `reset_time` dạng string. Probe chỉ lưu schema và số lượng; không ghi giá trị quota hoặc danh tính tài khoản.
- `TestLiveEmptyProfile` với `agy` 1.5.27 đạt trên Windows. Test chỉ tạo profile tạm và xác nhận file-token storage được dùng, không đọc hay thay đổi profile thật.
- `TestLiveQuotaRendersProviderFractions` chạy một refresh qua `profiles.Service` trên một profile đã liên kết. Danh tính trả về khớp binding, kết quả là `Live`, và cùng snapshot 2 nhóm/4 bucket được dựng thành hai phần trăm quota trong dashboard. Cache được cập nhật bằng đúng đường refresh của ứng dụng; không lưu raw output, tên profile hay giá trị quota trong ghi chú.
- `TestLiveMultiAccountIsolation` chạy đồng thời hai profile hiện có với binding khác nhau qua `profiles.Service.Query(force=true)`. Cả hai trả `Live`, state binding không đổi và cache/snapshot được lưu trong profile tương ứng. Chỉ dùng truy vấn quota, không gửi prompt; output không chứa email hoặc tên.
- Sau kiểm toán, client quota được chuyển từ `agy -p "/usage" --output-format json` sang lệnh chính thức `agy usage --json` (tương đương đầu ra theo tài liệu Antigravity). Giữ nguyên `--log-file` riêng tư, home/env/profile tách biệt và kiểm chứng nhận dạng. Chạy lại `TestLiveQuotaRendersProviderFractions` sau thay đổi: live refresh, account binding, hai nhóm/bốn bucket và phần trăm hiển thị đạt. [Tài liệu lệnh usage](https://antigravity.google/docs/cli/commands/usage/)
- `go test -race -count=1 ./...` đạt khi chạy riêng. Test dọn tiến trình treo theo dõi goroutine, Windows process handle và heap; thời gian chờ dọn handle được giới hạn và kiểm tra trạng thái thật.

## Final Stability Validation — 2026-12-09

- Windows 11 Home Single Language build 26300, Go 1.27.5, agy 1.5.27, GravityQuota 0.2.0. Người dùng xác nhận không có Windows VM/user phụ phù hợp và không có profile thử nghiệm tự nhiên đến hạn token; không thay đổi OS clock, mạng, token hay profile thật ngoài hai lượt quota live nêu trên.
- `TestLiveMultiAccountIsolation` là LIVE PASS cho hai binding hiện có và một đợt concurrent quota refresh. Token renewal sau expiry tự nhiên vẫn PENDING; không sửa/đọc token để ép tình huống.
- `TestAbnormalGravityQuotaExitCleansUpAgy` là MOCK PASS: tiến trình parent cô lập bị kết thúc khi agy giả lập treo; Windows Job Object dọn child. `TestLookupFailureLifecycle` kiểm tra mock offline→Stale→Live và backoff.
- `TestResetCountdownWithTimezoneAndClockChanges` là MOCK PASS cho UTC/UTC+9/UTC−8 và clock jump; thay đổi timezone/system clock thật vẫn PENDING.
- Đo CLI `gq.exe version` qua 30 process start trực tiếp: median 29.47 ms, p95 50.80 ms, min 24.79 ms, max 60.70 ms. TUI Windows PTY không account: working set 19.6–20.9 MB, peak 20.0 MiB; CPU 0.625, 0.859, 0.734 giây trong ba cửa sổ 60 giây. Handle count 165→172→182→182; lần tăng ban đầu có cùng nhóm object I/O worker như test, không tăng ở cửa sổ cuối.
- Mock soak 24h chạy từ `%TEMP%\gravityquota-mock-soak-retry-20261209`, dùng profile tạm, refresh mỗi 5 phút, render mỗi 10 giây, mẫu resource mỗi phút và outage mock dự kiến giờ 1–2. Lượt đầu bị timeout harness 10 phút nên loại; lượt mới tăng test timeout lên 25h. Mốc 15m đạt lúc `2026-12-09T16:19:20Z`: status Live, 3 refreshes, 90 frames. Tại elapsed 38m: 39 mẫu, 7 refreshes, 228 frames, 2 goroutines, 9 provider calls, cache 364 bytes, max render 3.86 ms, heap 0.75–3.30 MiB; working set sau phút đầu dao động 32.9–55.4 MiB do Windows trim, peak 55.5 MiB, handles 154 ổn định từ phút 16 đến 38. Mốc 1h/6h/24h và outage còn PENDING cho đến khi có telemetry đủ thời gian.
- Build mới `dist\gq.exe`: Windows amd64, Go 1.27.5, `gq 0.2.0`, 9,698,304 bytes, SHA-256 `304D5E2C88F88193743A75B475CF1BDC8464033984A8483F2B3AB9A53DB61069`.

- Bản `dist/gq.exe` cuối sau audit chạy `refresh --json` trên một profile đã bind: status Live, 2 nhóm/bốn bucket; lệnh kiểm tra chỉ in trạng thái và số nhóm/bucket, không ghi profile name hay giá trị quota vào log.
- `TestConcurrentForcedQueriesCoalesce` xác nhận hai forced refresh trùng cùng profile chỉ gọi mock provider một lần; request đang chờ khóa dùng snapshot vừa cập nhật. Default refresh mới là 5 phút; interval đã lưu được giữ nguyên.

## Căn cột quota trên Windows Terminal

Ngày 2026-12-09, kiểm tra `gq 0.2.0` build Windows amd64 bằng Go 1.27.5 trên Windows Terminal 1.25.3131.0. Luồng cũ căn phải cả cụm thanh, phần trăm và reset theo chiều dài nội dung từng hàng. Khi reset thiếu hoặc countdown đổi số chữ số, vị trí bắt đầu của thanh và phần trăm thay đổi.

Quota Panel tính một lưới năm cột từ chiều rộng bên trong khung. Mọi nhóm dùng chung các độ rộng này. Cột Remaining căn phải, hai cột reset căn trái và có dấu gạch ngang khi thiếu thời gian reset. Mỗi thanh chiếm một vùng cố định, với một dòng đệm giữa các hàng quota. Khi vùng quota hẹp, thông tin reset chuyển xuống dòng phụ của mọi hàng. Cắt nhãn và đo cột theo số ô hiển thị Unicode và ANSI.

- `go test -count=1 ./...` và `go vet ./...` đạt trên Windows. Test căn cột kiểm tra nhiều nhóm, nhãn Unicode dài, `2.5%`, `50.0%`, `100.0%`, reset thiếu và countdown đổi độ dài. Test cũng kiểm tra chế độ reset xuống dòng ở 62 × 24.
- Chụp trực tiếp `dist\gq.exe` trong Windows Terminal với dữ liệu quota giả lập. Console báo đúng 80 × 24, 100 × 30, 120 × 40 và 160 × 50. Ảnh lưu cục bộ trong `dist\validation\quota-grid`. Lượt 160 × 50 dùng Windows Terminal Portable cùng phiên bản và phông 10 pt để vừa màn hình. [Windows Terminal Portable](https://learn.microsoft.com/en-us/windows/terminal/distributions#windows-terminal-portable)

## Quota History & Analytics 0.4.0 preview — 2026-12-10

Tiếp tục theo yêu cầu người dùng từ `docs/analytics/IMPLEMENTATION_HANDOFF.md`. Go 1.27.5 windows/amd64; modernc.org/sqlite v1.64.0 (Go requirement 1.26). Đây là native Windows build/mock/synthetic validation, không phải cross-compilation hoặc live Google verification. Không chạy OAuth/usage trên tài khoản thật trong lượt này.

- Đã nối collector chỉ sau verified Live + successful cache/sign-in commit; giữ provider command `agy usage --json`, không thêm scheduler/provider client. Cấu hình cũ mặc định disabled; root mới enabled, retention mặc định 30 ngày. DB/export dưới private root hiện hữu, không lưu binding/session stamp/token/raw output.
- Đã sửa busy coordination bằng cách reserve SQLite writer trước profile lease; kiểm tra setting chung trước commit; remote clear epoch tự phục hồi và bỏ queue cũ; close có deadline; metadata được lọc và validate; explicit sign-in đổi generation nhưng verified token metadata refresh giữ generation; retention dọn orphan series và cập nhật clock marker khi explicit cleanup; forecast xử lý disabled/past reset/clock rollback; checkpoint busy không báo thành công.
- TUI F4 có bốn modes và cached render; CLI history/analytics không cần agy, JSON snake_case, nullable metrics, private atomic CSV/JSON exports và explicit truncation. Layout/mock tests đạt ở 80×24, 100×30, 120×40, 160×50 và 32×12; golden cập nhật sau review version/footer.
- `go test -count=1 ./...` PASS. Full `go test -race -p 1 -count=1 ./...` PASS với CGO=1/LLVM MinGW chỉ trong shell kiểm tra; release vẫn CGO=0. Vet, Staticcheck, module verify/tidy-diff và govulncheck PASS (`No vulnerabilities found`). CSV formula fuzz 5s đạt 172.518 executions. Các failure simulations dùng temp files/mocks, không áp lên data directory thật.
- Full shuffle có một FAIL ở Windows handles (159→165→171→172 sau warm-up), goroutines giữ 3. Rerun test riêng PASS ở 165→165; rerun toàn suite với cùng seed 1796873897751675000 và `-p 1` PASS. Giữ handle stability INCONCLUSIVE, không nới assertion hoặc gọi đó là leak clearance. Một lượt race trước timeout ACP fixture 2s; tăng non-hung fixture budget 5s, hung scenario vẫn 2s. Một lượt race đang chạy bị source-edit/import-config failure; không tính hai lượt đó là PASS.
- Synthetic capacity 10k/100k/1M/5M samples PASS. 5M có 445.890.560 bytes, 100 profiles/20 buckets; SQL bulk load không đo production collector. Open + quick_check trước fix mất 3,212s, vượt collector context 3s; sau bỏ startup full scan, Open xác minh schema trong 3,81ms dưới context 3s. Full integrity check vẫn ở maintenance. Stats toàn DB có thể 6,05s; một-series analytics 69,88ms, export 70,46ms; đây không phải export toàn bộ 5M rows. Chi tiết/môi trường/tải/giới hạn ở performance report.
- Mock soak 15m có collector, History queries và bốn chart renders PASS: 900,04s, 2 scheduled refreshes, 90 frames, 4 mock provider calls, max dashboard View 3,4382ms. Handle snapshots khoảng 160→176 chưa có attribution/plateau; 1h/6h/24h Analytics soak vẫn PENDING. Script `scripts/run-mock-soak.ps1` đã dùng History/chart path, có thể chạy các duration này trong temp profile.
- `scripts/build-windows.ps1 -Channel preview` tạo và validate native artifact 0.4.0: `dist/gq.exe` 14.077.440 bytes, SHA-256 `8426dbc4c9090a0cac642f036204d6b9dadfe0b5ca691aba12b126fe2cf30be9`, build date 2026-12-10T03:41:17Z, commit a31aae0-dirty. PE/CLI metadata và ZIP executable hash khớp; baseline gq-before-analytics.exe giữ nguyên hash E57565A95D080A1AFEBAEC319D22815E2005D6221CA0F24256C47DB66FB4DAD3. 30 lần CLI version: median 17,72ms, p95 20,79ms; không đại diện TUI/DB startup.
- Không đổi LICENSE; license dự án, approved icon, Authenticode và upstream go-localereader notice gap vẫn chưa được giải quyết. Notices regenerate có SQLite/transitives; giữ nguyên upstream license text, kể cả một trailing space mà diff-check báo. Không commit/push hoặc publish lên dịch vụ ngoài. Chưa Production Stable.

Xem `docs/audit/QUOTA_HISTORY_ANALYTICS_REPORT.md`, `ANALYTICS_AUDIT.md`, `ANALYTICS_PERFORMANCE_REPORT.md` và năm tài liệu thiết kế trong `docs/analytics/` để biết contract, commands và các mục còn PENDING/INCONCLUSIVE.

## Analytics readability follow-up — 2026-12-10

Sau phản hồi ảnh màn hình khó đọc khi mới có hai observations, tách renderer sang `internal/dashboard/analytics_view.go`. Selector xếp cùng phía, range hiển thị 1h/6h/24h/7d/30d/90d, focus có dấu >, metrics chia cột khi đủ chỗ và frame co theo nội dung. Ít hơn ba observations hoặc chỉ một chart bin hiện summary + latest-observed meter + hướng dẫn thay vì chart gần trống. Chart đủ dữ liệu có trục %, lưới, ba mốc thời gian và legend; line giữa bins là visual guide, không nối qua gap/missing/reset/identity-window boundaries. Comparison có số và màu riêng. Không đổi collector, query ranges, metrics hoặc provider calls.

- Native Windows Go 1.27.5: `go test -count=1 ./...`, `go vet ./...`, Staticcheck PASS. Focused Analytics tests kiểm tra sparse 80x24/120x34, responsive/ASCII các modes, trục và cấm guide xuyên boundaries; full dashboard suite PASS. Không chạy lại capacity/long soak vì không đổi storage/analytics engine.
- Build pipeline preview với ValidateOnly PASS PE/CLI metadata. Ứng dụng `dist/gq.exe` đang được người dùng mở nên giữ process đó và lưu candidate đã validate thành `dist/gq-readable.exe`, 14.117.888 bytes, SHA-256 A02C7A4EFEEE65DED77AD442278BCB48540018C571DD2560580CB6137A7F66EC. Version vẫn 0.4.0 preview, build date 2026-12-10T03:57:37Z, git metadata 941edbd-dirty. Người dùng đóng cửa sổ cũ rồi mở executable mới để dùng UI đã sửa; không hot-reload process đang chạy.
- Preview sparse/dense trong `dist/validation/analytics-readable/` là render từ fixture synthetic, không phải ảnh chụp dữ liệu hoặc tài khoản thật. Không chạy live Google, không thay settings/history thật, chưa commit/push thay đổi follow-up này.

## Main executable rebuild, dist cleanup and chart guide — 2026-12-10

Theo yêu cầu người dùng, đưa UI readability follow-up vào bản chính `dist/gq.exe`, cập nhật README và chuẩn bị commit/push main. README giải thích từng metric, các selector/modes, sparse-state và ví dụ neutral 14 observations ở 100%, decrease 0pp, recorded coverage 24.6% của 1h. Đây là mô tả ảnh người dùng cung cấp, không phải một lượt tự chạy live Google của agent; coverage khoảng 14m46s chưa đủ mốc 15m, và quota không giảm không tạo depletion rate.

- Native Windows amd64, Go 1.27.5, version 0.4.0 preview, CGO_ENABLED=0. `scripts/build-windows.ps1 -Channel preview` PASS PE/CLI metadata và ZIP executable hash khớp. Release hash/commit chính xác nằm trong `dist/gq.exe.sha256` và `dist/buildinfo.json` của mỗi lượt; build cuối sau commit dùng clean HEAD.
- Giữ kết quả full Go tests/vet/Staticcheck PASS từ readability follow-up; không đổi thêm Go source trong bước rebuild/docs/cleanup. PowerShell cleanup script đã parse và chạy WhatIf. Chỉ xóa generated entries đã nhận diện, sau checksum validation; từ chối unknown paths/reparse points và kiểm tra toàn bộ cây nằm trong repository dist trước khi xóa. Không sửa hoặc dọn profile, credentials, history database thật.
- Đã gặp Windows file lock khi executable thử `gq-readable.exe` còn chạy. Không kết thúc cưỡng bức process; yêu cầu người dùng thoát ứng dụng, thêm preflight process check để lần dọn sau phát hiện trước khi xóa. Sau khi dọn xong, dist giữ đúng executable, checksum, ZIP, metadata, COPYRIGHT, LICENSE, license proposal và third-party notices; loại staging, previews, probe/baseline/binary thử cũ. Các đường dẫn artifact lịch sử trong ghi chú trước có thể không còn sau lần dọn này.
- Cleanup và bản build mới không thay trạng thái license/icon/Authenticode hoặc các giới hạn kiểm chứng trước đó. Không chạy thêm OAuth/quota live, capacity hoặc long soak cho thay đổi trình bày này.

## Analytics UX simplification and quota accuracy — 2026-12-10

Native Windows amd64, Go 1.27.5, GravityQuota 0.4.0 preview, agy 1.5.27. Audit từ provider parser, verified profile/cache và history collector đến SQLite query, Analytics/Forecast Engine, selectors, chart, export/settings và keyboard/layout. Triển khai trực tiếp trên engine hiện có; không thêm dependency, provider request path hoặc refresh scheduler. Không sửa authentication, schema DB hay observation gốc.

- Main Analytics có filters gọn, ba KPI Remaining quota / Quota used / Resets in, minimal line chart, estimate ngắn và Last updated. D mở Data Details; ? mở Help, Esc quay lại. Samples/coverage/gaps/missing/resets/range/forecast basis nằm trong Details. Help giải thích Quota used chỉ là observed decrease theo pp, không phải tổng usage hoặc token. NO_COLOR giữ Unicode khi ASCII chưa bật.
- Renderer dùng timestamp thực của first/last/min/max, trục x cùng thang width-1, lưới nhẹ 100/50/0 khi đủ hàng, line màu rõ và điểm cuối. Không nối qua gap/reset/identity/window/missing; không dựng vertical envelope xuyên boundary trong một bin. Giữ cực trị khi nhiều mẫu cùng cột, không stride-sample mất spike. Nil không trở thành quota 0%; giá trị gần 100% dùng formatter của Accounts (>99.9% thay vì làm tròn thành 100.0%).
- Không tìm thấy parser/default tự sinh 100%. LIVE PASS: một refresh qua service đã xác minh danh tính, một tài khoản đã đăng nhập, hai nhóm. History đang enabled sẵn; mẫu do chính refresh này ghi qua collector bình thường. Test kiểm tra tất cả series hiện tại trong DB thật có cùng timestamp và current fraction với snapshot, đồng thời đi qua normalization → SQLite tạm → Accounts/Analytics/chart. Không lưu danh tính, quota values, raw output hay credential vào repo; không đổi settings hoặc OAuth. Đây là bằng chứng consistency cho một tài khoản/timestamp, không phải kết luận mọi tài khoản đều đúng.
- Synthetic tests đối chiếu nhiều account/group/bucket có cùng tên; 100%, 90%, 42%, 0%, gần 100%, gần 0%, missing/disabled; decoy 100% không lẫn account. 5.000 samples giữ low/high và chart bounded. TUI tests bao gồm 4 views, 44/62/80/100/120/160 columns, terminal nhỏ có hướng dẫn, Unicode/ASCII/no-color, resize, local refresh, đổi cả 5 filters, Help/Details, export CSV, settings và clear theo account trong temp data. Chặn report cũ dưới filter mới, giữ page/focus/scroll khi async load hoàn tất, giữ chart ổn định khi refresh và ngừng estimate sau reset deadline khi chưa có data mới.
- `go fmt ./...`, full `go test -count=1 ./...`, `go vet ./...`: PASS. Full `go test -race -p 1 -count=1 ./...` PASS hai lượt với CGO=1/LLVM MinGW; sau tối ưu buffer cuối, lặp lại full regular tests/vet và focused chart/accuracy/navigation race tests: PASS. Live test opt-in `TestLiveAnalyticsPipeline`: PASS. `git diff --check`: PASS. Không tính các lần chạy bị sandbox chặn cache hoặc test expectation cũ sau đổi UI là lượt validation thành công.
- Benchmark View 120×40/200ms trước → sau: Remaining 1,577 → 0,411 ms (93.054 → 86.458 B/frame); Used 3,103 → 0,444 ms (175.305 → 109.334 B); Compare 1,986 → 0,458 ms (93.212 → 87.415 B); Timeline 1,031 → 0,283 ms (52.458 → 54.830 B). Fixture sau có last-observation timestamp; chart tối đa 15 thay vì 9 hàng. Đây là microbenchmark synthetic, không chứng nhận throughput terminal hoặc process memory. Timeline cấp phát thêm khoảng 2,4 kB/frame; không có persistent buffer/I/O mới.
- Pipeline `scripts/build-windows.ps1 -Channel preview -ValidateOnly`: PASS PE/CLI metadata. CGO_ENABLED=0, native Windows amd64, version 0.4.0 preview, build date 2026-12-10T04:53:25Z, commit ea5037df16dfee9c1a70b0a7a39f0c276862fb65-dirty. `dist/gq.exe` đang chạy nên giữ nguyên process và artifact đó, lưu bản mới ở `dist/gq-analytics.exe`, 14.166.528 bytes, SHA-256 `6e35f26b9aace0a403063ddc3bd9a3b7aded70b6839adc7685fb9463c0467c91`, kèm checksum/metadata tên riêng.
- Preview trước/sau ở `dist/validation/analytics-before/` và `analytics-after/` là console render synthetic, không phải ảnh tài khoản thật. Mục tiêu đọc trong 3–5 giây chưa được đo bằng user study. Không ép reset/outage/token expiry thật, không chạy lại long soak/capacity. Bản preview chưa có chứng nhận Production Stable. Không commit, push hoặc publish release.

Chi tiết audit, bảng trước/sau, thuật ngữ, danh sách file và giới hạn: `docs/audit/ANALYTICS_UX_REFINEMENT.md`.
