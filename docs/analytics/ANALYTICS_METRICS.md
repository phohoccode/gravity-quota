# Analytics metrics và JSON v1

Một report tương ứng đúng một profile, group key và bucket key. Comparison tối đa ba tài khoản, mỗi tài khoản giữ entitlement và metrics riêng. Không cộng fraction của các tài khoản hoặc bucket khác window.

| Metric | Ý nghĩa |
|---|---|
| Remaining | Fraction của observation cuối còn fresh, không disabled; không phải provider call mới |
| First / Last / Lowest / Highest | Các fraction hợp lệ đã quan sát trong khoảng chọn |
| Net change | `(last-first)*100` percentage points, N/A nếu không đủ thời gian hoặc có generation/window/duplicate ambiguity |
| Observed decrease | Tổng `max(previous-current,0)*100` của các cặp tương thích; không phải tokens/requests |
| Average rate | Observed decrease / tổng số giờ của cặp tương thích |
| Peak rate | Rate lớn nhất trên một interval quan sát, không phải peak tức thời |
| Coverage | Thời lượng các cặp tương thích / độ dài range; không suy ra thời gian hoạt động người dùng |
| Historical age | `now-last_at`, NULL nếu clock rollback làm kết quả âm |
| Next provider reset | Chỉ timestamp provider cung cấp còn ở tương lai; không tự cộng window |

Generation, window, duplicate timestamp, missing/disabled samples, gap lớn (mặc định >10 phút), reset metadata thay đổi và quota tăng cắt chuỗi rate. Duplicate timestamp không có thứ tự nội tại đáng tin cậy. Query input không được sắp xếp gây error. Net change chỉ so sánh endpoints; coverage/gaps phải được đọc cùng nó.

Reset evidence:

- `observed_reset_transition`: fraction tăng cùng reset timestamp tiến lên và reset trước đã nằm trong interval quan sát. Chỉ biết interval, không biết thời điểm chính xác.
- `inferred_replenishment`: fraction tăng khi không có reset metadata.
- `unexpected_quota_increase`: fraction tăng nhưng reset timestamp không đổi.
- `reset_boundary_unknown`: reset metadata thay đổi mà không đủ bằng chứng replenishment.
- `observation_gap`, `identity_generation_boundary`, `quota_window_changed`, `ambiguous_same_timestamp`: cảnh báo chất lượng chuỗi.

Clock qua reset không tạo event xác nhận hoặc fraction 100%.

Forecast dùng phần recent tối đa một giờ, ít nhất ba points trải ≥15 phút, fresh theo MaxGap, cùng generation/window/reset, không gap hay missing trong chuỗi dùng tính. Không dự báo cho bucket disabled, reset đã quá hạn, rate không giảm, độ bất thường quá lớn, hoặc horizon >24 giờ. Confidence chỉ low/moderate; moderate cần ≥6 points và ≥30 phút. Mô hình giả định rate quan sát tiếp tục không đổi. Reset provider trước depletion có cờ riêng; không khẳng định quota sẽ cạn hoặc tự chuyển đổi sang token/request.

Chart bins giữ first/last/min/max, timestamp thực của từng giá trị và gap/reset/decrease flags. `at_utc` là thời điểm mẫu đầu trong bin; `first_at_utc`, `last_at_utc`, `min_at_utc`, `max_at_utc` là metadata bổ sung cho renderer, không sửa observation gốc. Không nối line qua khoảng không biết. Trend line giữa các mẫu tương thích không phải giá trị quota đã đo ở mọi thời điểm; không nối qua missing, gap, reset hoặc identity/window boundaries. Trong bin có boundary, các cực trị hiển thị riêng, không dựng envelope nối xuyên reset/gap. Decrease bar được gán vào cuối interval và gom theo giờ/ngày, không phải thời điểm consumption chính xác.

TUI ưu tiên Remaining quota / Quota used / Resets in, biểu đồ đường với lưới nhẹ 100/50/0 khi đủ hàng, Estimated time left và Last updated. Chỉ có một mẫu hoặc một chart bin thì hiện hướng dẫn thu thập thêm dữ liệu. Range giữ nguyên theo lựa chọn; không tự zoom hoặc suy đoán dữ liệu trước lúc bật History. Comparison dùng số/màu riêng cho từng tài khoản. D mở Data Details với samples/coverage/gaps/events và cơ sở forecast; ? mở Help. Hai trang hỗ trợ cuộn và quay lại Analytics bằng Esc. Selector đang focus có dấu `>` để dùng được cả khi không có màu. KPI dùng cùng formatter phần trăm với Accounts; report cũ quá 10 phút không tiếp tục hiển thị như quota hiện tại chỉ vì chưa có sample mới.

JSON dùng snake_case có `schema_version:1`, `from_utc`, `until_utc`, `remaining_fraction`, PP fields và chart `first_fraction/last_fraction/min_fraction/max_fraction`. Arrays report rỗng là `[]`; metric không đủ dữ liệu là `null`, optional timestamps có thể vắng mặt. Events tối đa 512 và có `events_truncated`. CSV events bị từ chối khi truncated; JSON giữ cờ để consumer biết dữ liệu không đầy đủ. Query chạm safety limit trả error, không xuất summary hoàn chỉnh giả.
