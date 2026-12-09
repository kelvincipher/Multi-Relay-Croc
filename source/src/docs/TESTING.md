# Kiểm tra các hành vi Croc kế thừa

Các ví dụ ở đây dành cho Croc cũ/legacy. Kiểm thử hai relay của dự án nằm trong [TESTING.md cấp source](../../TESTING.md).

## Kiểm tra cập nhật

Fork mặc định tắt thông báo upstream. `CROC_DO_CHECK=1` chủ động kiểm tra, bỏ qua cache 24 giờ và chờ tối đa hai giây trước khi truyền; lỗi kiểm tra không làm thất bại phiên, `--quiet` vẫn không hiển thị thông báo. Không đồng nghĩa được cài upstream vào fork.

```bash
CROC_DO_CHECK=1 croc send file.zip
CROC_DO_CHECK=0 croc send file.zip
```

Dùng file trên 32.768 byte nếu gửi bằng mặc định Multi-Relay. `CROC_DO_CHECK=0` không gửi yêu cầu, không đọc/ghi `version-check.json`. `--no-update-check`/`CROC_NO_UPDATE_CHECK=1` cũng tắt trừ khi bị `CROC_DO_CHECK=1` chủ động ghi đè. `update --check` là thao tác đọc riêng; `update`/`upgrade` cài upstream bị fork chặn.

## Thử reconnect một relay local

Đây không phải full-pair failover. Cần file lớn tại `/tmp/croc-big.bin`, terminal riêng và công cụ `ss`. Chạy từ `source/`:

```bash
go build -o /tmp/croc-legacy-test .
/tmp/croc-legacy-test relay --host 127.0.0.1 --ports 9009,9010
```

Máy nhận, trong thư mục thử nghiệm mới để tránh ghi đè dữ liệu khác:

```bash
CROC_SECRET=test-reconnect-code /tmp/croc-legacy-test --single-relay --relay 127.0.0.1:9009 --debug --yes
```

Máy gửi:

```bash
/tmp/croc-legacy-test --single-relay --relay 127.0.0.1:9009 --throttleUpload 512K --no-compress send --code test-reconnect-code --no-local --no-multi /tmp/croc-big.bin
```

Mã cố định chỉ dùng cho thử local. Nếu cấu hình riêng đang được chọn qua `CROC_MULTIRELAY_CONFIG`, loại biến đó khỏi shell thử để không xung đột với `--single-relay`.

Khi đang truyền, ngắt socket dữ liệu hoặc điều khiển:

```bash
sudo ss -K dst 127.0.0.1 dport = :9010
sudo ss -K dst 127.0.0.1 dport = :9009
```

Chỉ thực hiện với tiến trình thử nghiệm được phép gián đoạn. Dùng `sudo ss -tnp` để xác định đúng socket nếu cổng khác. Kiểm tra chương trình tiếp tục hoặc báo lỗi đúng, rồi so sánh hash file hoàn tất. Hai lệnh ngắt là hai tình huống thử riêng.
