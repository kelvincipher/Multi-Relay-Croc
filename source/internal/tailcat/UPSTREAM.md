# Nguồn gốc bản sao Tailcat

Thư mục này chứa lõi mạng của [`tailscale/tailcat`](https://github.com/tailscale/tailcat) tại commit `c04c5afee401df40e620db8ae108e957ae07bcd9`, ngày 27/08/2026. Đây là thành phần Croc kế thừa; Multi-Relay không dùng nó để thay thế hai relay dữ liệu.

Các file nhập từ upstream: `LICENSE`, `disco.go`, `pickregion.go`, `pickregion_js.go`, `tailcat.go`, `wire.go`, `export_test.go`, `tailcat_test.go`, `wire_test.go`. Không nhập CLI, SSH standalone, README nhúng, demo web, ảnh, Nix, module và cấu hình repository. Croc dùng trực tiếp lớp mạng/wire, không công bố giao thức standalone của Tailcat.

## Các sửa đổi cục bộ

| File | Thay đổi |
|---|---|
| `tailcat.go` | Thêm `Server.StartContext` để hủy tìm DERP map theo hạn thiết lập 30 giây; `Start` vẫn gọi bằng background context. Mô tả gói bỏ tuyên bố SSH server standalone không được nhập vào Croc |
| `croc_authorization.go` | Địa chỉ Tailcat xác định từ node key, ràng buộc vai trò lời mời với nguồn tunnel; `RemoveAllowedClient` thu hồi key dùng một lần |
| `croc_status.go` | Đọc trạng thái direct/DERP và tổng byte cuối |
| `tailcat.go`, `pickregion.go`, `pickregion_js.go`, `wire.go` | Backport thay ID region từ commit `93727442357477eed62e939327dff26c648aabd1`: mạng dùng `tailcfg.DERPRegionID`, kiểu wire độc lập dùng `int64`, giữ mã hóa CBOR/JSON số |
| `tailcat.go` | Tương thích callback trả `wgcfg.PeerConfig`, theo commit `522df6f59825dc8da3a1fbcaaf4e549594d3e458`; chỉ đặt `AllowedIPs`, preshared key tùy chọn để zero |
| `tailcat_test.go` | Test thu hồi client |
| `croc_compat_test.go` | Test blob kết nối cũ, region ID 64 bit, JSON số và cấu hình peer |

`SOURCE_HASHES.sha256` ghi hash **file upstream chưa vá** để giữ nguồn gốc snapshot. Backport không đổi commit gốc đã ghi. Các hash source đã vá được bản ghi trước lưu như sau:

```text
b35b0c74dd88209210756d72e0c9413b8f53078cdf8c57d7cf3b569336fa6af3  tailcat.go
6db28d7ab032ac35e399468b328a74cfc563066bcc256d8883041cb3cfcceab4  wire.go
749cf062c79f531b02b6891dcbcf5fce1e8b1b1286e95a3755c49a2538424a0b  pickregion.go
9c188c59c09aa67ab5d96d2c95eeeadc46e5e6258a9ef52a648d87464fe6e91b  pickregion_js.go
```

Phụ thuộc hiện tại lấy từ `go.mod`: cần Go 1.27.3 trở lên, `tailscale.com v1.104.6`, `gvisor.dev/gvisor v0.0.0-20261112101947-136968485ee1` tại mốc rà soát tài liệu. Khi module đổi, kiểm tra lại tương thích thay vì suy ra từ các phiên bản lịch sử.

## Khi cập nhật snapshot

1. Chọn và ghi commit upstream bất biến; kiểm tra nguồn tải đúng commit.
2. Chép lại đúng danh sách file trên, giữ `LICENSE`.
3. Tạo lại `SOURCE_HASHES.sha256` từ file gốc chưa sửa.
4. Áp lại và rà soát bản vá cục bộ; cập nhật hash file đã vá. Giữ phần chỉ dùng cho Croc trong `croc_*.go` khi phù hợp.
5. Chạy `go test ./internal/tailcat ./src/tailcattransport`, race test trọng tâm, hồi quy và ma trận build nền tảng. Ghi rõ lỗi môi trường/loại trừ, không coi build chéo là runtime native.
