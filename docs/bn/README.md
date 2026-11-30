# SocksScout — বাংলা

[ভাষাসমূহ](../../README.md#languages) · [English](../../README.md)

SocksScout একটি হালকা স্থানীয় SOCKS5 প্রক্সি। এটি পাবলিক SOCKS5 ও HTTP CONNECT আপস্ট্রিম খুঁজে পরীক্ষা করে এবং চালু পথটি ব্যর্থ হলে যাচাই করা বিকল্প পথে যায়। ইমেজটি Linux amd64 ও arm64 সমর্থন করে এবং Docker দিয়ে macOS ও Windows-এ চলে।

**[ইনস্টলেশন নির্দেশিকা](setup.md)** · [Compose ফাইল](../../compose.yaml) · [GHCR](https://github.com/mlkmhd/socksscout/pkgs/container/socksscout)

```sh
curl -fsSLo compose.yaml https://raw.githubusercontent.com/mlkmhd/socksscout/main/compose.yaml
docker compose up -d
```

প্রক্সির ধরন SOCKS5, হোস্ট `127.0.0.1` এবং পোর্ট `1080` দিন। ব্যবহারকারীর নাম ও পাসওয়ার্ড খালি রাখুন।

## আপস্ট্রিম নির্বাচন

চালু হওয়ার সময় এবং ডিফল্টভাবে প্রতি ঘণ্টায় SocksScout, Dahono-এর তালিকা নিয়ে প্রতি প্রোটোকলে সর্বোচ্চ ৯৬টি প্রার্থী পরীক্ষা করে। HTTPS সার্টিফিকেট ও Telegram MTProto পরীক্ষায় উত্তীর্ণ পথগুলোকে HTTPS সাড়া দেওয়ার সময় অনুযায়ী সাজায়। এটি সর্বোচ্চ পাঁচটি পথ রাখে এবং প্রতি মিনিটে পরীক্ষা করে। চালু TCP সংযোগ বিচ্ছিন্ন হলে বিকল্প পথ ব্যবহার করতে অ্যাপকে আবার সংযোগ করতে হবে। [Dahono](https://github.com/Dahono-com/free-proxy-list)

পাবলিক আপস্ট্রিমের পরিচালকেরা সংযোগের গন্তব্য দেখতে ও এনক্রিপশনবিহীন ট্র্যাফিক পড়তে পারেন। এই SOCKS5 শুধু TCP বহন করে। প্রমাণীকরণবিহীন পোর্টটি লুপব্যাক ঠিকানাতেই রাখুন।

## ডেভেলপমেন্ট ও প্রকাশ

```sh
go test -race ./...
docker compose -f compose.yaml -f compose.dev.yaml up -d --build
```

ডেভেলপমেন্টের Compose ওভাররাইড একটি স্ট্যাটিক Go বাইনারি তৈরি করে এবং CA সার্টিফিকেটসহ scratch ইমেজে রাখে। GitHub Actions পরীক্ষা চালায়, `main` থেকে `latest` প্রকাশ করে, প্রতিটি বিল্ডে SHA ট্যাগ দেয় এবং `v0.1.0`-এর মতো Git ট্যাগ থেকে ভার্সন প্রকাশ করে।
