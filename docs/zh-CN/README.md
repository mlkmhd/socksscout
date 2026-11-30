# SocksScout — 简体中文

[语言](../../README.md#languages) · [English](../../README.md)

SocksScout 是一个轻量级的本地 SOCKS5 代理。它发现并测试公共 SOCKS5 和 HTTP CONNECT 上游代理，并在当前上游故障时切换到已验证的备用路由。镜像支持 Linux amd64 和 arm64，也可通过 Docker 在 macOS 和 Windows 上运行。

**[安装指南](setup.md)** · [Compose 文件](../../compose.yaml) · [GHCR](https://github.com/mlkmhd/socksscout/pkgs/container/socksscout)

```sh
curl -fsSLo compose.yaml https://raw.githubusercontent.com/mlkmhd/socksscout/main/compose.yaml
docker compose up -d
```

代理类型选 SOCKS5，主机填 `127.0.0.1`，端口填 `1080`。用户名和密码留空。

## 上游选择

SocksScout 会在启动时和默认每小时获取 Dahono 列表，每种协议最多测试 96 个候选项。它按 HTTPS 响应时间对通过 HTTPS 证书检查和 Telegram MTProto 检查的路由排序。它最多保留五条路由，每分钟检查一次。已建立的 TCP 连接中断后，应用需要重新连接才能使用备用路由。 [Dahono](https://github.com/Dahono-com/free-proxy-list)

公共上游运营者可以看到连接目标并读取未加密流量。这里的 SOCKS5 只转发 TCP。请将这个无需身份验证的监听端口限制在回环地址上。

## 开发与发布

```sh
go test -race ./...
docker compose -f compose.yaml -f compose.dev.yaml up -d --build
```

开发用的 Compose 覆盖文件会构建静态 Go 二进制文件，并将其与 CA 证书打包到 scratch 镜像。GitHub Actions 会运行测试，从 `main` 发布 `latest`，为每次构建发布 SHA 标签，并为 `v0.1.0` 等 Git 标签发布版本标签。
