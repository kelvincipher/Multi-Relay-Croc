# Đo truyền repository — 01/11/2026

Bản ghi lịch sử của Croc gốc cho bài [How fast is croc?](https://getcroc.com/blog/croc-cli-speed-comparison), không phải kết quả Multi-Relay hiện tại. [JSON](CLI_FOLDER_BENCHMARK.json) giữ nguồn, hash binary, lệnh và từng lượt đo.

## Dữ liệu và phương pháp

Clone đóng băng ở `cc781806baaa17d29d94209eecf0c85bc178d9e1`: 532 file, 20.708.906 byte, gồm 28 file `.git` và lịch sử 2.719 commit, không thêm build/dependency/symlink. Manifest SHA-256: `5f2140965030d1db1929c193e99867b74ac70db055e9edc41c749866f9313b88`.

Máy gửi Mac14,15, macOS 26.5.2 arm64, 8 CPU/8 GiB; máy nhận Ubuntu 24.04.4 amd64, 1 CPU/961 MiB, DigitalOcean Toronto (`root@134.122.43.205`). Mỗi lượt dùng thư mục/cấu hình mới; ba vòng xáo thứ tự với seed `202611010401`–`202611010403`. Giữ mặc định nén, transport và concurrency. SSH chỉ điều phối.

Đo từ khởi động sender tới thư mục dùng được ở đích, gồm chuẩn bị, mã truyền, receiver, kết nối và giải nén bắt buộc; không tính mở SSH hoặc kiểm chứng độc lập sau đó. AirPipe tính cả tạo/giải ZIP. Timeout 900 giây. Output được đọc qua pipe để tránh `fsync` của progress log làm lệch số đo.

Bảng lấy trung vị ba lượt thành công, MB/s = 20.708.906 / 1.000.000 / giây. Các file nhận phải khớp path/size/hash, commit và `git fsck --full`.

| Công cụ | Lượt 1 (s) | Lượt 2 (s) | Lượt 3 (s) | Trung vị (s) | MB/s |
| --- | ---: | ---: | ---: | ---: | ---: |
| croc | 4.702182 | 4.280003 | 4.418808 | 4.418808 | 4.686537 |
| derphole | 4.608819 | 4.758592 | 4.919216 | 4.758592 | 4.351898 |
| iroh Sendme / DashBeam CLI | 6.371759 | 4.350014 | 8.406795 | 6.371759 | 3.250108 |
| Magic Wormhole | 6.665642 | 12.191651 | 9.138338 | 9.138338 | 2.266157 |
| wormhole-william | 12.971378 | 10.692962 | 10.008926 | 10.692962 | 1.936686 |
| AirPipe | 15.207018 | 13.317141 | 19.468238 | 15.207018 | 1.361799 |
| Floe | 57.839122 | 66.783369 | 53.253666 | 57.839122 | 0.358043 |
| WebWormhole | — | — | — | Không hỗ trợ thư mục | — |

WebWormhole từ chối thư mục khi preflight; không bọc ZIP để tạo số đo thay thế. Sendme là CLI DashBeam khuyến nghị, dùng chung bộ kết quả.

## Bản build và lệnh

Croc ở commit `f41e167877b0cb2900ef1c76b2ba02f9c259de23`, báo 11.6.1. Hash macOS: `6874d4bf37d18a8115d971527064cc04c9c9d27ccb75a631f09343931a4b6a9c`; Linux: `ee13875c09610e6c52ad3de5857e0168c577ff15efe1a3835ec8e181367d1372`. Đây là bản lịch sử cùng [benchmark âm thanh](CLI_AUDIO_BENCHMARK.md), không phải binary fork nhúng hai relay.

| Công cụ | Phiên bản / nguồn |
| --- | --- |
| croc | commit nguồn `f41e167877b0cb2900ef1c76b2ba02f9c259de23` |
| derphole | v0.18.2 |
| Sendme / DashBeam CLI | v0.37.1 |
| Magic Wormhole | 0.24.0, cùng bộ dependency Python đã đóng băng và chuẩn hóa |
| wormhole-william | v1.0.8 |
| AirPipe | v5.0.0 |
| Floe | v1.11.7 |
| WebWormhole | `abf852af0458ba79772d9c26ef01434165f217d8` |

| Công cụ | Người gửi | Người nhận |
| --- | --- | --- |
| croc | `croc-audio --yes --ignore-stdin --disable-clipboard send SOURCE` | `CROC_SECRET=CODE croc-audio --yes --ignore-stdin --disable-clipboard` |
| derphole | `derphole send SOURCE --hide-progress` | `derphole receive CODE --hide-progress` |
| Magic Wormhole | `wormhole send --hide-progress SOURCE` | `wormhole receive --accept-file --hide-progress CODE` |
| Sendme | `sendme send --no-progress SOURCE` | `sendme receive --no-progress TICKET` |
| wormhole-william | `wormhole-william send --hide-progress SOURCE` | `wormhole-william receive --hide-progress CODE`, gửi `y\n` qua stdin |
| AirPipe | `airpipe send --mode p2p SOURCE` | `airpipe download WORD WORD WORD WORD NN`, sau đó giải ZIP bằng Python trong thời gian đo |
| Floe | `floe send SOURCE` | `floe receive --yes CODE` |

`SOURCE` là đường dẫn tuyệt đối tới clone đóng băng; `CODE`/`TICKET` do công cụ sinh. Mỗi lượt dùng `CROC_CONFIG_DIR`/`XDG_CONFIG_HOME` mới, `NO_COLOR=1`, `TERM=dumb`, không ép relay/proxy. Magic Wormhole dùng Python cô lập; WebWormhole build từ source. Chi tiết cờ build, checksum archive và thứ tự từng lượt nằm trong JSON.

## Bằng chứng và giới hạn

Artifact lịch sử: `/Users/zns/.cache/croc-cli-benchmark/20261101T151339Z/folder-refresh-20261101T191225Z`; log remote dưới `/root/croc-cli-benchmark-20261101T151339Z/trials/`. File nhận thành công được dọn sau xác minh. Không coi các đường dẫn của máy thực nghiệm là log có sẵn trong repo.

Croc dùng TCP relay với dữ liệu dưới 128 MiB; Magic Wormhole/Floe báo đường trực tiếp; AirPipe báo p2p nhưng không công bố candidate cuối; công cụ khác không luôn ghi rõ tuyến. Không ép transport. Hồ sơ còn ghi 12 test bài blog, typecheck/build web và kiểm tra màn hình desktop/mobile; không phải đo lại tốc độ.

## Đối chứng SSH

Các lượt thêm dùng cùng dữ liệu và endpoint, tính cả kết nối SSH mới. Xem [CLI_SSH_BENCHMARK.md](CLI_SSH_BENCHMARK.md).

| Công cụ | Thời gian | Tốc độ thực tế |
| --- | ---: | ---: |
| SCP | 158.52 s | 0.13 MB/s |
| rsync | 4.50 s | 4.60 MB/s |
