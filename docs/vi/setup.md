# SocksScout — Hướng dẫn cài đặt

[README](README.md) · [Ngôn ngữ](../../README.md#languages) · [English](../setup.md)

SocksScout là một proxy SOCKS5 cục bộ, gọn nhẹ. Công cụ tìm và kiểm tra các proxy SOCKS5 và HTTP CONNECT công cộng, rồi chuyển sang tuyến dự phòng đã được xác minh nếu tuyến đang dùng gặp lỗi. Ảnh hỗ trợ Linux amd64 và arm64, đồng thời chạy qua Docker trên macOS và Windows.

## 1. Cài Docker

Khởi động Docker Desktop trên macOS hoặc Windows. Trên Linux, cài Docker Engine và phần bổ trợ Compose. Kiểm tra Docker đang chạy và Compose có sẵn. Ảnh được công khai, nên không cần đăng nhập kho ảnh hay biên dịch tại chỗ. [Cài đặt Docker](https://docs.docker.com/compose/install/)

```sh
docker version
docker compose version
```

## 2. Khởi động SocksScout

Chạy các lệnh sau trong thiết bị đầu cuối của máy tính hoặc máy chủ sẽ chạy proxy. Trong Windows PowerShell, dùng `curl.exe` thay cho `curl`. Bạn cũng có thể tải tệp Compose từ GitHub và lưu thành `compose.yaml` trong thư mục trống. [Tệp Compose](../../compose.yaml) · [GHCR](https://github.com/mlkmhd/socksscout/pkgs/container/socksscout)

```sh
mkdir socksscout
cd socksscout
curl -fsSLo compose.yaml https://raw.githubusercontent.com/mlkmhd/socksscout/main/compose.yaml
docker compose up -d
docker compose ps
docker compose logs -f proxy
```

Chờ đến khi nhật ký có dòng chứa `selected` và địa chỉ proxy. Lần quét đầu có thể mất khoảng một phút. Nhấn Ctrl+C để thoát khỏi chế độ xem nhật ký. Container vẫn chạy nền.

## 3. Kết nối Firefox hoặc Telegram

Đặt kiểu proxy là SOCKS5, máy chủ `127.0.0.1` và cổng `1080`. Để trống tên người dùng và mật khẩu.

- **Firefox** — Mở cài đặt proxy, chọn cấu hình thủ công, nhập địa chỉ vào ô **SOCKS Host**, chọn **SOCKS v5** và bật tùy chọn gửi DNS qua SOCKS v5. [Trợ giúp Firefox](https://support.mozilla.org/en-US/kb/connection-settings-firefox)
- **Telegram Desktop** — Vào **Settings → Advanced → Connection Type**, thêm proxy SOCKS5 rồi bật. Với Telegram cho macOS, xem **Settings → Data and Storage → Use Proxy**. [Trợ giúp Telegram](https://core.telegram.org/proxy#adding-a-proxy)

## 4. Kết nối máy chủ từ xa

Giữ ánh xạ cổng ở địa chỉ loopback của máy chủ. Mở đường hầm SSH trên máy chạy Firefox hoặc Telegram và thay `user@your-server` bằng tên người dùng SSH và địa chỉ máy chủ. Giữ thiết bị đầu cuối mở và dùng cài đặt proxy cục bộ như trên.

```sh
ssh -o ExitOnForwardFailure=yes -N -L 127.0.0.1:1080:127.0.0.1:1080 user@your-server
```

Nhà vận hành proxy công cộng có thể thấy đích kết nối và đọc lưu lượng chưa mã hóa. SOCKS5 ở đây chỉ chuyển tiếp TCP. Hãy giữ cổng không xác thực trên địa chỉ loopback.

## 5. Kiểm tra kết nối

Chạy lệnh trên máy dùng các ứng dụng khách. Phản hồi HTTP 200 xác nhận yêu cầu HTTPS đã đi qua SOCKS5 và truy vấn DNS cũng được gửi qua proxy.

```sh
curl --proxy socks5h://127.0.0.1:1080 --fail --include https://www.cloudflare.com/cdn-cgi/trace
```

## 6. Cập nhật, điều chỉnh hoặc dừng

Hai lệnh đầu cập nhật ảnh phát hành và chạy dịch vụ. Chạy riêng lệnh cuối để dừng và gỡ dịch vụ Compose. Đổi `REFRESH_INTERVAL` trong Compose (mặc định `1h`) để chỉnh tần suất tải danh sách, rồi chạy lại `docker compose up -d`.

```sh
docker compose pull
docker compose up -d
```

```sh
docker compose down
```

## Khắc phục sự cố

- **Cổng đã được sử dụng.** Chỉ đổi cổng công bố, ví dụ `127.0.0.1:1081:1080/tcp`. Tùy trường hợp, cập nhật cổng trong ứng dụng, lệnh kiểm tra hoặc phía máy chủ của đường hầm SSH.
- **Không có tuyến đã xác minh.** Xem nhật ký container. Máy chủ cần truy cập được danh sách công cộng và các proxy ứng viên. Hãy thử lại sau khi công cụ tìm được tuyến hoạt động. [Dahono](https://github.com/Dahono-com/free-proxy-list)
- **Chỉ trình duyệt hoặc Telegram kết nối được.** Kiểm tra SOCKS5, máy chủ và cổng trong ứng dụng. Với Firefox, kiểm tra cả tùy chọn DNS qua proxy. Kết nối đang mở có thể đứt khi đổi tuyến. Tính năng dùng UDP như một số cuộc gọi có thể cần tuyến khác.

[README](README.md) · [Ngôn ngữ](../../README.md#languages)
