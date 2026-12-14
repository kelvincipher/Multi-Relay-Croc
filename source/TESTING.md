# Kiểm thử Multi-Relay

Chạy các lệnh tại `source/` với Go 1.27.3 trở lên. Các test local dùng relay TCP thật trên loopback và credential thử nghiệm; không cần mật khẩu cloud.

## Bộ kiểm tra trọng tâm

```sh
go test -race -tags croc_no_tailcat ./src/multirelay ./src/croc ./src/cli -run 'TestConfig|TestStrictYAML|TestOrderedPairs|TestAgreement|TestExplicitMissing|TestResolvePinned|TestDefaultConfiguration|TestBuiltin|TestMultiRelay|TestRelayPasswordTerminal|TestNoUpdateCheck|TestFailedSendAndReceiveRunDeferredVersionNotice' -count=1 -timeout 180s
go test ./src/utils -run '^TestMultiRelaySHA256$' -count=1
```

| Nội dung | Test tiêu biểu | Cần bảo đảm |
|---|---|---|
| Cấu hình | `TestConfigValidation`, `TestConfigFingerprint`, `TestAgreement` | Cặp hợp lệ, không trùng, dấu vân tay có thứ tự |
| Mặc định không YAML | `TestBuiltinConfigurationAndCredentials`, `TestMultiRelayDefaultSelection` | Đúng cặp nhúng, ưu tiên cấu hình đúng, không lưu mật khẩu |
| Hai luồng và mức lộ dữ liệu | `TestMultiRelayIntegrationNormalExposure` | Hai worker chạy đồng thời, mỗi relay chỉ thấy parity của mình |
| Ngắt A/B và giữ tiến độ | `TestMultiRelayIntegrationFailoverResume` | Đổi cả cặp, backup không gửi lại chunk đã xác minh |
| Cấu hình khác nhau | `TestMultiRelayIntegrationMismatch` | Từ chối sau đối chiếu được xác thực |
| Hết cặp | `TestMultiRelayIntegrationExhaustion` | Trả lỗi, không chuyển sang một relay |
| Sửa, phát lại, bỏ hoặc trì hoãn dữ liệu | `TestMultiRelayIntegrationRelayInterference` | Khôi phục an toàn hoặc thất bại, không chấp nhận dữ liệu sai |
| Điều khiển giả/phát lại | `TestMultiRelayControlReplayAndReflection` | Kiểm tra hướng và số thứ tự |
| Peer cũ | `TestMultiRelayIntegrationIncompatiblePeer` | Không âm thầm hạ giao thức |
| Rỗng, biên, nén, nhiều file, hủy | Các test `TestMultiRelayIntegration...` | Không nhận sai hoặc báo thành công khi còn dở |
| Nhập mật khẩu | `TestRelayPasswordTerminal` | Nhập ẩn, sửa ký tự, Ctrl-C/EOF và khôi phục terminal |

Test exposure thu lưu lượng ở relay rồi dùng khóa của endpoint do bộ test giữ để phân loại khung. Khóa này không được cung cấp cho relay hoặc ghi vào log. Đây là kiểm tra có instrumentation, không phải relay tự giải mã được dữ liệu.

## Chạy chương trình với các tiến trình riêng

```sh
CGO_ENABLED=0 go build -tags netgo,osusergo,croc_no_tailcat -o croc-multirelay .
python3 scripts/multirelay/demo.py --binary ./croc-multirelay
python3 scripts/multirelay/demo.py --binary ./croc-multirelay --kill a
python3 scripts/multirelay/demo.py --binary ./croc-multirelay --kill b
```

Script tự tạo/dọn bốn relay và hai client. Cả ba ca truyền 8.388.612 byte và so sánh SHA-256; hai ca ngắt còn kiểm tra cả hai client chuyển sang cặp backup. Để demo Windows/cloud thật, dùng [hướng dẫn kiểm tra thủ công](MANUAL_ACCEPTANCE.md).

## Kiểm thử hồi quy

```sh
go test -tags croc_no_tailcat ./... -skip '^(TestStoreCommandUploads|TestLocalIP|TestHalfClose|TestTailcat)$' -count=1 -timeout 5m
```

Bốn tên loại trừ là các lỗi môi trường đã được hồ sơ cũ đối chiếu trên baseline: stored upload trả `upstream failure`, xác định local IP không thành công, hoặc netlink không được cấp quyền. Không sửa/xóa test để che lỗi. Lệnh có loại trừ không đồng nghĩa toàn bộ `go test ./...` đều đạt.

## Kiểm thử với hai cặp relay

Cấu hình nhúng hiện có chính xác hai cặp primary A+B rồi backup C+D. Test builtin kiểm tra cả bốn địa chỉ/cổng, thứ tự cặp và lane, fingerprint, trùng ID/endpoint và cấu hình custom một cặp. Test pool trong RAM thay địa chỉ cả bốn relay bằng loopback, không thử kết nối VM cloud. Integration failover A và B truyền hơn 8 MiB, kiểm tra SHA-256 và chunk đã xác minh không bị gửi lại.

Để thử cloud, truyền bằng A+B trước, dừng A khi đang truyền để kiểm tra chuyển C+D; khôi phục A rồi bắt đầu phiên mới và lặp lại với B. Hai client phải báo `Multi-Relay: reconnecting with unused pair backup`, hoàn tất và cho SHA-256 hai đầu khớp. Các bước kiểm tra systemd, khôi phục dịch vụ và thử hết cặp nằm ở [MANUAL_ACCEPTANCE.md](MANUAL_ACCEPTANCE.md).

## Đọc kết quả theo đúng mốc

| Mốc | Kết quả và bằng chứng |
|---|---|
| Triển khai giao thức ban đầu | Log ở `docs/multirelay/test-results/`; test truyền, exposure, failover/resume và can thiệp relay |
| Cập nhật CLI từ base `da674cd826c1c18409fab8240e524e34cb632be1` | [USABILITY_IMPLEMENTATION.md](USABILITY_IMPLEMENTATION.md), log ở `docs/usability/test-results/` |
| Kiểm tra remote ngày 09/12/2026, base `4088c86` + sửa assertion/tài liệu | Bộ trọng tâm có race detector PASS; hồi quy 34 package, 1.433 test/subtest PASS, ba test tự skip, bốn tên loại trừ như trên; build Linux/Windows và ba demo PASS |

Mốc remote cuối được ghi trong gói `Croc_Remote_Verification.zip` đã bàn giao riêng, không phải log có sẵn trong checkout. Không suy ra đã kiểm tra lại mọi commit sau đó chỉ từ các kết quả này. Ba test tự skip ở mốc đó là `TestProtectedInstallation`, `TestEmbeddedClientContainsNativeWorkersAndSSHWasm`, `TestGetFilesInfoSkipsDirectoryJunctions`.

Trong lượt remote nói trên, Windows chỉ được build chéo; không chạy native, truyền cloud hoặc Docker Compose. Hồ sơ thêm backup và kết quả local riêng ở [CLOUD_BACKUP_IMPLEMENTATION.md](CLOUD_BACKUP_IMPLEMENTATION.md). Chủ dự án đã xác nhận truyền cloud qua A+B, failover sang C+D khi dừng riêng A hoặc B, cùng truyền Linux → Windows và Windows → Windows. Đây là kết quả thử thủ công, tách biệt với bộ tự động local; chưa có kết quả stress test dài hạn, benchmark TiB hoặc kiểm toán bảo mật độc lập.
