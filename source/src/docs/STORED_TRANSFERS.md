# Lưu file mã hóa để nhận sau

Stored transfer là chế độ bất đồng bộ kế thừa từ Croc gốc, **không phải đường truyền Multi-Relay**. Người gửi mã hóa file tại máy mình, tải bản mã lên dịch vụ rồi chia sẻ liên kết có khóa. Dữ liệu bị xóa khi hết lượt tải hoặc hết hạn; mặc định một ngày. Hai đầu không cần cùng online như truyền trực tiếp.

## Sử dụng

```bash
croc store photo.jpg document.pdf
croc store --downloads 3 photo.jpg document.pdf
croc store --expiration 3d photo.jpg document.pdf
croc store --url https://files.example.com photo.jpg
```

Cách viết cũ `send --store` cùng `--store-downloads`, `--store-expiration`, `--store-url` vẫn có. Dịch vụ đích phải tồn tại, được cấu hình và cho phép yêu cầu. Trong fork, cấu hình Multi-Relay riêng đã chọn có thể khiến thao tác store bị từ chối; không coi store là cách chuyển sang khi Multi-Relay thất bại.

Kết quả gồm liên kết `https://files.example.com/s/<id>#v1.<key>`, token CLI `croc-store-v1...`, thời điểm hết hạn và ID để thu hồi. Người nhận chạy `croc` rồi dán token/liên kết; chạy tự động có thể dùng:

```bash
CROC_STORE_TOKEN='croc-store-v1....' croc --out ./received
```

Client giải mã manifest trước khi hỏi xác nhận, nhận vào file tạm, xác thực chunk, kiểm tra SHA-256 toàn file và đổi tên vào đích rồi mới chốt một lượt tải. CLI có thể tiếp tục chunk hoàn tất. Trình duyệt dùng Web Crypto và worker SHA-256, không dùng WASM cho store. Khi có thể, ghi bằng File System Access hoặc service worker streaming; Blob fallback giới hạn 256 MiB. Không tiếp tục sau khi đóng tab.

Người gửi thu hồi bằng `croc --revoke <transfer-id>`. Capability thu hồi CLI được lưu với quyền `0600`; capability upload/claim trên web chỉ giữ trong phiên tab.

## Khóa trong liên kết và định dạng mã hóa

Phần sau `#` được đọc ở trình duyệt, không nằm trong HTTP request target hoặc `Referer`. Server thường chỉ thấy `/s/<id>`. Trang chia sẻ dùng `Cache-Control: no-store`, `Referrer-Policy: no-referrer` và không chèn quảng cáo/analytics. Script vẫn có thể đọc fragment, nên **toàn bộ liên kết là bí mật mang quyền truy cập**; ai có nó có thể giải mã hoặc cố tình dùng hết lượt tải.

Giao thức `croc-store-v1`:

- Master key ngẫu nhiên 256 bit, ID công khai ngẫu nhiên 128 bit.
- HKDF-SHA-256 tách khóa/quyền `manifest`, `data`, `redeem`.
- Manifest và mỗi chunk file không rỗng 4 MiB dùng AES-256-GCM, nonce ngẫu nhiên 96 bit mới.
- Dữ liệu xác thực bổ sung ràng buộc phiên bản và ID; chunk còn ràng buộc index object/file/chunk cùng độ dài plaintext để chống thay thế/đổi thứ tự.
- Manifest mã hóa chứa tên file an toàn, kích thước, thời gian sửa, SHA-256 và bản đồ chunk.
- Server chỉ giữ SHA-256 của capability upload/redeem/claim. Giá trị capability đi trong `Authorization: Bearer` và phản hồi không cache.

Server vẫn biết metadata kết nối, thời gian, kích thước bản mã, tổng byte plaintext, số file/chunk dùng tính quota và ID. Không đọc được tên, nội dung, hash hoặc master key từ dữ liệu lưu. Nó có thể từ chối dịch vụ hoặc trả dữ liệu cũ/hỏng; client chính thức phải xác thực trước khi chốt nhận.

## Vòng đời và lượt tải

| Trạng thái | Ý nghĩa |
|---|---|
| `uploading` | Giữ chỗ tối đa một giờ cho upload |
| `available` | Đủ dữ liệu, được nhận trong thời hạn đã chấp nhận |
| `claimed` | Một người nhận giữ quyền tối đa 30 phút, gia hạn khi đọc chunk |
| `consumed`, `revoked`, `expired` | Xóa bản mã; giữ bản ghi trạng thái cuối 24 giờ |

