# Hướng dẫn sử dụng Multi-Relay Croc

## Người gửi và người nhận trên Windows

Tải `croc.exe`, mở PowerShell trong thư mục có chương trình. Người gửi chạy:

```powershell
.\croc.exe send "file.zip"
```

Người nhận mở chương trình từ thư mục muốn lưu file:

```powershell
.\croc.exe
```

CMD cũng dùng được: `croc.exe send "file.zip"` và `croc.exe`. Nhập mật khẩu truy cập relay khi được hỏi; ký tự không hiển thị trên màn hình. Người gửi lấy mã truyền do chương trình tạo rồi gửi riêng cho người nhận. Người nhận nhập mã tại `Enter receive code:` và xác nhận nhận file. Mật khẩu relay do người quản lý cung cấp, khác với mã truyền file. Mỗi lần chạy nhập lại mật khẩu; chương trình không lưu mật khẩu đã nhập.

Không cần cài Go, WSL, cấu hình PATH, tạo YAML hoặc đặt biến môi trường. File không rỗng phải lớn hơn 32.768 byte.

## Người gửi và người nhận trên Linux

Tải `croc`, cấp quyền thực thi một lần:

```sh
chmod +x ./croc
```

Người gửi chạy:

```sh
./croc send file.zip
```

Người nhận chạy từ thư mục muốn lưu file:

```sh
./croc
```

Nhập mật khẩu relay ở prompt ẩn, trao đổi riêng mã truyền do người gửi nhận được, nhập mã ở máy nhận và xác nhận. Giữ nguyên chính sách upstream trên Unix: mặc định nhập mã tương tác thay vì đặt mã vào command line. Không cần thêm `--no-update-check` hoặc `--multirelay-config`.

## Điều kiện của hai relay mặc định

Cặp `primary` gồm Relay A `34.1.133.44` (Singapore) rồi Relay B `35.213.33.213` (Tokyo); control TCP `19009`, data TCP `19010`. Thứ tự A/B cố định cho parity chẵn/lẻ. Hai dịch vụ relay và bốn endpoint TCP phải hoạt động, firewall cho phép kết nối. Phiên SSH đang chạy relay phải tiếp tục mở; thiết lập systemd nằm ngoài thay đổi này.

Hai IP hiện là IP ephemeral. Nếu IP đổi, người quản lý cập nhật `src/multirelay/defaults.yaml` và build lại cả hai bản, rồi phân phối cùng cấu hình mới cho hai phía. Không có dịch vụ tải cấu hình từ xa. Cặp mặc định không có backup: lỗi relay hoặc sai mật khẩu kết thúc bằng lỗi sau khi hết cặp, không chuyển sang relay public. Không hạ kiểm tra fingerprint để kết nối hai bản cấu hình khác nhau.

## Cấu hình nâng cao và chế độ legacy

Thứ tự lựa chọn cho gửi/nhận file thông thường:

1. `--multirelay-config /path/relays.yaml`.
2. `CROC_MULTIRELAY_CONFIG`.
3. File `multirelay.yaml` đã cài trong thư mục cấu hình Croc.
4. Cặp được nhúng trong executable, nếu không yêu cầu định tuyến/chế độ legacy rõ ràng.

Thư mục cấu hình ưu tiên `CROC_CONFIG_DIR`, rồi `$XDG_CONFIG_HOME/croc`, rồi `$HOME/.config/croc`, theo codebase trên cả Windows và Linux. File được chọn mà sai/mất phải báo lỗi; file đã cài mà sai cũng báo lỗi. Hai phía dùng cùng cấu hình. Ví dụ Linux:

```sh
./croc --multirelay-config ./relays-remote.yaml send file.zip
./croc --multirelay-config ./relays-remote.yaml
```

PowerShell:

```powershell
.\croc.exe --multirelay-config .\relays-remote.yaml send "file.zip"
.\croc.exe --multirelay-config .\relays-remote.yaml
```

Cấu hình custom giữ nguyên `password_env` riêng của từng relay; chương trình không giả định các relay custom chung mật khẩu và không hiện prompt mật khẩu mới cho chúng. Relay không khai báo `password_env` giữ cơ chế fallback password hiện có. Với cặp nhúng, nếu `CROC_REMOTE_RELAY_PASS` có giá trị không rỗng thì dùng trực tiếp, nếu không thì hỏi tương tác. Biến này không thay thế các biến riêng của cấu hình custom.

Chạy không tương tác cần cung cấp credential qua môi trường của hệ thống automation. Nếu thiếu, chương trình báo cách xử lý thay vì chờ password vô hạn. Không đặt mật khẩu vào command line hoặc commit vào Git. Với mật khẩu đã có nhưng sai, cơ chế xác thực relay hiện có trả lỗi; kiểm tra mật khẩu với người quản lý và chạy lại.

`--single-relay` chủ động dùng Croc legacy, bỏ qua file pool đã cài; không kết hợp với flag/biến chọn pool custom. Các tùy chọn explicit `--relay`, `--relay6`, `--local`, `--ip`, `send --no-multi`, `send --qrcode`, `send --transport derp` giữ cách chạy legacy khi không chọn pool custom. Các địa chỉ/chế độ legacy đã nhớ cũng được giữ. Pool custom vẫn giữ kiểm tra tương thích hiện có. `--transport relay` và `send --no-local` không tắt cặp nhúng. Các lệnh relay server, ssh, store, revoke, help, version và completion không tự tải cặp nhúng hoặc hỏi mật khẩu client.

