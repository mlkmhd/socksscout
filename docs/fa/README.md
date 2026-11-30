# SocksScout — فارسی

[زبان‌ها](../../README.md#languages) · [English](../../README.md)

SocksScout یک پراکسی محلی و سبک SOCKS5 است. پراکسی‌های عمومی SOCKS5 و HTTP CONNECT را پیدا و آزمایش می‌کند و اگر مسیر فعال خراب شود، به مسیر جایگزین تأییدشده می‌رود. ایمیج آن برای لینوکس amd64 و arm64 آماده است و روی macOS و Windows هم با Docker اجرا می‌شود.

**[راهنمای نصب](setup.md)** · [فایل Compose](../../compose.yaml) · [GHCR](https://github.com/mlkmhd/socksscout/pkgs/container/socksscout)

```sh
curl -fsSLo compose.yaml https://raw.githubusercontent.com/mlkmhd/socksscout/main/compose.yaml
docker compose up -d
```

نوع پراکسی را SOCKS5، میزبان را `127.0.0.1` و پورت را `1080` بگذارید. نام کاربری و رمز را خالی بگذارید.

## انتخاب مسیر خروجی

در شروع و سپس به‌طور پیش‌فرض هر ساعت، فهرست‌های Dahono دریافت و حداکثر ۹۶ مورد از هر پروتکل آزمایش می‌شوند. مسیرهایی که گواهی معتبر HTTPS و پاسخ MTProto تلگرام دارند بر اساس زمان پاسخ HTTPS مرتب می‌شوند. حداکثر پنج مسیر نگه داشته می‌شود و سلامت آن‌ها هر دقیقه بررسی می‌شود. پس از قطع یک اتصال TCP فعال، برنامه باید دوباره وصل شود تا از مسیر جایگزین استفاده کند. [Dahono](https://github.com/Dahono-com/free-proxy-list)

اپراتور پراکسی عمومی می‌تواند مقصد اتصال و ترافیک رمزنگاری‌نشده را ببیند. پراکسی SOCKS5 این پروژه فقط TCP را عبور می‌دهد. پورت بدون احراز هویت را روی آدرس loopback نگه دارید.

## توسعه و انتشار

```sh
go test -race ./...
docker compose -f compose.yaml -f compose.dev.yaml up -d --build
```

فایل Compose توسعه یک باینری استاتیک Go می‌سازد و آن را همراه گواهی‌های CA در ایمیج scratch قرار می‌دهد. GitHub Actions تست‌ها را اجرا می‌کند و از شاخهٔ `main` برچسب `latest`، برای هر ساخت برچسب SHA و برای تگ‌های Git مثل `v0.1.0` برچسب نسخه منتشر می‌کند.
