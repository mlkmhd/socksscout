# SocksScout — Español

[Idiomas](../../README.md#languages) · [English](../../README.md)

SocksScout es un proxy SOCKS5 local y ligero. Encuentra y comprueba proxies públicos SOCKS5 y HTTP CONNECT, y cambia a una ruta de reserva verificada si falla la activa. La imagen admite Linux amd64 y arm64 y funciona mediante Docker en macOS y Windows.

**[Guía de instalación](setup.md)** · [Archivo Compose](../../compose.yaml) · [GHCR](https://github.com/mlkmhd/socksscout/pkgs/container/socksscout)

```sh
curl -fsSLo compose.yaml https://raw.githubusercontent.com/mlkmhd/socksscout/main/compose.yaml
docker compose up -d
```

Selecciona SOCKS5, indica `127.0.0.1` como servidor y `1080` como puerto. Deja en blanco el nombre de usuario y la contraseña.

## Selección de rutas

Al arrancar y, por defecto, cada hora, SocksScout descarga las listas de Dahono y comprueba hasta 96 candidatos por protocolo. Ordena las rutas que superan la validación del certificado HTTPS y la prueba MTProto de Telegram según el tiempo de respuesta HTTPS. Conserva hasta cinco rutas y comprueba su estado cada minuto. Si se corta una conexión TCP activa, la aplicación debe reconectarse para usar una ruta de reserva. [Dahono](https://github.com/Dahono-com/free-proxy-list)

Los operadores de proxies públicos pueden ver los destinos y leer el tráfico sin cifrar. Este SOCKS5 solo transporta TCP. Mantén el puerto sin autenticación enlazado a la interfaz de bucle local.

## Desarrollo y publicación

```sh
go test -race ./...
docker compose -f compose.yaml -f compose.dev.yaml up -d --build
```

El archivo adicional de Compose para desarrollo compila un binario estático de Go y lo empaqueta en una imagen scratch junto con los certificados de CA. GitHub Actions ejecuta las pruebas y publica `latest` desde `main`, una etiqueta SHA para cada compilación y una etiqueta de versión a partir de etiquetas Git como `v0.1.0`.
