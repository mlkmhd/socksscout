# SocksScout — 한국어

[언어](../../README.md#languages) · [English](../../README.md)

SocksScout는 가벼운 로컬 SOCKS5 프록시입니다. 공개 SOCKS5 및 HTTP CONNECT 업스트림을 찾아 검사하고, 사용 중인 경로가 고장 나면 검증된 예비 경로로 전환합니다. 이미지는 Linux amd64와 arm64를 지원하며 Docker를 통해 macOS와 Windows에서도 실행됩니다.

**[설치 안내서](setup.md)** · [Compose 파일](../../compose.yaml) · [GHCR](https://github.com/mlkmhd/socksscout/pkgs/container/socksscout)

```sh
curl -fsSLo compose.yaml https://raw.githubusercontent.com/mlkmhd/socksscout/main/compose.yaml
docker compose up -d
```

프록시 유형은 SOCKS5, 호스트는 `127.0.0.1`, 포트는 `1080`으로 설정하세요. 사용자 이름과 비밀번호는 비워 두세요.

## 경로 선택

SocksScout는 시작할 때와 기본 설정에서 매시간 Dahono 목록을 가져와 프로토콜별로 최대 96개 항목을 검사합니다. HTTPS 인증서와 Telegram MTProto 검사에 통과한 경로를 HTTPS 응답 시간순으로 정렬합니다. 경로는 최대 5개를 유지하고 매분 검사합니다. 기존 TCP 연결이 끊기면 앱에서 다시 연결해야 예비 경로를 사용할 수 있습니다. [Dahono](https://github.com/Dahono-com/free-proxy-list)

공개 프록시 운영자는 연결 대상과 암호화되지 않은 트래픽을 볼 수 있습니다. 이 SOCKS5 프록시는 TCP만 전달합니다. 인증이 없는 포트는 루프백 주소에만 열어 두세요.

## 개발 및 게시

```sh
go test -race ./...
docker compose -f compose.yaml -f compose.dev.yaml up -d --build
```

개발용 Compose 재정의 파일은 정적 Go 바이너리를 빌드하고 CA 인증서와 함께 scratch 이미지에 담습니다. GitHub Actions는 테스트를 실행하고 `main`에서 `latest`, 빌드마다 SHA 태그, `v0.1.0` 같은 Git 태그에서 버전 태그를 게시합니다.
