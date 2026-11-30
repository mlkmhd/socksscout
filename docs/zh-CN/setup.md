# SocksScout — 安装指南

[README](README.md) · [语言](../../README.md#languages) · [English](../setup.md)

SocksScout 是一个轻量级的本地 SOCKS5 代理。它发现并测试公共 SOCKS5 和 HTTP CONNECT 上游代理，并在当前上游故障时切换到已验证的备用路由。镜像支持 Linux amd64 和 arm64，也可通过 Docker 在 macOS 和 Windows 上运行。

## 1. 安装 Docker

在 macOS 或 Windows 上启动 Docker Desktop。在 Linux 上安装 Docker Engine 和 Compose 插件。确认 Docker 正在运行且 Compose 可用。镜像是公开的，无需登录镜像仓库或在本地构建。 [Docker 安装说明](https://docs.docker.com/compose/install/)

```sh
docker version
docker compose version
```

## 2. 启动 SocksScout

在运行代理的电脑或服务器上用终端执行以下命令。使用 Windows PowerShell 时，请用 `curl.exe` 代替 `curl`。也可以从 GitHub 下载 Compose 文件，在空目录中将其保存为 `compose.yaml`。 [Compose 文件](../../compose.yaml) · [GHCR](https://github.com/mlkmhd/socksscout/pkgs/container/socksscout)

```sh
mkdir socksscout
cd socksscout
curl -fsSLo compose.yaml https://raw.githubusercontent.com/mlkmhd/socksscout/main/compose.yaml
docker compose up -d
docker compose ps
docker compose logs -f proxy
```

等待日志显示包含 `selected` 和上游地址的一行。首次扫描可能需要一分钟。按 Ctrl+C 退出日志查看，容器会继续在后台运行。

## 3. 连接 Firefox 或 Telegram

代理类型选 SOCKS5，主机填 `127.0.0.1`，端口填 `1080`。用户名和密码留空。

- **Firefox** — 打开代理设置，选“手动配置代理”，在“SOCKS 主机”中填写地址，选“SOCKS v5”，并启用“使用 SOCKS v5 时代理 DNS”。 [Firefox 帮助](https://support.mozilla.org/en-US/kb/connection-settings-firefox)
- **Telegram Desktop** — 打开“设置 → 高级 → 连接类型”，添加并启用 SOCKS5 代理。Telegram for macOS 的对应选项在“设置 → 数据与存储 → 使用代理”。 [Telegram 帮助](https://core.telegram.org/proxy#adding-a-proxy)

## 4. 连接远程服务器

将服务器上的端口映射保留在回环地址。请在运行 Firefox 或 Telegram 的设备上执行 SSH 隧道命令，并将 `user@your-server` 替换为 SSH 用户名和服务器地址。保持终端打开，应用继续使用上述本地代理地址和端口。

```sh
ssh -o ExitOnForwardFailure=yes -N -L 127.0.0.1:1080:127.0.0.1:1080 user@your-server
```

公共上游运营者可以看到连接目标并读取未加密流量。这里的 SOCKS5 只转发 TCP。请将这个无需身份验证的监听端口限制在回环地址上。

## 5. 测试连接

在运行客户端应用的设备上执行此命令。收到 HTTP 200 表示 HTTPS 请求通过了 SOCKS5，DNS 查询也经由代理发送。

```sh
curl --proxy socks5h://127.0.0.1:1080 --fail --include https://www.cloudflare.com/cdn-cgi/trace
```

## 6. 更新、调整或停止

前两条命令用于更新并运行已发布的镜像。最后一条命令单独执行，用于停止并移除 Compose 服务。要调整列表刷新间隔，请编辑 Compose 中的 `REFRESH_INTERVAL`（默认 `1h`），然后再次执行 `docker compose up -d`。

```sh
docker compose pull
docker compose up -d
```

```sh
docker compose down
```

## 故障排查

- **端口被占用。** 只修改对外映射的端口，例如改为 `127.0.0.1:1081:1080/tcp`。按实际情况同步修改应用、测试命令或 SSH 隧道服务器端的端口。
- **没有已验证的上游。** 查看容器日志。主机需要能访问公共列表和候选代理。公共代理可能暂时离线，等扫描器找到可用路由后再试。 [Dahono](https://github.com/Dahono-com/free-proxy-list)
- **浏览器或 Telegram 只有一个能连接。** 检查应用中的 SOCKS5 类型、地址和端口。Firefox 还要检查代理 DNS 选项。已打开的连接可能在切换时中断，需要 UDP 的通话等功能可能需要其他路由。

[README](README.md) · [语言](../../README.md#languages)
