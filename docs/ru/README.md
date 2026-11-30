# SocksScout — Русский

[Языки](../../README.md#languages) · [English](../../README.md)

SocksScout — лёгкий локальный SOCKS5-прокси. Он находит и проверяет общедоступные прокси SOCKS5 и HTTP CONNECT, а при сбое переключается на проверенный резервный маршрут. Образ поддерживает Linux amd64 и arm64 и работает через Docker на macOS и Windows.

**[Руководство по установке](setup.md)** · [Файл Compose](../../compose.yaml) · [GHCR](https://github.com/mlkmhd/socksscout/pkgs/container/socksscout)

```sh
curl -fsSLo compose.yaml https://raw.githubusercontent.com/mlkmhd/socksscout/main/compose.yaml
docker compose up -d
```

Выберите SOCKS5, укажите хост `127.0.0.1` и порт `1080`. Оставьте имя пользователя и пароль пустыми.

## Выбор маршрутов

При запуске и по умолчанию каждый час SocksScout загружает списки Dahono и проверяет до 96 адресов на протокол. Маршруты, прошедшие проверку сертификата HTTPS и тест Telegram MTProto, сортируются по времени ответа HTTPS. Программа хранит до пяти маршрутов и проверяет их каждую минуту. Если открытое TCP-соединение прервётся, приложению нужно подключиться заново, чтобы использовать резерв. [Dahono](https://github.com/Dahono-com/free-proxy-list)

Операторы общедоступных прокси могут видеть адреса назначения и читать незашифрованный трафик. Этот SOCKS5 передаёт только TCP. Оставляйте порт без аутентификации привязанным к адресу обратной петли.

## Разработка и публикация

```sh
go test -race ./...
docker compose -f compose.yaml -f compose.dev.yaml up -d --build
```

Файл Compose для разработки собирает статический бинарный файл Go и помещает его с сертификатами CA в образ scratch. GitHub Actions запускает тесты и публикует тег `latest` из `main`, тег SHA для каждой сборки и тег версии из тегов Git, например `v0.1.0`.
