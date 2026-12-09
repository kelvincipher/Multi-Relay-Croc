# Tự động gộp các file nhỏ

Đây là cơ chế kế thừa của đường truyền Croc thông thường. **Multi-Relay không thương lượng cơ chế gộp này**; giới hạn file tối thiểu của Multi-Relay vẫn áp dụng từng file.

Gộp file giúp giảm số lượt yêu cầu điều khiển khi có nhiều file nhỏ. `small-file-bundles-v1` gửi các nội dung nối tiếp qua kết nối dữ liệu hiện có; manifest gốc vẫn quyết định tên, đường dẫn, kích thước, hash, quyền, thời gian và tiến độ từng file.

## Khi nào được gộp?

Hai peer phải quảng bá khả năng trong PAKE và manifest mã hóa phải có `BundleLimits` hợp lệ. Giá trị thực tế là giới hạn nhỏ hơn của hai đầu, tính trên byte chưa nén.

| Giới hạn | `small-file-bundles-v1` | `native-file-bundles-v2` |
|---|---|---|
| File đủ điều kiện | File thường, không rỗng, tối đa 1 MiB, hash `xxhash` | File thường đã chuẩn bị, tới giới hạn payload |
| Số file tối thiểu | 4 | 4 |
| Số file tối đa | 128 | 1.024 |
| Payload native | 32 MiB | 32 MiB |
| Payload trình duyệt | 8 MiB | Không thương lượng v2 trong bản trình duyệt được mô tả |

V2 được thương lượng riêng ở hai client native. Nó có thể gộp file rỗng cùng dữ liệu không rỗng; cả nhóm rỗng dùng cách xử lý file rỗng cũ. Peer thiếu khả năng mở rộng vẫn dùng giới hạn v1. File trên 32 MiB truyền riêng.

Lập nhóm theo thứ tự manifest, dừng khi gặp file không đủ điều kiện hoặc chạm giới hạn. Nhóm còn dưới bốn file dùng yêu cầu riêng. File đích không đổi được bỏ qua trước khi gộp; ghi đè và tiếp tục file dở dùng đường truyền riêng. File đổi sang tên đích mới có thể được gộp.

Symlink, thư mục rỗng, archive tạm, hash khác, văn bản, stdout, xác nhận phía gửi, stored transfer và SSH giữ cách xử lý cũ. Thông tin/giới hạn/hash hoặc ghi dữ liệu sai làm phiên thất bại.

## Giao thức và vòng đời

JSON bên trong khung điều khiển mã hóa tối đa 16 KiB. ID dương 32 bit tăng trong mỗi lần thử, đặt lại khi kết nối lại.

| Thông điệp | Nội dung |
|---|---|
| `bundle-request` | `id`, `indices` có thứ tự, `limits`, `MachineID`, `ReconnectVersion`, có thể có `ExternalIP` |
| `bundle-offer` | ID khớp, `size`, hash XXH64 8 byte dạng base64, `compressed` |
| `bundle-ready` | ID khớp, bên nhận sẵn sàng |
| `bundle-done` | ID khớp, đã kiểm tra và lưu các file |
| `bundle-closed` | ID khớp, worker gửi đã kết thúc |

Trình tự: yêu cầu → chuẩn bị/offer → ready → dữ liệu → kiểm tra/lưu file → done → chờ worker gửi → closed. Chỉ một bundle hoạt động; không nhận yêu cầu mới hoặc kết thúc phiên trước `closed`. ID dùng lại, index trùng/sai, offer không khớp, thông điệp ngoài lượt hoặc hoàn tất file kiểu cũ giữa bundle đều bị từ chối. Thông điệp không chứa đường dẫn đích.

Payload nối nội dung theo thứ tự yêu cầu; offset bằng tổng kích thước các file trước. Giữ chunk 32 KiB, offset little endian 8 byte đã mã hóa, pool kết nối, dò nén và giới hạn upload hiện có. Máy nhận kiểm tra độ dài/alignment chính xác và chunk duy nhất. Tiến độ chuyển từ vùng payload về từng file gốc; chỉ báo hoàn tất sau khi lưu file.

