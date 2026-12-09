# Giao diện web Croc

Đây là ứng dụng React/Vite **kế thừa từ Croc gốc**, không triển khai đường truyền Multi-Relay. Binary `croc-web` riêng nhúng website và WASM cho SSH, cung cấp asset, cấu hình runtime, health check cùng cầu nối WebSocket–TCP qua một địa chỉ HTTP.

## Các chế độ

| Chế độ | Khả năng |
|---|---|
| File trực tiếp | Gửi/nhận với peer Croc thông thường qua relay; mã hóa đầu cuối |
| Văn bản | Tương thích `croc send --text`, tối đa 1 MiB UTF-8; kiểm tra trước hiển thị, không tải thành file |
| Lưu để nhận sau | Chỉ bật khi server có `--store-dir`; mã hóa file/chunk 4 MiB, liên kết có khóa và thời hạn/lượt tải |
| SSH | Chỉ tham gia terminal do CLI host; xterm.js và Go WASM riêng |

Hai chế độ gửi file có thể hiển thị QR: mã trực tiếp điền mã nhận, mã store chứa toàn bộ liên kết có khóa. Tên/nội dung file vẫn được mã hóa giữa các endpoint.

File/văn bản dùng worker TypeScript khởi động khi cần: PAKE qua `@noble/curves` 2.4.0, JSON số lớn qua `lossless-json` 4.3.3, Web Crypto PBKDF2/HKDF/HMAC/AES-GCM, DEFLATE có giới hạn và XXH64 tăng dần. Sinh mã dùng danh sách EFF và `crypto.getRandomValues`; đọc mã/chọn relay không khởi động worker. Store dùng Web Crypto và worker SHA-256. Chỉ SSH tải `croc-ssh.wasm` cùng runtime Go.

Cần HTTPS hoặc localhost, Web Crypto và raw DEFLATE; thiếu khả năng thì lỗi trước kết nối, không có WASM fallback cho file/văn bản. SSH nhận lời mời sáu từ, xác thực vai trò và host key. Lời mời nằm trong fragment `#`, được xóa khỏi thanh địa chỉ, không đưa vào storage/log/analytics. Tiến độ gồm tổng/từng file, tốc độ và ETA bằng `arrival-time`.

## Phát triển local

Chạy tại `source/web/`:

```bash
npm install
npm run dev:stack
```

Lệnh build/nhúng client rồi chạy `croc-web localhost:5173`, phục vụ cả website và WebSocket. Dùng `npm run dev:hot` khi cần tự tải lại frontend.

```bash
npm test
npm run test:e2e
npm run typecheck
npm run build
npm run embed
```

`npm run embed` build WASM SSH và Vite, chép tới `source/src/webassets/dist` đã bỏ qua trong Git. Chỉ `croc-web` nhúng bộ asset này; binary triển khai không cần thư mục static bên ngoài. Từ `source/` có thể dùng `make build-web` và `go test ./...`.

Playwright build CLI/web thật, relay cô lập và web server trên cổng tạm. Nó kiểm tra từng byte file và terminal SSH thực. Cài engine một lần:

```bash
npx playwright install chromium firefox webkit
```

File/văn bản/store chạy với WASM bị tắt/chặn trên Chromium, Firefox, WebKit mobile; SSH thử riêng với WASM. Sau embed, `CROC_E2E_PRIVACY=1 npx playwright test stored-native.spec.ts` kiểm tra store khi có cấu hình quảng cáo/analytics. Harness dùng `CROC_CONFIG_DIR` và storage riêng. Các lệnh trên là cách chạy, không phải kết quả kiểm thử mới trong đợt Việt hóa.

## Relay riêng và endpoint

Ví dụ cấu hình server web kế thừa với relay riêng:

```bash
croc-web --pass YOUR_RELAY_PASSWORD \
  --bind 127.0.0.1:9014 \
  --relays relay.example.com \
  --ports 9009,9010,9011,9012,9013,9014,9015,9016,9017 \
  files.example.com
```

