# GravityQuota — Release Readiness

**Ngày:** 2026-12-09 · **Môi trường:** Windows 11 Home Single Language build 26300 amd64, Go 1.27.5, agy 1.5.27 · **Công cụ:** Staticcheck 2026.2.2, govulncheck 1.10.0, Gitleaks 8.30.1.  
**Quyết định:** **READY WITH LIMITATIONS** cho bản phát hành giới hạn; chưa đủ bằng chứng để tuyên bố đã xác nhận ổn định dài hạn hoặc mọi luồng token renewal.

## Gate

| Điều kiện | Kết quả | Bằng chứng |
|---|---|---|
| Không còn CRITICAL/HIGH security finding mở | PASS | GQ-SEC-001 HIGH đã sửa; các finding MEDIUM còn lại là dependency đã sửa và identity diagnostic limitation được fail-closed. |
| Không phát hiện credential leakage | PASS trong phạm vi scan | Gitleaks current tree + 6 local commits: 0 finding; code không xuất token/raw response. Remote history chưa scan. |
| Không cross-account leakage | LIVE PASS có giới hạn | `TestLiveMultiAccountIsolation` vừa refresh hai profile thật có binding khác nhau; cả hai Live, binding giữ nguyên và cache được cập nhật trong profile tương ứng. Chỉ có hai profile trên một Windows user trong một lượt. |
| Quota chính xác | LIVE PASS cho provider hiện tại | `agy usage --json` 1.5.27 → parser/service/cache/TUI; final `dist/gq.exe refresh` trả Live, identity match; 2 groups, 4 buckets; fractions render khớp. |
| OAuth/TUI restoration | LIVE PASS người dùng xác nhận | Login mới và re-auth quay lại dashboard, profile focus và Live; token renewal sau expiry chưa kiểm tra. |
| Double-click launch / profile persistence | PASS trong lần xác nhận trước + code checks | Người dùng đã chạy `dist/gq.exe` thực tế trong Explorer, thêm account và re-auth; profile store/persistence có tests. Không lặp lại thao tác trong lượt audit này. |
| Race/static/dependency checks | PASS | Full tests, shuffle, race, vet, Staticcheck, mod verify, tidy diff và govulncheck đạt. |
| Process/goroutine leak | MOCK PASS ngắn hạn | Parent GravityQuota bị terminate bất thường, Job Object dọn mock agy child; goroutine/heap ổn định. Handle audit tìm thấy worker initialization của Windows Go runtime rồi plateau; ba batch kiểm chứng sau warm-up không tăng. Soak dài hạn đang chạy, chưa đủ cơ sở tuyên bố không leak dài hạn. |
| Duplicate refresh/request frequency | PASS có giới hạn | Default 5 phút, countdown local, retry bounded, concurrency capped; request force trùng lặp đang đợi cùng profile được gộp. Người dùng vẫn có thể đặt interval 15/30 giây hoặc chạy CLI refresh nhiều lần. `agy` không expose Retry-After header cho client. |
| Release build | PASS | `dist/gq.exe` Windows amd64, reproducible SHA-256 `304D5E2C88F88193743A75B475CF1BDC8464033984A8483F2B3AB9A53DB61069`, version 0.2.0. |
| Soak 15m–24h và Windows sleep/resume | PARTIAL / PENDING | 15m MOCK PASS lúc `2026-12-09T16:19:20Z`, status Live, 3 refreshes, 90 frames. Sau 38m có 7 refreshes, 228 frames, 2 goroutines và cache 364 bytes; handles ổn định ở 154 từ phút 16. Lượt 24h vẫn chạy với profile tạm và outage mock giờ 1–2; mốc 1h/6h/24h chưa đạt. Sleep/Resume chưa chạy do không có VM/user phụ phù hợp. |

## Phạm vi khuyến nghị

Có thể phát hành bản **0.2.0** như quota monitor local-first với các giới hạn đã công bố. Không nên mô tả là production-certified, zero-leak, hoặc đã kiểm chứng tự động refresh token. Các khía cạnh còn phải hoàn tất để nâng mức readiness: (1) identity signal công khai từ agy, (2) token renewal tự nhiên, (3) soak 1h/6h/24h và reconnect sau mock outage, (4) ACL từ account Windows khác, (5) Sleep/Resume và clock mutation an toàn, (6) quét remote Git history nếu cần xác minh lịch sử đầy đủ.

Không nâng version lên 1.0.0 trong audit này. Không commit hoặc push thay đổi.

## Artifact

- File: `dist/gq.exe`
- CLI: `gq 0.2.0`
- Platform: Windows x64, build với Go 1.27.5 và `scripts/build-windows.ps1`, `-trimpath`, `-s -w`
- Size: 9,698,304 bytes
- SHA-256: `304D5E2C88F88193743A75B475CF1BDC8464033984A8483F2B3AB9A53DB61069`
- Rebuild consistency: hai lần build liên tiếp cùng hash
- Authenticode cho GravityQuota: chưa ký; binary agy đã cài trên host có chữ ký Google hợp lệ.
