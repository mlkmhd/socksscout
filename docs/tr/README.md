# SocksScout — Türkçe

[Diller](../../README.md#languages) · [English](../../README.md)

SocksScout hafif bir yerel SOCKS5 proxy’sidir. Herkese açık SOCKS5 ve HTTP CONNECT proxy’lerini bulup sınar, etkin rota çalışmazsa doğrulanmış bir yedeğe geçer. İmaj Linux amd64 ve arm64’ü destekler, Docker ile macOS ve Windows’ta da çalışır.

**[Kurulum kılavuzu](setup.md)** · [Compose dosyası](../../compose.yaml) · [GHCR](https://github.com/mlkmhd/socksscout/pkgs/container/socksscout)

```sh
curl -fsSLo compose.yaml https://raw.githubusercontent.com/mlkmhd/socksscout/main/compose.yaml
docker compose up -d
```

Türü SOCKS5, adresi `127.0.0.1`, portu `1080` olarak ayarlayın. Kullanıcı adı ve parola alanlarını boş bırakın.

## Rota seçimi

SocksScout başlangıçta ve varsayılan olarak her saat Dahono listelerini alır ve protokol başına 96 adede kadar adayı sınar. HTTPS sertifika doğrulamasını ve Telegram MTProto sınamasını geçen rotaları HTTPS yanıt süresine göre sıralar. En fazla beş rota tutar ve bunları her dakika denetler. Açık bir TCP bağlantısı koparsa uygulama, yedek rotayı kullanmak için yeniden bağlanmalıdır. [Dahono](https://github.com/Dahono-com/free-proxy-list)

Herkese açık proxy’lerin işletmecileri hedefleri görebilir ve şifrelenmemiş trafiği okuyabilir. Bu SOCKS5 proxy’si yalnızca TCP taşır. Kimlik doğrulaması olmayan portu geri döngü adresine bağlı tutun.

## Geliştirme ve yayımlama

```sh
go test -race ./...
docker compose -f compose.yaml -f compose.dev.yaml up -d --build
```

Geliştirme için ek Compose dosyası statik bir Go çalıştırılabilir dosyası derler ve CA sertifikalarıyla birlikte scratch imajına koyar. GitHub Actions testleri çalıştırır, `main` dalından `latest`, her derleme için bir SHA etiketi ve `v0.1.0` gibi Git etiketlerinden bir sürüm etiketi yayımlar.