## Lưu tạm và khôi phục

Máy gửi native có spool riêng tối đa 32 MiB, kiểm tra định danh nguồn trước/sau khi sao chép và hash từng file theo manifest. Máy nhận giữ payload cùng file staging tối đa 64 MiB. Mọi hash phải đúng trước khi công bố file đích.

Thao tác đích dùng receive-root, kiểm tra đường dẫn, xung đột portable và symlink. Công bố bằng hard link không ghi đè, từ chối file vừa xuất hiện sau kiểm tra. Nếu filesystem không hỗ trợ hard link hoặc đích ở mount khác thì dùng truyền từng file. Quyền, I/O và dọn tạm lỗi vẫn là lỗi; áp dụng quyền/thời gian cho file staging. Native có tối đa 32 worker ghi file độc lập, nhưng phải kết thúc tất cả trước công bố/dọn dẹp.

Trình duyệt tạo Blob gửi có giới hạn; payload nhận tối đa 8 MiB. Chỉ sau xác minh payload và từng file mới ghi qua `ReceiveDestination`/`ReceiveSink`. Tải từng file được giãn nhịp để Chromium không bỏ loạt download. Không cần WASM hoặc thư viện archive.

Khi hủy/mất kết nối, đóng worker và dọn dữ liệu tạm. Dọn thất bại vẫn giữ quyền sở hữu tài nguyên và chặn đơn vị kế tiếp/reconnect. File đã lưu xong được giữ. Reconnect thương lượng lại và kiểm tra đích: bundle dở được truyền lại cả đơn vị; file lớn hoặc đích đã có một phần dùng cơ chế resume riêng.

## Kiểm chứng

Fixture chung: `testdata/bundles/v1.json` cho Go/TypeScript. Test bao phủ planner, offset/hash/giới hạn, nguồn đổi, dữ liệu hỏng, xung đột đích, hủy, cleanup, danh tính khi reconnect và callback hoàn tất đúng một lần.

Chạy từ `source/`:

```sh
go test ./... ./web/testdata/oracle
go test -race ./src/croc ./src/receivefs ./src/message
npm --prefix web test
npm --prefix web run typecheck
npm --prefix web run test:e2e
python3 scripts/test-bundle-compatibility.py --artifacts /tmp/croc-bundle-compat
```

Script build client trước mở rộng tại `ebcdc31b413991e4892260b9f43697eb1797f7ca`, thử hai chiều với 3, 4 và 256 file, giữ log và manifest SHA-256 độc lập. Trong fork này cần bảo đảm harness chọn cấu hình/đường truyền Croc cũ phù hợp, không dùng cặp cloud nhúng để đánh giá bundle.

Để thử trình duyệt với client đã đóng băng:

```sh
npm --prefix /tmp/croc-bundle-compat/frozen-ebcdc31b/web ci
npm --prefix /tmp/croc-bundle-compat/frozen-ebcdc31b/web run embed
CROC_E2E_FROZEN_SOURCE=/tmp/croc-bundle-compat/frozen-ebcdc31b \
CROC_E2E_OLD_BINARY=/tmp/croc-bundle-compat/bin/old \
  npm --prefix web run test:e2e -- --grep 'small-file bundles|frozen bundle compatibility'
```

Các biến trên chỉ cấu hình harness. Peer cũ không được nhận thông điệp bundle. Bộ kiểm tra Chromium/Firefox/WebKit thử download, ghi thư mục và retry. Theo cấu hình CI được ghi ở đợt upstream, matrix client đóng băng/trình duyệt chạy qua **CI → Run workflow**; không coi mô tả này là kết quả Actions mới của fork.

Số liệu và giới hạn phép đo ở [SMALL_FILE_BUNDLES_BENCHMARKS.md](SMALL_FILE_BUNDLES_BENCHMARKS.md).
