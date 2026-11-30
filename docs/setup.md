# SocksScout — Installation guide

[README](../README.md) · [Languages](../README.md#languages)

SocksScout is a lightweight local SOCKS5 proxy. It discovers and tests public SOCKS5 and HTTP CONNECT upstreams and switches to a verified backup when one fails. Its image supports Linux amd64 and arm64 and runs through Docker on macOS and Windows.

## 1. Install Docker

On macOS or Windows, start Docker Desktop. On Linux, install Docker Engine and the Compose plugin. Check that Docker is running and Compose is available. The image is public and requires no registry login or local build. [Docker installation](https://docs.docker.com/compose/install/)

```sh
docker version
docker compose version
```

## 2. Start SocksScout

Run these commands in a terminal on the computer or server that will host the proxy. In Windows PowerShell use `curl.exe` instead of `curl`. If you prefer, download the Compose file from GitHub and save it as `compose.yaml` in an empty folder. [Compose file](../compose.yaml) · [GHCR](https://github.com/mlkmhd/socksscout/pkgs/container/socksscout)

```sh
mkdir socksscout
cd socksscout
curl -fsSLo compose.yaml https://raw.githubusercontent.com/mlkmhd/socksscout/main/compose.yaml
docker compose up -d
docker compose ps
docker compose logs -f proxy
```

Wait for a log line containing `selected` with an upstream. The first scan may take a minute. Press Ctrl+C to leave the log view. The container keeps running in the background.

## 3. Connect Firefox or Telegram

Use SOCKS5 with host `127.0.0.1` and port `1080`. Leave username and password blank.

- **Firefox** — Open the proxy settings, select **Manual proxy configuration**, enter the address in **SOCKS Host**, select **SOCKS v5**, and enable **Proxy DNS when using SOCKS v5**. [Firefox help](https://support.mozilla.org/en-US/kb/connection-settings-firefox)
- **Telegram Desktop** — Open **Settings → Advanced → Connection Type**, add a SOCKS5 proxy, and enable it. In Telegram for macOS, look under **Settings → Data and Storage → Use Proxy**. [Telegram help](https://core.telegram.org/proxy#adding-a-proxy)

## 4. Connect to a remote server

Keep the port mapping on server loopback. Run this SSH tunnel on the machine running Firefox or Telegram and replace `user@your-server` with your SSH login and server address. Leave that terminal open and use the same local proxy settings as above.

```sh
ssh -o ExitOnForwardFailure=yes -N -L 127.0.0.1:1080:127.0.0.1:1080 user@your-server
```

Public upstream operators can see connection destinations and read unencrypted traffic. SOCKS5 here carries TCP only. Keep the unauthenticated listener on loopback.

## 5. Test the connection

Run this on the machine running the client apps. An HTTP 200 response confirms the HTTPS request traversed the SOCKS5 proxy, with DNS sent through it.

```sh
curl --proxy socks5h://127.0.0.1:1080 --fail --include https://www.cloudflare.com/cdn-cgi/trace
```

## 6. Update, tune, or stop

Run the first two commands to update the published image. Run the last command by itself to stop and remove the Compose service. To change the list refresh interval, edit `REFRESH_INTERVAL` in the Compose file (default `1h`) and run `docker compose up -d` again.

```sh
docker compose pull
docker compose up -d
```

```sh
docker compose down
```

## Troubleshooting

- **Port already in use.** Change only the published port: for example, use `127.0.0.1:1081:1080/tcp`. Update the port in the app, test command, or server side of the SSH tunnel as appropriate.
- **No verified upstream.** Check the container logs. The host needs outbound access to the public lists and candidate proxies. Public upstreams may temporarily be unavailable, so retry after the scanner finds a working route. [Dahono](https://github.com/Dahono-com/free-proxy-list)
- **Browser fails but Telegram connects, or vice versa.** Verify that the app is using SOCKS5 and the right host and port. For Firefox, verify that proxy DNS is enabled. An open connection can break during failover, and some features such as UDP-based calls may need another route.

[README](../README.md) · [Languages](../README.md#languages)
