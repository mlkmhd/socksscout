# SocksScout — دليل التثبيت

[README](README.md) · [اللغات](../../README.md#languages) · [English](../setup.md)

SocksScout وكيل SOCKS5 محلي وخفيف. يعثر على وكلاء SOCKS5 وHTTP CONNECT العموميين ويختبرهم، وينتقل إلى مسار احتياطي متحقق منه إذا تعطل المسار النشط. تدعم الصورة Linux بمعماريتَي amd64 وarm64، وتعمل عبر Docker على macOS وWindows.

## ١. تثبيت Docker

شغّل Docker Desktop على macOS أو Windows. على Linux ثبّت Docker Engine وإضافة Compose. تحقق من تشغيل Docker وتوفر Compose. الصورة عامة ولا تتطلب تسجيل الدخول إلى السجل أو البناء محليًا. [تثبيت Docker](https://docs.docker.com/compose/install/)

```sh
docker version
docker compose version
```

## ٢. تشغيل SocksScout

نفّذ هذه الأوامر في طرفية الجهاز أو الخادم الذي سيشغّل الوكيل. في Windows PowerShell استخدم `curl.exe` بدل `curl`. يمكنك أيضًا تنزيل ملف Compose من GitHub وحفظه باسم `compose.yaml` في مجلد فارغ. [ملف Compose](../../compose.yaml) · [GHCR](https://github.com/mlkmhd/socksscout/pkgs/container/socksscout)

```sh
mkdir socksscout
cd socksscout
curl -fsSLo compose.yaml https://raw.githubusercontent.com/mlkmhd/socksscout/main/compose.yaml
docker compose up -d
docker compose ps
docker compose logs -f proxy
```

انتظر ظهور سطر في السجل يتضمن `selected` وعنوان الوكيل المختار. قد يستغرق الفحص الأول دقيقة. اضغط Ctrl+C للخروج من عرض السجل، وستستمر الحاوية في العمل في الخلفية.

## ٣. توصيل Firefox أو Telegram

اختر SOCKS5، وأدخل `127.0.0.1` للمضيف و`1080` للمنفذ. اترك اسم المستخدم وكلمة المرور فارغين.

- **Firefox** — افتح إعدادات الوكيل، واختر الضبط اليدوي، وأدخل العنوان في حقل مضيف SOCKS، واختر **SOCKS v5**، وفعّل تمرير DNS عبر SOCKS v5. [مساعدة Firefox](https://support.mozilla.org/en-US/kb/connection-settings-firefox)
- **Telegram Desktop** — افتح **الإعدادات ← متقدم ← نوع الاتصال**، ثم أضف وكيل SOCKS5 وفعّله. في Telegram for macOS، ابحث عن خيار استخدام الوكيل ضمن **الإعدادات ← البيانات والتخزين**. [مساعدة Telegram](https://core.telegram.org/proxy#adding-a-proxy)

## ٤. الاتصال بخادم بعيد

أبقِ المنفذ على الخادم مرتبطًا بعنوان الاسترجاع المحلي. نفّذ أمر نفق SSH على الجهاز الذي يشغّل Firefox أو Telegram، واستبدل `user@your-server` باسم مستخدم SSH وعنوان الخادم. اترك الطرفية مفتوحة، واستخدم إعدادات الوكيل المحلية نفسها في التطبيق.

```sh
ssh -o ExitOnForwardFailure=yes -N -L 127.0.0.1:1080:127.0.0.1:1080 user@your-server
```

يمكن لمشغلي الوكلاء العموميين رؤية وجهات الاتصال وقراءة البيانات غير المشفرة. ينقل هذا الوكيل اتصالات TCP فقط. أبقِ المنفذ الذي لا يتطلب مصادقة مرتبطًا بعنوان الاسترجاع المحلي.

## ٥. اختبار الاتصال

نفّذ الأمر على جهاز تطبيقات العميل. تعني استجابة HTTP 200 أن طلب HTTPS مرّ عبر SOCKS5 وأن استعلام DNS أُرسل عبر الوكيل أيضًا.

```sh
curl --proxy socks5h://127.0.0.1:1080 --fail --include https://www.cloudflare.com/cdn-cgi/trace
```

## ٦. التحديث والضبط والإيقاف

استخدم الأمرين الأولين لتحديث الصورة وتشغيلها. نفّذ الأمر الأخير بمفرده لإيقاف خدمة Compose وإزالتها. غيّر `REFRESH_INTERVAL` في ملف Compose لتعديل فترة تحديث القوائم (الافتراضي `1h`)، ثم شغّل `docker compose up -d` مجددًا.

```sh
docker compose pull
docker compose up -d
```

```sh
docker compose down
```

## استكشاف الأخطاء

- **المنفذ مستخدم بالفعل.** غيّر المنفذ المنشور فقط، مثل `127.0.0.1:1081:1080/tcp`. عدّل المنفذ في التطبيق أو أمر الاختبار أو طرف الخادم من نفق SSH حسب الحاجة.
- **لم يُعثر على وكيل متحقق منه.** افحص سجلات الحاوية. يحتاج الجهاز المضيف إلى اتصال صادر بالقوائم العامة والوكلاء المرشحين. قد تتوقف الوكلاء العامة مؤقتًا. أعد المحاولة عند العثور على مسار يعمل. [Dahono](https://github.com/Dahono-com/free-proxy-list)
- **يعمل المتصفح أو Telegram وحده.** تحقّق من نوع SOCKS5 والمضيف والمنفذ في التطبيق. وفي Firefox تأكد من تفعيل تمرير DNS عبر الوكيل. قد ينقطع الاتصال المفتوح عند تبديل المسار، وقد تحتاج بعض الميزات مثل المكالمات المعتمدة على UDP إلى مسار آخر.

[README](README.md) · [اللغات](../../README.md#languages)
