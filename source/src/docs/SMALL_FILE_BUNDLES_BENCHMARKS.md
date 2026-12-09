# Số đo gộp file nhỏ

Đây là thí nghiệm lịch sử của cơ chế bundle Croc gốc, **không phải benchmark Multi-Relay**. So sánh bản chưa commit với baseline `ebcdc31b413991e4892260b9f43697eb1797f7ca`; tham chiếu `q` giữ ở `05f75b6dbae40352f0c43d6900f244b6602cce32`. Không đưa adaptive controller, resume journal hay tùy chỉnh của tham chiếu đó vào bản triển khai.

## Dữ liệu và build

Đóng băng dữ liệu ngoài checkout, đối chiếu path/size/SHA-256 độc lập sau thời gian đo ở mọi lượt thành công.

| Dữ liệu thử | Số file | Byte chưa nén |
| --- | ---: | ---: |
| Sinh tự động file nhỏ, 1,024–1,039 byte mỗi file | 256 | 264,064 |
| Mã nguồn đóng băng | 278 | 13,699,876 |
| Video đóng băng | 1 | 773,207,161 |

Video có SHA-256 `4a234f1607a136ad648f91439090bfc90fc4f5f85137f84aacc399f34bbd557f`, không lưu video riêng tư trong repository. Fixture nhỏ sinh xác định bằng `scripts/benchmark-bundles.py`. Hai bản native dùng Go 1.27.2 và cùng cờ:

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
  -buildvcs=false -trimpath -tags netgo,osusergo \
  -ldflags='-s -w -buildid=' -o /outside/checkout/bin/new-linux-amd64 .
```

Baseline build trên `git archive` của commit đóng băng. Binary WAN local dùng `GOOS=darwin GOARCH=arm64`; hash binary và manifest giữ cùng artifact. Sửa bổ sung handle ghi trên Windows trước `Sync` và assertion quyền Unix không thay đường chạy Linux/macOS đã đo; hash source cuối và binary đo được giữ riêng.

## Tuyến TCP có kiểm soát

Harness tạo hai network namespace Linux, nối veth và đặt `tc netem` 37,5 ms mỗi chiều, ping xác nhận RTT 75 ms. Relay nằm ở namespace thứ hai. Hai bản cùng dùng tám kết nối dữ liệu, chunk 32 KiB, xxhash và cách dò nén; video cùng dùng `--no-compress`.

Các lượt xen kẽ cũ/mới, đích và phòng relay mới. Thời gian toàn trình gồm mở process, chuẩn bị metadata/hash, transport, payload, xác minh đích và hoàn tất. Output đọc qua pipe; các lượt thử ban đầu ghi progress trực tiếp gây `fsync` được loại. Lấy mẫu file tạm mỗi 5 ms và socket mỗi 100 ms; sau thành công phải hết spool/staging rò rỉ.

Chạy trên Linux rảnh với root, Python 3.12+, `ip`, `tc`, `ping`; thay các đường dẫn mẫu bằng dữ liệu/binary đóng băng:

```sh
python3 scripts/benchmark-bundles.py \
  --base /outside/checkout/bin/base-linux-amd64 \
  --new /outside/checkout/bin/new-linux-amd64 \
  --source-dir /outside/checkout/inputs/src \
  --video /outside/checkout/inputs/video \
  --artifacts /outside/checkout/results/controlled \
  --repeats 3 --rtt-ms 75
