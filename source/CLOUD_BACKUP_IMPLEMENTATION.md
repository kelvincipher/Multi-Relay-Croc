# Thêm cặp cloud dự phòng C+D

Đây là hồ sơ lịch sử của lần thêm cặp backup, không phải trạng thái triển khai hiện tại. Hướng dẫn đang áp dụng nằm ở [SETUP_GUIDE.md](SETUP_GUIDE.md), cách kiểm tra ở [TESTING.md](TESTING.md).

Ngày kiểm tra: 10/12/2026. Base mới nhất đã clone: `1a9818ae4f0513a97c9ae97b419259e61dc42805` (main). Không push, không thay đổi dịch vụ/password hay tài nguyên Google Cloud.

## Thay đổi

- Nhúng primary A+B trước backup C+D đúng IP, cổng và thứ tự chẵn/lẻ yêu cầu. Dùng loader, strict validation, prompt ẩn và credential runtime sẵn có; không đổi giao thức hay thêm dependency.
- Test cấu hình xác nhận đủ bốn relay, thứ tự cặp/lane và fingerprint; từ chối relay ID/endpoint trùng; giữ cấu hình custom một cặp. CLI kiểm tra mật khẩu được chia sẻ cho cả hai cặp, giữ precedence và chế độ Croc cũ.
- Các test dùng builtin trong RAM được đổi để ánh xạ cả bốn relay sang loopback, kể cả nhánh sai mật khẩu/hết cặp; không phụ thuộc VM cloud.
- Hai integration test ngắt A/B dùng hơn 8 MiB; cả ba demo CLI dùng 8.388.612 byte. Tài liệu tiếng Việt cập nhật kiến trúc, lệnh chạy đơn giản và checklist cloud/Windows.

## Kiểm thử

| Phạm vi | Kết quả |
|---|---|
| Bộ trọng tâm với race detector | PASS cả 3 package multirelay/croc/cli; cấu hình, xác thực, truyền mã hóa, failover A/B, mismatch, exhaustion, giữ chunk, prompt và CLI |
| SHA-256 Multi-Relay | PASS `TestMultiRelaySHA256` |
| Demo executable Linux: bình thường, ngắt A, ngắt B | PASS cả 3; mỗi ca 8.388.612 byte, SHA-256 hai đầu khớp; hai ca ngắt quan sát cả hai client chuyển backup |
| Hồi quy đầy đủ, không loại trừ | FAIL: 1.439 test/subtest PASS, 8 sự kiện FAIL gồm 4 test gốc và 4 subtest stored upload, 3 tự SKIP |
| Đối chiếu 4 test lỗi trên base chưa sửa | Cùng 8 sự kiện FAIL: `TestStoreCommandUploads` + 4 subtest (`upstream failure`), `TestLocalIP` (UDP network unreachable), `TestHalfClose`/`TestTailcat` (netlink operation not permitted) |
| Hồi quy theo lệnh loại trừ đã được repo ghi nhận | PASS: 1439 test/subtest; 3 tự SKIP; loại trừ đúng 4 test gốc đã đối chiếu baseline |
| Google Cloud / Windows native | Chưa kiểm chứng; C/D chưa xác minh dịch vụ độc lập |

Ba test tự skip: `TestProtectedInstallation`, `TestEmbeddedClientContainsNativeWorkersAndSSHWasm`, `TestGetFilesInfoSkipsDirectoryJunctions`. Không sửa/xóa test lỗi. Không tuyên bố bộ đầy đủ PASS. Bằng chứng và số liệu từng lượt ở [regression-summary.json](docs/cloud-backup/test-results/regression-summary.json), các log/demo trong cùng thư mục.

Lệnh đã chạy tại `source/` với Go 1.27.3 linux/amd64:

