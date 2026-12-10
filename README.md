# Multi-Relay Croc

Multi-Relay Croc mở rộng [Croc](https://github.com/schollz/croc) để truyền dữ liệu đã mã hóa qua **hai máy chủ relay độc lập**. Mục tiêu là hạn chế lượng bản mã mà kẻ tấn công thu được khi chiếm quyền một relay. Dự án giữ cơ chế xác thực và mã hóa đầu cuối của Croc.

## Cách hoạt động

Mỗi file được chia thành các khối 32 KiB (chunk). Khối chẵn đi qua relay A, khối lẻ qua relay B; hai luồng chạy đồng thời. Máy nhận ghép dữ liệu theo vị trí và kiểm tra SHA-256 toàn file trước khi báo thành công.

Nếu một relay lỗi, hai bên đóng cả cặp và chuyển sang **cặp dự phòng chưa dùng**. Máy nhận kiểm tra lại các khối đã nhận hợp lệ, rồi chỉ yêu cầu phần còn thiếu. Hai bên phải xác thực và thống nhất cấu hình, cặp relay cùng lần thử trước khi gửi dữ liệu. Nếu hết cặp, chương trình báo lỗi; không tự chuyển sang một relay hoặc truyền trực tiếp.

Chi tiết nằm trong [tài liệu kiến trúc](source/ARCHITECTURE.md).

## Gửi và nhận nhanh

Dùng binary của dự án trên cả hai máy. Không cần Go hoặc YAML nếu chỉ gửi/nhận thông thường.

| Hệ điều hành | Người gửi | Người nhận |
|---|---|---|
| Linux | `./croc send file.zip` | `./croc` |
| Windows PowerShell | `.\croc.exe send "file.zip"` | `.\croc.exe` |

Trên Linux, cấp quyền chạy một lần bằng `chmod +x ./croc`. Người nhận mở terminal tại thư mục muốn lưu file. Hai bên nhập mật khẩu truy cập relay ở ô nhập ẩn; người gửi chia sẻ mã truyền để người nhận nhập và xác nhận. **Mật khẩu relay khác mã truyền file.** Chương trình không lưu mật khẩu đã nhập.

Hai cặp được nhúng theo thứ tự **primary A+B → backup C+D**:

| Relay | Địa chỉ | Cổng điều khiển | Cổng dữ liệu |
|---|---|---:|---:|
| A (primary, chẵn, Singapore) | `34.1.199.227` | 19009 | 19010 |
| B (primary, lẻ, Tokyo) | `35.213.116.148` | 19009 | 19010 |
| C (backup, chẵn, Singapore) | `34.1.201.36` | 19009 | 19010 |
| D (backup, lẻ, Tokyo) | `35.213.106.112` | 19009 | 19010 |

Cả bốn relay cần phần mềm tương thích, cùng mật khẩu truy cập và mở hai cổng TCP. C/D đã có VM nhưng dịch vụ chưa được xác minh độc lập; cấu hình mới không chứng minh failover cloud đã chạy thành công. Hai client phải dùng cùng danh sách cặp có thứ tự. Tiến độ chỉ được giữ khi client còn chạy, không có checkpoint sau khi thoát. Địa chỉ chính thức trong mã nguồn nằm ở [defaults.yaml](source/src/multirelay/defaults.yaml).

## Cấu hình riêng

Thứ tự ưu tiên: `--multirelay-config` → `CROC_MULTIRELAY_CONFIG` → file `multirelay.yaml` đã cài → cặp nhúng. Hai đầu phải có cùng cấu hình. File được chọn rõ mà thiếu, hoặc cấu hình không hợp lệ, sẽ gây lỗi.

Cấu hình riêng cho phép khai báo các cặp dự phòng không dùng lại relay. Với cặp nhúng, biến `CROC_REMOTE_RELAY_PASS` không rỗng có thể cung cấp mật khẩu cho tác vụ tự động. Cấu hình riêng dùng `password_env` của từng relay.

`--single-relay` chủ động chọn cách truyền Croc cũ và không được kết hợp với lựa chọn cấu hình Multi-Relay rõ ràng. Các tùy chọn định tuyến cũ vẫn có ý nghĩa khi không chọn cấu hình riêng. Xem [hướng dẫn sử dụng](source/SETUP_GUIDE.md) để biết đầy đủ thứ tự lựa chọn và cách xử lý lỗi.

## Build và demo trên một máy

Cần Go **1.27.3 trở lên**; demo cần thêm Python 3. Chạy từ thư mục `source/`:

```sh
CGO_ENABLED=0 go build -tags netgo,osusergo,croc_no_tailcat -o croc-multirelay .
python3 scripts/multirelay/demo.py --binary ./croc-multirelay
python3 scripts/multirelay/demo.py --binary ./croc-multirelay --kill a
python3 scripts/multirelay/demo.py --binary ./croc-multirelay --kill b
```

Script tạo bốn tiến trình relay, chạy hai client, kiểm tra SHA-256 rồi dọn tiến trình. Hai lệnh cuối ngắt A hoặc B giữa lúc truyền để kiểm tra chuyển sang cặp dự phòng. Bốn tiến trình local chứng minh chức năng, không chứng minh cách ly hạ tầng.

## Giới hạn cần biết

- File không rỗng phải **lớn hơn 32.768 byte** để đi qua cả hai relay. File nhỏ hơn hoặc bằng ngưỡng bị từ chối; file rỗng được xử lý riêng.
- Không hỗ trợ liên kết tượng trưng (symlink) trong Multi-Relay.
- Khôi phục tiến độ chỉ trong cùng lần chạy client; trạng thái khối đã xác minh nằm trong RAM. File còn dở sau lỗi không phải kết quả hoàn tất.
- Thời gian chờ thiết lập mặc định là 120 giây, chờ không có hoạt động khi truyền là 45 giây. Mạng quá chậm có thể làm hết cặp.
- Không cung cấp ẩn danh hoặc tăng độ mạnh của AES-GCM. Không bảo vệ khi cả hai relay, máy gửi/nhận, hoặc nhà cung cấp quản lý cả hai máy bị chiếm quyền; không ngăn phân tích lưu lượng hay từ chối dịch vụ.

## Đọc tiếp

| Nhu cầu | Tài liệu |
|---|---|
| Cài đặt, chạy và sửa lỗi | [SETUP_GUIDE.md](source/SETUP_GUIDE.md) |
| Hiểu cấu trúc mã và luồng truyền | [ARCHITECTURE.md](source/ARCHITECTURE.md) |
| Chạy kiểm thử, hiểu phạm vi kết quả | [TESTING.md](source/TESTING.md) |
| Demo thủ công Linux/Windows | [MANUAL_ACCEPTANCE.md](source/MANUAL_ACCEPTANCE.md) |
| Tra cứu phần mã nguồn và tính năng kế thừa | [source/README.md](source/README.md) |

Dự án dựa trên upstream commit `d77d59a8931d67460574f7603b9446470d475070`, giữ module `github.com/schollz/croc/v11` và [giấy phép MIT](source/LICENSE). Các benchmark/tài liệu web, SSH và đóng gói kế thừa không phải kết quả đánh giá Multi-Relay.
