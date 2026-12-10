# Tóm tắt bản mở rộng Multi-Relay

Dự án bổ sung truyền đồng thời qua hai relay và chuyển sang cặp dự phòng khi có lỗi. Nền tảng là Croc commit `d77d59a8931d67460574f7603b9446470d475070`, module `github.com/schollz/croc/v11`, Go 1.27.3 trở lên.

## Phần bổ sung

1. Chia file thành chunk 32 KiB: chẵn qua A, lẻ qua B. Mỗi relay chỉ thấy bản mã thuộc luồng của mình.
2. Xác thực hai đầu bằng PAKE của Croc, rồi thống nhất cấu hình và lần thử qua kênh mã hóa.
3. Khi một relay lỗi, đóng cả cặp; dùng cặp chưa sử dụng kế tiếp và xác thực lại.
4. Kiểm tra lại chunk đã nhận trên đĩa; chỉ yêu cầu phần thiếu. So sánh SHA-256 toàn file trước khi hoàn tất.

Không tự chuyển sang một relay, Tailcat, truyền trực tiếp hoặc lưu trữ trung gian khi Multi-Relay lỗi.

## Chạy chương trình

Linux: `./croc send file.zip` ở máy gửi, `./croc` ở máy nhận. Windows: `.\croc.exe send "file.zip"` và `.\croc.exe`. Nhập mật khẩu relay ẩn rồi trao đổi mã truyền riêng. Không cần YAML cho trường hợp thông thường.

Pool nhúng có primary A `34.1.199.227` + B `35.213.116.148`, tiếp theo backup C `34.1.201.36` + D `35.213.106.112`; mỗi cặp giữ thứ tự chẵn/lẻ, dùng TCP điều khiển `19009`, dữ liệu `19010`. Cả bốn cần phần mềm tương thích và cùng mật khẩu relay; hai client cần cấu hình có thứ tự giống nhau. C/D chưa được xác minh dịch vụ độc lập, chưa có kết quả failover cloud cho cấu hình mới. Nguồn địa chỉ là `src/multirelay/defaults.yaml`.

## Phạm vi và giới hạn

| Nội dung | Giới hạn hiện tại |
|---|---|
| File nhỏ | Từ 1 đến 32.768 byte bị từ chối để tránh toàn bộ dữ liệu chỉ qua một relay |
| File rỗng, nhiều file, nén | Có xử lý; mỗi file không rỗng vẫn phải vượt ngưỡng trên |
| Symlink | Chưa hỗ trợ trong Multi-Relay |
| Khôi phục | Chỉ khi client còn chạy; không có checkpoint bền vững sau khi tắt |
| Cách ly relay | Người triển khai bảo đảm; phần mềm không chứng thực hai địa chỉ là hai máy độc lập |
| Bảo mật | Giảm lượng bản mã bị lộ ở một relay; không tăng độ mạnh AES-GCM, không cung cấp ẩn danh |

Bốn relay process local chỉ minh họa chức năng. Việc cùng nhà cung cấp cloud được phép, nhưng không bảo vệ trước sự cố chiếm quyền toàn nhà cung cấp.

Đọc [cách chạy](SETUP_GUIDE.md), [kiến trúc](ARCHITECTURE.md), [kiểm thử](TESTING.md) và [demo thủ công](MANUAL_ACCEPTANCE.md). Hồ sơ lịch sử về bản cập nhật CLI ở [USABILITY_IMPLEMENTATION.md](USABILITY_IMPLEMENTATION.md).
