# SocksScout — Italiano

[Lingue](../../README.md#languages) · [English](../../README.md)

SocksScout è un proxy SOCKS5 locale e leggero. Individua e verifica proxy pubblici SOCKS5 e HTTP CONNECT, quindi passa a un percorso di riserva verificato se quello attivo non funziona. L’immagine supporta Linux amd64 e arm64 e funziona tramite Docker su macOS e Windows.

**[Guida all’installazione](setup.md)** · [File Compose](../../compose.yaml) · [GHCR](https://github.com/mlkmhd/socksscout/pkgs/container/socksscout)

```sh
curl -fsSLo compose.yaml https://raw.githubusercontent.com/mlkmhd/socksscout/main/compose.yaml
docker compose up -d
```

Seleziona SOCKS5, indica l’host `127.0.0.1` e la porta `1080`. Lascia vuoti nome utente e password.

## Scelta dei percorsi

All’avvio e, per impostazione predefinita, ogni ora, SocksScout scarica gli elenchi Dahono e verifica fino a 96 voci per protocollo. Ordina i percorsi che superano il controllo del certificato HTTPS e la prova Telegram MTProto in base al tempo di risposta HTTPS. Conserva al massimo cinque percorsi e li controlla ogni minuto. Se una connessione TCP aperta cade, l’app deve riconnettersi per usare un percorso di riserva. [Dahono](https://github.com/Dahono-com/free-proxy-list)

I gestori dei proxy pubblici possono vedere le destinazioni e leggere il traffico non cifrato. Questo proxy SOCKS5 inoltra solo TCP. Mantieni la porta senza autenticazione legata all’indirizzo di loopback.

## Sviluppo e pubblicazione

```sh
go test -race ./...
docker compose -f compose.yaml -f compose.dev.yaml up -d --build
```

Il file Compose aggiuntivo per lo sviluppo compila un eseguibile Go statico e lo include in un’immagine scratch insieme ai certificati CA. GitHub Actions esegue i test e pubblica `latest` da `main`, un tag SHA per ogni build e un tag di versione per tag Git come `v0.1.0`.
