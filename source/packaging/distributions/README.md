# Chuẩn bị recipe cho các bản phân phối Linux

Đây là tài liệu **kế thừa upstream**, ghi công việc với candidate v11.5.2; không phải gói Multi-Relay đã được distro chấp nhận. Source hiện tại cần Go 1.27.3 trở lên. Các phiên bản compiler/kết quả dưới đây thuộc mốc lịch sử trong [status.md](status.md).

## Đặt recipe ở đâu?

| Thư mục | Vị trí/đầu mối lịch sử |
|---|---|
| `arch/` | Repository đóng gói Croc, `croc.1` cạnh `PKGBUILD` |
| `alpine/` | `community/croc/` trong aports; MR 107977 |
| `void/` | `srcpkgs/croc/`, manual trong `files/`, patch trong `patches/`; PR 62515 |
| `nix/` | `pkgs/by-name/cr/croc/`; PR 562700 |
| `gentoo/` | `net-misc/croc/`; manual/patch trong `files/` |
| `fedora/` | Review 2432373; cấu hình vendor và báo cáo giấy phép |
| `opensuse/` | Gói OBS phát triển, source/manual là `Source0`/`Source1` |
| `debian/` | Thư mục `debian/` trong source đã giải nén; dependency chưa hoàn chỉnh |

Candidate v11.5.2 chưa có man page nên recipe mang bản sao. Khi bản source phát hành đã chứa `packaging/croc.1`, cài từ đó. `completions.patch` và `package-update.patch` đưa sửa Bash/Zsh và chặn updater cho gói quản lý bởi distro về v11.5.2; bỏ mỗi patch khi release nguồn đã có sửa tương ứng.

Giữ chính sách kiến trúc sẵn có: Arch epoch 1 và PIE/external linker; Alpine `arch="all"` và patch thông báo cập nhật; Void trường maintainer orphan; Gentoo bốn keyword chưa ổn định. Candidate không thêm dịch vụ relay nền.

## Debian và dependency không vendor

Bản [pkg.haus](https://github.com/pkghaus/packages/tree/master/croc) được hồ sơ gốc dùng tham khảo cho cài đặt/test/manual; không chép mã của nó. Không chép workaround sửa lại phiên bản cũ vì tag phát hành đã chứa phiên bản.

Candidate Debian dùng dh-golang, `GOTOOLCHAIN=local`, GOPATH để không âm thầm tải/vendor thư viện. Tạo được source package nhưng **chưa build đủ điều kiện vào kho chính thức**: cần xác minh các package/version rồi điền `Build-Depends`.

| Danh mục | Nội dung tại mốc lịch sử |
|---|---|
| `cli-dependencies.json` | 53 module dùng bởi CLI Linux khi tắt CGO |
| `go-dependencies.json` | 632 entry module graph, gồm test và đường phụ thuộc tùy chọn |
| `debian-dependencies.json` | 45/53 module khớp metadata `Go-Import-Path` trong sid ngày 13/09/2026 |

632 entry không phải 632 thư viện liên kết. Tám import chưa khớp metadata không chứng minh không có package dùng được. Khớp tên cũng không chứng minh tương thích API. Chỉ số sid ngày đó ghi Go 1.27.1-2; kiểm tra source trên trixie dùng Go 1.24 không build được candidate.

Tái tạo ánh xạ bằng `map-debian.py --sources Sources.xz --date YYYY-MM-DD --output debian-dependencies.json`. Đối chiếu từng source/import, package `-dev`, phiên bản và bản vá; đóng gói dependency còn thiếu theo thứ tự, giữ giấy phép. Chú ý Tailscale/gVisor và pseudo-version. Sau đó chạy sbuild, lintian, autopkgtest tắt mạng. Không đổi dependency hoặc bỏ tính năng chỉ để build qua.

Đầu mối cần phối hợp là [Debian Go Packaging Team](https://go-team.pages.debian.net/packaging.html) về ownership, ITP, dependency và sponsorship. Ubuntu có thể theo Debian qua đồng bộ kho; DEB upstream không chứng minh đã vào kho Debian/Ubuntu. Không gửi liên hệ thay người dùng nếu chưa được yêu cầu.

## Những việc còn lại tại mốc ghi nhận

- **Void:** template Go 1.26.5 chưa đáp ứng 1.27; còn build xbps-src glibc/musl.
- **Fedora:** cần mock trên distro đích và review license/nguồn vendor; `rpmbuild` trong container chưa thay thế mock. Không thêm Obsoletes chỉ vì đổi tên source package.
- **openSUSE:** cần OBS, source build Leap và hướng dẫn security team trước Factory. Đóng ticket sau khi gỡ package không đồng nghĩa chấp nhận bản sửa.
- **Gentoo:** cần review ánh xạ license và các kiến trúc khác; vấn đề hiển thị đầy đủ danh sách file trước xác nhận còn mở. Xem [bằng chứng bảo mật](security-evidence.md).

Các ID submission và kết quả có thể đã thay đổi sau mốc hồ sơ; phải kiểm tra lại trước khi gửi cập nhật, tránh tạo PR trùng.
