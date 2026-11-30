# SocksScout — ইনস্টলেশন নির্দেশিকা

[README](README.md) · [ভাষাসমূহ](../../README.md#languages) · [English](../setup.md)

SocksScout একটি হালকা স্থানীয় SOCKS5 প্রক্সি। এটি পাবলিক SOCKS5 ও HTTP CONNECT আপস্ট্রিম খুঁজে পরীক্ষা করে এবং চালু পথটি ব্যর্থ হলে যাচাই করা বিকল্প পথে যায়। ইমেজটি Linux amd64 ও arm64 সমর্থন করে এবং Docker দিয়ে macOS ও Windows-এ চলে।

## ১. Docker ইনস্টল করুন

macOS বা Windows-এ Docker Desktop চালু করুন। Linux-এ Docker Engine ও Compose প্লাগইন ইনস্টল করুন। Docker চলছে এবং Compose পাওয়া যাচ্ছে কি না পরীক্ষা করুন। ইমেজটি পাবলিক, তাই রেজিস্ট্রিতে লগইন বা স্থানীয় বিল্ডের প্রয়োজন নেই। [Docker ইনস্টলেশন](https://docs.docker.com/compose/install/)

```sh
docker version
docker compose version
```

## ২. SocksScout চালু করুন

যে কম্পিউটার বা সার্ভারে প্রক্সি চলবে, সেখানকার টার্মিনালে এই কমান্ডগুলো চালান। Windows PowerShell-এ `curl`-এর বদলে `curl.exe` ব্যবহার করুন। চাইলে GitHub থেকে Compose ফাইল নামিয়ে খালি ফোল্ডারে `compose.yaml` নামে রাখুন। [Compose ফাইল](../../compose.yaml) · [GHCR](https://github.com/mlkmhd/socksscout/pkgs/container/socksscout)

```sh
mkdir socksscout
cd socksscout
curl -fsSLo compose.yaml https://raw.githubusercontent.com/mlkmhd/socksscout/main/compose.yaml
docker compose up -d
docker compose ps
docker compose logs -f proxy
```

লগে `selected` ও আপস্ট্রিমের ঠিকানা দেখা পর্যন্ত অপেক্ষা করুন। প্রথম স্ক্যান প্রায় এক মিনিট নিতে পারে। Ctrl+C চাপলে লগ দেখা বন্ধ হবে। কনটেইনার পেছনে চলতে থাকবে।

## ৩. Firefox বা Telegram সংযুক্ত করুন

প্রক্সির ধরন SOCKS5, হোস্ট `127.0.0.1` এবং পোর্ট `1080` দিন। ব্যবহারকারীর নাম ও পাসওয়ার্ড খালি রাখুন।

- **Firefox** — প্রক্সি সেটিংসে ম্যানুয়াল কনফিগারেশন বেছে নিন, **SOCKS Host**-এ ঠিকানা দিন, **SOCKS v5** বাছুন এবং **Proxy DNS when using SOCKS v5** চালু করুন। [Firefox সহায়তা](https://support.mozilla.org/en-US/kb/connection-settings-firefox)
- **Telegram Desktop** — **Settings → Advanced → Connection Type**-এ SOCKS5 প্রক্সি যোগ করে চালু করুন। macOS-এর Telegram-এ **Settings → Data and Storage → Use Proxy** দেখুন। [Telegram সহায়তা](https://core.telegram.org/proxy#adding-a-proxy)

## ৪. দূরের সার্ভারে সংযোগ করুন

সার্ভারের পোর্ট লুপব্যাক ঠিকানাতেই রাখুন। Firefox বা Telegram চালানো কম্পিউটারে SSH টানেল কমান্ড চালান এবং `user@your-server`-এর জায়গায় SSH ব্যবহারকারীর নাম ও সার্ভারের ঠিকানা দিন। টার্মিনাল খোলা রাখুন ও অ্যাপে উপরের স্থানীয় সেটিংস দিন।

```sh
ssh -o ExitOnForwardFailure=yes -N -L 127.0.0.1:1080:127.0.0.1:1080 user@your-server
```

পাবলিক আপস্ট্রিমের পরিচালকেরা সংযোগের গন্তব্য দেখতে ও এনক্রিপশনবিহীন ট্র্যাফিক পড়তে পারেন। এই SOCKS5 শুধু TCP বহন করে। প্রমাণীকরণবিহীন পোর্টটি লুপব্যাক ঠিকানাতেই রাখুন।

## ৫. সংযোগ পরীক্ষা করুন

ক্লায়েন্ট অ্যাপ যে কম্পিউটারে চলছে সেখানে কমান্ডটি চালান। HTTP 200 এলে HTTPS অনুরোধ SOCKS5 দিয়ে গেছে এবং DNS-ও এর মাধ্যমে পাঠানো হয়েছে।

```sh
curl --proxy socks5h://127.0.0.1:1080 --fail --include https://www.cloudflare.com/cdn-cgi/trace
```

## ৬. আপডেট, সেটিংস পরিবর্তন বা বন্ধ

প্রথম দুই কমান্ড দিয়ে ইমেজ আপডেট করে চালু করুন। Compose সার্ভিস বন্ধ ও সরাতে শেষ কমান্ডটি আলাদা করে চালান। তালিকা রিফ্রেশের সময় বদলাতে Compose-এ `REFRESH_INTERVAL` (ডিফল্ট `1h`) পরিবর্তন করে আবার `docker compose up -d` চালান।

```sh
docker compose pull
docker compose up -d
```

```sh
docker compose down
```

## সমস্যা সমাধান

- **পোর্টটি আগে থেকেই ব্যবহৃত হচ্ছে।** শুধু প্রকাশিত পোর্ট বদলান, যেমন `127.0.0.1:1081:1080/tcp`। প্রয়োজনমতো অ্যাপ, পরীক্ষার কমান্ড বা SSH টানেলের সার্ভার প্রান্তেও পোর্ট বদলান।
- **যাচাই করা আপস্ট্রিম নেই।** কনটেইনারের লগ দেখুন। হোস্ট থেকে পাবলিক তালিকা ও প্রার্থী প্রক্সিগুলোতে পৌঁছানো দরকার। প্রক্সি সাময়িকভাবে অচল হতে পারে। কাজ করে এমন পথ বাছাই হলে আবার চেষ্টা করুন। [Dahono](https://github.com/Dahono-com/free-proxy-list)
- **শুধু ব্রাউজার বা Telegram সংযুক্ত হচ্ছে।** অ্যাপে SOCKS5, হোস্ট ও পোর্ট যাচাই করুন। Firefox-এ প্রক্সি দিয়ে DNS পাঠানোর সেটিংটিও দেখুন। পথ বদলালে চলমান সংযোগ বিচ্ছিন্ন হতে পারে। UDP-নির্ভর কলের মতো ফিচারে অন্য পথ লাগতে পারে।

[README](README.md) · [ভাষাসমূহ](../../README.md#languages)
