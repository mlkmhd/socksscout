# SocksScout — اردو

[زبانیں](../../README.md#languages) · [English](../../README.md)

SocksScout ایک ہلکا مقامی SOCKS5 پراکسی ہے۔ یہ عوامی SOCKS5 اور HTTP CONNECT اپ اسٹریم تلاش کرتا اور جانچتا ہے، اور فعال راستہ ناکام ہو تو تصدیق شدہ متبادل استعمال کرتا ہے۔ امیج Linux amd64 اور arm64 کے لیے دستیاب ہے اور Docker کے ذریعے macOS اور Windows پر چلتی ہے۔

**[تنصیب کی رہنمائی](setup.md)** · [Compose فائل](../../compose.yaml) · [GHCR](https://github.com/mlkmhd/socksscout/pkgs/container/socksscout)

```sh
curl -fsSLo compose.yaml https://raw.githubusercontent.com/mlkmhd/socksscout/main/compose.yaml
docker compose up -d
```

قسم SOCKS5 منتخب کریں، میزبان `127.0.0.1` اور پورٹ `1080` دیں۔ صارف نام اور پاس ورڈ خالی چھوڑیں۔

## راستے کا انتخاب

شروع ہونے پر اور طے شدہ طور پر ہر گھنٹے SocksScout، Dahono کی فہرستیں حاصل کر کے ہر پروٹوکول کے 96 تک امیدوار جانچتا ہے۔ HTTPS سرٹیفکیٹ اور Telegram MTProto کی جانچ میں کامیاب راستوں کو HTTPS کے جواب کے وقت کے لحاظ سے ترتیب دیتا ہے۔ یہ پانچ تک راستے رکھتا ہے اور ہر منٹ ان کی جانچ کرتا ہے۔ فعال TCP کنکشن ٹوٹ جائے تو متبادل راستہ استعمال کرنے کے لیے ایپ کو دوبارہ جڑنا ہوگا۔ [Dahono](https://github.com/Dahono-com/free-proxy-list)

عوامی پراکسی چلانے والے کنکشن کی منزل دیکھ سکتے ہیں اور غیر رمز شدہ ٹریفک پڑھ سکتے ہیں۔ یہ SOCKS5 صرف TCP ٹریفک لے جاتا ہے۔ بغیر تصدیق والے پورٹ کو لوپ بیک ایڈریس پر رکھیں۔

## ڈویلپمنٹ اور اشاعت

```sh
go test -race ./...
docker compose -f compose.yaml -f compose.dev.yaml up -d --build
```

ڈویلپمنٹ کے لیے Compose اوور رائیڈ ایک جامد Go بائنری بناتا ہے اور اسے CA سرٹیفکیٹس کے ساتھ scratch امیج میں رکھتا ہے۔ GitHub Actions جانچ چلاتا ہے، `main` سے `latest`، ہر بلڈ کے لیے SHA ٹیگ اور `v0.1.0` جیسے Git ٹیگ سے ورژن شائع کرتا ہے۔
