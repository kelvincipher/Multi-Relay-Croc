# Hồ sơ cập nhật cách sử dụng một executable

Đây là hồ sơ lịch sử của đợt triển khai từ nhánh `main`, base commit `da674cd826c1c18409fab8240e524e34cb632be1`, repository `kelvincipher/Multi-Relay-Croc`. Các kết quả/checksum bên dưới thuộc đúng đợt đó, không tự áp dụng cho binary mới hơn. Không push hoặc phát hành remote trong đợt được ghi lại.

## Người dùng nhận được gì?

Người gửi chạy `./croc send file.zip`, người nhận chạy `./croc`; trên Windows dùng `.\croc.exe`. Chương trình chọn cặp nhúng, dùng `CROC_REMOTE_RELAY_PASS` nếu có hoặc hỏi mật khẩu ẩn. Mã truyền và bước nhập mã giữ nguyên. Không cần wrapper, alias, trình cài đặt, dịch vụ cấu hình từ xa hoặc thư viện mới.

## Cách triển khai

- `src/multirelay/defaults.yaml` chứa địa chỉ/cổng công khai, thứ tự relay và tên biến mật khẩu. Go embed đưa nó qua parser, validator và dấu vân tay cấu hình sẵn có.
- Mật khẩu được gắn vào bản sao cấu hình trong RAM, giữ qua bước phân giải địa chỉ, không xuất ra JSON/YAML/dấu vân tay và được che khi định dạng chuỗi.
- CLI đưa pool qua `Options.MultiRelayPool`, trường bị loại khỏi JSON ghi nhớ. Mật khẩu nhúng không đi vào `Options.RelayPassword`, tránh đường lưu/hiển thị lệnh cũ. Không tạo file credential tạm hay tự đặt biến môi trường.
- Ưu tiên: cờ cấu hình → biến cấu hình → YAML đã cài → cặp nhúng. Cấu hình riêng vẫn dùng biến mật khẩu từng relay. Chọn cấu hình sai/mất báo lỗi.
- `--single-relay` chủ động chọn chế độ cũ. Các lựa chọn định tuyến cũ giữ ý nghĩa khi không chọn pool riêng; lỗi của cặp nhúng không tự kích hoạt chế độ cũ.
- Prompt dùng `golang.org/x/term`, khôi phục terminal khi nhập xong, lỗi, EOF hoặc hủy. Thiếu credential ở stdin không phải terminal thì báo lỗi ngay. Khi hủy có thể còn một goroutine đọc chờ tới khi CLI thoát; terminal đã được khôi phục.
- Kiểm tra cập nhật upstream mặc định tắt; cài bằng `update`/`upgrade` bị chặn. `update --check` vẫn chỉ đọc thông tin upstream.

Đợt này không thiết kế lại chia chunk, mã hóa, relay server hoặc cơ chế giữ chunk hợp lệ. Hành vi sử dụng hiện tại ở [SETUP_GUIDE.md](SETUP_GUIDE.md); địa chỉ mới nhất lấy từ `src/multirelay/defaults.yaml`, không từ bản ghi lịch sử.

## Kết quả được ghi nhận ở đợt triển khai

Môi trường: Go 1.27.3, Linux AMD64. Bản phân phối dùng `croc_no_tailcat`, tắt CGO.

| Kiểm tra | Kết quả lịch sử | Log trong `docs/usability/test-results/` |
|---|---|---|
| Cấu hình, xác thực, Multi-Relay, prompt và cập nhật với race detector | Ba package PASS | `race-focused-final.log` |
| Cờ riêng, loại credential khỏi cấu hình nhớ, pool không tới được và prompt | PASS | `final-additional.log` |
| Build mặc định, bộ test CLI/core/config trọng tâm | PASS | `default-build-focused.log` |
| Hồi quy toàn repo, loại trừ bốn test môi trường | 34 package có test PASS; 3 không có test | `full-regression-final.log` |
| Binary Linux: help/version/update, prompt, input rỗng/Ctrl-C | 12 ca PASS | `binary-smoke.json` |
| Truyền thường | 262.148 byte, SHA-256 khớp | `demo-normal.log` |
| Ngắt A hoặc B, chuyển backup | Mỗi ca 8.388.612 byte, SHA-256 khớp | `demo-a.log`, `demo-b.log` |
| Build Linux | PASS, chạy thử như trên | `build-linux-final.log` |
| Build Windows | Build chéo PASS, chưa chạy native | `build-windows-final.log` |

