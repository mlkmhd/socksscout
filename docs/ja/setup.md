# SocksScout — インストールガイド

[README](README.md) · [言語](../../README.md#languages) · [English](../setup.md)

SocksScout は軽量なローカル SOCKS5 プロキシです。公開の SOCKS5 および HTTP CONNECT プロキシを探してテストし、使用中の経路に障害が起きると検証済みの予備経路へ切り替えます。イメージは Linux amd64 と arm64 に対応し、macOS や Windows でも Docker 経由で動きます。

## 1. Docker をインストールする

macOS または Windows では Docker Desktop を起動します。Linux には Docker Engine と Compose プラグインをインストールしてください。Docker が実行中で Compose が使えることを確認します。イメージは公開されているため、レジストリへのログインやローカルビルドは不要です。 [Docker のインストール](https://docs.docker.com/compose/install/)

```sh
docker version
docker compose version
```

## 2. SocksScout を起動する

プロキシを動かす PC またはサーバーのターミナルでコマンドを実行します。Windows PowerShell では `curl` の代わりに `curl.exe` を使います。GitHub から Compose ファイルをダウンロードし、空のフォルダーに `compose.yaml` として保存しても構いません。 [Compose ファイル](../../compose.yaml) · [GHCR](https://github.com/mlkmhd/socksscout/pkgs/container/socksscout)

```sh
mkdir socksscout
cd socksscout
curl -fsSLo compose.yaml https://raw.githubusercontent.com/mlkmhd/socksscout/main/compose.yaml
docker compose up -d
docker compose ps
docker compose logs -f proxy
```

ログに `selected` とプロキシのアドレスが表示されるまで待ちます。最初のスキャンには約 1 分かかることがあります。Ctrl+C でログ表示を終了しても、コンテナはバックグラウンドで動き続けます。

## 3. Firefox または Telegram を接続する

種類は SOCKS5、ホストは `127.0.0.1`、ポートは `1080` です。ユーザー名とパスワードは空欄にします。

- **Firefox** — プロキシ設定で手動設定を選び、SOCKS ホストにアドレスを入力します。**SOCKS v5** を選び、SOCKS v5 を使用する場合の DNS プロキシも有効にします。 [Firefox のヘルプ](https://support.mozilla.org/en-US/kb/connection-settings-firefox)
- **Telegram Desktop** — **Settings → Advanced → Connection Type** から SOCKS5 プロキシを追加し、有効にします。Telegram for macOS では **Settings → Data and Storage → Use Proxy** を開きます。 [Telegram のヘルプ](https://core.telegram.org/proxy#adding-a-proxy)

## 4. リモートサーバーに接続する

サーバーのポート公開先はループバックのままにします。Firefox や Telegram を使う PC で SSH トンネルを実行し、`user@your-server` を SSH ユーザー名とサーバーアドレスに置き換えます。ターミナルを開いたまま、上と同じローカルプロキシ設定を使います。

```sh
ssh -o ExitOnForwardFailure=yes -N -L 127.0.0.1:1080:127.0.0.1:1080 user@your-server
```

公開プロキシの運営者は接続先を確認でき、暗号化されていない通信を読み取れます。この SOCKS5 は TCP 専用です。認証なしの待ち受けポートはループバックアドレスに限定してください。

## 5. 接続を確認する

クライアントアプリを使う PC でコマンドを実行します。HTTP 200 が返れば、HTTPS リクエストが SOCKS5 を通り、DNS クエリーもプロキシ経由で送信されたことを確認できます。

```sh
curl --proxy socks5h://127.0.0.1:1080 --fail --include https://www.cloudflare.com/cdn-cgi/trace
```

## 6. 更新、設定変更、停止

最初の 2 コマンドで公開イメージを更新します。最後のコマンドは Compose サービスを停止・削除するときに単独で実行します。一覧の取得間隔を変えるには Compose の `REFRESH_INTERVAL`（既定値 `1h`）を変更し、`docker compose up -d` を再実行します。

```sh
docker compose pull
docker compose up -d
```

```sh
docker compose down
```

## トラブルシューティング

- **ポートが使用中の場合。** 公開ポートだけを変更します。たとえば `127.0.0.1:1081:1080/tcp` にし、必要に応じてアプリ、テスト用コマンド、SSH トンネルのサーバー側ポートも変更します。
- **検証済みのプロキシが見つからない場合。** コンテナのログを確認します。ホストから公開一覧と候補プロキシにアクセスできる必要があります。利用可能な経路が見つかった後で再試行してください。 [Dahono](https://github.com/Dahono-com/free-proxy-list)
- **ブラウザーと Telegram の片方だけ接続できる場合。** アプリの SOCKS5 設定とホスト、ポートを確認します。Firefox では DNS のプロキシ設定も確認します。経路切り替え時に既存の接続が切れることがあります。UDP を使う通話などには別の経路が必要な場合があります。

[README](README.md) · [言語](../../README.md#languages)
