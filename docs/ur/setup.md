# SocksScout — تنصیب کی رہنمائی

[README](README.md) · [زبانیں](../../README.md#languages) · [English](../setup.md)

SocksScout ایک ہلکا مقامی SOCKS5 پراکسی ہے۔ یہ عوامی SOCKS5 اور HTTP CONNECT اپ اسٹریم تلاش کرتا اور جانچتا ہے، اور فعال راستہ ناکام ہو تو تصدیق شدہ متبادل استعمال کرتا ہے۔ امیج Linux amd64 اور arm64 کے لیے دستیاب ہے اور Docker کے ذریعے macOS اور Windows پر چلتی ہے۔

## ۱. Docker انسٹال کریں

macOS یا Windows پر Docker Desktop چلائیں۔ Linux پر Docker Engine اور Compose پلگ اِن انسٹال کریں۔ دیکھیں کہ Docker چل رہا ہے اور Compose دستیاب ہے۔ امیج عوامی ہے اور اسے چلانے کے لیے رجسٹری لاگ اِن یا مقامی بلڈ درکار نہیں۔ [Docker کی تنصیب](https://docs.docker.com/compose/install/)

```sh
docker version
docker compose version
```

## ۲. SocksScout چلائیں

یہ کمانڈز اس کمپیوٹر یا سرور کے ٹرمینل میں چلائیں جہاں پراکسی چلے گی۔ Windows PowerShell میں `curl` کی جگہ `curl.exe` استعمال کریں۔ چاہیں تو GitHub سے Compose فائل ڈاؤن لوڈ کر کے خالی فولڈر میں `compose.yaml` کے نام سے محفوظ کریں۔ [Compose فائل](../../compose.yaml) · [GHCR](https://github.com/mlkmhd/socksscout/pkgs/container/socksscout)

```sh
mkdir socksscout
cd socksscout
curl -fsSLo compose.yaml https://raw.githubusercontent.com/mlkmhd/socksscout/main/compose.yaml
docker compose up -d
docker compose ps
docker compose logs -f proxy
```

لاگ میں `selected` اور اپ اسٹریم کا پتہ نظر آنے تک انتظار کریں۔ پہلی اسکیننگ میں تقریباً ایک منٹ لگ سکتا ہے۔ لاگ بند کرنے کے لیے Ctrl+C دبائیں۔ کنٹینر پس منظر میں چلتا رہے گا۔

## ۳. Firefox یا Telegram کو جوڑیں

قسم SOCKS5 منتخب کریں، میزبان `127.0.0.1` اور پورٹ `1080` دیں۔ صارف نام اور پاس ورڈ خالی چھوڑیں۔

- **Firefox** — پراکسی ترتیبات میں دستی ترتیب منتخب کریں۔ **SOCKS Host** میں پتہ دیں، **SOCKS v5** منتخب کریں اور **Proxy DNS when using SOCKS v5** فعال کریں۔ [Firefox کی مدد](https://support.mozilla.org/en-US/kb/connection-settings-firefox)
- **Telegram Desktop** — **Settings → Advanced → Connection Type** میں SOCKS5 پراکسی شامل کر کے فعال کریں۔ Telegram for macOS میں **Settings → Data and Storage → Use Proxy** دیکھیں۔ [Telegram کی مدد](https://core.telegram.org/proxy#adding-a-proxy)

## ۴. ریموٹ سرور سے جڑیں

سرور کے پورٹ کو لوپ بیک ایڈریس تک محدود رکھیں۔ SSH ٹنل اس کمپیوٹر پر چلائیں جس پر Firefox یا Telegram چلتا ہے۔ `user@your-server` کو اپنے SSH صارف نام اور سرور کے پتے سے بدلیں۔ ٹرمینل کھلا رکھیں اور ایپ میں اوپر والی مقامی ترتیبات استعمال کریں۔

```sh
ssh -o ExitOnForwardFailure=yes -N -L 127.0.0.1:1080:127.0.0.1:1080 user@your-server
```

عوامی پراکسی چلانے والے کنکشن کی منزل دیکھ سکتے ہیں اور غیر رمز شدہ ٹریفک پڑھ سکتے ہیں۔ یہ SOCKS5 صرف TCP ٹریفک لے جاتا ہے۔ بغیر تصدیق والے پورٹ کو لوپ بیک ایڈریس پر رکھیں۔

## ۵. کنکشن جانچیں

یہ کمانڈ کلائنٹ ایپس والے کمپیوٹر پر چلائیں۔ HTTP 200 سے تصدیق ہوتی ہے کہ HTTPS درخواست SOCKS5 سے گزری اور DNS بھی پراکسی کے ذریعے بھیجا گیا۔

```sh
curl --proxy socks5h://127.0.0.1:1080 --fail --include https://www.cloudflare.com/cdn-cgi/trace
```

## ۶. اپ ڈیٹ، ترتیب یا بندش

پہلی دو کمانڈز نئی امیج حاصل کر کے سروس چلاتی ہیں۔ Compose سروس روکنے اور ہٹانے کے لیے آخری کمانڈ الگ سے چلائیں۔ فہرست کی تازہ کاری کا وقفہ بدلنے کے لیے Compose میں `REFRESH_INTERVAL` بدلیں (طے شدہ `1h`) اور پھر `docker compose up -d` چلائیں۔

```sh
docker compose pull
docker compose up -d
```

```sh
docker compose down
```

## مسائل کا حل

- **پورٹ پہلے ہی استعمال میں ہے۔** صرف شائع شدہ پورٹ بدلیں، مثلاً `127.0.0.1:1081:1080/tcp`۔ حسب ضرورت ایپ، جانچ کی کمانڈ یا SSH ٹنل کے سرور والے پورٹ کو بھی بدلیں۔
- **کوئی تصدیق شدہ پراکسی نہیں ملی۔** کنٹینر لاگ دیکھیں۔ میزبان سے عوامی فہرستوں اور امیدوار پراکسیوں تک رسائی ضروری ہے۔ جب چلتا ہوا راستہ منتخب ہو جائے تو دوبارہ کوشش کریں۔ [Dahono](https://github.com/Dahono-com/free-proxy-list)
- **صرف براؤزر یا Telegram جڑتا ہے۔** ایپ میں SOCKS5، میزبان اور پورٹ جانچیں۔ Firefox میں پراکسی کے ذریعے DNS بھی جانچیں۔ راستہ تبدیل ہونے پر فعال کنکشن ٹوٹ سکتا ہے۔ UDP پر مبنی کالوں جیسے فیچر کے لیے دوسرا راستہ درکار ہو سکتا ہے۔

[README](README.md) · [زبانیں](../../README.md#languages)
