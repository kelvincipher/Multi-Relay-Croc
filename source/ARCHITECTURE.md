# Kiến trúc Multi-Relay

## Ý tưởng chính

Mỗi lần thử dùng một cặp gồm hai relay độc lập. Cấu hình nhúng chọn A+B (primary) trước C+D (backup): A hoặc C chuyển chunk chẵn, B hoặc D chuyển chunk lẻ, tùy cặp đang dùng. Máy nhận ghi từng chunk vào đúng vị trí, nên dữ liệu có thể đến khác thứ tự. Mã hóa và xác thực dùng lại Croc; phần mới quản lý hai luồng, cấu hình và việc chuyển cặp.

| Thành phần | Trách nhiệm |
|---|---|
| `src/cli/multirelay.go` | Chọn cấu hình trước khi tìm relay công cộng; hỏi mật khẩu chung cho các cặp nhúng |
| `src/multirelay/config.go` | Đọc YAML, kiểm tra cặp không trùng, tạo dấu vân tay và kiểm tra đồng thuận |
| `src/multirelay/defaults.go`, `defaults.yaml` | Nhúng cấu hình công khai và gắn mật khẩu chỉ trong RAM |
| `src/croc/croc.go` | Tích hợp với luồng gửi/nhận, nén, mã hóa và hàng đợi hiện có |
| `src/croc/multirelay.go` | Quản lý lần thử, hai luồng, kiểm tra chunk và giữ tiến độ |

Relay server không cần giao thức Multi-Relay riêng. Môi trường mẫu chạy mỗi relay với một cổng điều khiển và một cổng dữ liệu.

## Thiết lập một lần thử

1. Hai client gặp nhau qua cổng điều khiển của relay đầu tiên trong cặp.
2. PAKE v2 và bước xác nhận khóa của Croc xác thực hai đầu.
3. Qua kênh mã hóa, hai bên gửi `multirelay-agreement-v1`: phiên bản, dấu vân tay cấu hình, mã phiên truyền, cặp relay, số lần thử và vai trò.
4. Chỉ khi thông tin khớp mới mở đủ hai kết nối dữ liệu. Máy gửi còn chờ máy nhận báo sẵn sàng.
5. Hai worker gửi chunk đồng thời. Nhận đủ dữ liệu thì kiểm tra SHA-256 toàn file.

```mermaid
stateDiagram-v2
    state "Tìm nhau và xác thực" as Auth
    state "Đối chiếu cấu hình" as Agree
    state "Truyền qua hai relay" as Send
    state "Kiểm tra SHA-256" as Verify
    state "Chọn cặp kế tiếp" as Retry
    state "Hoàn tất" as Done
    state "Thất bại" as Fail
    [*] --> Auth
    Auth --> Agree: PAKE thành công
    Agree --> Send: Khớp và mở đủ hai luồng
    Send --> Verify: Nhận đủ dữ liệu
    Verify --> Done: Hash khớp
    Auth --> Retry: Lỗi mạng hoặc hết thời gian
    Send --> Retry: Mất kết nối hoặc ngừng hoạt động
    Retry --> Auth: Còn cặp chưa dùng
    Retry --> Fail: Hết cặp
    Agree --> Fail: Thông tin không khớp
    Send --> Fail: Lỗi dữ liệu hoặc ổ đĩa không thể thử lại
    Verify --> Fail: Hash sai
    Done --> [*]
    Fail --> [*]
```

Không gặp được nhau chỉ là lỗi kết nối/hết cặp. Chỉ báo cấu hình không khớp sau khi đã so sánh qua kênh được xác thực.

## Chunk và kênh điều khiển

Chunk thường dài 32 KiB; chunk cuối có thể ngắn hơn. Trước nén và mã hóa, khung dữ liệu gồm `SHA-256 file (32 byte) || offset uint64 (little endian, 8 byte) || nội dung chunk`. Luồng được chọn theo `(offset / 32768) % 2`, không phụ thuộc thứ tự đến hay lần thử.

