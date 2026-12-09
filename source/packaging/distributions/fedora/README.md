# Candidate đóng gói Fedora

Hồ sơ upstream đề xuất tiếp tục [review 2432373](https://bugzilla.redhat.com/show_bug.cgi?id=2432373). Binary package đã tên `croc`; thay đổi liên quan tên source cũ `golang-github-schollz-croc`. Đây không phải xác nhận review hiện đã được chấp nhận.

Candidate v11.5.2 giữ macro hardening Go/RPM, cần Go 1.27, cài manual và completion cho ba shell; không cài relay unit hoặc service scriptlet. Giữ loại trừ public-IP test của review cũ.

Tạo lại `Source1` từ tag v11.5.2 không sửa module lock, với go-vendor-tools 0.13.0:

```sh
cd croc-11.5.2
sha256sum go.mod go.sum > ../module-locks.sha256
GOTOOLCHAIN=local go_vendor_archive create . --no-tidy \
  -c ../go-vendor-tools.toml -O ../croc-11.5.2-vendor.tar.bz2
sha256sum -c ../module-locks.sha256
tar -xf ../croc-11.5.2-vendor.tar.bz2
go_vendor_license -c ../go-vendor-tools.toml -C . report --no-prompt
```

Cấu hình ghi hash năm ánh xạ license rõ ràng. Module Plan 9 có BSD-3-Clause trong header; YAML/Staticcheck có nhiều văn bản giấy phép; murmur3 có hai thông báo BSD. Ba file Askalono không nhận diện được đã được hồ sơ gốc đối chiếu ScanCode và nội dung.

Askalono từng nhận nhầm creachadair/msync thành BSD-3-Clause-HP; văn bản không có điều khoản patent như [định nghĩa SPDX](https://spdx.org/licenses/BSD-3-Clause-HP.html), nên dùng ánh xạ BSD-3-Clause. `license-report.json` giữ output để review; đây không thay đánh giá licensing của Fedora.

Đặt Source0/Source1, TOML và `croc.1` vào thư mục nguồn RPM. Chạy `rpmbuild -ba croc.spec`, rpmlint và mock trên Fedora đích. Kết quả local lịch sử ở [status.md](../status.md); build container không đồng nghĩa mock hoặc distro acceptance.
