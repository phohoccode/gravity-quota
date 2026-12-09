# GravityQuota — Quota Accuracy & Data Integrity

**Ngày:** 2026-12-09 · **Môi trường:** Windows 11 Home Single Language build 26300 amd64, Go 1.27.5, GravityQuota 0.2.0, Antigravity CLI 1.5.27.  
**Trạng thái tổng:** LIVE PASS cho schema/provider hiện tại và đường parse → cache/state → TUI. **Chưa lưu raw quota values vào báo cáo** nhằm tránh đưa dữ liệu tài khoản vào repository.

## Pipeline được xác minh

```text
agy usage --json
  → capped stdout + private diagnostic pipe
  → parseQuota (status, command name, groups, buckets, fraction/count/reset)
  → profile identity/session stamp check
  → State snapshot/cache
  → profiles.Result (Live/Cached/Stale/Unavailable)
  → quotaGrid / percentage / reset countdown
```

Tài liệu Antigravity nêu `agy usage --json` là lệnh shell không mở interactive TUI từ v1.5.22 trở lên và trả cùng output với `/usage`. Bản live dùng audit là agy 1.5.27. GravityQuota trước audit gọi `agy -p "/usage"`; đổi sang subcommand chính thức và chạy lại live test thành công. [Tài liệu provider](https://antigravity.google/docs/cli/commands/usage/)

## Bằng chứng live

| Kiểm tra | Trạng thái | Bằng chứng |
|---|---|---|
| `agy usage --json` | LIVE PASS | `gq probe --agy <agy>` gọi lệnh trong 3,403 ms; exit thành công; schema nhận diện 2 nhóm, 4 bucket, `remaining_fraction` là number và `reset_time` là string. Probe chỉ giữ tên field, JSON type và số lượng. |
| Parser, identity binding, cache, display | LIVE PASS | `TestLiveQuotaRendersProviderFractions` sau đổi command chạy `profiles.Service.Query(force=true)`, yêu cầu status Live và snapshot; service identity khớp profile binding; cùng fractions được render thành đúng phần trăm trên dashboard. Snapshot có 2 nhóm/4 bucket. Cache profile chọn được cập nhật theo refresh bình thường. |
| Final `dist/gq.exe refresh <profile> --json` | LIVE PASS | Chạy binary build cuối trên một profile đã bind; status `live`, 2 nhóm/4 bucket, profile selection hợp lệ. Output quota được giữ trong tiến trình PowerShell và không in raw values ra log. |
| Profile rỗng | LIVE PASS | `TestLiveEmptyProfile` với agy 1.5.27 xác minh file-token mode trước login, không mượn session host; query trả trạng thái cần xác thực. Test dùng profile tạm, không sửa profile thật. |
| Danh tính nhiều profile | LIVE PASS | `TestLiveMultiAccountIsolation` refresh đồng thời hai profile có account binding khác nhau. Hai phản hồi đều `Live`; binding, snapshot và cache vẫn gắn với profile tương ứng. Chỉ quan sát fingerprint đã băm, không ghi email hay tên profile. |

## Chính xác dữ liệu và missing data

- `remaining_fraction` được đọc trực tiếp, kiểm tra trong `[0,1]` và hiển thị bằng `fraction × 100`, một chữ số thập phân. Các trường hợp test: `0 → 0.0%`, `0.1% → 0.1%`, `1% → 1.0%`, `2.5%`, `50%`, `99.9%`, `100%`; NaN/ngoài miền hiển thị Unavailable hoặc bị parser từ chối.
- Không tự suy đoán quota: thiếu fraction có thể hiển thị count nếu provider trả count, Disabled/Exhausted nếu có cờ tương ứng, còn lại là Unavailable. `nil` không bị chuyển thành `0%`.
- Model group/bucket được lặp động theo response; không có tên model hoặc giới hạn weekly/five-hour hardcode trong parser. Count-only quota không được render thành percentage.
- Reset được parse bằng RFC3339Nano, giữ instant/timezone offset, hiển thị local time và countdown theo clock cục bộ. Reset null/missing/empty dùng placeholder `—`; không tạo thời gian giả.
- JSON sai envelope/schema, status khác SUCCESS, command không phải usage, fraction `<0`/`>1`, count âm, reset không parse được hoặc output vượt hạn mức đều fail closed. Fuzz target kiểm tra parser, labels/control chars và profile name/path.
- Dữ liệu Live/Cached/Stale/Unavailable phân loại theo snapshot, session stamp, TTL và lỗi gần nhất. Stale chỉ dùng snapshot cùng binding/session stamp; account changed/auth revoked không được coi là Live.

## Kiểm thử mock và giới hạn

| Dạng | Trạng thái | Ghi chú |
|---|---|---|
| Boundary percent, rounding, NaN | MOCK PASS | `internal/dashboard/quota_view_test.go`, `dashboard_test.go`. |
| Null/missing/reset/count/invalid schema | MOCK PASS | Parser/fuzz seeds và parser validation; live sample có reset field dạng string ở một số bucket, missing được kiểm tra bằng unit test. |
| ANSI/control/format labels | MOCK PASS | `FuzzCleanLabel` và `FuzzParseQuota`; fuzz 20 giây mỗi target đã đạt. |
| Raw-to-render | LIVE PASS trong bộ nhớ | So sánh fraction parsed từ response live với string percentage render. Giá trị thô không được ghi ra report; không lưu bản raw độc lập hoặc checksum từng giá trị để tái kiểm toán. |
| Weekly/Five Hour semantics giữa nhiều tài khoản/chu kỳ | PENDING | Tên/window được giữ theo provider; audit này không đối chiếu nhiều chu kỳ reset hay tất cả loại account. |
| Thay đổi schema trong tương lai | PENDING | Probe và fail-closed parser cho phép phát hiện, nhưng chưa có canary nhiều phiên bản. |

## Kết luận

Với agy 1.5.27 và hai profile live đã kiểm tra trong một đợt refresh, quota fraction không bị biến đổi trước khi hiển thị, identity binding khớp, và cache được cập nhật qua service path thông thường. Đây không xác nhận mọi model/account/provider rollout, các chu kỳ quota khác hoặc timezone/system-clock mutation của hệ điều hành.
