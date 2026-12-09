# Mã nguồn Multi-Relay Croc

Đây là thư mục Go của dự án. Để gửi/nhận ngay, đọc [hướng dẫn sử dụng](SETUP_GUIDE.md). Phần giới thiệu chung nằm ở [README gốc](../README.md).

## Các phần chính

| Đường dẫn | Vai trò |
|---|---|
| `src/cli/` | Đọc lệnh, chọn cấu hình và hỏi mật khẩu relay |
| `src/multirelay/` | Kiểm tra cặp relay, cấu hình nhúng, dấu vân tay cấu hình |
| `src/croc/croc.go` | Luồng gửi/nhận và tích hợp với Croc sẵn có |
| `src/croc/multirelay.go` | Chia luồng, đồng thuận lần thử, chuyển cặp và giữ tiến độ |
| `src/crypt/`, `src/pakekey/` | Mã hóa và xác thực kế thừa từ Croc |
| `scripts/multirelay/demo.py` | Demo một cặp chính và một cặp dự phòng trên local |
| `examples/multirelay/`, `deploy/multirelay/` | Cấu hình mẫu và Docker Compose tùy chọn |
| `web/`, `src/docs/`, `packaging/` | Web, tài liệu tính năng và đóng gói kế thừa |

## Build nhanh

Cần Go 1.27.3 trở lên. Chạy tại thư mục này:

```sh
CGO_ENABLED=0 go build -tags netgo,osusergo,croc_no_tailcat -o croc-multirelay .
python3 scripts/multirelay/demo.py --binary ./croc-multirelay
```

Tag `croc_no_tailcat` tạo bản truyền qua relay, không có chia sẻ SSH/Tailcat. Lệnh build Linux và Windows đầy đủ nằm trong [SETUP_GUIDE.md](SETUP_GUIDE.md).

## Tài liệu theo mục đích

- [Kiến trúc](ARCHITECTURE.md): luồng kết nối, phân phối chunk và khôi phục.
- [Kiểm thử](TESTING.md): các lệnh và điều kiện để đọc kết quả đúng.
- [Demo thủ công](MANUAL_ACCEPTANCE.md): kiểm tra trên Linux/Windows thật.
- [Tóm tắt Multi-Relay](README_MULTIRELAY.md): phạm vi và giới hạn.
- [Hồ sơ cập nhật cách sử dụng](USABILITY_IMPLEMENTATION.md): mốc triển khai trước đây, log và checksum lịch sử.
- [Đóng gói](packaging/README.md): công cụ phát hành kế thừa, không phải hướng dẫn sử dụng hằng ngày.

Multi-Relay dùng đúng hai relay dữ liệu trong mỗi lần thử. Web, stored transfer, SSH và gộp file của Croc gốc có tài liệu riêng; chúng không phải đường truyền Multi-Relay và không phải phương án chuyển sang khi Multi-Relay lỗi.
