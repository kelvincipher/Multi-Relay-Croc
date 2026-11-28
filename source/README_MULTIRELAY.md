# Croc Multi-Relay Security Extension

Bản mở rộng dựa trên Croc `main`, commit `d77d59a8931d67460574f7603b9446470d475070`, module `github.com/schollz/croc/v11`, Go `1.27.3`.

Client truyền các chunk 32 KiB qua hai relay instance độc lập. Chunk có chỉ số chẵn đi qua lane 0, chỉ số lẻ qua lane 1. Hai worker chạy đồng thời. Một relay chỉ thấy ciphertext của lane của nó. PAKE v2 và AES-GCM của Croc được tái sử dụng. Hash SHA-256 toàn file được kiểm tra trước khi receiver báo hoàn tất.

Khi một lane hoặc control connection lỗi, client đóng cả cặp, đợi worker cũ kết thúc, chuyển sang cặp kế tiếp trong pool và thực hiện PAKE mới. Receiver giữ digest của những chunk đã xác thực và ghi đầy đủ, kiểm tra lại chúng trên đĩa rồi chỉ yêu cầu các range thiếu. Không dùng nhận diện vùng zero của cơ chế resume legacy cho chế độ này.

Gửi/nhận thông thường tự dùng cặp nhúng A `34.1.133.44` rồi B `35.213.33.213`, control `19009`, data `19010`. Chỉ cần `./croc send file.zip` hoặc `./croc` trên Linux; `.\croc.exe send "file.zip"` hoặc `.\croc.exe` trên Windows. Nhập mật khẩu relay ở prompt ẩn, rồi trao đổi mã truyền riêng. Không cần YAML hoặc biến môi trường cho người dùng thông thường. Mật khẩu đã nhập chỉ ở RAM; biến `CROC_REMOTE_RELAY_PASS` không rỗng được tái sử dụng cho automation.

Flag `--multirelay-config`, biến `CROC_MULTIRELAY_CONFIG` và file `multirelay.yaml` đã cài vẫn ưu tiên hơn cặp nhúng. Cấu hình custom giữ cơ chế password environment riêng từng relay. `--single-relay` chủ động chọn legacy, bỏ qua file pool đã cài và không được kết hợp với lựa chọn pool explicit. Các flag định tuyến/mode legacy rõ ràng giữ cách dùng cũ khi không chọn pool custom. File config sai hoặc mất được chọn rõ vẫn gây lỗi, không fallback sang cặp nhúng/public. Khi Multi-Relay đã được chọn không fallback tự động sang một relay, local relay, Tailcat, P2P hoặc stored transfer.

Hai relay cloud phải đang chạy. IP ephemeral có thể đổi; sửa `src/multirelay/defaults.yaml`, build lại và phân phối cho cả hai phía. Cặp nhúng chỉ có primary, không có backup cloud. Kiểm tra cập nhật upstream mặc định tắt và cài qua `croc update` bị chặn để giữ fork.

Đọc [SETUP_GUIDE.md](SETUP_GUIDE.md) để chạy. Demo tự tạo bốn relay process, chạy sender/receiver bằng CLI và so sánh SHA-256:

```sh
go build -o croc-multirelay .
python3 scripts/multirelay/demo.py --binary ./croc-multirelay
python3 scripts/multirelay/demo.py --binary ./croc-multirelay --kill a
python3 scripts/multirelay/demo.py --binary ./croc-multirelay --kill b
```

## Giới hạn cụ thể

- File không rỗng phải lớn hơn 32.768 byte. File từ 1 đến 32.768 byte bị từ chối trước payload vì chỉ tạo một chunk. Đây là giới hạn có chủ đích để giữ S1. Chưa triển khai ciphertext fragmentation cho file nhỏ. File rỗng được xử lý bằng metadata.
- Không hỗ trợ symlink trong Multi-Relay. Croc legacy giữ nguyên khả năng của nó. Nhiều file thông thường và compression đã có integration test.
- Resume tự động giữ trạng thái trong cùng process. Khởi động lại client không phục hồi bảng digest từ checkpoint trên đĩa.
- Setup/rendezvous tối đa 120 giây cho mỗi giai đoạn có watchdog, idle khi đang truyền là 45 giây. Pool hữu hạn, mỗi cặp chỉ dùng một lần. Chậm quá ngưỡng có thể làm hết pool và kết thúc an toàn. Không bảo đảm liveness trước DoS hoặc mọi lịch mạng bất đối xứng.
- File đích có thể còn ở trạng thái dở dang nếu chuyển thất bại. Chỉ coi thành công khi client báo hoàn tất và SHA-256 khớp.
- Digest lưu trong RAM tăng theo số chunk. Không có benchmark cho file cỡ TiB.
- Kiểm tra ID, endpoint, localhost/IP aliases và DNS alias giúp phát hiện cấu hình trùng. Phần mềm không chứng thực được rằng hai endpoint thực sự thuộc hai máy hay hai process cách ly. Người triển khai chịu trách nhiệm về tính độc lập đó.
- Tăng mức phân tách quan sát ciphertext, không tăng độ mạnh mật mã của AES-GCM. Không cung cấp anonymity hay perfect secrecy. Không bảo vệ trước chiếm quyền hai relay, endpoint bị xâm nhập, provider-wide compromise, traffic analysis hoặc DoS.
- Bốn process trên localhost chỉ chứng minh chức năng. Triển khai thực tế cần các instance cách ly và đặt ở vị trí địa lý phù hợp. Cùng provider được phép theo yêu cầu.
- Bản cập nhật Windows được cross-compile, chưa chạy trên Windows. Kết quả Linux → Windows và Windows → Windows do chủ dự án báo thuộc bản cũ. Docker Compose chưa được thực thi trong đợt cập nhật này.

Xem [ARCHITECTURE.md](ARCHITECTURE.md), [TESTING.md](TESTING.md) và [USABILITY_IMPLEMENTATION.md](USABILITY_IMPLEMENTATION.md) để đối chiếu protocol, kết quả kiểm thử và các mục chưa xác minh.
