# SocksScout

SocksScout runs a local SOCKS5 proxy that discovers and tests public SOCKS5 and HTTP CONNECT upstreams, then switches to a verified backup when an upstream fails. It runs on Linux `amd64` and `arm64`, including on macOS and Windows through Docker.

## Run the published image

With Docker and the Compose plugin installed, put the single [Compose file](compose.yaml) in an empty directory and start it:

```sh
curl -fsSLo compose.yaml https://raw.githubusercontent.com/mlkmhd/socksscout/main/compose.yaml
docker compose up -d
docker compose logs -f proxy
```

Compose pulls `ghcr.io/mlkmhd/socksscout:latest` from [GitHub Container Registry](https://github.com/mlkmhd/socksscout/pkgs/container/socksscout). Wait for a `selected` line in the logs before connecting. To update, run `docker compose pull` and `docker compose up -d`.

Use **SOCKS5**, host **`127.0.0.1`**, port **`1080`**, and leave the username and password blank.

- **Firefox:** Use manual proxy configuration, select SOCKS v5, and enable **Proxy DNS when using SOCKS v5**. [Firefox settings guide](https://support.mozilla.org/en-US/kb/connection-settings-firefox)
- **Telegram Desktop:** Add a SOCKS5 proxy with the host and port above. [Telegram proxy guide](https://core.telegram.org/proxy)
- **Terminal:** Try `curl --proxy socks5h://127.0.0.1:1080 https://www.cloudflare.com/cdn-cgi/trace`.

When running SocksScout on a remote server, keep the Compose port bound to loopback and open an SSH tunnel from your computer:

```sh
ssh -N -L 127.0.0.1:1080:127.0.0.1:1080 user@your-server
```

Point the apps on your computer at the same `127.0.0.1:1080` endpoint. SOCKS5 has no authentication in this project, so keep the listener private.

## Upstream selection

On startup and once an hour, SocksScout fetches the [Dahono public lists](https://github.com/Dahono-com/free-proxy-list) and tests up to 96 entries per protocol. It verifies TLS on an HTTPS request, checks the first Telegram MTProto response without credentials, and ranks compatible results by HTTPS response time. It keeps up to five routes and rechecks their health every minute.

A failed upstream is temporarily removed from rotation. A failed tunnel setup can try another route within the same SOCKS5 request. If an established TCP stream breaks, the app reconnects and its next connection can use a backup. Discovery intervals can be changed with `REFRESH_INTERVAL` in `compose.yaml`.

Public upstreams can observe your destination and read unencrypted traffic. Their availability is variable. The proxy carries TCP connections. Apps that rely on UDP, including some calls, may require a different route.

## Development and publishing

```sh
go test -race ./...
docker compose -f compose.yaml -f compose.dev.yaml up -d --build
```

The development override builds from source. The final image uses `scratch` and contains only the static Go binary and CA certificates. GitHub Actions tests the code before publishing images for both supported architectures. It publishes `latest` on `main`, a commit SHA tag for each published build, and a version tag for Git tags such as `v0.1.0`.
