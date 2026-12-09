# GravityQuota — Threat Model

**Ngày:** 2026-12-09 · **Môi trường kiểm tra:** Windows 11 Home Single Language build 26300 amd64, Go 1.27.5, GravityQuota 0.2.0, agy 1.5.27 · **Công cụ scan:** Gitleaks 8.30.1, govulncheck 1.10.0.  
**Phạm vi:** ứng dụng CLI/TUI local-first trên Windows; đọc quota qua binary Antigravity CLI; OAuth và token persistence thuộc runtime chính thức `agy`.

## Assets

| Tài sản | Vị trí / chủ sở hữu | Mức nhạy cảm |
|---|---|---|
| OAuth session/token | Profile riêng dưới `%LOCALAPPDATA%\GravityQuota`; được agy tạo/quản lý | Cao |
| Google identity binding | `gq-state.json`, hash lowercase email | Cao; pseudonym vẫn có thể dò |
| Snapshot quota/reset | `gq-state.json` và cache runtime | Trung bình |
| Profile name/settings | Thư mục dữ liệu GravityQuota | Thấp đến trung bình |
| Executable agy | Bản cài user-local Google hoặc đường dẫn `--agy` tường minh | Cao: đọc được session profile khi được chạy |
| Terminal output | Windows Terminal/console của người dùng | Trung bình; dữ liệu provider/profile không tin cậy |

## Ranh giới tin cậy

```text
Windows user + SYSTEM ACL
  └─ GravityQuota
      ├─ profile staging/session/cache riêng
      ├─ agy chính thức (subprocess, env/home riêng, context/job giới hạn)
      │   ├─ Google OAuth/browser
      │   └─ Google quota service qua cơ chế agy
      └─ terminal (provider labels được làm sạch trước render)
```

GravityQuota tin tưởng user hiện tại, Windows kernel/ACL, binary agy được chọn, TLS và kết quả agy. Terminal output, JSON, profile labels, manifest và sự tồn tại của file profile được kiểm tra như input có thể lỗi. Không có service backend GravityQuota hoặc API proxy.

## Threats và mitigations

| Threat | Tác động | Mitigation hiện có | Residual |
|---|---|---|---|
| `agy.exe` giả mạo nằm trước trong PATH | Đọc profile session, giả quota | Windows default tìm bản cài ở `%LOCALAPPDATA%\agy\bin\agy.exe`; explicit absolute `--agy`; test PATH shadow | Custom executable được người dùng chọn vẫn là trust decision của họ. |
| Profile khác đọc session/cache | Cross-account disclosure | DACL chỉ user + SYSTEM, protected ACL, thư mục/profile locks, check path/reparse/hardlink | Chưa thử từ một Windows account thứ hai. Malware cùng user có thể đọc dữ liệu user. |
| Host credentials/env lọt sang profile | Identity/quota contamination | HOME/USERPROFILE/GEMINI/XDG/AGY/GOOGLE/SSH vars bị loại rồi dựng lại env profile; file token storage ép buộc | Env còn các biến hệ thống khác; không có kiểm thử mọi plugin/thành phần agy. |
| JSON schema đổi/invalid | Sai quota hoặc crash | Envelope/schema validate, bounds, timestamp parse, capped output; fail closed `ErrSchema`; fuzz parser | Chưa có lịch sử dài hạn nhiều phiên bản provider. |
| Nhãn provider/profile chứa ANSI/OSC/control | Terminal spoofing hoặc điều khiển terminal | Profile grammar giới hạn; clean label loại control/format rune; fuzz test | Unicode lookalike không hoàn toàn được chuẩn hóa; tên profile ASCII tránh spoof trong tên do user đặt. |
| Profile path traversal/junction/hard link | Xóa/ghi file ngoài root | Profile name grammar, local NTFS, path checks, reject reparse points, hard links, protected parent | Chưa chạy fuzz property cho toàn bộ Win32 path namespace hoặc multi-user race lab. |
| OAuth mới không khớp binding | Ghi đè tài khoản hợp lệ hoặc trộn quota | Login staging, identity compare trước publish, rollback backup; test account mismatch | Identity diagnostic signal chưa phải API provider ổn định; xem GQ-SEC-005. |
| agy hang/orphan process hoặc GravityQuota bị kill | Tốn tài nguyên, terminal/session treo | Context timeout/cancel, `WaitDelay`, Windows Job Object `KILL_ON_JOB_CLOSE`, output cap; test mock giết parent GravityQuota và xác nhận agy child dừng | Soak 24 giờ đang chạy; chưa thử mọi cách agy con detaches hoặc Sleep/Resume thật. |
| Installer manifest/redirect bị đổi | Binary ngoài nguồn tin cậy | HTTPS allowlist, host-bound redirects, SHA-512/version verify | Phụ thuộc TLS/DNS/Google hosting; không có reproducible source build của agy. |
| Quota polling quá thường | Tải provider không cần thiết | Default 5 phút; user interval settings giữ nguyên; countdown local; query cache TTL; retry exponential capped 5m; concurrency default 2 | Không đo request frequency bằng live instrumentation nhiều giờ; agy không expose Retry-After cho client này. |
| Secret bị commit | Credential/account disclosure | `.gitignore` chỉ track source; Gitleaks history/worktree scan | History scan chỉ 6 commit local; remote history chưa tải. |

## Abuse cases nằm ngoài thiết kế

- Dùng nhiều account để chuyển qua lại nhằm vượt quota: không tự động chuyển account; mỗi profile có quota/binding riêng.
- Tạo request nội dung model: kiểm thử live chỉ gọi lệnh usage/identity; không gửi prompt tạo nội dung.
- Đọc/giải mã token để dùng ngoài runtime: GravityQuota không làm việc này.
- Gọi API quota nội bộ hoặc proxy: không có trong kiến trúc.

## Đánh giá

Threat model tập trung vào local-user boundary và provider subprocess. Quyền cùng user Windows được xem là cùng trust domain: GravityQuota không chống malware đã chạy bằng cùng user. Mức bảo vệ phù hợp với monitor local-first, với điều kiện provider identity trace tiếp tục được fail-closed và theo dõi khi agy đổi phiên bản.