Đọc manifest không khóa hoặc tiêu thụ lượt. Claim được tạo ngay trước khi đọc chunk; chỉ capability claim được đọc/chốt. Người nhận biến mất thì claim hết hạn để người khác thử. Chốt thành công trừ đúng một lượt: còn lượt thì trở về `available`, hết thì `consumed`. Mỗi lúc một claim, không tải đồng thời các lượt. Server không chứng minh client tự viết đã thực sự kiểm tra dữ liệu trước khi chốt.

## Chạy dịch vụ riêng

Storage mặc định tắt. Dùng thư mục bền vững, riêng cho tài khoản dịch vụ:

```bash
croc-web --bind 127.0.0.1:9014 --store-dir /var/lib/croc/store files.example.com
```

Đặt HTTPS phía trước và proxy toàn bộ origin, gồm `/api/v1/store`, `/ws`, asset và đường dẫn chia sẻ, tới cùng tiến trình. Không cache API. Một thư mục storage chỉ được một tiến trình giữ lock.

| Cờ | Mặc định | Tác dụng |
|---|---|---|
| `--store-max-transfer` | `1GiB` | Byte plaintext tối đa mỗi phiên, tới `2GiB` |
| `--store-quota` | `5GiB` | Tổng bản mã được giữ chỗ |
| `--store-min-free` | `512MiB` | Dung lượng phải còn trống |
| `--store-max-files` | `100` | Số file thường mỗi phiên |
| `--store-downloads` | `1` | Lượt tải tối đa người gửi có thể yêu cầu |
| `--store-max-expiration` | `0` | Trần thời hạn; 0 nghĩa không đặt trần chính sách |
| `--store-create-rate` | `5` | Lượt tạo mỗi IP mỗi giờ |
| `--store-active-uploads` | `2` | Upload chưa hoàn tất đồng thời mỗi IP |
| `--store-upload-timeout` | `5m` | Thời gian đọc body của mỗi yêu cầu API |
| `--store-trusted-proxy` | Không có | CIDR proxy tin cậy, có thể lặp |

Biến môi trường tương ứng gồm `CROC_STORE_DOWNLOADS`, `CROC_STORE_MAX_EXPIRATION`, `CROC_STORE_CREATE_RATE`, `CROC_STORE_ACTIVE_UPLOADS`, `CROC_STORE_UPLOAD_TIMEOUT`, `CROC_STORE_TRUSTED_PROXY` (CIDR phân cách dấu phẩy). Cờ rõ ràng ưu tiên hơn biến.

Thời hạn dùng số nguyên với `m`, `h`, `d`, `w`, ít nhất một phút; vượt trần server sẽ được giảm xuống. Trần rỗng/0 cho phép mọi thời hạn hữu hạn biểu diễn được. Thời hạn được giữ khi tạo, không đổi theo chính sách mới. Metadata cũ giữ mặc định một ngày. Đơn vị byte: `B`, `KB`, `MB`, `GB`, `TB`, `KiB`, `MiB`, `GiB`, `TiB`.

Tốc độ tạo, upload đồng thời và timeout phải dương. Yêu cầu tạo bị từ chối vẫn tính vào cửa sổ giờ. Hoàn tất/thu hồi giải phóng slot upload nhưng không reset bộ đếm giờ. Timeout áp dụng từng body, không áp cho cả phiên truyền, download hoặc WebSocket; có thể trả HTTP 408 và bỏ file tạm. Upload bỏ dở hết hạn sau một giờ. Dọn dẹp mỗi phút, bỏ qua bản ghi đang bận và thử lại, không dừng cả đợt vì một lỗi.

HTTP 429 có `X-Croc-Rate-Limit-Reason: create-rate` hoặc `active-uploads`. `Retry-After` với create-rate là phần thời gian cửa sổ còn lại; 60 giây với active-uploads chỉ là gợi ý thử lại. Khởi động server dựng lại quota/upload từ metadata. Theo dõi dung lượng và HTTP 429/507; không backup bản mã nếu cần giữ ý nghĩa xóa sau tiêu thụ.

Chỉ tin proxy do mình quản lý và có ghi đè forwarding header. Server kiểm tra toàn chuỗi `X-Forwarded-For`, chọn IP không tin cậy đầu tiên từ phải; chuỗi sai quay về socket peer, IPv4-mapped IPv6 được chuẩn hóa. Không tin mọi mạng private chỉ để forwarding hoạt động.

API có phiên bản ở `/api/v1/store/transfers`. Create có thể gửi `expiresSeconds`; bỏ qua giữ mặc định client một ngày. Giá trị chấp nhận không thêm vào response create để giữ client cũ strict; response hoàn tất đã có `expiresAt`. Cấu hình runtime web có `expiresSeconds` và `maxExpiresSeconds`; trần 0 nghĩa không đặt trần chính sách.
