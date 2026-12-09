# Hướng dẫn sử dụng Multi-Relay Croc

## Gửi và nhận thông thường

Dùng bản `croc`/`croc.exe` của dự án trên cả hai đầu. Không cần Go, WSL hay YAML nếu chỉ sử dụng binary. File không rỗng phải **lớn hơn 32.768 byte**.

| Máy | Linux | Windows PowerShell |
|---|---|---|
| Gửi | `./croc send file.zip` | `.\croc.exe send "file.zip"` |
| Nhận | `./croc` | `.\croc.exe` |

Linux cần `chmod +x ./croc` một lần. CMD dùng `croc.exe` thay cho `.\croc.exe`. Mở máy nhận tại thư mục muốn lưu file.

Hai bên nhập mật khẩu relay khi được hỏi; ký tự không hiện trên màn hình. Người gửi lấy mã truyền và chia sẻ riêng cho người nhận. Người nhận nhập mã tại `Enter receive code:` rồi xác nhận. Mật khẩu relay là quyền truy cập máy chủ, **khác mã truyền**. Mật khẩu nhập ở prompt chỉ nằm trong RAM và phải nhập lại ở lần chạy sau.

Sau khi hoàn tất, so sánh `sha256sum file.zip` trên Linux hoặc `Get-FileHash .\file.zip -Algorithm SHA256` trên PowerShell.

## Cặp relay mặc định

Cấu hình được nhúng từ `src/multirelay/defaults.yaml`: A `34.1.199.227`, B `35.213.116.148`; cả hai dùng TCP điều khiển `19009` và dữ liệu `19010`. A chuyển chunk chẵn, B chuyển chunk lẻ.

Cả hai dịch vụ phải hoạt động và firewall cho phép kết nối. Nếu chạy relay trong terminal foreground, giữ tiến trình/phiên đó sống; nếu đã cài service, kiểm tra service đang chạy. Tài liệu này không tự thay cấu hình triển khai trên VM.

Cặp nhúng chưa có backup cloud. Một relay hỏng có thể làm truyền thất bại; chương trình không chuyển sang relay công cộng. Nếu địa chỉ VM đổi, cập nhật YAML nhúng, các test kỳ vọng địa chỉ và tài liệu liên quan, build rồi phân phối cùng bản mới cho hai đầu.

## Khi cần YAML riêng

Thứ tự chọn cấu hình cho gửi/nhận thông thường:

1. Cờ `--multirelay-config`.
2. Biến `CROC_MULTIRELAY_CONFIG`.
3. File `multirelay.yaml` trong thư mục cấu hình Croc.
4. Cặp nhúng, nếu không chọn định tuyến/chế độ Croc cũ rõ ràng.

Thư mục cấu hình ưu tiên `CROC_CONFIG_DIR`, sau đó `$XDG_CONFIG_HOME/croc`, rồi `$HOME/.config/croc`, theo cách triển khai hiện tại trên cả Windows/Linux. File được chọn rõ mà thiếu, hoặc file được chọn không hợp lệ, sẽ gây lỗi. Không tự lấy cấu hình của bên kia.

```sh
./croc --multirelay-config ./relays-remote.yaml send file.zip
./croc --multirelay-config ./relays-remote.yaml
```

PowerShell dùng `.\croc.exe --multirelay-config .\relays-remote.yaml ...`. Hai bên dùng cùng cấu hình, bao gồm thứ tự các cặp. Xem [cấu hình mẫu](examples/multirelay/relays.yaml). Muốn failover cần ít nhất hai cặp không dùng lại relay.

Cấu hình riêng dùng biến `password_env` của từng relay và không hỏi mật khẩu cặp nhúng. Nếu relay không khai báo `password_env`, cơ chế mật khẩu dự phòng hiện có được giữ. Với cặp nhúng, `CROC_REMOTE_RELAY_PASS` không rỗng sẽ thay prompt, phù hợp chạy tự động. Không ghi mật khẩu vào source, YAML, tham số lệnh hoặc Git.

## Chế độ Croc cũ và cập nhật

