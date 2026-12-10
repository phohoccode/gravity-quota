# Privacy và giới hạn bảo vệ

History chỉ lưu stable local profile ID, display labels đã lọc, generation ngẫu nhiên, provider version, observation time, group/bucket keys, fraction/count/reset và quota flags. Không nhận token, binding, session stamp, email tài khoản, OAuth payload hoặc raw provider output. Nhãn giống email được redacted; ANSI/OSC/control được loại khi normalize và trước khi dữ liệu database được render/export. Không đặt email trong profile labels.

Database và exports dùng private root hiện hữu, local NTFS trên Windows, ACL helpers và kiểm tra reparse/hardlink cho database/sidecars. Đây là kiểm soát filesystem, không phải encryption hay bảo vệ khỏi administrator hoặc malware chạy cùng user. Đọc thử từ Windows user khác chưa được thực hiện trong lượt triển khai này.

Tắt collection bằng Settings hoặc `gq history settings --enabled=false` giữ dữ liệu cũ để xem/export. Collector đang chạy đọc lại shared setting trước commit tiếp theo và dừng khi thấy disabled; một commit đã qua bước kiểm tra có thể hoàn tất. UI preferences của process khác không tự reload toàn bộ. Muốn bật lại collector đã dừng thì mở lại TUI/process. Không cam kết disable đồng bộ ngay tức thì trên toàn máy.

Exports chỉ ghi bên trong `<root>/exports`, bằng simple `.csv`/`.json` filename hoặc absolute path nằm trong đúng thư mục đó. Từ chối traversal, reserved Windows names, external directories và implicit overwrite. Ghi temp file, sync, close rồi atomic move; cancellation/error giữ destination cũ. CSV prefix bảo vệ text có thể bị spreadsheet coi là formula. File export vẫn chứa historical labels và quota; người dùng quyết định chia sẻ.

Không thêm telemetry, cloud sync, inference, provider polling hay dịch vụ nền. Analytics/navigation chỉ dùng database local. OAuth và credential storage tiếp tục do runtime Antigravity chính thức quản lý.

Clear/remove và export có chính sách ở [retention](DATA_RETENTION.md). Những kiểm tra đã chạy và giới hạn còn lại được nêu tại [audit](../audit/ANALYTICS_AUDIT.md), không suy ra bảo đảm an toàn tổng quát từ việc unit tests đạt.
