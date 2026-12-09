# Truyền file và văn bản bằng API trình duyệt

Tài liệu mô tả tính năng **kế thừa từ Croc gốc**, không phải đường truyền Multi-Relay. File trực tiếp, văn bản và stored transfer không cần WebAssembly; chia sẻ SSH vẫn có mô-đun Go WASM riêng.

## Cách triển khai

`web/src/protocol/engine.ts` cung cấp `CrocProtocolEngine`. Sinh mã, đọc mã và chọn relay bằng SHA-256 chạy trên luồng gọi. Worker chỉ khởi động khi cần thao tác giao thức; nó giữ trạng thái PAKE, AES-GCM, nén và hash XXH64 tăng dần. Các thao tác có thứ tự và giữ cơ chế điều tiết tốc độ nhận dữ liệu. Worker đóng/lỗi sẽ hủy yêu cầu chờ và giải phóng trạng thái; hủy thao tác cũng thu hồi handle được cấp muộn.

| Thành phần | Cách xử lý |
|---|---|
| PAKE | `@noble/curves` 2.4.0; P-256, P-384, P-521, SIEC và Ed25519 |
| JSON PAKE | `lossless-json` 4.3.3 giữ số nguyên lớn và cách biểu diễn tương thích Go |
| Khóa relay | Web Crypto PBKDF2-SHA-256, 100 vòng, 32 byte |
| Khóa peer | HKDF gắn với danh tính và transcript; xác nhận khóa theo vai trò |
| Khung AES-GCM | Nonce 12 byte, ciphertext, tag 16 byte; mỗi cipher nhập khóa một lần |
| Nén | DEFLATE thô qua Compression Streams; giới hạn đầu ra và yêu cầu giải nén hoàn tất |
| XXH64 | Seed 0, xử lý tăng dần bằng hai từ 32 bit, đuôi 32 byte, digest big endian 8 byte |

Một số Web Crypto giới hạn HKDF `info` ở 1.024 byte. Adapter thực hiện extract/expand RFC 5869 bằng HMAC, giữ nguyên transcript, không cắt/băm rút gọn trước khi dẫn xuất. Bộ oracle Go kiểm tra khóa và xác nhận giống nhau.

Adapter giữ cách chuẩn hóa scalar, clamp Ed25519, thứ tự JSON và trường null của Go; từ chối vai trò, đường cong, điểm hoặc tọa độ không hợp lệ. Dẫn xuất khóa dùng đúng byte nhận trên wire. Input của caller được sao chép trước khi chuyển buffer cho worker.

Chunk, offset 8 byte, thương lượng nén, cache hash và callback tiến độ giữ nguyên. Văn bản tối đa 1 MiB UTF-8. Stored transfer có worker SHA-256 riêng. Build loại `croc.wasm`/`croc-worker.js` cũ và chỉ sinh WASM cho SSH; không có fallback WASM cho file/văn bản.

## Kiểm thử và điều kiện chạy

Cần HTTPS hoặc localhost và trình duyệt có Web Crypto, raw DEFLATE. Thiếu khả năng cần thiết phải báo lỗi trước khi kết nối.

Chạy từ `source/`:

```sh
npm --prefix web test
npm --prefix web run typecheck
npm --prefix web run embed
go test ./... ./web/testdata/oracle
```

Sau bước embed, chạy từ `source/web/`:

```sh
CROC_E2E_PRIVACY=1 npx playwright test
```

Oracle JSON-lines dùng module PAKE Go đã khóa phiên bản, kiểm tra hai vai trò trên năm đường cong, ba mục đích xác thực, byte JSON, khóa và xác nhận. Các ca lỗi bao gồm mật khẩu sai, transcript/phòng bị đổi, số/điểm không hợp lệ, AES-GCM bị sửa, biên giải nén, XXH64 phân mảnh, lỗi worker, hủy và giải phóng context. Vector chung: `web/testdata/native-vectors.json`.

Ma trận trình duyệt gồm Chromium, Firefox và WebKit kích thước 390 × 844. File/văn bản/store được thử với `WebAssembly` bị vô hiệu hóa và chặn tải WASM; SSH được thử riêng với WASM. Bao phủ CLI ↔ trình duyệt, trình duyệt ↔ trình duyệt qua relay, nhiều/rỗng/lớn, định dạng mã, lưu thư mục, tải dự phòng và mật khẩu sai trước metadata.

Bản ghi upstream ngày **22/10/2026** ghi 88 E2E PASS, gồm hai ca SSH, cùng unit/typecheck/Go/vector. Đây là kết quả lịch sử, chưa được chạy lại trong đợt Việt hóa.

## Số đo hiệu năng lịch sử

Máy macOS arm64, Chromium 149.0.7827.55; trung vị ba context mới, trừ phép truyền chỉ đo một lần. Baseline: `a5f4c54a7576e88911b7cb293fcfc6f8a431f8be`.

| Phép đo | Go WASM cũ | API trình duyệt |
|---|---:|---:|
| Asset riêng của giao thức trực tiếp, byte chưa nén | 6.489.668 | 75.683 |
| Import tới tạo context hash đầu tiên, ms | 44,4 | 21,8 |
| XXH64 tăng dần, MiB/s | 1523,8 | 252,7 |
| Mã hóa/giải mã chunk 32 KiB, MiB/s | 16,5 | 325,2 |
| CLI → trình duyệt, fixture 16 MiB, MiB/s | 13,3 | 28,1 |
| Heap/buffer/WASM sau GC, MiB | 10,26 | 2,64 |

Đây không phải cam kết hiệu năng production/mobile. Đo khởi động qua Vite có thể chịu chi phí biến đổi module; cache server/OS ấm dần. Kích thước asset loại bundle chung/ảnh/SSH và không phải số byte HTTP. Phép hash xử lý 64 MiB theo block 1 MiB; phép chunk chạy 512 vòng, tính plaintext một lần dù có cả mã hóa và giải mã. Truyền 16 MiB tính cả xác nhận UI và kiểm tra file. Số đo bộ nhớ không phải RSS/đỉnh của toàn trình duyệt; Blob fallback vẫn có thể giữ cả file và giới hạn 256 MiB.

XXH64 TypeScript chậm hơn trong phép đo này, trong khi khởi động, bộ nhớ giữ lại và AES-GCM được cải thiện. Điều kiện chấp nhận vẫn là tương thích, giới hạn bộ nhớ, hủy đúng và không dùng WASM cho file/văn bản.

Kết quả gốc: `web/testdata/native-performance.json`. Chạy trong `source/web/`:

```sh
node scripts/benchmark-engine.mjs --baseline-ref=a5f4c54a7576e88911b7cb293fcfc6f8a431f8be --output=.e2e/baseline.json
node scripts/benchmark-engine.mjs --output=.e2e/native.json
```

Baseline được đọc bằng `git show` và build trong thư mục tạm, không thay checkout. Phép truyền lớn dùng `CROC_E2E_PERF_FIXTURE`, `CROC_E2E_PERF_OUTPUT` là đường dẫn tuyệt đối rồi chạy test Playwright Chromium `large croc executable`.