`--single-relay` chủ động chọn chế độ cũ, bỏ qua pool đã cài; không kết hợp với cờ/biến chọn cấu hình Multi-Relay riêng. Khi không chọn pool riêng, các tùy chọn rõ ràng như `--relay`, `--relay6`, `--local`, `--ip`, `send --no-multi`, `send --qrcode`, `send --transport derp`, hoặc địa chỉ/chế độ cũ đã nhớ vẫn có thể chọn cách chạy cũ. `--transport relay` và `send --no-local` không tự tắt cặp nhúng.

Sau khi Multi-Relay được chọn, lỗi không làm chương trình hạ xuống một relay/P2P. Các lệnh relay server, SSH, store, revoke, help, version và completion có đường xử lý riêng, không tự hỏi mật khẩu cặp nhúng cho client.

Kiểm tra cập nhật upstream mặc định tắt. `CROC_DO_CHECK=1`, `CROC_NO_UPDATE_CHECK=0` hoặc `--no-update-check=false` chủ động bật; `CROC_DO_CHECK=0` tắt. `update --check` chỉ xem upstream. `update`/`upgrade` không cài upstream vào fork; lấy binary fork mới từ người quản lý.

## Build Linux và Windows

Chạy tại `source/` với Go 1.27.3 trở lên. Chỉ địa chỉ/cổng công khai được nhúng; không đưa mật khẩu vào cờ build.

```sh
mkdir -p dist/linux-amd64 dist/windows-amd64
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -buildvcs=false -trimpath -tags netgo,osusergo,croc_no_tailcat -ldflags='-s -w -buildid=' -o dist/linux-amd64/croc .
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -buildvcs=false -trimpath -tags netgo,osusergo,croc_no_tailcat -ldflags='-s -w -buildid=' -o dist/windows-amd64/croc.exe .
sha256sum dist/linux-amd64/croc dist/windows-amd64/croc.exe
```

Nếu build trên PowerShell:

```powershell
$env:CGO_ENABLED = "0"
$env:GOARCH = "amd64"
$env:GOOS = "windows"
go build -buildvcs=false -trimpath -tags netgo,osusergo,croc_no_tailcat -ldflags="-s -w -buildid=" -o dist/windows-amd64/croc.exe .
Get-FileHash .\dist\windows-amd64\croc.exe -Algorithm SHA256
```

Tag `croc_no_tailcat` tạo bản dùng relay, không hỗ trợ chia sẻ SSH/Tailcat. Không cần phân phối `croc-update`. Kiểm tra đúng binary cuối trước khi thay bản đang dùng.

## Demo local và relay riêng

```sh
python3 scripts/multirelay/demo.py --binary ./dist/linux-amd64/croc
python3 scripts/multirelay/demo.py --binary ./dist/linux-amd64/croc --kill a
python3 scripts/multirelay/demo.py --binary ./dist/linux-amd64/croc --kill b
```

Script cần Python 3, tạo bốn relay local và kiểm tra chuyển cặp. Credential của demo chỉ dùng local. Bốn process local không chứng minh cách ly địa lý. Docker Compose tùy chọn ở [deploy/multirelay/compose.yaml](deploy/multirelay/compose.yaml); trạng thái kiểm chứng ở [TESTING.md](TESTING.md).

Relay server giữ lệnh cũ, mật khẩu từ `CROC_PASS`. Ví dụ cho phát triển:

```sh
./croc relay --host 127.0.0.1 --ports 9009,9010
```

## Xử lý lỗi

| Thông báo/tình huống | Việc cần kiểm tra |
|---|---|
| `relay password required` | Dùng terminal tương tác hoặc credential môi trường cho tác vụ tự động |
| `relay password input canceled or closed` | Nhập bị hủy/EOF; chạy lại, kiểm tra terminal đã khôi phục |
| `no unused multirelay pair remains` | Kiểm tra cả hai relay, IP, cổng, firewall và mật khẩu; cặp nhúng không có backup |
| `authenticated ... mismatch` | Đồng bộ executable/YAML, thứ tự cặp và phiên bản giao thức |
| File nhỏ bị từ chối | Dùng file trên 32.768 byte; file rỗng là trường hợp riêng |
| File nhận còn dở | Không coi là thành công; resume tự động chỉ giữ trong cùng tiến trình |

Thực hiện [kiểm tra thủ công](MANUAL_ACCEPTANCE.md) trên máy demo thật. Build chéo Windows không chứng minh prompt và truyền file native Windows đã chạy đúng.
