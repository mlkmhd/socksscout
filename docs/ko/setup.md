# SocksScout — 설치 안내서

[README](README.md) · [언어](../../README.md#languages) · [English](../setup.md)

SocksScout는 가벼운 로컬 SOCKS5 프록시입니다. 공개 SOCKS5 및 HTTP CONNECT 업스트림을 찾아 검사하고, 사용 중인 경로가 고장 나면 검증된 예비 경로로 전환합니다. 이미지는 Linux amd64와 arm64를 지원하며 Docker를 통해 macOS와 Windows에서도 실행됩니다.

## 1. Docker 설치

macOS 또는 Windows에서 Docker Desktop을 실행하세요. Linux에는 Docker Engine과 Compose 플러그인을 설치하세요. Docker가 실행 중이고 Compose를 쓸 수 있는지 확인하세요. 공개 이미지이므로 레지스트리 로그인이나 로컬 빌드가 필요 없습니다. [Docker 설치](https://docs.docker.com/compose/install/)

```sh
docker version
docker compose version
```

## 2. SocksScout 시작

프록시를 실행할 컴퓨터나 서버의 터미널에서 아래 명령을 실행하세요. Windows PowerShell에서는 `curl` 대신 `curl.exe`를 사용하세요. GitHub에서 Compose 파일을 내려받아 빈 폴더에 `compose.yaml`로 저장해도 됩니다. [Compose 파일](../../compose.yaml) · [GHCR](https://github.com/mlkmhd/socksscout/pkgs/container/socksscout)

```sh
mkdir socksscout
cd socksscout
curl -fsSLo compose.yaml https://raw.githubusercontent.com/mlkmhd/socksscout/main/compose.yaml
docker compose up -d
docker compose ps
docker compose logs -f proxy
```

로그에 `selected`와 업스트림 주소가 표시될 때까지 기다리세요. 첫 검색에는 약 1분이 걸릴 수 있습니다. Ctrl+C로 로그 보기를 종료해도 컨테이너는 백그라운드에서 계속 실행됩니다.

## 3. Firefox 또는 Telegram 연결

프록시 유형은 SOCKS5, 호스트는 `127.0.0.1`, 포트는 `1080`으로 설정하세요. 사용자 이름과 비밀번호는 비워 두세요.

- **Firefox** — 프록시 설정에서 수동 설정을 선택하고 SOCKS 호스트에 주소를 입력하세요. **SOCKS v5**를 선택하고 SOCKS v5를 통해 DNS를 보내는 옵션을 켜세요. [Firefox 도움말](https://support.mozilla.org/en-US/kb/connection-settings-firefox)
- **Telegram Desktop** — **Settings → Advanced → Connection Type**에서 SOCKS5 프록시를 추가하고 활성화하세요. macOS용 Telegram에서는 **Settings → Data and Storage → Use Proxy**를 찾으세요. [Telegram 도움말](https://core.telegram.org/proxy#adding-a-proxy)

## 4. 원격 서버에 연결

서버 포트는 루프백 주소에만 연결해 두세요. Firefox나 Telegram을 쓰는 컴퓨터에서 SSH 터널을 열고 `user@your-server`를 SSH 사용자 이름과 서버 주소로 바꾸세요. 터미널을 열어 둔 채 앱에서 위와 같은 로컬 프록시 설정을 사용하세요.

```sh
ssh -o ExitOnForwardFailure=yes -N -L 127.0.0.1:1080:127.0.0.1:1080 user@your-server
```

공개 프록시 운영자는 연결 대상과 암호화되지 않은 트래픽을 볼 수 있습니다. 이 SOCKS5 프록시는 TCP만 전달합니다. 인증이 없는 포트는 루프백 주소에만 열어 두세요.

## 5. 연결 테스트

클라이언트 앱을 실행하는 컴퓨터에서 명령을 실행하세요. HTTP 200 응답이 오면 HTTPS 요청이 SOCKS5를 통과했고 DNS도 프록시로 전송됐음을 확인할 수 있습니다.

```sh
curl --proxy socks5h://127.0.0.1:1080 --fail --include https://www.cloudflare.com/cdn-cgi/trace
```

## 6. 업데이트, 설정 변경, 종료

첫 두 명령은 공개 이미지를 업데이트한 뒤 서비스를 시작합니다. 마지막 명령은 Compose 서비스를 중지하고 제거할 때 따로 실행하세요. 목록 확인 주기를 바꾸려면 Compose의 `REFRESH_INTERVAL`(기본값 `1h`)을 수정한 후 `docker compose up -d`를 다시 실행하세요.

```sh
docker compose pull
docker compose up -d
```

```sh
docker compose down
```

## 문제 해결

- **이미 사용 중인 포트.** 공개 포트만 변경하세요. 예를 들어 `127.0.0.1:1081:1080/tcp`로 바꾼 후, 필요한 경우 앱이나 테스트 명령 또는 SSH 터널의 서버 쪽 포트를 수정하세요.
- **검증된 업스트림을 찾지 못함.** 컨테이너 로그를 확인하세요. 호스트에서 공개 목록과 후보 프록시에 접근할 수 있어야 합니다. 정상 경로가 선택된 후 다시 시도하세요. [Dahono](https://github.com/Dahono-com/free-proxy-list)
- **브라우저나 Telegram 중 하나만 연결됨.** 앱의 SOCKS5 유형, 호스트, 포트를 확인하세요. Firefox에서는 프록시 DNS 설정도 확인하세요. 경로 전환 시 열린 연결이 끊길 수 있으며 UDP를 사용하는 통화는 다른 경로가 필요할 수 있습니다.

[README](README.md) · [언어](../../README.md#languages)
