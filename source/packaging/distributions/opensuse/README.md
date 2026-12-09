# Candidate phát triển openSUSE

Candidate upstream cập nhật recipe `network/croc`. File `.changes` dành cho OBS; changelog trong spec giúp lint local. Khi gửi source downstream, dùng changelog do OBS sinh. Trạng thái lịch sử ở [status.md](../status.md).

Source là archive v11.5.2 đã vendor, `go.mod`/`go.sum` khớp tag; không nâng dependency hoặc bỏ tính năng. Biểu thức license theo [báo cáo Fedora](../fedora/license-report.json) với cùng module. Cài thông báo vendor/internal, khai báo giấy phép Plan 9 và license wordlist để review; vẫn cần đánh giá licensing downstream.

Build bằng Go 1.27, golang-packaging và RPM tool của distro. Recipe giữ PIE, dùng DWARF 4 cho debugedit, bỏ bộ sinh external Go provides không cần cho CLI, giữ loại trừ local/public-IP test cũ. Không cài service relay.

Chạy `rpmbuild -ba croc.spec`, rpmlint rồi OBS trước khi đề xuất cập nhật dự án phát triển. Cài được static RPM upstream trên Leap không chứng minh compiler trong kho Leap build được source này.

Ticket bảo mật lịch sử đóng sau khi package bị gỡ, không chứng minh mọi vấn đề đã được xử lý. Build đạt không đủ để vào Factory hoặc giải quyết việc thiếu danh sách file đầy đủ trước xác nhận. Đọc [bằng chứng bảo mật](../security-evidence.md) trước khi đề xuất xem xét lại.
