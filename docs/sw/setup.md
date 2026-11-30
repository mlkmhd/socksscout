# SocksScout — Mwongozo wa usakinishaji

[README](README.md) · [Lugha](../../README.md#languages) · [English](../setup.md)

SocksScout ni proksi nyepesi ya ndani ya SOCKS5. Hutafuta na kupima proksi za umma za SOCKS5 na HTTP CONNECT, kisha huhamia njia mbadala iliyothibitishwa ikiwa njia inayotumika itashindwa. Taswira inatumika kwenye Linux amd64 na arm64 na huendeshwa kwenye macOS na Windows kupitia Docker.

## 1. Sakinisha Docker

Washa Docker Desktop kwenye macOS au Windows. Kwenye Linux, sakinisha Docker Engine na programu-jalizi ya Compose. Hakikisha Docker inaendeshwa na Compose inapatikana. Taswira ni ya umma na inatumika bila kuingia katika sajili au kuijenga kwenye kifaa chako. [Usakinishaji wa Docker](https://docs.docker.com/compose/install/)

```sh
docker version
docker compose version
```

## 2. Washa SocksScout

Tekeleza amri hizi kwenye terminali ya kompyuta au seva itakayoendesha proksi. Kwenye Windows PowerShell, tumia `curl.exe` badala ya `curl`. Vinginevyo pakua faili ya Compose kutoka GitHub na uihifadhi kama `compose.yaml` kwenye folda tupu. [Faili ya Compose](../../compose.yaml) · [GHCR](https://github.com/mlkmhd/socksscout/pkgs/container/socksscout)

```sh
mkdir socksscout
cd socksscout
curl -fsSLo compose.yaml https://raw.githubusercontent.com/mlkmhd/socksscout/main/compose.yaml
docker compose up -d
docker compose ps
docker compose logs -f proxy
```

Subiri hadi kumbukumbu zionyeshe mstari wenye `selected` na anwani ya proksi. Uchunguzi wa kwanza unaweza kuchukua dakika moja. Bonyeza Ctrl+C kuacha kuangalia kumbukumbu. Kontena litaendelea kuendeshwa chinichini.

## 3. Unganisha Firefox au Telegram

Chagua SOCKS5, weka mwenyeji `127.0.0.1` na mlango `1080`. Acha jina la mtumiaji na nenosiri wazi.

- **Firefox** — Fungua mipangilio ya proksi, chagua usanidi wa mkono, ingiza anwani kwenye **SOCKS Host**, chagua **SOCKS v5** na washa chaguo la kupitisha DNS kupitia SOCKS v5. [Msaada wa Firefox](https://support.mozilla.org/en-US/kb/connection-settings-firefox)
- **Telegram Desktop** — Fungua **Settings → Advanced → Connection Type**, ongeza proksi ya SOCKS5 na uiwashe. Kwenye Telegram ya macOS, angalia **Settings → Data and Storage → Use Proxy**. [Msaada wa Telegram](https://core.telegram.org/proxy#adding-a-proxy)

## 4. Unganisha seva ya mbali

Acha mlango wa seva umefungwa kwenye anwani yake ya loopback. Endesha amri ya handaki la SSH kwenye kompyuta inayotumia Firefox au Telegram na ubadilishe `user@your-server` kwa jina lako la SSH na anwani ya seva. Acha terminali wazi na utumie mipangilio ileile ya proksi ya ndani.

```sh
ssh -o ExitOnForwardFailure=yes -N -L 127.0.0.1:1080:127.0.0.1:1080 user@your-server
```

Waendeshaji wa proksi za umma wanaweza kuona unakounganisha na kusoma trafiki isiyosimbwa. SOCKS5 hapa hupitisha TCP pekee. Weka mlango usio na uthibitishaji kwenye anwani ya loopback.

## 5. Pima muunganisho

Endesha amri kwenye kompyuta yenye programu za mteja. Jibu la HTTP 200 linathibitisha kwamba ombi la HTTPS limepitia SOCKS5 na hoja ya DNS ilitumwa kupitia proksi.

```sh
curl --proxy socks5h://127.0.0.1:1080 --fail --include https://www.cloudflare.com/cdn-cgi/trace
```

## 6. Sasisha, badili mipangilio au simamisha

Amri mbili za kwanza husasisha taswira iliyochapishwa na kuanzisha huduma. Endesha amri ya mwisho peke yake ili kusimamisha na kuondoa huduma ya Compose. Kubadili muda wa kusasisha orodha, hariri `REFRESH_INTERVAL` kwenye Compose (chaguo-msingi `1h`) na uendeshe `docker compose up -d` tena.

```sh
docker compose pull
docker compose up -d
```

```sh
docker compose down
```

## Utatuzi wa matatizo

- **Mlango tayari unatumika.** Badili mlango uliochapishwa pekee, kwa mfano `127.0.0.1:1081:1080/tcp`. Rekebisha mlango kwenye programu, amri ya kupima au upande wa seva wa handaki la SSH inapohitajika.
- **Hakuna proksi iliyothibitishwa.** Kagua kumbukumbu za kontena. Kifaa mwenyeji kinahitaji kufikia orodha za umma na proksi zinazopimwa. Jaribu tena baada ya njia inayofanya kazi kuchaguliwa. [Dahono](https://github.com/Dahono-com/free-proxy-list)
- **Kivinjari au Telegram pekee inaunganishwa.** Kagua aina ya SOCKS5, mwenyeji na mlango kwenye programu. Kwenye Firefox kagua pia DNS kupitia proksi. Muunganisho wazi unaweza kukatika njia inapobadilishwa. Vipengele vya UDP kama baadhi ya simu vinaweza kuhitaji njia tofauti.

[README](README.md) · [Lugha](../../README.md#languages)