Thông báo cập nhật upstream mặc định tắt, kể cả cấu hình đã nhớ từ bản trước không lưu lựa chọn này. `--no-update-check=false`, `CROC_NO_UPDATE_CHECK=0` hoặc `CROC_DO_CHECK=1` chủ động bật kiểm tra upstream; `CROC_DO_CHECK=0` tắt kiểm tra. `croc update --check` chỉ xem phiên bản upstream, không xác định bản mới nhất của fork. `croc update` và `croc upgrade` không cài upstream; thay executable bằng bản fork được build mới từ người quản lý.

## Build và sửa địa chỉ mặc định

Chạy trong `source/`, dùng Go 1.27.3 trở lên. Mật khẩu riêng không được có trong YAML, source hoặc build flags. Chỉ sửa địa chỉ/port public trong `src/multirelay/defaults.yaml`, giữ schema và thứ tự relay. Loader hiện có kiểm tra YAML và fingerprint; không tạo file config tạm cho người dùng.

Build theo quy ước CGO tắt, trimpath và strip của repository. Tag `croc_no_tailcat` đã được dùng cho bản Windows trước đây; hai binary phân phối này dùng cùng tag relay-only. Tên phát triển cũ vẫn dùng được nếu đổi đường dẫn `-o`.

Linux shell, tạo output riêng trước khi thay binary đang hoạt động:

```sh
mkdir -p dist/linux-amd64 dist/windows-amd64
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -buildvcs=false -trimpath -tags netgo,osusergo,croc_no_tailcat -ldflags='-s -w -buildid=' -o dist/linux-amd64/croc .
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -buildvcs=false -trimpath -tags netgo,osusergo,croc_no_tailcat -ldflags='-s -w -buildid=' -o dist/windows-amd64/croc.exe .
sha256sum dist/linux-amd64/croc dist/windows-amd64/croc.exe
```

Native PowerShell, khi người phát triển có Go:

```powershell
$env:CGO_ENABLED = "0"
$env:GOARCH = "amd64"
$env:GOOS = "windows"
go build -buildvcs=false -trimpath -tags netgo,osusergo,croc_no_tailcat -ldflags="-s -w -buildid=" -o dist/windows-amd64/croc.exe .
Get-FileHash .\dist\windows-amd64\croc.exe -Algorithm SHA256
```

Kiểm thử trước khi phân phối lại; ghi SHA-256 cho đúng file cuối. Không cần build hoặc phân phối `croc-update` cho người dùng này.

## Demo và triển khai nâng cao

Demo local cần Python 3 và executable đã build. Script tạo bốn relay process để kiểm tra một cặp chính và một cặp backup, không tạo thêm server cloud:

```sh
python3 scripts/multirelay/demo.py --binary ./dist/linux-amd64/croc
python3 scripts/multirelay/demo.py --binary ./dist/linux-amd64/croc --kill a
python3 scripts/multirelay/demo.py --binary ./dist/linux-amd64/croc --kill b
```

Các fixture mật khẩu/mã trong demo chỉ dùng localhost. Cấu hình custom chọn explicit nên không hỏi mật khẩu cặp cloud. Demo kiểm tra SHA-256 và dọn process. Backup trong demo không có nghĩa triển khai cloud hiện có backup.

Relay server giữ lệnh và biến `CROC_PASS` hiện có. Ví dụ host loopback cho phát triển:

```sh
./croc relay --host 127.0.0.1 --ports 9009,9010
```

Cấu hình mẫu nằm ở `examples/multirelay/relays.yaml`. Docker Compose tùy chọn nằm ở `deploy/multirelay/compose.yaml`; chưa chạy Docker trong đợt thay đổi này. Không coi bốn process local là bằng chứng cách ly địa lý.

## Lỗi và giới hạn

- `relay password required`: mở terminal tương tác hoặc cấu hình credential môi trường cho automation.
- `relay password input canceled or closed`: nhập bị hủy/EOF; chạy lại. Ctrl-C hoặc cancellation khôi phục terminal.
- `no unused multirelay pair remains`: kiểm tra cả hai relay, firewall, IP và mật khẩu. Cặp nhúng chỉ có một lần thử; nhập lại mật khẩu đúng và bắt đầu transfer mới.
- `authenticated ... mismatch`: hai đầu khác cấu hình/protocol/attempt; đồng bộ bản executable hoặc YAML custom.
- File 1–32.768 byte bị từ chối; dùng file lớn hơn. File rỗng được xử lý bằng metadata. Không hỗ trợ symlink trong Multi-Relay.
- Khôi phục chunk chỉ trong cùng process; khởi động lại không phục hồi bảng verified trong RAM. File dở dang không phải kết quả thành công.

Bản cũ được chủ dự án báo đã chạy Linux → Windows và Windows → Windows. Bản cập nhật được kiểm thử trên Linux và cross-compile Windows AMD64; cần thực hiện [MANUAL_ACCEPTANCE.md](MANUAL_ACCEPTANCE.md) trên Windows thật. Không coi cross-compile hoặc kết quả bản cũ là đã kiểm thử runtime bản Windows mới. Chi tiết kết quả, base commit và giới hạn thực thi nằm trong [USABILITY_IMPLEMENTATION.md](USABILITY_IMPLEMENTATION.md).
