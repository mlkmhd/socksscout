# SocksScout

## Languages

**English** · [فارسی](docs/fa/README.md) · [简体中文](docs/zh-CN/README.md) · [हिन्दी](docs/hi/README.md) · [Español](docs/es/README.md) · [العربية](docs/ar/README.md) · [Français](docs/fr/README.md) · [বাংলা](docs/bn/README.md) · [Português (Brasil)](docs/pt-BR/README.md) · [Русский](docs/ru/README.md) · [اردو](docs/ur/README.md) · [Bahasa Indonesia](docs/id/README.md) · [Deutsch](docs/de/README.md) · [日本語](docs/ja/README.md) · [Türkçe](docs/tr/README.md) · [한국어](docs/ko/README.md) · [Tiếng Việt](docs/vi/README.md) · [Italiano](docs/it/README.md) · [Kiswahili](docs/sw/README.md) · [தமிழ்](docs/ta/README.md) · [ไทย](docs/th/README.md)

SocksScout is a lightweight local SOCKS5 proxy. It discovers and tests public SOCKS5 and HTTP CONNECT upstreams and switches to a verified backup when one fails. Its image supports Linux amd64 and arm64 and runs through Docker on macOS and Windows.

**[Installation guide](docs/setup.md)** · [Compose file](compose.yaml) · [GHCR](https://github.com/mlkmhd/socksscout/pkgs/container/socksscout)

```sh
curl -fsSLo compose.yaml https://raw.githubusercontent.com/mlkmhd/socksscout/main/compose.yaml
docker compose up -d
```

Use SOCKS5 with host `127.0.0.1` and port `1080`. Leave username and password blank.

## Upstream selection

At startup and hourly by default, SocksScout fetches the Dahono lists, tests up to 96 entries per protocol, and ranks routes that pass HTTPS certificate and Telegram MTProto checks by HTTPS response time. It keeps up to five routes and checks them every minute. [Dahono](https://github.com/Dahono-com/free-proxy-list)

SocksScout learns which route works for each hostname (or IP address) and port. If tunnel setup fails, it tries another verified upstream before replying to the client. It aims for under three seconds across upstream tunnel setup and the wait for the first upstream bytes after the client sends data. A slow or broken tunnel lowers that route's priority for new connections to the same destination. A slow tunnel can still finish, and an app with a broken tunnel can reconnect through a backup. Subsequent requests on a reused tunnel share its upstream.

Public upstream operators can see connection destinations and read unencrypted traffic. SOCKS5 here carries TCP only. Keep the unauthenticated listener on loopback.

## Development and publishing

```sh
go test -race ./...
docker compose -f compose.yaml -f compose.dev.yaml up -d --build
```

The development override builds a static Go binary and packages it with CA certificates in a scratch image. GitHub Actions runs the tests and publishes `latest` from `main`, a SHA tag for each build, and a version tag from Git tags such as `v0.1.0`.
