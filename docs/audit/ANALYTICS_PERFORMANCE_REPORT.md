# Analytics performance — 2026-12-10

Windows amd64, Intel i5-11400H, Go 1.27.5. Số đo local synthetic/mock, không phải SLO hay số đo provider. Disk D còn 20,61 GiB trước scale run. Dữ liệu chỉ ở Go TempDir, được dọn khi test kết thúc. Các process kiểm tra khác có thể đồng thời dùng CPU/disk; không coi số đo ngắn là benchmark phòng lab.

Capacity fixture có 100 profiles, 20 buckets/profile. SQL bulk load bỏ qua production collector/identity validation để đo dung lượng. Mỗi observation chứa 20 samples. Analytics/export chọn một series; Stats và cleanup xử lý toàn dataset. Không suy ra throughput export toàn bộ từ số đo một series. SQL bulk load và `InsertBatch(32)` không phải throughput production per-observation writer.

| Samples | DB bytes | SQL bulk load (lượt đầu) | Open + quick_check trước fix | Stats | Analytics một series | Export một series | Cleanup |
|---:|---:|---:|---:|---:|---:|---:|---:|
| 10.000 | 1.916.928 | 40,8 ms | 8,7 ms | 2,7 ms | 0,7 ms | 0,5 ms | 60,5 ms |
| 100.000 | 9.486.336 | 340,6 ms | 56,8 ms | 23,1 ms | 1,0 ms | < timer resolution | 588,4 ms |
| 1.000.000 | 87.392.256 | 15,43 s | 570,3 ms | 308,5 ms | 5,0 ms | 3,0 ms | 34,60 s |
| 5.000.000 | 445.890.560 | 141,08 s | **3,212 s** | 3,475 s | 31,6 ms | 26,8 ms | 209,98 s |

Đây là lượt PASS 410,23 giây trước startup optimization. Scan toàn DB lúc Open vượt context collector 3 giây ở 5M. Final Open chỉ xác minh schema/metadata; kiểm tra toàn vẹn nằm trong `history maintenance --check`. Lượt xác nhận sau fix dùng context 3 giây khi Open; số đo cuối được bổ sung bên dưới. Việc bỏ startup scan không xóa dữ liệu hoặc bỏ lỗi từ SQLite; lỗi đọc/schema vẫn làm History unavailable, file được giữ lại.

| Profiles | Scheduler due check | Dashboard View | InsertBatch(32), observations/s |
|---:|---:|---:|---:|
| 1 | 236,8 ns | 0,648 ms | 6.343 |
| 6 | 920,9 ns | 0,729 ms | 6.856 |
| 20 | 3,143 µs | 0,795 ms | 6.605 |
| 50 | 7,648 µs | 0,990 ms | 3.782 |
| 100 | 13,527 µs | 0,841 ms | 4.717 |
| 500 | 73,460 µs | 0,838 ms | 5.760 |

`-benchtime=100ms`, một lượt. So với baseline bàn giao, due-check và View vẫn cùng bậc chi phí; không có bằng chứng từ số đo này để khẳng định cải thiện/regression nhỏ. Insert API dùng synthetic one-sample observations, SQLite FULL/WAL, không bao gồm profile ACL/session checks. Production collector hiện transaction từng observation.

Analytics View ở 120×40, cached fixture: Remaining 0,417 ms/frame, Decrease 0,406 ms, Comparison 0,401 ms, Timeline 0,314 ms; khoảng 54–96 kB allocations/frame. View không đọc database hoặc gọi provider. Soak thực đo riêng với local mock; các mốc dài chưa chạy không được coi là PASS.

Mock soak 15m: **functional PASS**, test 900,04 s, 2 scheduled mock refreshes, 90 dashboard frames cùng History query/bốn chart modes mỗi lần render, tổng 4 mock provider calls, max dashboard View 3,4382 ms. Không chạy real Google. Process snapshots khoảng 160 handles đầu lượt và 176 gần cuối, chưa có type attribution/plateau: resource stability **INCONCLUSIVE**. Soak Analytics 1h/6h/24h vẫn **PENDING**.

Native preview executable cuối 14.077.440 bytes (baseline 9.762.816), tăng 4.314.624 bytes, dưới 25 MB. CLI `version` 30 process starts: median 17,72 ms, p95 20,79 ms. Không dùng CLI version startup để đại diện cho first history query hoặc GUI working set.

Lượt sau startup fix: **PASS**, 369,30 giây (374,05 giây gồm package overhead). Open dưới context 3 giây ở cả bốn size.

| Samples | Open schema validation | Stats | Analytics một series | Query allocations tổng | Goroutines |
|---:|---:|---:|---:|---:|---:|
| 10.000 | 2,35 ms | 2,56 ms | < timer resolution | 183.232 B | 4 |
| 100.000 | 3,66 ms | 21,62 ms | 1,04 ms | 222.096 B | 4 |
| 1.000.000 | 3,21 ms | 299,47 ms | 6,07 ms | 922.472 B | 4 |
| 5.000.000 | **3,81 ms** | **6,05 s** | 69,88 ms | 3.989.296 B | 4 |

5M: bulk load 112,75 s, export một series 70,46 ms, cleanup 198,68 s; full integrity check sau cleanup đạt. WAL bytes = 0 khi Stats chạy vì fixture đã close/reopen sau bulk load; đây không phải peak WAL. Allocation là tổng allocated trong query, không phải retained heap hoặc working set. Có tải kiểm tra khác đồng thời; Stats 6,05 s cho thấy UI stats context 5 giây có thể không hoàn tất ở dataset lớn. CLI có thể dùng timeout dài hơn. Chưa có SLO cho Stats 5M; không che giới hạn này bằng số đo query một series nhanh hơn.

Các field CSV bổ sung count/disabled/exhausted/provider version và thông báo lỗi/maintenance cuối được kiểm tra bằng regression sau scale run; không coi thời gian export phía trên là benchmark lại từng field schema cuối. Chưa benchmark export toàn bộ 5M rows, peak WAL/handles cho mọi workload hoặc Cartesian matrix size×profiles. Benchmark không biện minh thêm aggregation table/downsampling.

Lệnh tái hiện:

```powershell
$env:GQ_ANALYTICS_SCALE='1'
go test -run '^TestSyntheticCapacity$' -v -count=1 -timeout=30m ./internal/analytics
Remove-Item Env:\GQ_ANALYTICS_SCALE
go test -run '^$' -bench 'BenchmarkHistoryInsert' -benchtime=100ms ./internal/history
go test -run '^$' -bench 'BenchmarkSchedulerTick|BenchmarkScheduledDashboardView|BenchmarkAnalyticsView' -benchtime=100ms ./internal/dashboard
.\scripts\run-mock-soak.ps1 -Go <absolute-go.exe> -Duration 1h
```

Script soak cũng nhận 15m/6h/24h. Nó dùng mock provider và temp profile, ghi runtime/process counters vào output directory do người chạy chọn; không phải telemetry gửi mạng. Bài scale không áp vào production data directory. Dataset lớn cần chừa disk cho WAL/indexes và thời gian cleanup; retention có thể hoàn tất qua nhiều lượt maintenance có timeout.
