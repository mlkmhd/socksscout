# SocksScout — Installationsanleitung

[README](README.md) · [Sprachen](../../README.md#languages) · [English](../setup.md)

SocksScout ist ein schlanker lokaler SOCKS5-Proxy. Er findet und testet öffentliche SOCKS5- und HTTP-CONNECT-Proxys und wechselt bei einem Ausfall auf eine geprüfte Ersatzroute. Das Image unterstützt Linux amd64 und arm64 und läuft über Docker auch unter macOS und Windows.

## 1. Docker installieren

Starten Sie Docker Desktop unter macOS oder Windows. Installieren Sie unter Linux Docker Engine und das Compose-Plug-in. Prüfen Sie, ob Docker läuft und Compose verfügbar ist. Das Image ist öffentlich und erfordert weder eine Anmeldung an der Registry noch einen lokalen Build. [Docker-Installation](https://docs.docker.com/compose/install/)

```sh
docker version
docker compose version
```

## 2. SocksScout starten

Führen Sie die Befehle im Terminal des Rechners oder Servers aus, der den Proxy bereitstellt. Verwenden Sie in Windows PowerShell `curl.exe` statt `curl`. Alternativ können Sie die Compose-Datei von GitHub laden und als `compose.yaml` in einem leeren Ordner speichern. [Compose-Datei](../../compose.yaml) · [GHCR](https://github.com/mlkmhd/socksscout/pkgs/container/socksscout)

```sh
mkdir socksscout
cd socksscout
curl -fsSLo compose.yaml https://raw.githubusercontent.com/mlkmhd/socksscout/main/compose.yaml
docker compose up -d
docker compose ps
docker compose logs -f proxy
```

Warten Sie auf eine Protokollzeile mit `selected` und einer Proxyadresse. Der erste Suchlauf kann eine Minute dauern. Mit Strg+C verlassen Sie die Protokollanzeige. Der Container läuft im Hintergrund weiter.

## 3. Firefox oder Telegram verbinden

Wählen Sie SOCKS5, geben Sie `127.0.0.1` als Host und `1080` als Port ein. Lassen Sie Benutzername und Passwort leer.

- **Firefox** — Öffnen Sie die Proxy-Einstellungen und wählen Sie die manuelle Konfiguration. Tragen Sie die Adresse bei **SOCKS-Host** ein, wählen Sie **SOCKS v5** und aktivieren Sie die DNS-Auflösung über SOCKS v5. [Firefox-Hilfe](https://support.mozilla.org/en-US/kb/connection-settings-firefox)
- **Telegram Desktop** — Öffnen Sie **Einstellungen → Erweitert → Verbindungstyp**, fügen Sie einen SOCKS5-Proxy hinzu und aktivieren Sie ihn. Unter Telegram für macOS finden Sie die Option unter **Einstellungen → Daten und Speicher → Proxy verwenden**. [Telegram-Hilfe](https://core.telegram.org/proxy#adding-a-proxy)

## 4. Mit einem entfernten Server verbinden

Lassen Sie den veröffentlichten Port auf dem Server an Loopback gebunden. Starten Sie den SSH-Tunnel auf dem Rechner mit Firefox oder Telegram und ersetzen Sie `user@your-server` durch Ihren SSH-Namen und die Serveradresse. Lassen Sie das Terminal offen und verwenden Sie in der App dieselben lokalen Proxy-Einstellungen.

```sh
ssh -o ExitOnForwardFailure=yes -N -L 127.0.0.1:1080:127.0.0.1:1080 user@your-server
```

Betreiber öffentlicher Proxys können Verbindungsziele sehen und unverschlüsselten Datenverkehr lesen. Dieser SOCKS5-Proxy leitet nur TCP weiter. Der Port ohne Authentifizierung sollte an die Loopback-Adresse gebunden bleiben.

## 5. Verbindung testen

Führen Sie den Befehl auf dem Client-Rechner aus. HTTP 200 bestätigt, dass die HTTPS-Anfrage durch SOCKS5 lief und DNS über den Proxy gesendet wurde.

```sh
curl --proxy socks5h://127.0.0.1:1080 --fail --include https://www.cloudflare.com/cdn-cgi/trace
```

## 6. Aktualisieren, einstellen oder beenden

Die ersten beiden Befehle aktualisieren das Image und starten den Dienst. Führen Sie den letzten Befehl einzeln aus, um den Compose-Dienst zu stoppen und zu entfernen. Ändern Sie für ein anderes Abrufintervall `REFRESH_INTERVAL` in Compose (Standard `1h`) und führen Sie `docker compose up -d` erneut aus.

```sh
docker compose pull
docker compose up -d
```

```sh
docker compose down
```

## Fehlerbehebung

- **Port bereits belegt.** Ändern Sie nur den veröffentlichten Port, etwa auf `127.0.0.1:1081:1080/tcp`. Passen Sie bei Bedarf den Port in der App, im Testbefehl oder auf der Serverseite des SSH-Tunnels an.
- **Kein geprüfter Proxy verfügbar.** Prüfen Sie die Containerprotokolle. Der Host braucht ausgehenden Zugriff auf die öffentlichen Listen und Proxykandidaten. Versuchen Sie es erneut, sobald eine funktionierende Route ausgewählt wurde. [Dahono](https://github.com/Dahono-com/free-proxy-list)
- **Nur der Browser oder Telegram verbindet sich.** Prüfen Sie SOCKS5, Host und Port in der App. Kontrollieren Sie in Firefox auch DNS über den Proxy. Eine offene Verbindung kann beim Wechsel abbrechen. UDP-Funktionen wie Anrufe können eine andere Route erfordern.

[README](README.md) · [Sprachen](../../README.md#languages)
