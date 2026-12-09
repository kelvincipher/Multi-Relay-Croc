# Bản đồ bằng chứng bảo mật — 13/09/2026

Đây là hồ sơ upstream lịch sử cho [Gentoo 980854](https://bugs.gentoo.org/980854), [Gentoo 918091](https://bugs.gentoo.org/918091) và [openSUSE 1215507](https://bugzilla.opensuse.org/show_bug.cgi?id=1215507). Không phải kiểm toán mới của fork hoặc đề nghị đóng các vấn đề.

Hồ sơ đối chiếu source v11.5.2 và Git ancestry khi xác định release đầu có bản sửa. Ticket openSUSE đóng tháng 10/2024 vì Croc không còn trong bản phát hành hỗ trợ, không phải vì security team chấp nhận mọi sửa đổi. Các phản hồi Gentoo năm 2026 vẫn nêu lo ngại về xác nhận file nguy hiểm.

| Vấn đề | Bằng chứng trong source/test tại mốc ghi nhận | Giới hạn kết luận |
|---|---|---|
| 980854: xóa file theo cleanup manifest do peer điều khiển | `src/utils/utils.go:RemoveMarkedFiles` chỉ dùng danh sách file tạm của tiến trình; `TestRemoveMarkedFilesIgnoresTransferredCleanupFile`, `TestRemoveMarkedFilesRemovesOnlyLocalMarkedFiles` và test archive có/không đánh dấu | Sửa gốc `c0d51f0`, có từ v11.0.3; hardening archive/root sau đó có ở v11.5.2 |
| CVE-2023-43616: ZIP thoát thư mục/ghi đè | `UnzipDirectoryFromFileAtRootWithLimitContext`; `src/receivefs/path.go:Normalize`, `ValidateEntries`; thao tác giới hạn root trong `root.go`; test traversal, symlink, va chạm Unicode/case và thay đổi filesystem đồng thời | Root-scoped `c4e9f077` từ v11.2.5; sensitive-component `cb5273d0` từ v11.3.6; không suy ra toàn báo cáo đã đóng |
| CVE-2023-43617: lộ phần bí mật cho relay | `src/codephrase/codephrase.go:Parse` tách/băm selector khỏi PAKE passphrase; `TestParseUsesStableRoomHash`; `src/pakekey` ràng buộc danh tính/transcript và xác nhận khóa | Có ở v11.5.2, PAKE hardening từ v11.2.5; mã ngắn tự chọn vẫn có thể bị đoán |
| CVE-2023-43618: lộ local IP trước xác thực | `TestLocalIPExchangeRequiresAuthenticatedEncryption`, `TestFailedPakeConfirmationDoesNotActivateSecureChannel` | Regression hiện tại từ `c4e9f077`, có từ v11.2.5 |
| CVE-2023-43619: file nguy hiểm bị che, thiếu danh sách đầy đủ trước nhận | Root confinement, kiểm tra tên/path và symlink giảm thoát filesystem; `processMessageFileInfo` vẫn tóm tắt nhiều file theo số lượng/kích thước | **Vấn đề xác nhận/thiết kế chưa giải quyết đầy đủ**; chặn tên nhạy cảm không thay thế lựa chọn nhận có đủ thông tin |
| CVE-2023-43620: escape terminal trong tên | `src/croc/terminal_display.go:quotedFilename`, `TestQuotedFilename`, test peer/metadata độc hại | Có ở v11.5.2; hồ sơ chưa kiểm toán mọi nơi in terminal hoặc release đầu đầy đủ |
| CVE-2023-43621: bí mật trong tham số tiến trình | Hướng dẫn Unix dùng biến môi trường; test shell quoting ở `src/cli/unix_receive_message_test.go`; `src/redact` và `TestClientErrorsRedactSharedCodeAndDerivedSecrets` | Classic/legacy vẫn cho bí mật ở command line; biến môi trường không chống mọi tiến trình cùng user/quyền cao |

Unit/race, transfer gói Linux, portability và fuzz ngắn cho path/manifest/ZIP là bằng chứng cho các thuộc tính đã thử, không thay audit độc lập hoặc tiêu chuẩn acceptance của distro. Xem [status.md](status.md) để biết mốc kiểm tra.

Trước khi đề nghị xem xét lại, chuẩn bị bản đồ này, ebuild đã thử và nội dung phản hồi đầy đủ; hỏi maintainer các yêu cầu còn thiếu. Không dùng version bump hoặc test pass để tuyên bố đảo quyết định gỡ gói/đóng lỗ hổng.

## Cập nhật tương thích Git — 01/11/2026

Source sau đó cho phép thành phần `.git`, kể cả biến thể chữ hoa/thường, để truyền repository nguyên vẹn qua file trực tiếp, ZIP và metadata store ở Go/trình duyệt. Dùng xác nhận/ghi đè bình thường, không có opt-in riêng. `.ssh`/`.gnupg` vẫn bị chặn, cả khi nằm trong `.git`; kiểm tra root, traversal, collision và symlink vẫn giữ.

Điều này thu hẹp chính sách thành phần nhạy cảm trong bảng lịch sử, không giải quyết lo ngại thiếu manifest đầy đủ hoặc chứng minh đóng các báo cáo bảo mật.
