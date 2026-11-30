# SocksScout — Guide d’installation

[README](README.md) · [Langues](../../README.md#languages) · [English](../setup.md)

SocksScout est un proxy SOCKS5 local et léger. Il découvre et teste des proxys publics SOCKS5 et HTTP CONNECT, puis bascule vers une route de secours vérifiée si la route active échoue. L’image prend en charge Linux amd64 et arm64 et fonctionne via Docker sur macOS et Windows.

## 1. Installer Docker

Lancez Docker Desktop sur macOS ou Windows. Sur Linux, installez Docker Engine et le module Compose. Vérifiez que Docker fonctionne et que Compose est disponible. L’image est publique et ne nécessite ni connexion au registre ni compilation locale. [Installation de Docker](https://docs.docker.com/compose/install/)

```sh
docker version
docker compose version
```

## 2. Démarrer SocksScout

Exécutez ces commandes dans le terminal de la machine qui hébergera le proxy. Dans Windows PowerShell, utilisez `curl.exe` à la place de `curl`. Vous pouvez aussi télécharger le fichier Compose depuis GitHub et l’enregistrer sous `compose.yaml` dans un dossier vide. [Fichier Compose](../../compose.yaml) · [GHCR](https://github.com/mlkmhd/socksscout/pkgs/container/socksscout)

```sh
mkdir socksscout
cd socksscout
curl -fsSLo compose.yaml https://raw.githubusercontent.com/mlkmhd/socksscout/main/compose.yaml
docker compose up -d
docker compose ps
docker compose logs -f proxy
```

Attendez de voir une ligne de journal contenant `selected` et une adresse de proxy. La première analyse peut prendre une minute. Appuyez sur Ctrl+C pour quitter l’affichage des journaux. Le conteneur continue en arrière-plan.

## 3. Connecter Firefox ou Telegram

Sélectionnez SOCKS5, l’hôte `127.0.0.1` et le port `1080`. Laissez vides le nom d’utilisateur et le mot de passe.

- **Firefox** — Dans les réglages du proxy, choisissez la configuration manuelle. Saisissez l’adresse dans le champ d’hôte SOCKS, choisissez **SOCKS v5**, puis activez la résolution DNS via SOCKS v5. [Aide Firefox](https://support.mozilla.org/en-US/kb/connection-settings-firefox)
- **Telegram Desktop** — Ouvrez **Paramètres → Avancé → Type de connexion**, ajoutez un proxy SOCKS5 et activez-le. Dans Telegram pour macOS, cherchez l’option du proxy dans **Paramètres → Données et stockage**. [Aide Telegram](https://core.telegram.org/proxy#adding-a-proxy)

## 4. Accéder à un serveur distant

Laissez le port du serveur lié à son adresse de bouclage. Lancez le tunnel SSH depuis la machine qui utilise Firefox ou Telegram et remplacez `user@your-server` par votre identifiant SSH et l’adresse du serveur. Laissez le terminal ouvert et reprenez les réglages locaux ci-dessus.

```sh
ssh -o ExitOnForwardFailure=yes -N -L 127.0.0.1:1080:127.0.0.1:1080 user@your-server
```

Les opérateurs des proxys publics peuvent voir la destination des connexions et lire le trafic non chiffré. Ce proxy SOCKS5 transporte uniquement du TCP. Gardez le port sans authentification sur l’adresse de bouclage.

## 5. Tester la connexion

Exécutez cette commande sur la machine cliente. Une réponse HTTP 200 indique que la requête HTTPS et la résolution DNS sont passées par SOCKS5.

```sh
curl --proxy socks5h://127.0.0.1:1080 --fail --include https://www.cloudflare.com/cdn-cgi/trace
```

## 6. Mettre à jour, configurer ou arrêter

Les deux premières commandes mettent à jour l’image et démarrent le service. Exécutez la dernière seule pour arrêter et supprimer le service Compose. Pour modifier la fréquence de récupération des listes, changez `REFRESH_INTERVAL` dans Compose (valeur par défaut `1h`), puis relancez `docker compose up -d`.

```sh
docker compose pull
docker compose up -d
```

```sh
docker compose down
```

## Dépannage

- **Port déjà utilisé.** Changez uniquement le port publié, par exemple `127.0.0.1:1081:1080/tcp`. Adaptez le port de l’application, de la commande de test ou du côté serveur du tunnel SSH selon le cas.
- **Aucun proxy vérifié.** Consultez les journaux. La machine hôte doit pouvoir joindre les listes publiques et les proxys candidats. Attendez qu’une route fonctionnelle soit sélectionnée avant de réessayer. [Dahono](https://github.com/Dahono-com/free-proxy-list)
- **Firefox ou Telegram seul fonctionne.** Vérifiez le type SOCKS5, l’hôte et le port dans l’application. Dans Firefox, vérifiez aussi la résolution DNS via le proxy. Un changement de route peut interrompre une connexion ouverte. Certaines fonctions, comme les appels UDP, peuvent nécessiter une autre route.

[README](README.md) · [Langues](../../README.md#languages)
