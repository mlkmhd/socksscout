# SocksScout — راهنمای نصب

[README](README.md) · [زبان‌ها](../../README.md#languages) · [English](../setup.md)

SocksScout یک پراکسی محلی و سبک SOCKS5 است. پراکسی‌های عمومی SOCKS5 و HTTP CONNECT را پیدا و آزمایش می‌کند و اگر مسیر فعال خراب شود، به مسیر جایگزین تأییدشده می‌رود. ایمیج آن برای لینوکس amd64 و arm64 آماده است و روی macOS و Windows هم با Docker اجرا می‌شود.

## ۱. نصب Docker

در macOS یا Windows، Docker Desktop را اجرا کنید. در لینوکس، Docker Engine و افزونهٔ Compose را نصب کنید. بررسی کنید که Docker در حال اجرا و Compose در دسترس باشد. ایمیج عمومی است و به ورود به رجیستری یا ساخت محلی نیازی ندارد. [نصب Docker](https://docs.docker.com/compose/install/)

```sh
docker version
docker compose version
```

## ۲. اجرای SocksScout

این دستورها را در ترمینال سیستم یا سروری اجرا کنید که قرار است پراکسی روی آن فعال باشد. در Windows PowerShell به‌جای `curl` از `curl.exe` استفاده کنید. می‌توانید فایل Compose را از GitHub دریافت کنید و با نام `compose.yaml` در یک پوشهٔ خالی ذخیره کنید. [فایل Compose](../../compose.yaml) · [GHCR](https://github.com/mlkmhd/socksscout/pkgs/container/socksscout)

```sh
mkdir socksscout
cd socksscout
curl -fsSLo compose.yaml https://raw.githubusercontent.com/mlkmhd/socksscout/main/compose.yaml
docker compose up -d
docker compose ps
docker compose logs -f proxy
```

صبر کنید تا خطی با عبارت `selected` و آدرس یک upstream در لاگ ظاهر شود. اولین اسکن ممکن است حدود یک دقیقه طول بکشد. با Ctrl+C از نمایش لاگ خارج شوید. کانتینر در پس‌زمینه فعال می‌ماند.

## ۳. اتصال Firefox یا Telegram

نوع پراکسی را SOCKS5، میزبان را `127.0.0.1` و پورت را `1080` بگذارید. نام کاربری و رمز را خالی بگذارید.

- **Firefox** — در تنظیمات پراکسی، **Manual proxy configuration** را انتخاب کنید، آدرس را در **SOCKS Host** وارد کنید، **SOCKS v5** را انتخاب کنید و **Proxy DNS when using SOCKS v5** را روشن کنید. [راهنمای Firefox](https://support.mozilla.org/en-US/kb/connection-settings-firefox)
- **Telegram Desktop** — به **Settings → Advanced → Connection Type** بروید و یک پراکسی SOCKS5 اضافه و فعال کنید. در Telegram for macOS گزینهٔ **Use Proxy** در **Settings → Data and Storage** قرار دارد. [راهنمای Telegram](https://core.telegram.org/proxy#adding-a-proxy)

## ۴. اتصال به سرور راه دور

پورت روی سرور را محدود به loopback نگه دارید. دستور تونل SSH را روی سیستمی اجرا کنید که Firefox یا Telegram روی آن باز است. به‌جای `user@your-server`، نام کاربری SSH و آدرس سرور را وارد کنید. ترمینال را باز بگذارید و در برنامه همان آدرس و پورت محلی بالا را وارد کنید.

```sh
ssh -o ExitOnForwardFailure=yes -N -L 127.0.0.1:1080:127.0.0.1:1080 user@your-server
```

اپراتور پراکسی عمومی می‌تواند مقصد اتصال و ترافیک رمزنگاری‌نشده را ببیند. پراکسی SOCKS5 این پروژه فقط TCP را عبور می‌دهد. پورت بدون احراز هویت را روی آدرس loopback نگه دارید.

## ۵. تست اتصال

این دستور را روی سیستمِ برنامهٔ کاربر اجرا کنید. پاسخ HTTP 200 نشان می‌دهد درخواست HTTPS از SOCKS5 عبور کرده و DNS هم از طریق پراکسی انجام شده است.

```sh
curl --proxy socks5h://127.0.0.1:1080 --fail --include https://www.cloudflare.com/cdn-cgi/trace
```

## ۶. به‌روزرسانی، تنظیم و توقف

دو دستور اول برای گرفتن ایمیج جدید و اجرای آن هستند. دستور آخر را جداگانه برای توقف و حذف سرویس اجرا کنید. برای تغییر فاصلهٔ دریافت فهرست، `REFRESH_INTERVAL` را در Compose ویرایش کنید. مقدار پیش‌فرض `1h` است. سپس دوباره `docker compose up -d` را اجرا کنید.

```sh
docker compose pull
docker compose up -d
```

```sh
docker compose down
```

## رفع اشکال

- **پورت اشغال است.** فقط پورت منتشرشده را تغییر دهید، مثلاً `127.0.0.1:1081:1080/tcp`. در صورت نیاز، پورت برنامه، دستور تست یا سمت سرور در تونل SSH را هم تغییر دهید.
- **هیچ مسیر سالمی پیدا نشده.** لاگ کانتینر را بررسی کنید. سیستم میزبان باید به فهرست‌های عمومی و پراکسی‌های کاندید دسترسی خروجی داشته باشد. گاهی پراکسی‌های عمومی در دسترس نیستند. پس از انتخاب مسیر سالم دوباره امتحان کنید. [Dahono](https://github.com/Dahono-com/free-proxy-list)
- **فقط یکی از مرورگر و تلگرام وصل می‌شود.** نوع پراکسی و آدرس و پورت هر برنامه را بررسی کنید. در Firefox گزینهٔ DNS از طریق SOCKS را هم چک کنید. هنگام تعویض مسیر ممکن است اتصال فعال قطع شود. تماس‌هایی که به UDP نیاز دارند ممکن است به مسیر دیگری نیاز داشته باشند.

[README](README.md) · [زبان‌ها](../../README.md#languages)
