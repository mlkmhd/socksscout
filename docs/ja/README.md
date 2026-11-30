# SocksScout — 日本語

[言語](../../README.md#languages) · [English](../../README.md)

SocksScout は軽量なローカル SOCKS5 プロキシです。公開の SOCKS5 および HTTP CONNECT プロキシを探してテストし、使用中の経路に障害が起きると検証済みの予備経路へ切り替えます。イメージは Linux amd64 と arm64 に対応し、macOS や Windows でも Docker 経由で動きます。

**[インストールガイド](setup.md)** · [Compose ファイル](../../compose.yaml) · [GHCR](https://github.com/mlkmhd/socksscout/pkgs/container/socksscout)

```sh
curl -fsSLo compose.yaml https://raw.githubusercontent.com/mlkmhd/socksscout/main/compose.yaml
docker compose up -d
```

種類は SOCKS5、ホストは `127.0.0.1`、ポートは `1080` です。ユーザー名とパスワードは空欄にします。

## 経路の選択

SocksScout は起動時と、既定では毎時 Dahono の一覧を取得し、プロトコルごとに最大 96 件をテストします。HTTPS 証明書の検証と Telegram MTProto のテストに通った経路を HTTPS の応答時間順に並べます。最大 5 経路を保持し、毎分状態を確認します。接続中の TCP が切れた場合、予備経路を使うにはアプリの再接続が必要です。 [Dahono](https://github.com/Dahono-com/free-proxy-list)

公開プロキシの運営者は接続先を確認でき、暗号化されていない通信を読み取れます。この SOCKS5 は TCP 専用です。認証なしの待ち受けポートはループバックアドレスに限定してください。

## 開発と公開

```sh
go test -race ./...
docker compose -f compose.yaml -f compose.dev.yaml up -d --build
```

開発用の Compose オーバーライドは静的な Go バイナリをビルドし、CA 証明書とともに scratch イメージに格納します。GitHub Actions はテストを行い、`main` から `latest`、ビルドごとに SHA タグ、`v0.1.0` などの Git タグからバージョンタグを公開します。