```sh
go test -race -tags croc_no_tailcat ./src/multirelay ./src/croc ./src/cli -run 'TestConfig|TestStrictYAML|TestOrderedPairs|TestAgreement|TestExplicitMissing|TestResolvePinned|TestDefaultConfiguration|TestBuiltin|TestMultiRelay|TestRelayPasswordTerminal|TestNoUpdateCheck|TestFailedSendAndReceiveRunDeferredVersionNotice' -count=1 -timeout 180s
go test ./src/utils -run '^TestMultiRelaySHA256$' -count=1
go test -json -tags croc_no_tailcat ./... -count=1 -timeout 5m
go test -json -tags croc_no_tailcat ./... -skip '^(TestStoreCommandUploads|TestLocalIP|TestHalfClose|TestTailcat)$' -count=1 -timeout 5m
python3 scripts/multirelay/demo.py --binary ../bin/release/croc
python3 scripts/multirelay/demo.py --binary ../bin/release/croc --kill a
python3 scripts/multirelay/demo.py --binary ../bin/release/croc --kill b
```

Đối chiếu baseline: checkout riêng base bên trên, chạy `go test -json -tags croc_no_tailcat ./src/cli ./src/utils ./internal/tailcat -run '^(TestStoreCommandUploads|TestLocalIP|TestHalfClose|TestTailcat)$' -count=1 -timeout 2m`.

## Build và checksum

Sau khi bộ trọng tâm PASS, build hai bản riêng trong `bin/release/` theo đúng flags được yêu cầu:

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -buildvcs=false -trimpath -tags netgo,osusergo,croc_no_tailcat -ldflags='-s -w -buildid=' -o ../bin/release/croc .
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -buildvcs=false -trimpath -tags netgo,osusergo,croc_no_tailcat -ldflags='-s -w -buildid=' -o ../bin/release/croc.exe .
```

Linux chạy được, báo `croc version 11.6.6`. Kiểm tra byte xác nhận cả hai executable chứa nguyên nội dung `defaults.yaml` mới. Windows chỉ build chéo, chưa chạy native. Phiên bản 11.6.6 không phân biệt bản cấu hình cũ/mới; dùng checksum bên dưới:

```text
1b3822c66eafab39626c45ecdf363e7a0cff0e62f51c6e68b0ae4813a736cb4d  croc
659301aa8cefde28da86a2dcbe7e95dc33e62f84c9bf405f1846353bfbdc1b8e  croc.exe

```

## Danh sách file

ZIP mã nguồn chứa các đường dẫn sau (chép vào đúng thư mục repo gốc, giữ nguyên đường dẫn):

- `README.md`
- `source/CLOUD_BACKUP_IMPLEMENTATION.md`
- `source/MANUAL_ACCEPTANCE.md`
- `source/README_MULTIRELAY.md`
- `source/SETUP_GUIDE.md`
- `source/TESTING.md`
- `source/USABILITY_IMPLEMENTATION.md`
- `source/docs/cloud-backup/SHA256SUMS`
- `source/docs/cloud-backup/test-results/demo-a.json`
- `source/docs/cloud-backup/test-results/demo-b.json`
- `source/docs/cloud-backup/test-results/demo-normal.json`
- `source/docs/cloud-backup/test-results/focused.log`
- `source/docs/cloud-backup/test-results/regression-summary.json`
- `source/scripts/multirelay/demo.py`
- `source/src/cli/defaults_test.go`
- `source/src/croc/multirelay_defaults_test.go`
- `source/src/croc/multirelay_test.go`
- `source/src/multirelay/defaults.yaml`
- `source/src/multirelay/defaults_test.go`

Hai executable được bàn giao riêng: `bin/release/croc`, `bin/release/croc.exe`. ZIP không chứa binary, credential, cache hay toàn bộ repo.

## Nghiệm thu còn lại tại mốc kiểm tra

Thực hiện [MANUAL_ACCEPTANCE.md](MANUAL_ACCEPTANCE.md): xác minh C/D và read-only kiểm tra B; kiểm tra đủ bốn endpoint TCP; truyền file >=8 MiB; khi được cho phép thử mất kết nối A/B từ client, quan sát chuyển C+D và hash khớp; thử hết hai cặp; chạy native Windows và kiểm tra prompt. Không restart/redeploy A/B đang hoạt động. Trạng thái resume chỉ giữ trong tiến trình còn sống, không có checkpoint sau khi thoát. Kiểm thử local không xác nhận hạ tầng hay failover Google Cloud.
