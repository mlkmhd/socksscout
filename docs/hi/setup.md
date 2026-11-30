# SocksScout — इंस्टॉलेशन गाइड

[README](README.md) · [भाषाएँ](../../README.md#languages) · [English](../setup.md)

SocksScout एक हल्का स्थानीय SOCKS5 प्रॉक्सी है। यह सार्वजनिक SOCKS5 और HTTP CONNECT अपस्ट्रीम ढूँढता और जाँचता है, और सक्रिय अपस्ट्रीम विफल होने पर जाँचे हुए वैकल्पिक मार्ग पर चला जाता है। इसकी इमेज Linux amd64 और arm64 के लिए उपलब्ध है और Docker के ज़रिए macOS और Windows पर चलती है।

## 1. Docker इंस्टॉल करें

macOS या Windows पर Docker Desktop शुरू करें। Linux पर Docker Engine और Compose प्लगइन इंस्टॉल करें। सुनिश्चित करें कि Docker चल रहा है और Compose उपलब्ध है। इमेज सार्वजनिक है और इसे चलाने के लिए रजिस्ट्री लॉगिन या स्थानीय बिल्ड की ज़रूरत नहीं है। [Docker इंस्टॉलेशन](https://docs.docker.com/compose/install/)

```sh
docker version
docker compose version
```

## 2. SocksScout शुरू करें

जिस कंप्यूटर या सर्वर पर प्रॉक्सी चलेगा, उसके टर्मिनल में ये कमांड चलाएँ। Windows PowerShell में `curl` की जगह `curl.exe` इस्तेमाल करें। चाहें तो GitHub से Compose फ़ाइल डाउनलोड करके किसी खाली फ़ोल्डर में `compose.yaml` नाम से सहेजें। [Compose फ़ाइल](../../compose.yaml) · [GHCR](https://github.com/mlkmhd/socksscout/pkgs/container/socksscout)

```sh
mkdir socksscout
cd socksscout
curl -fsSLo compose.yaml https://raw.githubusercontent.com/mlkmhd/socksscout/main/compose.yaml
docker compose up -d
docker compose ps
docker compose logs -f proxy
```

लॉग में अपस्ट्रीम के साथ `selected` वाली लाइन आने तक इंतज़ार करें। पहले स्कैन में लगभग एक मिनट लग सकता है। लॉग बंद करने के लिए Ctrl+C दबाएँ। कंटेनर बैकग्राउंड में चलता रहेगा।

## 3. Firefox या Telegram कनेक्ट करें

प्रॉक्सी प्रकार SOCKS5 रखें, होस्ट `127.0.0.1` और पोर्ट `1080` डालें। यूज़रनेम और पासवर्ड खाली छोड़ें।

- **Firefox** — प्रॉक्सी सेटिंग खोलें, **Manual proxy configuration** चुनें, **SOCKS Host** में पता डालें, **SOCKS v5** चुनें और **Proxy DNS when using SOCKS v5** चालू करें। [Firefox सहायता](https://support.mozilla.org/en-US/kb/connection-settings-firefox)
- **Telegram Desktop** — **Settings → Advanced → Connection Type** खोलें, SOCKS5 प्रॉक्सी जोड़ें और उसे चालू करें। Telegram for macOS में **Settings → Data and Storage → Use Proxy** देखें। [Telegram सहायता](https://core.telegram.org/proxy#adding-a-proxy)

## 4. रिमोट सर्वर से कनेक्ट करें

सर्वर पर पोर्ट मैपिंग को लूपबैक पर रखें। Firefox या Telegram वाले कंप्यूटर पर SSH टनल कमांड चलाएँ और `user@your-server` की जगह SSH यूज़र और सर्वर पता डालें। टर्मिनल खुला रखें और ऐप में ऊपर की स्थानीय प्रॉक्सी सेटिंग ही डालें।

```sh
ssh -o ExitOnForwardFailure=yes -N -L 127.0.0.1:1080:127.0.0.1:1080 user@your-server
```

सार्वजनिक अपस्ट्रीम के संचालक कनेक्शन का गंतव्य देख सकते हैं और बिना एन्क्रिप्शन वाला ट्रैफ़िक पढ़ सकते हैं। यहाँ SOCKS5 केवल TCP ट्रैफ़िक ले जाता है। बिना प्रमाणीकरण वाले पोर्ट को लूपबैक पर रखें।

## 5. कनेक्शन जाँचें

क्लाइंट ऐप वाले कंप्यूटर पर यह कमांड चलाएँ। HTTP 200 का मतलब है कि HTTPS अनुरोध SOCKS5 से गुज़रा और DNS भी प्रॉक्सी के ज़रिए भेजा गया।

```sh
curl --proxy socks5h://127.0.0.1:1080 --fail --include https://www.cloudflare.com/cdn-cgi/trace
```

## 6. अपडेट, सेटिंग बदलना या बंद करना

पहली दो कमांड नई इमेज डाउनलोड करके चलाती हैं। Compose सेवा को रोकने और हटाने के लिए आख़िरी कमांड को अलग से चलाएँ। सूची रीफ़्रेश का समय बदलने के लिए Compose में `REFRESH_INTERVAL` बदलें (डिफ़ॉल्ट `1h`), फिर `docker compose up -d` चलाएँ।

```sh
docker compose pull
docker compose up -d
```

```sh
docker compose down
```

## समस्या समाधान

- **पोर्ट पहले से इस्तेमाल में है।** केवल प्रकाशित पोर्ट बदलें, जैसे `127.0.0.1:1081:1080/tcp`। ज़रूरत के अनुसार ऐप, टेस्ट कमांड या SSH टनल के सर्वर वाले पोर्ट को अपडेट करें।
- **कोई जाँचा हुआ अपस्ट्रीम नहीं मिला।** कंटेनर लॉग देखें। प्रॉक्सी चलाने वाले सिस्टम से सार्वजनिक सूचियों और संभावित प्रॉक्सी तक पहुँचना ज़रूरी है। सार्वजनिक अपस्ट्रीम कुछ समय के लिए बंद हो सकते हैं। काम करने वाला मार्ग मिलने पर फिर कोशिश करें। [Dahono](https://github.com/Dahono-com/free-proxy-list)
- **ब्राउज़र या Telegram में से केवल एक चलता है।** ऐप में SOCKS5, होस्ट और पोर्ट जाँचें। Firefox में प्रॉक्सी से DNS भेजने का विकल्प भी देखें। रास्ता बदलने पर चालू कनेक्शन टूट सकता है। UDP पर निर्भर कॉल जैसे फ़ीचर को अलग मार्ग की ज़रूरत हो सकती है।

[README](README.md) · [भाषाएँ](../../README.md#languages)