`YOUR_RELAY_PASSWORD` chỉ là chỗ điền của ví dụ upstream; không dùng mật khẩu production trong lệnh/log chia sẻ. `--relays` là danh sách có thứ tự phân cách dấu phẩy, không phải schema cặp Multi-Relay. Pool public mặc định là `1.getcroc.com` tới `4.getcroc.com`. `/config.js` đưa danh sách và mật khẩu cấu hình vào mặc định trình duyệt, nên không dùng cơ chế này để giữ một mật khẩu bí mật khỏi người truy cập website.

Cầu nối chỉ cho host/cổng trong danh sách cho phép. Với lần gửi sinh mã trực tiếp, cookie chức năng `croc-best-relay` giữ địa chỉ thắng 30 ngày, không gia hạn khi tái dùng. Relay lỗi hoặc entry không hợp lệ làm chọn lại; xóa cookie cũng buộc làm mới.

| Endpoint | Chức năng |
|---|---|
| `GET /` | Website; curl/wget nhận installer theo hành vi kế thừa |
| `GET /config.js` | Cấu hình runtime |
| `GET /healthz` | Kiểm tra sống |
| `GET /ws?relay=<index>&port=<port>` | WebSocket nhị phân, index/cổng phải được cho phép |
| `/api/v1/store/transfers` | API lưu trữ khi bật `--store-dir` |

## Triển khai

```bash
croc-web --bind 127.0.0.1:9014 files.example.com
```

Đặt reverse proxy HTTPS phía trước, giữ `Host` và proxy toàn origin kể cả WebSocket tới cùng địa chỉ. TLS ở proxy. `--bind` mặc định `127.0.0.1:9014`; khi dùng địa chỉ loopback có port như `localhost:5173`, shortcut bind tại đó nếu không đặt cờ riêng.

Umami chỉ bật khi có cả `UMAMI_URL` và `UMAMI_WEBSITE_ID`. Các sự kiện gồm `send-direct`, `send-with-storage`, `receive`, `ssh-browser-session`; URL báo cáo loại query/fragment, sự kiện SSH không đếm reconnect. Trang `/s/…` không chèn quảng cáo/analytics, kể cả link sai, vì script đọc được khóa trong fragment. Server còn ghi `installer-curl` sau GET installer thành công của curl, không đếm wget/HEAD; nội dung chỉ có hostname, `/`, tên sự kiện và phiên bản.

Muốn lưu file mã hóa:

```bash
croc-web --bind 127.0.0.1:9014 \
  --store-dir /var/lib/croc/store --store-max-transfer 1GiB \
  --store-quota 5GiB --store-min-free 512MiB \
  --store-max-expiration 2w files.example.com
```

Thư mục phải riêng, bền vững, ghi được bởi tài khoản dịch vụ, không backup và chỉ một tiến trình giữ lock. Khai báo `--store-trusted-proxy CIDR` chỉ cho proxy tin cậy. Xem [lưu trữ mã hóa](../src/docs/STORED_TRANSFERS.md) để biết quota, TTL và rate limit.

## Giới hạn

- Một peer/một phiên truyền tại một thời điểm.
- Có thể gửi nhiều file đã chọn, chưa gửi thư mục hoặc tự tạo ZIP trên web.
- Nhận cấu trúc thư mục khi browser hỗ trợ directory access; tải từng file sẽ làm phẳng tên và thêm hậu tố khi trùng.
- Không có local multicast, kết nối trực tiếp P2P giữa browser, hoặc truyền trực tiếp dùng hash khác xxhash. Hai browser vẫn có thể trao đổi qua relay.
- Store chỉ nhận file thường; trình duyệt không resume sau khi đóng tab.
- SSH chỉ tham gia qua relay, không host shell hay kết nối SSH tùy ý; bản relay-only không có tính năng này.

Chi tiết giao thức và số đo lịch sử: [NATIVE_BROWSER_TRANSFERS.md](../src/docs/NATIVE_BROWSER_TRANSFERS.md).
