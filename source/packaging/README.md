# Công cụ đóng gói và phát hành

Thư mục này kế thừa công cụ phát hành của Croc gốc. Nó tách khỏi việc build binary Multi-Relay cho demo. Người dùng fork nên bắt đầu từ [hướng dẫn sử dụng](../SETUP_GUIDE.md), không dùng bộ cập nhật upstream để thay binary fork.

## Các phần cần biết

| Đường dẫn | Mục đích |
|---|---|
| `release.py` | Chuẩn bị/kiểm tra gói phát hành; không tự xuất bản |
| `verify.py`, `test_verify.py`, `test_release.py` | Kiểm tra nội dung gói và test cho bộ đóng gói |
| `nfpm.yaml`, `linux-targets.json`, `nfpm-version` | Cấu hình DEB/RPM và kiến trúc Linux |
| `lifecycle.sh` | Kiểm tra vòng đời cài, nâng cấp và gỡ gói |
| `croc.1` | Trang hướng dẫn man |
| [distributions/](distributions/README.md) | Recipe theo distro và hồ sơ đánh giá lịch sử |

Chạy tại `source/`:

```sh
python3 packaging/release.py --help
python3 packaging/verify.py --help
python3 -m unittest discover -s packaging -v
```

Quy trình Actions, tag và bản nháp nằm trong [AGENTS.md](../AGENTS.md). Không tự tạo/di chuyển release tag: workflow **Prepare Release** cập nhật phiên bản trong source rồi tạo tag. Kiểm tra tên artifact, checksum, file payload, quyền sở hữu và đường dẫn trước khi xuất bản khi được yêu cầu.

## Kiểm tra updater Windows kế thừa

Đối với bản phát hành upstream có updater, thử trên Windows thật với tài khoản thường: đồng ý UAC phải cập nhật đúng file/phiên bản; hủy UAC phải giữ binary cũ và báo trạng thái rõ ràng. Kiểm tra riêng vị trí cài không cần quyền cao và vị trí cần quyền cao. Không dùng build chéo làm bằng chứng đã thử UAC. Bản Multi-Relay hiện chặn cài upstream bằng `update`/`upgrade`, nên đây không phải luồng cập nhật thông thường của fork.

## Phân biệt kết quả

Build được DEB/RPM không đồng nghĩa được Debian/Fedora hoặc distro khác chấp nhận. Trạng thái thử nghiệm cũ và vấn đề còn lại ở [distributions/status.md](distributions/status.md); bằng chứng bảo mật ở [security-evidence.md](distributions/security-evidence.md). Đây là bản ghi có mốc, không phải tra cứu trạng thái distro mới nhất.
