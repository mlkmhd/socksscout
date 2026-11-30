# SocksScout — Guida all’installazione

[README](README.md) · [Lingue](../../README.md#languages) · [English](../setup.md)

SocksScout è un proxy SOCKS5 locale e leggero. Individua e verifica proxy pubblici SOCKS5 e HTTP CONNECT, quindi passa a un percorso di riserva verificato se quello attivo non funziona. L’immagine supporta Linux amd64 e arm64 e funziona tramite Docker su macOS e Windows.

## 1. Installa Docker

Avvia Docker Desktop su macOS o Windows. Su Linux, installa Docker Engine e il plugin Compose. Verifica che Docker sia in esecuzione e che Compose sia disponibile. L’immagine è pubblica. Non serve accedere al registro o compilarla in locale. [Installazione di Docker](https://docs.docker.com/compose/install/)

```sh
docker version
docker compose version
```

## 2. Avvia SocksScout

Esegui i comandi nel terminale del computer o server che ospiterà il proxy. In Windows PowerShell, usa `curl.exe` al posto di `curl`. In alternativa, scarica il file Compose da GitHub e salvalo come `compose.yaml` in una cartella vuota. [File Compose](../../compose.yaml) · [GHCR](https://github.com/mlkmhd/socksscout/pkgs/container/socksscout)

```sh
mkdir socksscout
cd socksscout
curl -fsSLo compose.yaml https://raw.githubusercontent.com/mlkmhd/socksscout/main/compose.yaml
docker compose up -d
docker compose ps
docker compose logs -f proxy
```

Attendi una riga di log con `selected` e l’indirizzo di un proxy. La prima scansione può richiedere un minuto. Premi Ctrl+C per uscire dalla vista dei log. Il container continua in background.

## 3. Collega Firefox o Telegram

Seleziona SOCKS5, indica l’host `127.0.0.1` e la porta `1080`. Lascia vuoti nome utente e password.

- **Firefox** — Nelle impostazioni del proxy, scegli la configurazione manuale. Inserisci l’indirizzo nel campo dell’host SOCKS, seleziona **SOCKS v5** e abilita il DNS tramite SOCKS v5. [Guida di Firefox](https://support.mozilla.org/en-US/kb/connection-settings-firefox)
- **Telegram Desktop** — Apri **Impostazioni → Avanzate → Tipo di connessione**, aggiungi un proxy SOCKS5 e attivalo. Su Telegram per macOS cerca **Usa proxy** in **Impostazioni → Dati e archivio**. [Guida di Telegram](https://core.telegram.org/proxy#adding-a-proxy)

## 4. Collegati a un server remoto

Tieni la porta vincolata al loopback del server. Avvia il tunnel SSH sul computer con Firefox o Telegram e sostituisci `user@your-server` con l’utente SSH e l’indirizzo del server. Lascia aperto il terminale e usa nell’app le stesse impostazioni locali.

```sh
ssh -o ExitOnForwardFailure=yes -N -L 127.0.0.1:1080:127.0.0.1:1080 user@your-server
```

I gestori dei proxy pubblici possono vedere le destinazioni e leggere il traffico non cifrato. Questo proxy SOCKS5 inoltra solo TCP. Mantieni la porta senza autenticazione legata all’indirizzo di loopback.

## 5. Verifica la connessione

Esegui il comando sul computer che usa le app client. Una risposta HTTP 200 conferma che la richiesta HTTPS è passata via SOCKS5 e che anche le richieste DNS sono state inviate attraverso il proxy.

```sh
curl --proxy socks5h://127.0.0.1:1080 --fail --include https://www.cloudflare.com/cdn-cgi/trace
```

## 6. Aggiorna, configura o arresta

I primi due comandi aggiornano l’immagine e avviano il servizio. Esegui l’ultimo separatamente per arrestare e rimuovere il servizio Compose. Per cambiare l’intervallo di aggiornamento degli elenchi, modifica `REFRESH_INTERVAL` in Compose (valore predefinito `1h`) ed esegui di nuovo `docker compose up -d`.

```sh
docker compose pull
docker compose up -d
```

```sh
docker compose down
```

## Risoluzione dei problemi

- **Porta già in uso.** Modifica solo la porta pubblicata, per esempio in `127.0.0.1:1081:1080/tcp`. Aggiorna la porta nell’app, nel comando di test o sul lato server del tunnel SSH, secondo necessità.
- **Nessun proxy verificato.** Controlla i log del container. L’host deve poter raggiungere gli elenchi pubblici e i proxy candidati. Riprova dopo che viene selezionato un percorso funzionante. [Dahono](https://github.com/Dahono-com/free-proxy-list)
- **Si connette solo il browser o solo Telegram.** Controlla SOCKS5, host e porta. In Firefox, verifica anche il DNS tramite proxy. Una connessione aperta può interrompersi quando si cambia percorso. Le funzioni che usano UDP, come alcune chiamate, potrebbero richiedere un altro percorso.

[README](README.md) · [Lingue](../../README.md#languages)
