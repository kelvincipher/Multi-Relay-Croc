# Kiểm tra thủ công trước khi demo

Dùng cùng bản chương trình trên hai máy. Bốn relay cloud phải đang chạy và mở TCP `19009`/`19010`. Chuẩn bị file thường **ít nhất 8 MiB**; lấy mật khẩu relay riêng từ người quản lý. Đây là các bước cần thực hiện, không phải tuyên bố mọi máy đã được kiểm tra.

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

## Checklist kiểm tra cloud

- [ ] Cả hai client dùng binary mới, không bị YAML riêng/cấu hình cũ ghi đè; primary A+B trước backup C+D. Dùng file ít nhất 8 MiB.
- [ ] Kiểm tra cả A, B, C và D: tên service thật, binary, phiên bản, trạng thái systemd và hai listener; bốn relay dùng phần mềm tương thích và cùng mật khẩu `CROC_PASS`. Không in mật khẩu hay nội dung Environment của service vào log.
- [ ] Kiểm tra chỉ đọc trên từng VM: `systemctl list-units --type=service --all '*croc*'`; gán `relay_service` bằng tên tìm được rồi chạy `systemctl is-active "$relay_service"`, `systemctl status "$relay_service" --no-pager`, `sudo ss -lntp '( sport = :19009 or sport = :19010 )'`. Với đường dẫn binary thực tế, chạy `--version` và `sha256sum`.
- [ ] Hash binary A đã ghi nhận: `6d678882604ce8a4af0d80935b58d5a5543d377fa734095d3d4e581a52def1ec`; đối chiếu hash từng binary relay với bản server được triển khai. Không yêu cầu hash server trùng hash client mới.
- [ ] Kiểm tra TCP từ máy client tới bốn IP trong [hướng dẫn](SETUP_GUIDE.md): Linux `nc -vz IP 19009` và `nc -vz IP 19010`; PowerShell `Test-NetConnection IP -Port 19009` và tương tự `19010`. Port mở chưa chứng minh xác thực relay thành công.
- [ ] Truyền bình thường: hoàn tất bằng A+B; so SHA-256 hai đầu.
- [ ] Trong môi trường được phép gián đoạn, bắt đầu truyền file đủ lớn để có thời gian gây lỗi. Trên VM A, gán `relay_service` bằng tên service đã tìm rồi chạy `sudo systemctl stop "$relay_service"`. Hai client phải báo `Multi-Relay: reconnecting with unused pair backup`, tiếp tục qua C+D và cho hash khớp. Khôi phục A bằng `sudo systemctl start "$relay_service"`, kiểm tra service/port, rồi mở phiên truyền mới và lặp lại thao tác trên VM B. Nếu file truyền quá nhanh, dùng `./croc --throttleUpload 1m send file.zip` (Windows: `.\croc.exe --throttleUpload 1m send "file.zip"`).
- [ ] Thử chặn cả hai cặp từ client: lỗi hết cặp, không có fallback public/single-relay. Hoàn tác chặn sau mỗi ca. Test local có instrumentation mới chứng minh backup không gửi lại chunk đã xác minh.
- [ ] Kiểm tra native Windows: `--version`, prompt ẩn/Ctrl-C, Linux → Windows, Windows → Linux và Windows → Windows nếu cần; so hash file và binary bằng `Get-FileHash -Algorithm SHA256`.

Khôi phục relay hoặc hoàn tác chặn kết nối sau mỗi ca. Bốn process local chứng minh chức năng, không thay thế kiểm tra cloud hoặc chứng minh cách ly hạ tầng. Failover giữ chunk đã xác minh khi tiến trình còn sống; tắt client sẽ mất trạng thái resume trong RAM.
