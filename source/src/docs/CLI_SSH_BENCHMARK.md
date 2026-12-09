# Đối chứng SCP và rsync — 01/11/2026

Đây là số đo lịch sử bổ sung cho benchmark Croc gốc, không đo Multi-Relay. [JSON](CLI_SSH_BENCHMARK.json) giữ phiên bản, hash binary, nguồn, lệnh, từng lượt và kết quả toàn vẹn.

## Dữ liệu và cách tính thời gian

Mac14,15 arm64 macOS 26.5.2 gửi tới Ubuntu 24.04.4 amd64 một CPU/961 MiB tại DigitalOcean Toronto, `root@134.122.43.205`.

- Repository: commit `cc781806baaa17d29d94209eecf0c85bc178d9e1`, 532 file/20.708.906 byte, đủ 28 file `.git`.
- WAV: 317.520.080 byte, SHA-256 `a692d566b00e9a4173ee20e2b7113cb12b204300e39e2953ab0c3dc8f26d9ec4`.

Sau bốn preflight không tính giờ, ba vòng xáo thứ tự bốn cặp công cụ/dữ liệu theo seed `202611010601`–`202611010603`. Mỗi đích mới/rỗng, rsync sao chép toàn bộ, không có dữ liệu cũ để delta/resume.

Đo từ mở `scp`/`rsync` tới exit thành công có xác nhận remote, gồm kết nối SSH mới, trao đổi khóa, xác thực, quét và sao chép. Không tính chuẩn bị đích và kiểm tra độc lập sau đó. Timeout 900 giây. SCP dùng SFTP mặc định và `-r`; rsync dùng `-a`; không bật nén, ép cipher hay xóa cache. SSH payload không dùng ControlMaster. Chẩn đoán ghi `chacha20-poly1305@openssh.com`, `sntrup761x25519-sha512@openssh.com`, không nén.

Mỗi repository khớp manifest, commit và `git fsck --full`; WAV khớp size/hash. Trường hợp rsync giữ quyền sở hữu làm Git từ chối được kiểm tra lại bằng `safe.directory` chỉ trong lệnh cho đúng đường dẫn, không thay Git toàn cục hay gửi lại dữ liệu.

## Kết quả

Trung vị ba lượt; MB/s = byte / 1.000.000 / giây.

| Dữ liệu | Công cụ | Lượt 1 (s) | Lượt 2 (s) | Lượt 3 (s) | Trung vị (s) | MB/s |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| Repository Git | SCP | 158.463289 | 158.516781 | 162.817416 | 158.516781 | 0.130642 |
| Repository Git | rsync | 4.303942 | 4.497940 | 5.049810 | 4.497940 | 4.604087 |
| Một file âm thanh | SCP | 159.515595 | 140.410412 | 174.762733 | 159.515595 | 1.990527 |
| Một file âm thanh | rsync | 133.133530 | 171.762514 | 186.117099 | 171.762514 | 1.848599 |

SCP/rsync cần SSH server tới được bằng mạng công khai, port forwarding hoặc mạng riêng. Những công cụ rendezvous/relay khác không đòi người dùng mở SSH service; đây là khác biệt điều kiện triển khai. Thí nghiệm không sửa firewall, host key hay cấu hình daemon.

## Phiên bản và lệnh lịch sử

SSH/SCP client OpenSSH 10.6p1; server nhận Ubuntu OpenSSH 9.6p1. Rsync 3.5.1 build cùng nguồn trên hai đầu, chữ ký được hồ sơ gốc xác minh với key `9FEF112DCE19A0DC7E882CB81BB24997A8535F6F`. Nguồn và hash đầy đủ ở JSON.

`SSH_OPTS` gồm `-F /dev/null -o BatchMode=yes -o StrictHostKeyChecking=yes -o ControlMaster=no -o ControlPath=none -o ControlPersist=no -o ConnectTimeout=15`. Các biến đường dẫn dưới đây phải được đặt theo môi trường thực nghiệm; không phải lệnh dùng nguyên trạng trên máy mới.

```sh
# Repository, gồm file ẩn và .git
"$BENCH_ROOT/bin/scp" -B -S "$BENCH_ROOT/bin/ssh" $SSH_OPTS -r \
  "$FROZEN_CLONE" root@134.122.43.205:"$FRESH_DEST/"
"$BENCH_ROOT/bin/rsync" -a -e "$BENCH_ROOT/bin/ssh $SSH_OPTS" \
  --rsync-path="$REMOTE_ROOT/bin/rsync" \
  "$FROZEN_CLONE" root@134.122.43.205:"$FRESH_DEST/"

# Một file
"$BENCH_ROOT/bin/scp" -B -S "$BENCH_ROOT/bin/ssh" $SSH_OPTS \
  /Users/zns/Music/audio.wav root@134.122.43.205:"$FRESH_DEST/"
"$BENCH_ROOT/bin/rsync" -a -e "$BENCH_ROOT/bin/ssh $SSH_OPTS" \
  --rsync-path="$REMOTE_ROOT/bin/rsync" \
  /Users/zns/Music/audio.wav root@134.122.43.205:"$FRESH_DEST/"
```

Tài liệu giao thức: [SCP](https://man.openbsd.org/scp), [rsync](https://download.samba.org/pub/rsync/rsync.1). Artifact lịch sử ở `/Users/zns/.cache/croc-ssh-benchmark/20261101T213256Z` và `/root/croc-ssh-benchmark-20261101T213256Z`; harness là `benchmark.py`, `verify_remote.py`. Đợt Việt hóa không chạy lại các công cụ hoặc truy cập máy đo này.
