# SocksScout — العربية

[اللغات](../../README.md#languages) · [English](../../README.md)

SocksScout وكيل SOCKS5 محلي وخفيف. يعثر على وكلاء SOCKS5 وHTTP CONNECT العموميين ويختبرهم، وينتقل إلى مسار احتياطي متحقق منه إذا تعطل المسار النشط. تدعم الصورة Linux بمعماريتَي amd64 وarm64، وتعمل عبر Docker على macOS وWindows.

**[دليل التثبيت](setup.md)** · [ملف Compose](../../compose.yaml) · [GHCR](https://github.com/mlkmhd/socksscout/pkgs/container/socksscout)

```sh
curl -fsSLo compose.yaml https://raw.githubusercontent.com/mlkmhd/socksscout/main/compose.yaml
docker compose up -d
```

اختر SOCKS5، وأدخل `127.0.0.1` للمضيف و`1080` للمنفذ. اترك اسم المستخدم وكلمة المرور فارغين.

## اختيار المسارات

عند التشغيل ثم كل ساعة افتراضيًا، يجلب SocksScout قوائم Dahono ويختبر ما يصل إلى 96 عنوانًا لكل بروتوكول. يرتب المسارات التي تجتاز فحص شهادة HTTPS واستجابة MTProto في تيليجرام حسب زمن استجابة HTTPS. يحتفظ بما يصل إلى خمسة مسارات ويفحصها كل دقيقة. إذا انقطع اتصال TCP مفتوح، يحتاج التطبيق إلى إعادة الاتصال لاستخدام المسار الاحتياطي. [Dahono](https://github.com/Dahono-com/free-proxy-list)

يمكن لمشغلي الوكلاء العموميين رؤية وجهات الاتصال وقراءة البيانات غير المشفرة. ينقل هذا الوكيل اتصالات TCP فقط. أبقِ المنفذ الذي لا يتطلب مصادقة مرتبطًا بعنوان الاسترجاع المحلي.

## التطوير والنشر

```sh
go test -race ./...
docker compose -f compose.yaml -f compose.dev.yaml up -d --build
```

يبني ملف Compose الإضافي للتطوير ملف Go تنفيذيًا ثابت الربط ويضعه مع شهادات CA في صورة scratch. تشغّل GitHub Actions الاختبارات، وتنشر `latest` من `main`، ووسم SHA لكل بناء، ووسم إصدار من وسوم Git مثل `v0.1.0`.
