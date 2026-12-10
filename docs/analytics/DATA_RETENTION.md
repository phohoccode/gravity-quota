# Retention và lifecycle

Cấu hình cũ mặc định **History disabled**. Chỉ private root vừa tạo có default enabled; cấu hình được lưu ngay khi tải lần đầu. Retention mặc định 30 ngày. Người dùng chọn 7/30/90/180/365 hoặc chủ động `--retention 0` cho unlimited.

JSON settings dùng `enabled`, `retention_days`, `default_range`, `forecast`; `default_range` là integer nanoseconds (24h = 86400000000000). CLI nhận duration dễ đọc qua `--default-range 24h`; setting này chọn range mặc định cho TUI, còn CLI history/analytics có `--range` riêng.

Automatic cleanup chạy sau write thành công, tối đa một lần mỗi ngày trong collector, context 2 giây. Xóa tối đa 1.000 observations mỗi transaction, tối đa 1.000 batches mỗi invocation. Orphan series được dọn theo batches. Nếu không hoàn tất, health message yêu cầu explicit maintenance. Hết retention không có nghĩa dữ liệu biến mất đúng từng giây; không có worker cleanup khi ứng dụng đóng.

Clock rollback hoặc shared cleanup clock cách hiện tại hơn bảy ngày sẽ dừng automatic deletion để tránh dựa vào đồng hồ không chắc chắn. Chạy `gq history maintenance --cleanup` sau khi xác nhận clock/policy để áp dụng retention. Unlimited không xóa theo tuổi. Clock checks không thay đổi OS clock.

```powershell
gq history settings --enabled=true --retention 30
gq history settings --retention 0
gq history maintenance --cleanup --check
gq history maintenance --vacuum
gq history clear work --yes
gq history clear --all --yes
gq remove work --yes --retain-history
```

Clear chỉ tác động history, không đổi credentials hoặc profile cache. Clear-all/selected có cutoff/fences chống queue cũ ghi lại. Metadata active không còn series/observations được xóa khi clear; tombstones đã rỗng giữ ID nhưng bỏ label. Default remove xóa observations/series và giữ tombstone không tên để ngăn stale writer. Archive chủ động giữ historical labels/data và không nhận writes mới. Tombstones/cutoff IDs có thể tồn tại lâu hơn retention để bảo vệ privacy fencing.

Nếu history delete/archive thành công nhưng xóa profile sau đó lỗi, CLI báo partial operation; không báo thành công toàn bộ. Export là file riêng trong `<root>/exports`, không bị retention/clear tự động xóa. Người dùng tự quản lý các bản export/backup.

SQLite DELETE, checkpoint và VACUUM **không phải forensic secure erase**, cũng không xóa backup, volume snapshots hoặc file đã copy. Không tự downsample hoặc xóa raw samples để đạt benchmark.
