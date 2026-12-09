# Kiểm tra DashBeam CLI — 31/10/2026

Bản ghi lịch sử của Croc gốc, không phải phép đo Multi-Relay. Trang [tải CLI DashBeam](https://www.dashbeam.net/en/downloads) được bản ghi gốc xác định dùng [iroh Sendme](https://github.com/n0-computer/sendme). Đợt đo dùng binary Sendme 0.37.1 trên macOS arm64/Linux x86_64, đối chiếu SHA-256 archive trước cài.

Mac gửi tới `root@134.122.43.205`, DigitalOcean Toronto. WAV dài 317.520.080 byte (302,81 MiB). Sender đã chờ với ticket trước khi tính giờ; receiver dùng thư mục mới và transport mặc định. Đồng hồ `time.perf_counter()` trên máy nhận tính từ mở lệnh tới exit thành công, **không tính** mở SSH hoặc kiểm tra hash sau đó. Vì cách tính khác, không gộp với benchmark đầy đủ ngày 01/11.

| Công cụ | Thời gian nhận | Tốc độ MB/s | Byte nhận | Exit code |
|---|---:|---:|---:|---:|
| DashBeam / Sendme 0.37.1 | 109.481942 s | 2.900205 | 317520080 | 0 |

MB/s dùng đơn vị thập phân. Hash nguồn/đích: `a692d566b00e9a4173ee20e2b7113cb12b204300e39e2953ab0c3dc8f26d9ec4`.

```sh
sendme send --no-progress ~/Music/audio.wav
sendme receive --no-progress YOUR-TICKET
```

Lệnh nhận chạy ở thư mục rỗng và thay `YOUR-TICKET` bằng ticket thực. Log lịch sử nằm tại `/root/croc-dashbeam-trial-20261031/sendme-1/result.json` và `receiver.log`; không phải file trong checkout. Chưa đo lại trong đợt Việt hóa.
