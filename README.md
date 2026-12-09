# GravityQuota

GravityQuota là ứng dụng terminal trên Windows giúp theo dõi quota còn lại và thời điểm đặt lại quota của nhiều tài khoản Google Antigravity.

## Cách chạy

Cần Windows x64 và ổ NTFS cục bộ. Nếu đã có `gq.exe`, nhấp đúp để mở.

Để chạy từ mã nguồn, cài Go 1.24 trở lên rồi chạy hai lệnh sau trong thư mục dự án.

```powershell
go build -o gq.exe ./cmd/gq
.\gq.exe
```

Nếu máy chưa có Antigravity CLI, chọn **Set up** rồi **Install**. Chọn **Add account**, đặt tên profile và chọn **Continue with Google**. Sau khi bạn đăng nhập trong trình duyệt, dashboard sẽ tự hiển thị quota.
