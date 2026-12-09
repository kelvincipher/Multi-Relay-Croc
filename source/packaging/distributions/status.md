# Trạng thái đóng gói Linux — mốc 13/09/2026

Hồ sơ upstream về kiểm tra **local** và candidate distro. Submission thuộc tác giả ban đầu; build được không đồng nghĩa được kho distro chấp nhận. Nội dung được Việt hóa từ bản ghi, chưa xác minh lại trạng thái bên ngoài tại ngày hiện tại và không phải kết quả đóng gói Multi-Relay.

## Candidate theo distro

| Distro | Công việc/kết quả lịch sử | Việc còn lại tại mốc ghi nhận |
|---|---|---|
| Debian | Khung dh-golang, `dpkg-source` build/giải nén đạt; danh mục 53 module CLI/632 entry module graph; 45 import khớp metadata sid; DEB lifecycle trên Debian 12/13 arm64 đạt | Tám import chưa khớp chính xác; kiểm tra phiên bản/API, Build-Depends, build không vendor, sbuild/lintian/autopkgtest và sponsorship [Go team](https://go-team.pages.debian.net/packaging.html) |
| Ubuntu | DEB cài/nâng cấp/gỡ/cài lại/purge đạt trên 22.04/24.04/26.04 arm64 | Chưa có đề xuất archive riêng; 26.04 amd64 bị emulation tar ENOSYS, cần native; ESM/Pro cũ chưa thử |
| Arch | Candidate `1:11.5.2-2` giữ epoch/PIE, thêm manual/completion/CA/notices/chặn updater; makepkg x86_64 và kiểm tra file cài đạt; namcap chỉ hỏi CA dependency | Maintainer review; [nguồn package](https://gitlab.archlinux.org/archlinux/packaging/packages/croc) |
| Nix | Hash source/vendor, build aarch64, guard updater, HTTPS/certificate và relay local đạt; ARMv7 cross/NixOS test được evaluate | Chưa chạy cross build/VM NixOS; host thiếu `/dev/kvm`; theo [PR 562700](https://github.com/NixOS/nixpkgs/pull/562700) |
| Alpine | Candidate 11.5.2 build abuild aarch64/musl, Go test với loại trừ patch cũ, cài CLI/doc/completion và guard updater đạt | Tám kiến trúc edge khác; theo [MR 107977](https://gitlab.alpinelinux.org/alpine/aports/-/merge_requests/107977); giữ `arch="all"` |
| Void | Template 11.5.2, source hash, manual/notices/completion, patch guard và CA; shell/xlint 0.70 đạt | Compiler template 1.26.5 chưa đủ 1.27; xbps-src glibc/musl; theo [PR 62515](https://github.com/void-linux/void-packages/pull/62515) |
| Fedora | Vendor từ tag không đổi module locks; license scan; rawhide aarch64 rpmbuild/test/cài/verify đạt; rpmlint 0 lỗi, 2 cảnh báo; RPM nâng gói cũ Fedora 43/44 arm64 đạt | Mock trên distro đích, URL vendor công khai, review license; [review 2432373](https://bugzilla.redhat.com/show_bug.cgi?id=2432373) |
| openSUSE | Spec 11.5.2, RPM lifecycle Leap 16/Tumbleweed arm64; source build Tumbleweed aarch64/test/cài/verify đạt, rpmlint 0 lỗi/cảnh báo | OBS, source build native Leap, review license và Factory/security; ticket đóng do gỡ package; [gói phát triển](https://build.opensuse.org/package/show/network/croc) |
| Gentoo | Ebuild/Manifest/manual/completion/notices/CA; build/test/cài/package/pkgcheck native arm64 với Go 1.27.1 đạt | Kiến trúc khác, license review, thiếu danh sách file đầy đủ trước xác nhận; namespace container EPERM; [980854](https://bugs.gentoo.org/980854), [918091](https://bugs.gentoo.org/918091) |

## Phạm vi kiểm tra upstream

Host macOS arm64, Go 1.27.1, Python 3.14.7; Linux dùng Docker tạm. Sáu CLI được build từ `6ff8cd6f` + guard updater, dùng 11.5.2 làm fixture; chúng không phải release asset v11.5.2 đã xuất bản. Recipe distro dùng tag/archive v11.5.2 kèm hai backport.

| Kiểm tra | Kết quả và giới hạn | Log/artifact lịch sử ngoài checkout |
|---|---|---|
| Sáu build Linux static | amd64, 386, ARMv7, ARMv5, arm64, riscv64; CGO tắt, netgo/osusergo | `tmp/linux-builds/` |
| 12 DEB/RPM | Tên/version/kiến trúc, root owner/mode, dependency/notices/manual/file list, không service, ELF static và khớp binary archive | `tmp/package-verification-final.log` |
| Giải RPM trên Ubuntu 24.04 | Tái hiện lỗi rpm2cpio 4.18.2; dùng digest + rpm2archive thì 12 fixture và transfer sáu kiến trúc/thư mục đạt; RPM hỏng bị từ chối | `tmp/rpm-compat-verification.log`; [CI lỗi ban đầu](https://github.com/schollz/croc/actions/runs/34777074801/job/103777037362) |
| Chạy sáu target | Help/version cả hai định dạng; kiến trúc khác dùng QEMU, ARMv5 dùng `-cpu arm926` | Cùng log trên |
| Truyền chéo gói | Sáu transfer vòng kiến trúc và thư mục RPM → DEB khớp SHA-256 | Cùng log trên |
| Lifecycle | Chín tổ hợp arm64 và tám amd64 đạt; 26.04 amd64 bị lỗi tar emulation kể cả archive nhỏ không liên quan; cấu hình user còn sau remove, stale registration không cho thay file | `tmp/lifecycle-*.log`, `tmp/ubuntu26-rosetta-tar.log` |
| Unit/race/security/portability | Go suite macOS; Fedora/Alpine có loại trừ ghi rõ; race trọng tâm macOS/Linux musl và test ngắt control/data đạt | `tmp/unit-tests.log`, `tmp/race-tests.log`, `tmp/linux-race-tests.log` |
| Transport tùy chọn | No-tailcat test, compile illumos và benchmark tag đạt; lỗi mount source read-only được khắc phục bằng source writable | `tmp/portability-tests-final.log` |
| Updater Linux | Package path, stale registration, standalone update đạt | `tmp/linux-update-tests.log` |
| Fuzz ngắn Linux | Normalize, ValidateEntries, ZIP preflight, mỗi mục 10 giây | `tmp/fuzz-tests.log` |
| Source offline | Hai archive byte-identical; module cache rỗng, proxy/sumdb tắt, không `.git`, giữ module lock | `tmp/source-check/normalized*.tar.gz` |
| Biên 34 artifact | Tên/checksum đạt với Linux/gói mới và fixture non-Linux/web/source tải từ release; không phải rebuild/ký mọi nền tảng | `tmp/release-dry-run/` |
| Test bộ phát hành | Chín Python test trên macOS/Ubuntu 24.04, bao phủ artifact thiếu/thừa/hỏng, draft và an toàn payload | `python3 -m unittest discover -s packaging -v` |
| Workflow/shell/manual | actionlint ba workflow, cú pháp shell, groff, completion Bash/Zsh đạt | `tmp/completion-tests.log` |
| Lint DEB | Còn `statically-linked-binary`, `initial-upload-closes-no-bugs`; không giấu hoặc gọi là gói Debian chính thức sạch | `tmp/lintian.log` |

Hash hai archive normalized: `073b4ccc50ebe00ac6557a9aa52bc5347ae351ef33536d4d509a340599f46b56`.

CI lifecycle amd64 còn cần xác nhận remote sau sửa tương thích RPM; lượt remote ban đầu dừng ở giải RPM. Container dùng chung kernel, không chứng minh mọi kernel/kiến trúc, NixOS VM, ký Windows hoặc downstream acceptance.

## Log cuối theo distro

Arch: `tmp/arch-final.log`; Alpine: `tmp/alpine-recovered.log`, `tmp/alpine-installed-final.log`; Fedora: `tmp/fedora-recovered.log`, `tmp/fedora-installed-final.log`; openSUSE: `tmp/opensuse-final.log`; Gentoo: `tmp/gentoo-verified.log`; Nix: `tmp/nix-final-verified.log`, `tmp/nix-relay-final.log`, `tmp/nix-installed-final.log`, `tmp/nix-cross-eval.log`, `tmp/nixos-final-eval.json`; Debian: `tmp/debian-source-final.log`; Void: `tmp/void-xlint.log`.

Docker từng hết dung lượng. Các build bị gián đoạn đã chạy lại, không tính lượt lỗi là thành công. Nix tắt sandbox trong container tạm; Gentoo không có namespace isolation. Những kết quả đó không thay builder cách ly của distro.

Mỗi release cần kiểm tra lại phiên bản/submission, tạo lại danh mục dependency từ tag đã ghi phiên bản, chạy build/transfer/lifecycle và cập nhật đúng mốc. Giữ các vấn đề bảo mật chưa giải quyết; phối hợp với maintainer submission hiện có thay vì mở bản trùng.
