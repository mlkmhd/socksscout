# SocksScout — Tiếng Việt

[Ngôn ngữ](../../README.md#languages) · [English](../../README.md)

SocksScout là một proxy SOCKS5 cục bộ, gọn nhẹ. Công cụ tìm và kiểm tra các proxy SOCKS5 và HTTP CONNECT công cộng, rồi chuyển sang tuyến dự phòng đã được xác minh nếu tuyến đang dùng gặp lỗi. Ảnh hỗ trợ Linux amd64 và arm64, đồng thời chạy qua Docker trên macOS và Windows.

**[Hướng dẫn cài đặt](setup.md)** · [Tệp Compose](../../compose.yaml) · [GHCR](https://github.com/mlkmhd/socksscout/pkgs/container/socksscout)

```sh
curl -fsSLo compose.yaml https://raw.githubusercontent.com/mlkmhd/socksscout/main/compose.yaml
docker compose up -d
```

Đặt kiểu proxy là SOCKS5, máy chủ `127.0.0.1` và cổng `1080`. Để trống tên người dùng và mật khẩu.

## Chọn tuyến

Khi khởi động và theo mặc định mỗi giờ, SocksScout tải danh sách Dahono và kiểm tra tối đa 96 mục cho mỗi giao thức. Các tuyến vượt qua xác minh chứng chỉ HTTPS và kiểm tra Telegram MTProto được xếp theo thời gian phản hồi HTTPS. Công cụ giữ tối đa năm tuyến và kiểm tra chúng mỗi phút. Nếu kết nối TCP đang mở bị đứt, ứng dụng phải kết nối lại để dùng tuyến dự phòng. [Dahono](https://github.com/Dahono-com/free-proxy-list)

Nhà vận hành proxy công cộng có thể thấy đích kết nối và đọc lưu lượng chưa mã hóa. SOCKS5 ở đây chỉ chuyển tiếp TCP. Hãy giữ cổng không xác thực trên địa chỉ loopback.

## Phát triển và phát hành

```sh
go test -race ./...
docker compose -f compose.yaml -f compose.dev.yaml up -d --build
```

Tệp Compose ghi đè dành cho phát triển biên dịch tệp thực thi Go tĩnh và đóng gói cùng chứng chỉ CA trong ảnh scratch. GitHub Actions chạy kiểm thử và phát hành `latest` từ `main`, một thẻ SHA cho mỗi bản dựng và thẻ phiên bản từ thẻ Git như `v0.1.0`.
