# Hướng dẫn làm việc với repository

## Quản lý phiên bản

Dùng Git cho các thao tác quản lý phiên bản. Khi được yêu cầu push rõ ràng, dùng helper của repository với thông điệp commit theo quy ước semantic/conventional:

```bash
~/dotfiles/git-pr '<commit message>'
```

Ví dụ: `fix: handle interrupted transfers`, `feat: add configurable relay timeouts`. Không gọi `git push` trực tiếp; helper quản lý commit, push và pull request. GitHub Actions và phát hành vẫn dùng GitHub CLI như bên dưới.

## Quy trình phát hành Croc kế thừa

Đây là quy trình upstream. Người dùng Multi-Relay thông thường chỉ cần binary fork; không tự phát hành upstream để thay cho bản fork.

1. Mở **Actions → Prepare Release → Run workflow** trên nhánh mặc định.
2. Nhập tag semantic ổn định, ví dụ `v11.2.5`.
3. Đợi mọi job thành công. Workflow cập nhật `src/version/version.go`, commit, tạo annotated tag, build/ký artifact và tạo bản phát hành nháp cùng checksum.
4. Kiểm tra ghi chú và artifact rồi mới xuất bản khi được yêu cầu.

Không tự tạo/di chuyển tag: trình quản lý gói build từ tag và cần phiên bản nằm trong source. Xuất bản kích hoạt Docker workflow. Chỉ chạy lại với cùng tag khi bản phát hành chưa có hoặc vẫn là bản nháp.

Trước khi xuất bản, kiểm tra binary native báo đúng `croc version X.Y.Z`, `croc-update version X.Y.Z`, `croc-web version X.Y.Z`.

### Thao tác bằng gh

Chạy tại thư mục source có workflow; tài khoản cần quyền chạy Actions và phát hành:

```bash
gh auth status
gh repo view --json nameWithOwner,defaultBranchRef
```

Chọn tag, kích hoạt và xem lượt chạy:

```bash
RELEASE_TAG=v11.2.5
gh workflow run release.yml --ref main -f tag="${RELEASE_TAG}"
gh run list --workflow release.yml --event workflow_dispatch --limit 5 \
  --json databaseId,displayTitle,status,url
```

Lượt chạy có tên `Prepare vMAJOR.MINOR.PATCH`. Lấy `databaseId` và đợi:

```bash
RELEASE_RUN_ID=123456789
gh run watch "${RELEASE_RUN_ID}" --exit-status
```

Nếu lỗi, dùng `gh run view RUN_ID --log-failed`. Sửa lỗi tạm thời rồi chạy lại bằng `gh run rerun RUN_ID --failed` hoặc kích hoạt cùng tag; chỉ làm khi chưa xuất bản.

Bản nháp phải có 34 artifact: 19 gói Croc theo nền tảng, một gói web, một gói source, 12 DEB/RPM và một file checksum:

```bash
gh release view "${RELEASE_TAG}" --json isDraft,url,assets \
  --jq '{isDraft: .isDraft, url: .url, assets: [.assets[].name]}'
test "$(gh release view "${RELEASE_TAG}" --json isDraft --jq .isDraft)" = true
test "$(gh release view "${RELEASE_TAG}" --json assets --jq '.assets | length')" -eq 34
```

Tải artifact nháp và kiểm tra bằng `python3 packaging/release.py verify-assets --version "${RELEASE_TAG}" --artifacts DIRECTORY`. Mỗi gói standalone cần cả hai executable theo quy ước upstream. Kiểm tra quyền nâng cao UAC và hủy UAC trên Windows trước lần phát hành updater đầu tiên; xem [tài liệu đóng gói](packaging/README.md).

Khi đã kiểm tra và có yêu cầu xuất bản, dùng:

```bash
gh release edit "${RELEASE_TAG}" --draft=false --latest
gh run list --workflow deploy.yml --limit 3 \
  --json databaseId,displayTitle,status,conclusion,url
```

Theo dõi Docker bằng `gh run watch RUN_ID --exit-status`. Không dùng `gh release create` hoặc tự tạo/di chuyển tag; workflow **Prepare Release** chịu trách nhiệm phiên bản, commit, tag và bản nháp.