Máy nhận xác thực GCM, rồi kiểm tra nhận diện file, offset, độ dài, luồng chẵn/lẻ và vùng đã yêu cầu. Chunk trùng hoàn toàn được bỏ qua; bản phát lại có nội dung khác bị từ chối. Nội dung file không đi qua kênh điều khiển.

Kênh điều khiển sau PAKE có thêm lớp AES-GCM bằng hàm `crypt.Encrypt` sẵn có. Phần được bảo vệ gồm hướng gửi, bộ đếm `uint64` tăng dần và khung điều khiển cũ. Sai hướng, số thứ tự hoặc thẻ xác thực đều bị từ chối. Mỗi lần mã hóa tạo nonce ngẫu nhiên; mỗi lần đổi cặp tạo phiên PAKE và khóa mới.

Mỗi relay dữ liệu xác thực riêng bằng mật khẩu relay, không dùng capability của relay khác; B không dùng capability do A cấp, D không dùng capability do C cấp. Mã phòng cho lần thử được suy ra có phân tách miền từ phòng ban đầu và chỉ số lần thử. Mã phòng giúp hai đầu tìm nhau; PAKE cùng bản đồng thuận mã hóa mới quyết định phiên hợp lệ.

## Chuyển cặp và giữ tiến độ

`multiRelayTransfer()` duyệt các cặp theo thứ tự. Khi gặp lỗi mạng có thể thử lại, client đóng cả cặp, hủy lần thử và chờ worker cũ kết thúc. Với cấu hình nhúng, lỗi A hoặc B làm cả hai client chuyển sang C+D, không thay riêng một relay. Cặp đã dùng không xuất hiện lại trong phiên truyền; A/B được khôi phục cũng không khiến phiên đang dùng backup quay về primary.

Máy nhận chỉ đánh dấu chunk hợp lệ sau khi xác thực và `WriteAt` ghi đủ. Trước khi yêu cầu dữ liệu qua cặp mới, `missing()` đọc lại các chunk đã giữ và đối chiếu hash. Vùng thiếu hoặc bị thay đổi được yêu cầu lại; vùng toàn byte zero hợp lệ vẫn được giữ đúng.

Manifest không được đổi giữa các lần thử. `verifyMultiRelayFile()` đồng bộ file xuống đĩa và kiểm tra SHA-256 toàn bộ trước khi báo hoàn tất. Bảng chunk nằm trong RAM, nên cơ chế này không khôi phục sau khi tắt client.

Thời gian chờ mặc định: thiết lập 120 giây, không có hoạt động khi truyền 45 giây. Hai đầu có thể quan sát timeout khác nhau; điều này có thể làm hết cặp, nhưng không cho phép chấp nhận hai lần thử khác nhau.

## Cấu hình và ranh giới bảo mật

YAML tối đa 1 MiB, một document, không có trường lạ hoặc khóa trùng. Mỗi cặp có đúng hai relay; ID và endpoint không được trùng. DNS được phân giải rồi cố định trong phiên; các bí danh nhận diện được cùng endpoint sẽ bị từ chối.

Dấu vân tay là SHA-256 của cấu trúc JSON có thứ tự: phiên bản, ID cặp/relay, địa chỉ, cổng và **tên** biến mật khẩu. Thứ tự relay xác định vai trò chẵn/lẻ. **Giá trị** mật khẩu không nằm trong dấu vân tay hoặc cấu hình công khai.

Multi-Relay không quảng bá Tailcat, gộp file, truyền theo giai đoạn hay progressive hash. Một số tùy chọn định tuyến cũ có thể chủ động chọn chế độ Croc cũ khi chưa chọn cấu hình Multi-Relay riêng; sau khi Multi-Relay được chọn thì không có đường tự hạ xuống một relay/P2P.

Kiểm tra endpoint không chứng minh cách ly máy chủ. Mục tiêu chỉ là hạn chế bản mã lộ ở một relay; không cung cấp ẩn danh, chống chiếm quyền nhiều relay hoặc chống từ chối dịch vụ. Xem [kiểm thử](TESTING.md) để biết những tình huống thực sự được kiểm tra.
