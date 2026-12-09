# Kiểm tra thủ công trước khi demo

Dùng cùng bản chương trình trên hai máy. Hai relay cloud phải đang chạy và mở TCP `19009`/`19010`. Chuẩn bị file thường **lớn hơn 32.768 byte**; lấy mật khẩu relay riêng từ người quản lý. Đây là các bước cần thực hiện, không phải tuyên bố mọi máy đã được kiểm tra.

## Truyền file và kiểm tra toàn vẹn

| Bước | Linux | Windows PowerShell |
|---|---|---|
| Cấp quyền chạy | `chmod +x ./croc` | Không cần |
| Người gửi | `./croc send file.zip` | `.\croc.exe send "file.zip"` |
| Người nhận, tại thư mục muốn lưu | `./croc` | `.\croc.exe` |
| Hash file ở cả hai đầu | `sha256sum file.zip` | `Get-FileHash .\file.zip -Algorithm SHA256` |

Nhập mật khẩu relay ở prompt ẩn. Người gửi chia sẻ mã truyền riêng; người nhận nhập mã tại `Enter receive code:` rồi xác nhận. Chỉ coi thành công khi hai đầu báo hoàn tất và hash khớp. Lặp lại Linux → Windows và Windows → Linux; nếu demo Windows → Windows, kiểm tra thêm chiều đó. CMD dùng `croc.exe` thay cho `.\croc.exe`.

Để thử đúng mặc định không YAML, dùng thư mục cấu hình sạch hoặc tạm chuyển file `multirelay.yaml` riêng ra chỗ khác. Loại bỏ các giá trị cấu hình relay cũ khỏi shell thử nghiệm; không xóa cấu hình đang cần dùng. Kiểm tra prompt trên cả PowerShell và CMD, gồm Ctrl-C và việc terminal hiển thị lại bình thường sau khi thoát.

## Các ca lỗi ngắn

| Thao tác | Kết quả cần thấy |
|---|---|
| Chạy `--help`, `--version`, `relay --help` | Không hỏi mật khẩu; có mô tả cờ Multi-Relay |
| Ctrl-C, EOF hoặc nhập rỗng ở prompt mật khẩu | Thoát/lỗi rõ ràng; khôi phục terminal; không dùng mật khẩu rỗng |
| Nhập sai mật khẩu | Truyền thất bại, không lộ mật khẩu và không chuyển relay public |
| Chọn `--multirelay-config missing.yaml` | Báo lỗi cấu hình, không dùng cặp nhúng thay thế |
| Dùng YAML giống nhau ở hai máy | Dùng cấu hình riêng và `password_env` của nó |
| Kết hợp `--single-relay` với cấu hình riêng được chọn rõ | Bị từ chối |
| Chạy `update` hoặc `upgrade` | Hướng dẫn cập nhật fork thủ công, không thay binary bằng upstream |
| Gửi file 32.768 byte | Bị từ chối trước dữ liệu; thử riêng file rỗng và file lớn hơn |

Nếu không có credential và stdin không phải terminal, `./croc < /dev/null` (CMD: `croc.exe < NUL`) phải báo cần terminal hoặc `CROC_REMOTE_RELAY_PASS`. Không đưa mật khẩu vào tham số lệnh hay ảnh chụp.

## Demo tự phục hồi

Chạy tại `source/` với binary Linux đã build và Python 3:

```sh
python3 scripts/multirelay/demo.py --binary ../bin/release/croc
python3 scripts/multirelay/demo.py --binary ../bin/release/croc --kill a
python3 scripts/multirelay/demo.py --binary ../bin/release/croc --kill b
```

Script tạo bốn relay local. Hai ca ngắt phải chuyển cả hai client sang cặp `backup`, hoàn tất và cho hash khớp. Việc backup không gửi lại chunk đã xác minh được kiểm tra sâu hơn bằng integration test trong [TESTING.md](TESTING.md).

Hai VM cloud hiện tại chỉ tạo một cặp. Nếu dừng một VM khi dùng cấu hình nhúng, kết quả đúng là lỗi sau khi hết cặp, không phải tiếp tục qua VM còn lại. Chỉ thử ngắt cloud khi có thể gián đoạn dịch vụ và nhớ khởi động lại relay. Bốn process local không chứng minh cách ly hạ tầng.
