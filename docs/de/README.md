# SocksScout — Deutsch

[Sprachen](../../README.md#languages) · [English](../../README.md)

SocksScout ist ein schlanker lokaler SOCKS5-Proxy. Er findet und testet öffentliche SOCKS5- und HTTP-CONNECT-Proxys und wechselt bei einem Ausfall auf eine geprüfte Ersatzroute. Das Image unterstützt Linux amd64 und arm64 und läuft über Docker auch unter macOS und Windows.

**[Installationsanleitung](setup.md)** · [Compose-Datei](../../compose.yaml) · [GHCR](https://github.com/mlkmhd/socksscout/pkgs/container/socksscout)

```sh
curl -fsSLo compose.yaml https://raw.githubusercontent.com/mlkmhd/socksscout/main/compose.yaml
docker compose up -d
```

Wählen Sie SOCKS5, geben Sie `127.0.0.1` als Host und `1080` als Port ein. Lassen Sie Benutzername und Passwort leer.

## Routenauswahl

Beim Start und standardmäßig einmal pro Stunde lädt SocksScout die Listen von Dahono und testet bis zu 96 Einträge pro Protokoll. Routen, die die HTTPS-Zertifikatsprüfung und den Telegram-MTProto-Test bestehen, werden nach HTTPS-Antwortzeit sortiert. SocksScout behält bis zu fünf Routen und prüft sie jede Minute. Bricht eine bestehende TCP-Verbindung ab, muss sich die Anwendung neu verbinden, um eine Ersatzroute zu nutzen. [Dahono](https://github.com/Dahono-com/free-proxy-list)

Betreiber öffentlicher Proxys können Verbindungsziele sehen und unverschlüsselten Datenverkehr lesen. Dieser SOCKS5-Proxy leitet nur TCP weiter. Der Port ohne Authentifizierung sollte an die Loopback-Adresse gebunden bleiben.

## Entwicklung und Veröffentlichung

```sh
go test -race ./...
docker compose -f compose.yaml -f compose.dev.yaml up -d --build
```

Die Compose-Ergänzung für die Entwicklung baut eine statische Go-Binärdatei und packt sie mit CA-Zertifikaten in ein Scratch-Image. GitHub Actions führt die Tests aus und veröffentlicht `latest` aus `main`, einen SHA-Tag pro Build und einen Versionstag aus Git-Tags wie `v0.1.0`.