```

Harness chỉ đổi namespace của mình và dọn khi thoát. `--resume` chỉ tái dùng kết quả khi khớp hash binary/input; lượt lỗi giữ riêng. Bảng là trung vị [nhỏ nhất–lớn nhất], đơn vị giây.

| Chiều | Truyền từng file | Gộp tự động | Tăng tốc theo trung vị |
| --- | ---: | ---: | ---: |
| Gửi lên | 41.936 [41.806–42.147] | 4.756 [3.763–4.789] | 8.82× |
| Tải xuống | 42.010 [41.842–42.046] | 4.415 [3.874–4.427] | 9.52× |

256 file dùng hai bundle 128 thành viên và mười thông điệp điều khiển, vượt ngưỡng tăng tốc 4× ở cả hai chiều.

| Dữ liệu và chế độ | Chiều | Bản cũ | Bản mới | Số lượt mỗi bản |
| --- | --- | ---: | ---: | ---: |
| Mã nguồn, file thông thường | Gửi lên | 48.071 [47.630–48.121] | 8.285 [6.557–8.333] | 3 |
| Mã nguồn, file thông thường | Tải xuống | 48.449 [48.145–49.893] | 8.556 [6.859–8.904] | 3 |
| Mã nguồn, đối chứng ZIP chủ động | Gửi lên | 5.164 [4.560–5.175] | 4.838 [4.466–7.190] | 3 |
| Mã nguồn, đối chứng ZIP chủ động | Tải xuống | 7.947 [7.583–9.036] | 8.064 [7.241–8.548] | 3 |
| 773 MB video | Gửi lên | 26.155 [24.907–28.155] | 23.519 [15.100–27.998] | 6 |
| 773 MB video | Tải xuống | 83.760 [81.982–93.313] | 63.491 [45.882–154.342] | 3 |

Đo riêng payload theo sự kiện byte giải mã đầu tiên và nhận xong, không gồm startup/hash. MB/s thập phân:

| Chiều | Bản cũ MB/s | Bản mới MB/s | Thay đổi trung vị | Số lượt mỗi bản |
| --- | ---: | ---: | ---: | ---: |
| Gửi lên | 53.60 [48.47–56.28] | 56.62 [45.40–99.78] | +5.63% | 6 |
| Tải xuống | 10.66 [9.12–10.67] | 14.41 [5.36–22.17] | +35.18% | 3 |

Không tái hiện giảm thông lượng trung vị trên 5% trên tuyến kiểm soát, nhưng chiều xuống dao động lớn. Kiểm tra qdisc không thấy drop tại điểm quan sát. Không diễn giải khác biệt này thành tối ưu file lớn; khung file lớn/số kết nối/nén giữ nguyên.

## WAN

SSH chỉ điều phối và kiểm chứng; dữ liệu đi qua relay Croc riêng với cùng cấu hình hai bản. Chép `bundle_remote_runner.py` và `bundle_bench_common.py` vào thư mục artifact remote. Manifest có map `src`/`large`, mỗi path mang `size`/`sha256`; JSON relay riêng chứa `port`/`password`, không đưa credential vào Git.

```sh
python3 scripts/benchmark-bundles-wan.py \
  --artifacts /outside/checkout/results/wan \
  --host user@host --relay-host host \
  --remote-root /remote/bundle-benchmark \
  --relay-settings /private/relay-settings.json \
  --manifest /outside/checkout/input-manifests.json \
  --source /outside/checkout/inputs/src \
  --video /outside/checkout/inputs/video \
  --remote-source /remote/inputs/src --remote-video /remote/inputs/video \
  --local-base /outside/checkout/bin/base-darwin-arm64 \
  --local-new /outside/checkout/bin/new-darwin-arm64 \
  --remote-base /remote/bundle-benchmark/bin/base \
  --remote-new /remote/bundle-benchmark/bin/new --repeats 3
