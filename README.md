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

At startup and then every hour by default, SocksScout fetches HTTP and SOCKS5 lists from Dahono and VLESS, VMess, Trojan and Shadowsocks subscriptions from Barry-Far. It verifies sampled routes with HTTPS and gives subscription routes more of the scan budget when web routes are scarce. The health check runs every minute and recovery scans use the cached lists. [Dahono](https://github.com/Dahono-com/free-proxy-list) · [Barry-Far](https://github.com/barry-far/v2ray-config)

Set `DISABLE_XRAY_UPSTREAMS=true` to discover and use only HTTP and SOCKS5 upstreams.

SocksScout keeps up to five active routes. For traffic without dedicated probes, it updates the speed ranking every five minutes and uses every tenth connection to sample a verified backup. When a route has no qualifying traffic in the current window, its last measurement stays valid for up to an hour. Unmeasured routes use Telegram MTProto compatibility and HTTPS probe latency for their initial order.

In the default SOCKS5 configuration, web connections on ports 80 and 443 prefer upstreams that completed an HTTPS test download of at least 64 KiB. Web routes are compared first by how often they complete both download tests and then by measured download speed. The ranking uses up to three recent health checks, applies new results immediately, and tests backups in the background. If no verified route is available for a destination, connections temporarily use routes that passed the short HTTPS probe. A failed tunnel or missing reply lowers the route's priority for the same destination on the next connection.

Connections to Telegram IPs prefer a route that recently returned data from the same IP and port. If a route fails before returning any data, the next connection to that destination favors other verified routes, including standby routes.

Compose mounts the `data/` directory. The `data/upstream-metrics.csv` snapshot records the ranking after each five-minute evaluation, with a row per verified upstream. Set `UPSTREAM_METRICS_FILE` to change the path.

- `active` marks the top five. `evaluated_at` is the ranking time, and `measured_at` is the evaluation time for the download sample used in that ranking. Both times are in UTC.
- `web_verified` marks routes eligible to carry web traffic.
- `web_probes_completed` and `web_probes_attempted` show how many recent web downloads finished. `web_probe_kib_s` measures completed downloads from connection setup through the end of the response.
- `download_kib_s` divides total sampled downstream bytes by total active transfer time. `download_bytes` and `download_active_ms` give the totals behind that rate. Sampling skips idle gaps of two seconds or longer, the first chunk of each burst, and measured bursts smaller than 64 KiB or shorter than 10 ms.
- `latency_ms` averages time to the first reply bytes in the current five-minute window. `latency_samples` gives the number of measured tunnels. For HTTPS this often measures the TLS handshake.

The Barry-Far importer uses Xray-core and accepts TCP, WebSocket and HTTP Upgrade with TLS certificate verification. It skips unsupported variants such as REALITY, ShadowsocksR and Hysteria2. [Xray-core](https://github.com/XTLS/Xray-core)

Public upstream operators can see connection destinations and read unencrypted traffic. SOCKS5 here carries TCP only. Keep the unauthenticated listener on loopback.

## Development and publishing

`main.go` is the CLI entry point. The proxy runtime and routing table live in `internal/proxy`, subscription parsing and Xray transport in `internal/v2ray`, and public endpoint validation in `internal/endpoint`.

```sh
go test -race ./...
docker compose -f compose.yaml -f compose.dev.yaml up -d --build
```

The development override builds a static Go binary and packages it with CA certificates in a scratch image. GitHub Actions runs the tests and publishes `latest` from `main`, a SHA tag for each build, and a version tag from Git tags such as `v0.1.0`.
