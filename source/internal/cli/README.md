# Bộ xử lý lệnh CLI của Croc

Gói này phát triển từ `github.com/schollz/cli/v2` v2.2.1, vốn dựa trên urfave/cli. Giữ giấy phép MIT đi kèm trong thư mục.

Gói giữ cách phân tích tham số và các API Croc sử dụng. Nội dung help và completion cho Fish được tạo trực tiếp thay vì qua `text/template`. Gọi phương thức động trong template cản Go loại mã không dùng, nên cách này giảm kích thước `croc` và `croc-web` mà vẫn giữ các tính năng CLI.
