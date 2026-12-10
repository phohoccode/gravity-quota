# Database schema v1

Database nằm tại `<private root>/data/history.db`; WAL/SHM/journal cùng thư mục được bảo vệ ACL. `modernc.org/sqlite v1.64.0` là driver pure Go; build Windows không cần CGO. Schema do `internal/history/store.go` định nghĩa; `PRAGMA user_version=1`. Migration chạy transaction, schema mới hơn bị từ chối và giữ nguyên database.

| Table | Nội dung và khóa |
|---|---|
| `metadata` | Integer values cho `privacy_epoch`, marker `cleanup_clock` khi có maintenance tự động |
| `profiles` | Stable ID, display label đã lọc, thời điểm tạo, archived/tombstone |
| `observations` | Unique observation UID, profile FK, generation, thời gian UTC nanoseconds, provider version, source `live`/`synthetic`, validation, schema version |
| `series` | Profile/generation + group key/bucket key + display labels/window; unique tuple này giữ các metadata khác nhau |
| `samples` | PK `(observation_id,series_id)`, thời gian quan sát, nullable fraction/count/reset, disabled/exhausted; cascade khi xóa observation |
| `clear_marks` | Cutoff theo profile ID hoặc `*`, ngăn observations cũ được ghi lại |

Group/bucket keys là SHA-256 của provider IDs nếu có. Fallback bao gồm label, window và ordinal để tránh gộp bucket trùng tên. Rename/reorder khi thiếu stable provider ID có thể tách series. Không thể khẳng định continuity xuyên các series đó. Display label không phải khóa định danh.

Indexes: `observations_profile_time(profile_id,observed_at,id)`, `observations_time(observed_at,id)`, `series_lookup(profile_id,group_key,bucket_key)`, `samples_series_time(series_id,observed_at,observation_id)` và các primary/unique indexes. Đọc samples theo `observed_at, observation row ID, series row ID`; không dùng thứ tự enqueue làm thứ tự thời gian.

Fraction có miền `[0,1]` hoặc SQL NULL; missing không thành 0. Mỗi observation chứa 1–4096 samples, batch API tối đa 256 observations. Production từ chối source synthetic. Các test capacity mở `AllowSynthetic` và chỉ dùng thư mục tạm.

WAL, synchronous FULL, foreign keys ON, trusted_schema OFF, busy timeout 2 giây, cache tối đa khoảng 8 MiB mỗi connection, tối đa hai connections. WAL autocheckpoint 1.000 pages và journal size limit 16 MiB không phải hard disk quota: reader dài hoặc workload lớn có thể làm WAL lớn hơn.

Transaction commit bảo vệ toàn bộ observation và samples, không bảo đảm queue chưa flush sống sót khi process crash. Duplicate UID là idempotent. Database không được mã hóa. Không tự xóa hoặc thay thế database hỏng; maintenance `--check` chạy integrity check, `--vacuum` là thao tác riêng có thể cần thêm disk space.