Test in-memory thay địa chỉ cloud bằng fixture loopback. Test PTY Linux kiểm tra nhập ẩn, sửa ký tự, Ctrl-C, EOF, hủy context và khôi phục terminal. Kết quả đó không phải truyền cloud hoặc kiểm tra console Windows.

Lệnh gốc chạy tại `source/`:

```sh
go test -race -tags croc_no_tailcat ./src/multirelay ./src/croc ./src/cli -run 'TestBuiltin|TestMultiRelay|TestRelayPasswordTerminal|TestNoUpdateCheck|TestFailedSendAndReceiveRunDeferredVersionNotice' -count=1
go test -race -tags croc_no_tailcat ./src/cli ./src/croc -run 'TestMultiRelayCustomFlag|TestMultiRelayInMemoryUnreachable|TestRelayPasswordTerminal|TestUpdate|TestNoUpdateCheck|TestTransferVersion|TestForcedTransfer|TestFailedSend' -count=1
go test ./src/cli ./src/croc ./src/multirelay -run 'TestBuiltin|TestMultiRelay|TestRelayPasswordTerminal' -count=1
go test -tags croc_no_tailcat ./... -skip '^(TestStoreCommandUploads|TestLocalIP|TestHalfClose|TestTailcat)$' -count=1 -timeout 5m
```

Bốn lỗi loại trừ đã được hồ sơ đợt đó đối chiếu trên baseline chưa sửa: `TestStoreCommandUploads` trả `upstream failure` ở bốn subcase; `TestLocalIP` không tìm được địa chỉ phù hợp; hai test `TestHalfClose`/`TestTailcat` bị từ chối quyền netlink. Xem `baseline-known-failures.log`, `baseline-tailcat.log`, `full-regression.log`. Không coi đây là toàn bộ suite không loại trừ đều PASS.

## Build và checksum lịch sử

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -buildvcs=false -trimpath -tags netgo,osusergo,croc_no_tailcat -ldflags='-s -w -buildid=' -o dist/linux-amd64/croc .
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -buildvcs=false -trimpath -tags netgo,osusergo,croc_no_tailcat -ldflags='-s -w -buildid=' -o dist/windows-amd64/croc.exe .
```

Các binary của đợt này vẫn báo `11.6.6`. Hash sau chỉ nhận diện **binary lịch sử đã bàn giao**, không phải checksum cam kết cho bản hiện tại:

```text
615bb9936f2ac483de29c7c32ccccb35389c191bb90f5e5322aac1c60b6aa406  croc
0755927d38f3e15a29acce9b36061963d946fe544d61214cedf6c718dfd6fdc7  croc.exe
```

Danh sách thay đổi cũ ở [changed-files.txt](docs/usability/changed-files.txt), diff ở `docs/usability/changes.patch`, bước khảo sát trước sửa ở [INSPECTION.md](docs/usability/INSPECTION.md). Không dùng các đường dẫn/checksum này thay cho manifest của một gói bàn giao mới.

## Giới hạn của đợt kiểm chứng

Không chạy Windows/Wine, Docker hoặc transfer cloud có xác thực trong đợt ghi lại này; không sửa VM, firewall, DNS, systemd hay địa chỉ cloud. Kết quả Linux–Windows/Windows–Windows do chủ dự án báo ở thời điểm đó thuộc bản trước. Các lần kiểm tra sau được tách trong [TESTING.md](TESTING.md).

Ở mốc lịch sử của tài liệu này, cặp nhúng chỉ có primary. Cấu hình hiện tại đã thêm backup C+D; xem `SETUP_GUIDE.md` và `CLOUD_BACKUP_IMPLEMENTATION.md`. File 1–32.768 byte và symlink vẫn bị từ chối; file rỗng được hỗ trợ. Chunk đã xác minh nằm trong RAM, không phục hồi sau khi tắt client.
