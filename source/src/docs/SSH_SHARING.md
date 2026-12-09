# Chia sẻ terminal qua Croc SSH

Đây là tính năng kế thừa từ Croc gốc, tách khỏi Multi-Relay. Bản build với `croc_no_tailcat` không hỗ trợ chia sẻ SSH. `croc ssh` mở một shell chung để hỗ trợ, debug hoặc demo mà không công khai SSH service thông thường của máy chủ.

## Mở và tham gia

Máy chủ cần PTY: Linux, macOS, FreeBSD hoặc OpenBSD. Các nền tảng này và Windows có thể tham gia trên bản build hỗ trợ.

```bash
croc ssh
croc ssh --headless
croc ssh --duration 30m
croc ssh --dir /path/to/project
```

Máy chủ tạo hai lời mời độc lập: **đọc/ghi** và **chỉ đọc**, kèm lệnh CLI và liên kết trình duyệt. Trên Unix, nhập lời mời qua prompt hoặc `CROC_SECRET` để tránh hiện trong danh sách tiến trình. Windows và chế độ classic có thể nhận mã ở tham số lệnh.

Mọi người nhìn cùng PTY/transcript. Người có quyền đọc/ghi và máy chủ có thể nhập; dữ liệu nhập từ khách chỉ đọc bị chặn ở máy chủ. Số người tham gia còn phụ thuộc giới hạn relay và tài nguyên host.

| Thao tác | Tác dụng |
|---|---|
| `--headless` | Giữ shell mà không gắn terminal host |
| `--duration` | Đặt thời gian sống; mặc định 12 giờ |
| `Ctrl-]` | Rời phiên nhưng shell chung vẫn sống |
| `Ctrl-C` tại tiến trình host đang gắn | Dừng phiên |
| `Ctrl-C` ở khách | Gửi vào shell, ngắt chương trình foreground như terminal thường |
| Gõ `exit` trong shell | Kết thúc shell cho mọi người |

Host hiển thị banner và đổi tiêu đề terminal tạm thời, khôi phục khi thoát. `--relay`/`--pass` chọn relay riêng; thông tin không mặc định được đưa vào lệnh mời. Host tắt bình thường thì khách được báo phiên kết thúc, không retry.

## Tham gia từ trình duyệt

Trang `croc-web` có lựa chọn **Files / SSH**. Chế độ SSH nhận một trong hai lời mời, xác thực vai trò rồi mở xterm.js. Khách chỉ đọc không nhập được cả ở UI lẫn máy chủ. **Disconnect** hoặc `Ctrl-]` rời phiên; `Ctrl-C` gửi vào shell.

Trình duyệt chỉ tham gia, không mở host hay kết nối SSH tùy ý. Nó dùng relay Croc thông thường; web server và host phải dùng pool/mật khẩu relay tương thích. Lời mời nằm sau `#`, được xóa khỏi thanh địa chỉ sau khi đọc và chỉ giữ trong RAM cho kết nối/reconnect; không lưu vào storage, log hay analytics.

Marker `ssh-rendezvous-v1` có thể xuất hiện trong phong bì PAKE chưa mã hóa. Nếu bật analytics, relay có thể ghi sự kiện tổng hợp `ssh-rendezvous`; web ghi `ssh-browser-session` sau handshake. Những sự kiện này không chứa lời mời, phòng suy ra, vai trò, lệnh hay nội dung terminal.

## Mất kết nối và tham gia lại

Mặc định khách thử lại trong hai phút:

```bash
croc ssh --reconnect-window 10m
croc ssh --no-reconnect
croc ssh --transport tailcat
croc ssh --transport relay
```

Mỗi lần reconnect chạy PAKE mới, cấp quyền transport mới và kiểm tra lại host key đã ghim. Mặc định `auto` thử Tailcat rồi xác thực lại qua relay Croc nếu không gắn được SSH qua Tailcat. Giới hạn admission được báo rõ; lần thử lại cách nhau ít nhất năm giây.

Chỉ một bộ đọc terminal local tồn tại qua reconnect, tránh worker cũ lấy input của phiên mới. Host giữ tối đa 8 MiB output để phát lại; nếu đã cắt phần cũ thì gửi cảnh báo/reset terminal. Trình duyệt cũng dùng thời hạn hai phút, kiểm tra vai trò/host key rồi reset trước khi nhận output cũ.

Peer trước v11.4.0 hoặc giao thức không tương thích nhận lỗi qua kênh điều khiển mã hóa.

## Xác thực và giới hạn tin cậy

Lời mời có sáu từ EFF: hai từ xác định phòng relay đã băm; bốn từ còn lại là bí mật PAKE. PAKE ràng buộc mục đích/phòng và xác nhận khóa hai chiều. Khách gửi public key Tailcat cùng credential SSH ngẫu nhiên dùng một lần qua kênh mã hóa. Host trả thông tin Tailcat, host key SSH tạm thời, port và vai trò đã xác thực.

Tailcat tạo mạng WireGuard userspace không cần tài khoản, bắt đầu qua DERP và có thể nâng lên UDP trực tiếp. Quyền của node gắn địa chỉ nguồn với vai trò; cổng đọc/ghi và chỉ đọc được lọc riêng. SSH còn kiểm tra credential dùng một lần. Nếu phải dùng relay, hai bên PAKE mới rồi chuyển phòng Croc từ khung điều khiển sang stream SSH thô có host key đã ghim.

Host key được đối chiếu chính xác với offer PAKE, không có bước tin cậy lần đầu. Server SSH chỉ nhận PTY tương tác, không nhận remote command, SFTP, agent/port forwarding hay cổng tùy ý. Không cần sửa SSH service, mật khẩu user, authorized_keys hoặc tài khoản Tailscale.

Relay/DERP vẫn quan sát thời gian, phòng mờ, marker và lượng bản mã. Người có lời mời giữ vai trò trong suốt vòng đời host; chưa có nhận diện cá nhân hay thu hồi riêng từng khách. Dừng host để thu hồi cả hai lời mời. Người chỉ đọc vẫn có thể ghi lại mọi nội dung terminal, kể cả bí mật hiển thị. Shell chạy với quyền của user mở host; tính năng không tự thêm sandbox, audit log hay chính sách lệnh.
