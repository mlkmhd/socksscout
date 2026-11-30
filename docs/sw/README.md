# SocksScout — Kiswahili

[Lugha](../../README.md#languages) · [English](../../README.md)

SocksScout ni proksi nyepesi ya ndani ya SOCKS5. Hutafuta na kupima proksi za umma za SOCKS5 na HTTP CONNECT, kisha huhamia njia mbadala iliyothibitishwa ikiwa njia inayotumika itashindwa. Taswira inatumika kwenye Linux amd64 na arm64 na huendeshwa kwenye macOS na Windows kupitia Docker.

**[Mwongozo wa usakinishaji](setup.md)** · [Faili ya Compose](../../compose.yaml) · [GHCR](https://github.com/mlkmhd/socksscout/pkgs/container/socksscout)

```sh
curl -fsSLo compose.yaml https://raw.githubusercontent.com/mlkmhd/socksscout/main/compose.yaml
docker compose up -d
```

Chagua SOCKS5, weka mwenyeji `127.0.0.1` na mlango `1080`. Acha jina la mtumiaji na nenosiri wazi.

## Uteuzi wa njia

Wakati wa kuwasha na kwa chaguo-msingi kila saa, SocksScout hupakua orodha za Dahono na hupima hadi anwani 96 kwa kila itifaki. Hupanga njia zilizopita uhakiki wa cheti cha HTTPS na jaribio la Telegram MTProto kwa muda wa majibu ya HTTPS. Huhifadhi hadi njia tano na huzikagua kila dakika. Muunganisho wa TCP ulio wazi ukikatika, programu lazima iunganishwe tena ili kutumia njia mbadala. [Dahono](https://github.com/Dahono-com/free-proxy-list)

Waendeshaji wa proksi za umma wanaweza kuona unakounganisha na kusoma trafiki isiyosimbwa. SOCKS5 hapa hupitisha TCP pekee. Weka mlango usio na uthibitishaji kwenye anwani ya loopback.

## Utengenezaji na uchapishaji

```sh
go test -race ./...
docker compose -f compose.yaml -f compose.dev.yaml up -d --build
```

Faili ya ziada ya Compose kwa maendeleo huunda faili tekelezi ya Go iliyounganishwa tuli na kuiweka pamoja na vyeti vya CA katika taswira ya scratch. GitHub Actions huendesha majaribio na kuchapisha `latest` kutoka `main`, lebo ya SHA kwa kila muundo na lebo ya toleo kutoka lebo za Git kama `v0.1.0`.
