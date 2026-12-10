# Quota History & Analytics — 0.4.0 preview

History là dữ liệu cục bộ, lấy từ đường Live hiện có. Không có provider client, timer thu thập, telemetry hay OAuth riêng cho Analytics.

```mermaid
flowchart LR
    A[Official agy usage --json] --> B[Verify identity and session]
    B --> C[Save profile cache]
    C --> D[Normalize quota only]
    D --> E[Bounded queue]
    E --> F[Reserve SQLite writer]
    F --> G[Check shared settings and current profile lease]
    G --> H[Atomic observation and samples commit]
    H --> I[Local streaming analytics]
    I --> J[Cached TUI report / CLI / private export]
```

`profiles.Service` chỉ gọi `History.Record` sau khi lookup Live hoặc sign-in commit thành công. Fetch trong migration staging, cache hit, stale/failure, render và countdown không ghi lịch sử. Analytics đọc snapshot lịch sử; thao tác điều hướng không tạo yêu cầu quota. Scheduler quota hiện hữu vẫn hoạt động khi màn hình Analytics mở.

`history.Manager` khởi tạo database và worker khi cần. Queue tối đa 256 observations, drain tối đa 32 mỗi lượt, flush 250 ms. Production ghi mỗi observation trong một transaction; benchmark `InsertBatch(32)` không phải throughput của collector. BUSY/LOCKED retry tối đa ba lần; mỗi attempt có context 3 giây. Queue đầy hoặc database lỗi được ghi nhận trong health counters, không thay kết quả Live.

SQLite dùng `BEGIN IMMEDIATE` trước khi lấy profile lock. Vì vậy chờ database bận không giữ profile lock. Trong transaction, writer đọc lại cấu hình, kiểm tra stable profile ID, generation, binding, session stamp và giữ profile lease đến commit. Việc ghi/flush đĩa trong commit vẫn có thể ảnh hưởng thời gian giữ lease; đây không phải bảo đảm latency tuyệt đối khi đĩa treo. Các thao tác lifecycle không lấy database lock trong profile lock để tránh đảo thứ tự khóa.

Open xác minh schema và metadata, không quét toàn bộ database. Sau khi số đo 5M cho thấy `quick_check` vượt context collector, full integrity scan được giữ ở explicit `history maintenance --check`. Lỗi schema/read không làm ứng dụng tự thay hoặc xóa database. Checkpoint maintenance đọc busy result và báo lỗi nếu chưa hoàn tất.

Explicit sign-in tạo generation mới. Refresh với cùng identity đã xác minh giữ generation khi runtime đổi metadata token. Observation chờ từ generation cũ bị từ chối; rename giữ stable ID và writer có thể tìm lại tên hiện tại. Remove mặc định tạo tombstone và xóa dữ liệu liên quan, `--retain-history` giữ dữ liệu ở trạng thái archived.

Clear có fence trong process, cutoff timestamp lưu trong database và privacy epoch khi clear-all. Writer phát hiện epoch của session khác sẽ bỏ observation đang xử lý và queue cũ, nhận epoch mới rồi tiếp tục với observations tương lai. Disable từ process khác được đọc trước commit; collector đó dừng sau khi nhận thay đổi. Transaction đã qua bước kiểm tra có thể hoàn tất. Bật lại ở process khác cần mở lại collector/TUI.

TUI gửi local query có context 8 giây và generation riêng. Kết quả cũ bị bỏ khi hủy/đổi selection. `View` chỉ dùng report đã cache; tick kiểm tra written counter để nạp lại dữ liệu khi cần. Query được giới hạn 500.000 samples, report tối đa 1.000 chart bins và 512 events; export samples streaming tối đa 5.000.000 rows. Stats và maintenance nằm ngoài render/tick.

Thiết kế không có bảng aggregate/event materialized. Reset events và metrics được tính từ raw samples có thứ tự. Các giới hạn và kết quả đo nằm trong [performance report](../audit/ANALYTICS_PERFORMANCE_REPORT.md); các phần chưa kiểm chứng nằm trong [audit](../audit/ANALYTICS_AUDIT.md).
