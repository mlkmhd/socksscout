# SocksScout — हिन्दी

[भाषाएँ](../../README.md#languages) · [English](../../README.md)

SocksScout एक हल्का स्थानीय SOCKS5 प्रॉक्सी है। यह सार्वजनिक SOCKS5 और HTTP CONNECT अपस्ट्रीम ढूँढता और जाँचता है, और सक्रिय अपस्ट्रीम विफल होने पर जाँचे हुए वैकल्पिक मार्ग पर चला जाता है। इसकी इमेज Linux amd64 और arm64 के लिए उपलब्ध है और Docker के ज़रिए macOS और Windows पर चलती है।

**[इंस्टॉलेशन गाइड](setup.md)** · [Compose फ़ाइल](../../compose.yaml) · [GHCR](https://github.com/mlkmhd/socksscout/pkgs/container/socksscout)

```sh
curl -fsSLo compose.yaml https://raw.githubusercontent.com/mlkmhd/socksscout/main/compose.yaml
docker compose up -d
```

प्रॉक्सी प्रकार SOCKS5 रखें, होस्ट `127.0.0.1` और पोर्ट `1080` डालें। यूज़रनेम और पासवर्ड खाली छोड़ें।

## अपस्ट्रीम का चुनाव

शुरू होने पर और डिफ़ॉल्ट रूप से हर घंटे SocksScout, Dahono की सूचियाँ लेता है और हर प्रोटोकॉल की अधिकतम 96 प्रविष्टियाँ जाँचता है। HTTPS प्रमाणपत्र और Telegram MTProto की जाँच पास करने वाले मार्गों को HTTPS प्रतिक्रिया समय के आधार पर क्रम देता है। यह पाँच तक मार्ग रखता है और हर मिनट उनका स्वास्थ्य जाँचता है। चालू TCP कनेक्शन टूटने पर वैकल्पिक मार्ग लेने के लिए ऐप को फिर से कनेक्ट करना होता है। [Dahono](https://github.com/Dahono-com/free-proxy-list)

सार्वजनिक अपस्ट्रीम के संचालक कनेक्शन का गंतव्य देख सकते हैं और बिना एन्क्रिप्शन वाला ट्रैफ़िक पढ़ सकते हैं। यहाँ SOCKS5 केवल TCP ट्रैफ़िक ले जाता है। बिना प्रमाणीकरण वाले पोर्ट को लूपबैक पर रखें।

## डेवलपमेंट और प्रकाशन

```sh
go test -race ./...
docker compose -f compose.yaml -f compose.dev.yaml up -d --build
```

डेवलपमेंट के लिए Compose का ओवरराइड एक स्टैटिक Go बाइनरी बनाता है और CA प्रमाणपत्रों के साथ उसे scratch इमेज में रखता है। GitHub Actions टेस्ट चलाता है, `main` से `latest` प्रकाशित करता है, हर बिल्ड को SHA टैग देता है और `v0.1.0` जैसे Git टैग से वर्ज़न प्रकाशित करता है।
