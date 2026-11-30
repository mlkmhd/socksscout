# SocksScout — Français

[Langues](../../README.md#languages) · [English](../../README.md)

SocksScout est un proxy SOCKS5 local et léger. Il découvre et teste des proxys publics SOCKS5 et HTTP CONNECT, puis bascule vers une route de secours vérifiée si la route active échoue. L’image prend en charge Linux amd64 et arm64 et fonctionne via Docker sur macOS et Windows.

**[Guide d’installation](setup.md)** · [Fichier Compose](../../compose.yaml) · [GHCR](https://github.com/mlkmhd/socksscout/pkgs/container/socksscout)

```sh
curl -fsSLo compose.yaml https://raw.githubusercontent.com/mlkmhd/socksscout/main/compose.yaml
docker compose up -d
```

Sélectionnez SOCKS5, l’hôte `127.0.0.1` et le port `1080`. Laissez vides le nom d’utilisateur et le mot de passe.

## Sélection des routes

Au démarrage puis toutes les heures par défaut, SocksScout récupère les listes Dahono et teste jusqu’à 96 entrées par protocole. Il classe les routes qui passent la validation du certificat HTTPS et le test MTProto de Telegram selon le temps de réponse HTTPS. Il conserve au plus cinq routes et les contrôle chaque minute. Si une connexion TCP ouverte se coupe, l’application doit se reconnecter pour utiliser une route de secours. [Dahono](https://github.com/Dahono-com/free-proxy-list)

Les opérateurs des proxys publics peuvent voir la destination des connexions et lire le trafic non chiffré. Ce proxy SOCKS5 transporte uniquement du TCP. Gardez le port sans authentification sur l’adresse de bouclage.

## Développement et publication

```sh
go test -race ./...
docker compose -f compose.yaml -f compose.dev.yaml up -d --build
```

Le fichier Compose de développement compile un binaire Go statique et l’intègre avec les certificats CA dans une image scratch. GitHub Actions exécute les tests, publie `latest` depuis `main`, un tag SHA par compilation et un tag de version à partir des tags Git tels que `v0.1.0`.
