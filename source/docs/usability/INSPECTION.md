# Khảo sát trước đợt cập nhật CLI

Đây là ghi chép **trước khi sửa**, không phải mô tả lựa chọn mặc định hiện tại.

| Mục | Mốc khảo sát |
|---|---|
| Repository | `https://github.com/kelvincipher/Multi-Relay-Croc.git` |
| Nhánh, base commit | `main`, `da674cd826c1c18409fab8240e524e34cb632be1` |
| Thư mục Go | `source/` |
| Toolchain | Go 1.27.3, Linux AMD64 |

- CLI ở `source/src/cli/cli.go`: gửi/nhận gọi `configureMultiRelay` trước khi tìm relay public; store, SSH, relay, help và version có đường riêng.
- Khi khảo sát, `multirelay.go`/`config.go` ưu tiên cờ, biến môi trường rồi YAML đã cài; không có cấu hình thì dùng chế độ cũ. Đợt cập nhật sau đó bổ sung cặp nhúng.
- Core đọc cấu hình, phân giải địa chỉ và dùng `Relay.Password` cho cả control/data. Giữ các điểm xác thực và giao thức đó.
- `Options.RelayPassword` có thể được ghi nhớ, nên mật khẩu mới phải gắn riêng vào pool trong RAM và bị loại khỏi JSON.
- Đã có `golang.org/x/term`; không cần thêm thư viện đọc mật khẩu.
- Bộ cập nhật trỏ tới `schollz/croc`; kế hoạch là tắt kiểm tra mặc định và chặn cài upstream trong fork.
- Build dùng CGO tắt, `trimpath`, strip; giữ tag `croc_no_tailcat` cho binary phân phối.
- Phạm vi sửa: nhúng YAML, gắn credential RAM, chuyển pool vào core, chọn chế độ CLI và prompt. Không sửa khung dữ liệu hoặc cơ chế retry.

Kế hoạch kiểm chứng gồm test cấu hình/CLI, relay/crypto, demo thường/ngắt A/ngắt B, và đối chiếu lỗi baseline. Kết quả triển khai nằm trong [USABILITY_IMPLEMENTATION.md](../../USABILITY_IMPLEMENTATION.md).
