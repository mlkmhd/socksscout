# SocksScout — Kurulum kılavuzu

[README](README.md) · [Diller](../../README.md#languages) · [English](../setup.md)

SocksScout hafif bir yerel SOCKS5 proxy’sidir. Herkese açık SOCKS5 ve HTTP CONNECT proxy’lerini bulup sınar, etkin rota çalışmazsa doğrulanmış bir yedeğe geçer. İmaj Linux amd64 ve arm64’ü destekler, Docker ile macOS ve Windows’ta da çalışır.

## 1. Docker’ı kurun

macOS veya Windows’ta Docker Desktop’ı başlatın. Linux’ta Docker Engine ve Compose eklentisini kurun. Docker’ın çalıştığını ve Compose’un kullanılabilir olduğunu denetleyin. İmaj herkese açıktır ve kayıt deposuna giriş ya da yerel derleme gerektirmez. [Docker kurulumu](https://docs.docker.com/compose/install/)

```sh
docker version
docker compose version
```

## 2. SocksScout’u başlatın

Komutları proxy’yi çalıştıracak bilgisayarın veya sunucunun terminalinde yürütün. Windows PowerShell’de `curl` yerine `curl.exe` kullanın. Compose dosyasını GitHub’dan indirip boş bir klasörde `compose.yaml` adıyla da kaydedebilirsiniz. [Compose dosyası](../../compose.yaml) · [GHCR](https://github.com/mlkmhd/socksscout/pkgs/container/socksscout)

```sh
mkdir socksscout
cd socksscout
curl -fsSLo compose.yaml https://raw.githubusercontent.com/mlkmhd/socksscout/main/compose.yaml
docker compose up -d
docker compose ps
docker compose logs -f proxy
```

Günlükte `selected` ve bir proxy adresi görünene dek bekleyin. İlk tarama bir dakika sürebilir. Günlükten çıkmak için Ctrl+C’ye basın. Konteyner arka planda çalışmayı sürdürür.

## 3. Firefox veya Telegram’ı bağlayın

Türü SOCKS5, adresi `127.0.0.1`, portu `1080` olarak ayarlayın. Kullanıcı adı ve parola alanlarını boş bırakın.

- **Firefox** — Proxy ayarlarında elle yapılandırmayı seçin. Adresi **SOCKS Sunucusu** alanına girin, **SOCKS v5**’i seçin ve SOCKS v5 kullanırken DNS’i proxy’den geçirme seçeneğini etkinleştirin. [Firefox yardımı](https://support.mozilla.org/en-US/kb/connection-settings-firefox)
- **Telegram Desktop** — **Ayarlar → Gelişmiş → Bağlantı Türü** bölümünden SOCKS5 proxy ekleyip etkinleştirin. Telegram for macOS’te **Ayarlar → Veri ve Depolama → Proxy Kullan** bölümüne bakın. [Telegram yardımı](https://core.telegram.org/proxy#adding-a-proxy)

## 4. Uzak sunucuya bağlanın

Sunucunun port eşlemesini geri döngü adresinde tutun. SSH tünelini Firefox veya Telegram’ın çalıştığı bilgisayarda başlatın ve `user@your-server` yerine SSH kullanıcı adınızı ve sunucu adresini girin. Terminali açık tutun ve uygulamada yukarıdaki yerel ayarları kullanın.

```sh
ssh -o ExitOnForwardFailure=yes -N -L 127.0.0.1:1080:127.0.0.1:1080 user@your-server
```

Herkese açık proxy’lerin işletmecileri hedefleri görebilir ve şifrelenmemiş trafiği okuyabilir. Bu SOCKS5 proxy’si yalnızca TCP taşır. Kimlik doğrulaması olmayan portu geri döngü adresine bağlı tutun.

## 5. Bağlantıyı sınayın

Komutu istemci uygulamalarının çalıştığı bilgisayarda yürütün. HTTP 200 yanıtı, HTTPS isteğinin SOCKS5 üzerinden geçtiğini ve DNS’in de proxy üzerinden gönderildiğini doğrular.

```sh
curl --proxy socks5h://127.0.0.1:1080 --fail --include https://www.cloudflare.com/cdn-cgi/trace
```

## 6. Güncelleyin, ayarlayın veya durdurun

İlk iki komut imajı günceller ve hizmeti başlatır. Compose hizmetini durdurup kaldırmak için son komutu tek başına çalıştırın. Liste yenileme aralığı için Compose’ta `REFRESH_INTERVAL` değerini değiştirin (varsayılan `1h`) ve `docker compose up -d` komutunu yeniden çalıştırın.

```sh
docker compose pull
docker compose up -d
```

```sh
docker compose down
```

## Sorun giderme

- **Port kullanımda.** Yalnızca yayımlanan portu değiştirin, örneğin `127.0.0.1:1081:1080/tcp`. Gerektiğinde uygulamadaki, test komutundaki veya SSH tünelinin sunucu tarafındaki portu da güncelleyin.
- **Doğrulanmış proxy bulunamadı.** Konteyner günlüklerine bakın. Ana makinenin herkese açık listelere ve aday proxy’lere erişebilmesi gerekir. Çalışan bir rota seçilince yeniden deneyin. [Dahono](https://github.com/Dahono-com/free-proxy-list)
- **Yalnızca tarayıcı veya Telegram bağlanıyor.** Uygulamada SOCKS5 türünü, adresi ve portu kontrol edin. Firefox’ta DNS’in proxy üzerinden gittiğini de doğrulayın. Geçişte açık bağlantılar kesilebilir. UDP kullanan aramalar gibi özellikler başka bir rota gerektirebilir.

[README](README.md) · [Diller](../../README.md#languages)