```

Thử WAN sau tuyến kiểm soát để tránh tranh CPU/băng thông. Cũ/mới xen kẽ; lặp sáu lượt cho video upload và ZIP chiều lên khi ba lượt đầu chưa rõ. Cả 48 lượt WAN thành công đều khớp path/size/hash.

| Dữ liệu và chế độ | Chiều | Bản cũ | Bản mới | Số lượt mỗi bản |
| --- | --- | ---: | ---: | ---: |
| Mã nguồn, file thông thường | Gửi lên | 41.881 [41.142–42.128] | 8.479 [6.690–8.645] | 3 |
| Mã nguồn, file thông thường | Tải xuống | 64.182 [61.919–70.075] | 6.548 [6.546–7.309] | 3 |
| Mã nguồn, đối chứng ZIP chủ động | Gửi lên | 4.794 [4.171–5.299] | 4.591 [4.141–33.094] | 6 |
| Mã nguồn, đối chứng ZIP chủ động | Tải xuống | 4.490 [3.835–4.636] | 3.995 [3.533–4.399] | 3 |
| 773 MB video | Gửi lên | 64.833 [58.866–69.720] | 71.792 [61.645–76.317] | 6 |
| 773 MB video | Tải xuống | 39.022 [36.431–43.001] | 37.772 [37.191–37.828] | 3 |

Mã nguồn thường nhanh hơn 4,94× chiều lên và 9,80× chiều xuống theo trung vị. Video upload có thông lượng toàn trình thấp hơn 9,69%; chiều xuống 37,772 so với 39,022 giây. Người vận hành báo có hoạt động khác trên mạng dùng chung, nhưng tải cạnh tranh không được đo/giữ cố định. Do đó số WAN chỉ là quan sát, không tách được tác động của triển khai. Điều kiện chấp nhận hiệu năng dựa trên tuyến RTT 75 ms kiểm soát.

## Lưu trữ tạm và cleanup

54 lượt thành công có kiểm soát đều quan sát tám kết nối dữ liệu ở cả hai bản. Đỉnh lưu tạm quan sát mỗi 5 ms:

| Dữ liệu | Đỉnh spool gửi (byte) | Đỉnh spool + staging nhận (byte) |
| --- | ---: | ---: |
| 256 file nhỏ | 132,032 | 264,064 |
| 14 MB cây mã nguồn | 3,324,559 | 6,649,118 |
| 773 MB video | 0 | 0 |

Giới hạn hợp đồng vẫn là spool gửi 32 MiB, payload + staging nhận 64 MiB; bảng chỉ ghi đỉnh đã quan sát, không thay kiểm thử biên. Nhóm 256 file có hai bundle/mười điều khiển; cây nguồn có bốn bundle/hai mươi điều khiển, file không đủ điều kiện vẫn truyền riêng.

Thời gian các pha trên 36 bundle, ms:

| Giai đoạn | Thời gian, ms | Số mẫu |
| --- | ---: | ---: |
| Chuẩn bị spool và dò nén | 17.36 [8.30–85.66] | 36 |
| Khoảng chờ local trước yêu cầu mới | 11.25 [2.68–1111.06] | 24 |
| Ready tới chunk cuối | 200.55 [110.88–573.68] | 36 |
| Kiểm tra payload/file và lưu đích | 954.96 [93.82–2135.00] | 36 |

Kiểm tra cuối không còn spool/staging hoặc namespace thử nghiệm; relay riêng đã dừng. Input đóng băng, binary, manifest và log giữ ngoài checkout.

## Kiểm chứng và lưu ý sau tái cấu trúc

Hồ sơ ghi native client cũ/mới hai chiều với 3/4/256 file: peer cũ không nhận bundle, ba file truyền riêng, bốn file một bundle, 256 file hai bundle. Các bộ Go/oracle/race, 297 unit browser và 121 E2E Chromium/Firefox/WebKit đã được ghi nhận ở mốc upstream. Không coi đó là kết quả CI mới của fork hoặc của đợt Việt hóa.

Số đo trên có trước các lần sửa chính sách đích, ownership cleanup, kiểm tra khả năng công bố file và progress browser. Các lần sau giữ wire/chunk/worker/giới hạn và kiểm tra lại tính đúng, nhưng **chưa đo lại hiệu năng**. Hash binary và manifest gốc là căn cứ nhận diện kết quả lịch sử.
