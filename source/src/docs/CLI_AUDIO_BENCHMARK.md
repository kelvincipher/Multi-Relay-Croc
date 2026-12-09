# Đo truyền file âm thanh — 01/11/2026

Đây là benchmark lịch sử của Croc gốc, **không phải benchmark Multi-Relay** và chưa được chạy lại trong đợt Việt hóa. Các bản build local chưa phát hành được nhận diện bằng hash/source trong [JSON gốc](CLI_AUDIO_BENCHMARK.json).

## Dữ liệu và cách đo

File WAV 317.520.080 byte, SHA-256 `a692d566b00e9a4173ee20e2b7113cb12b204300e39e2953ab0c3dc8f26d9ec4`. Gửi từ Mac14,15 arm64, macOS 26.5.2 tới Ubuntu 24.04.4 amd64, một CPU, DigitalOcean Toronto (`root@134.122.43.205`). Mọi lần nhận thành công đều khớp kích thước và hash.

Mỗi công cụ có ba lượt; bảng lấy trung vị. Đồng hồ monotonic tính từ trước khi mở sender tới thông báo file dùng được tại máy nhận, gồm chuẩn bị, khởi động receiver, kết nối, truyền và độ trễ điều phối; không tính mở SSH và kiểm tra hash độc lập sau đó. Timeout 900 giây. Tốc độ MB/s = byte / 1.000.000 / giây. Đây chỉ là kết quả cho file và tuyến mạng này.

| Bản build / công cụ | Thời gian | Tốc độ thực tế |
| --- | ---: | ---: |
| croc — bản local mới | 8.52 s | 37.27 MB/s |
| derphole | 10.65 s | 29.80 MB/s |
| croc — bản local trước | 11.67 s | 27.21 MB/s |

Thời gian từng lượt: Croc mới 9.929542 / 8.519712 / 8.142030 giây; derphole 10.653636 / 20.351070 / 10.636568; Croc trước 11.586485 / 11.722892 / 11.667700. Trung vị giảm 20,0% so với derphole và 27,0% so với bản Croc trước.

## Thay đổi được đánh giá

Dò nén trước đây chỉ đọc 256 KiB đầu, dễ đánh giá sai WAV có phần đầu yên lặng. Với file trên 32 MiB, ngân sách đọc 256 KiB được chia vào năm cửa sổ; chỉ nén nếu ít nhất ba cửa sổ tiết kiệm trên 5%. File nhỏ/bundle giữ cách dò cũ. Khả năng nén từng file được thương lượng với peer; không đổi khung wire, mã hóa hay kiểm tra an toàn.

Chẩn đoán ghi 8,04/9,74 giây CPU mẫu cho giải nén; đối chứng không nén 10,84 giây và ép Tailcat trực tiếp không nén 35,94 giây. Các lượt chẩn đoán không nằm trong bảng. Hồ sơ cũ ghi unit/race trọng tâm, truyền tương thích hai chiều với bản phát hành và kiểm tra clone 532 file đều đạt.

## Tái hiện tại đúng mốc nguồn

Base ban đầu `f5e643f0dcd76b3b39e768a95ca58720b8a73085`; bản vá và fingerprint đầy đủ ở JSON. Binary báo 11.6.1 nên chỉ chuỗi phiên bản không đủ nhận diện. Các lệnh lịch sử dùng biến đường dẫn `BENCH_ROOT` và bản Croc **trước mặc định Multi-Relay**:

```sh
CGO_ENABLED=0 go build -buildvcs=false -trimpath -tags netgo,osusergo \
  -ldflags='-s -w -buildid=' -o "$BENCH_ROOT/performance/croc-audio" .
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -buildvcs=false -trimpath \
  -tags netgo,osusergo -ldflags='-s -w -buildid=' \
  -o "$BENCH_ROOT/performance/croc-audio-linux-amd64" .

# Người gửi
"$BENCH_ROOT/performance/croc-audio" --yes --ignore-stdin --disable-clipboard \
  send /Users/zns/Music/audio.wav

# Người nhận, thư mục mới
CROC_SECRET=CODE /root/croc-audio-benchmark-20261101T173618Z/performance/croc-audio \
  --yes --ignore-stdin --disable-clipboard
```

Derphole dùng v0.18.2, `send ... --hide-progress` / `receive CODE --hide-progress`. Seed thứ tự ba lượt: `202611010201`, `202611010202`, `202611010203`. Artifact lịch sử ở `/Users/zns/.cache/croc-audio-benchmark/20261101T173618Z` và `/root/croc-audio-benchmark-20261101T173618Z`; các đường dẫn đó không phải file có sẵn trong checkout.

## So sánh đủ các công cụ

Cùng file/tuyến mạng, ba lượt thành công và hash khớp mới có thời gian đại diện. Croc/derphole lấy bộ lượt tối ưu đã ghép cặp; công cụ khác hoàn tất các lượt còn thiếu. AirPipe bị ngắt ở một lượt trước đó được loại khỏi thống kê. WebWormhole nhận đúng byte nhưng báo lỗi đóng kết nối, nên không có trung vị hợp lệ.

| Công cụ | Thời gian | Tốc độ thực tế |
| --- | ---: | ---: |
| croc | 8.52 s | 37.27 MB/s |
| derphole | 10.65 s | 29.80 MB/s |
| wormhole-william | 126.81 s | 2.50 MB/s |
| iroh Sendme / DashBeam CLI | 129.72 s | 2.45 MB/s |
| Magic Wormhole | 150.36 s | 2.11 MB/s |
| Floe | 190.69 s | 1.67 MB/s |
| AirPipe | 200.26 s | 1.59 MB/s |
| WebWormhole | Truyền thất bại | — |

## Số liệu cũ để đối chiếu

Bảng sau thuộc thí nghiệm 23/08/2026 với file 303 MB từ Hetzner US West tới DigitalOcean US East, trừ DashBeam đo 31/10/2026 với file 317,5 MB Mac → Toronto. Đồng hồ và dữ liệu khác bảng chính, không gộp chúng để suy ra mức cải thiện.

| Công cụ | Thời gian | Tốc độ thực tế |
| --- | ---: | ---: |
| croc | 7.2 s | 42.1 MB/s |
| derphole | 9.6 s | 31.6 MB/s |
| Magic Wormhole | 11.5 s | 26.3 MB/s |
| iroh Sendme | 20.7 s | 14.6 MB/s |
| wormhole-william | 42.4 s | 7.15 MB/s |
| DashBeam (Sendme CLI) | 109.5 s | 2.90 MB/s |
| AirPipe | 110.0 s | 2.75 MB/s |
| Floe | 116.6 s | 2.60 MB/s |
| WebWormhole | 156.5 s | 1.94 MB/s |

## Đối chứng SSH

Cùng payload và endpoint, ba lượt sao chép đầy đủ. SSH được tính trong thời gian này. Xem [cách đo SCP/rsync](CLI_SSH_BENCHMARK.md).

| Công cụ | Thời gian | Tốc độ thực tế |
| --- | ---: | ---: |
| SCP | 159.52 s | 1.99 MB/s |
| rsync | 171.76 s | 1.85 MB/s |
