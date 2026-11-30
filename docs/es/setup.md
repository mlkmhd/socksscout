# SocksScout — Guía de instalación

[README](README.md) · [Idiomas](../../README.md#languages) · [English](../setup.md)

SocksScout es un proxy SOCKS5 local y ligero. Encuentra y comprueba proxies públicos SOCKS5 y HTTP CONNECT, y cambia a una ruta de reserva verificada si falla la activa. La imagen admite Linux amd64 y arm64 y funciona mediante Docker en macOS y Windows.

## 1. Instala Docker

En macOS o Windows, inicia Docker Desktop. En Linux, instala Docker Engine y el complemento Compose. Comprueba que Docker esté en ejecución y que Compose esté disponible. La imagen es pública y se puede usar sin iniciar sesión en el registro ni compilarla localmente. [Instalación de Docker](https://docs.docker.com/compose/install/)

```sh
docker version
docker compose version
```

## 2. Inicia SocksScout

Ejecuta estos comandos en el equipo o servidor que alojará el proxy. En Windows PowerShell usa `curl.exe` en lugar de `curl`. También puedes descargar el archivo Compose desde GitHub y guardarlo como `compose.yaml` en una carpeta vacía. [Archivo Compose](../../compose.yaml) · [GHCR](https://github.com/mlkmhd/socksscout/pkgs/container/socksscout)

```sh
mkdir socksscout
cd socksscout
curl -fsSLo compose.yaml https://raw.githubusercontent.com/mlkmhd/socksscout/main/compose.yaml
docker compose up -d
docker compose ps
docker compose logs -f proxy
```

Espera a ver una línea de registro con `selected` y la dirección de un proxy. La primera comprobación puede tardar un minuto. Pulsa Ctrl+C para salir de los registros. El contenedor seguirá en marcha en segundo plano.

## 3. Conecta Firefox o Telegram

Selecciona SOCKS5, indica `127.0.0.1` como servidor y `1080` como puerto. Deja en blanco el nombre de usuario y la contraseña.

- **Firefox** — Abre los ajustes de proxy, elige la configuración manual, introduce la dirección en el campo de servidor SOCKS, selecciona **SOCKS v5** y habilita el DNS a través del proxy SOCKS v5. [Ayuda de Firefox](https://support.mozilla.org/en-US/kb/connection-settings-firefox)
- **Telegram Desktop** — Ve a **Ajustes → Avanzados → Tipo de conexión**, añade un proxy SOCKS5 y actívalo. En Telegram para macOS, busca **Usar proxy** en **Ajustes → Datos y almacenamiento**. [Ayuda de Telegram](https://core.telegram.org/proxy#adding-a-proxy)

## 4. Conéctate a un servidor remoto

Mantén el puerto del servidor enlazado al bucle local. Ejecuta el túnel SSH en el equipo donde se usa Firefox o Telegram y sustituye `user@your-server` por tu usuario SSH y la dirección del servidor. Deja la terminal abierta y usa la misma configuración local indicada arriba.

```sh
ssh -o ExitOnForwardFailure=yes -N -L 127.0.0.1:1080:127.0.0.1:1080 user@your-server
```

Los operadores de proxies públicos pueden ver los destinos y leer el tráfico sin cifrar. Este SOCKS5 solo transporta TCP. Mantén el puerto sin autenticación enlazado a la interfaz de bucle local.

## 5. Prueba la conexión

Ejecuta este comando en el equipo donde usas las aplicaciones. Una respuesta HTTP 200 confirma que la solicitud HTTPS pasó por SOCKS5 y que el DNS también se envió a través del proxy.

```sh
curl --proxy socks5h://127.0.0.1:1080 --fail --include https://www.cloudflare.com/cdn-cgi/trace
```

## 6. Actualiza, ajusta o detén el servicio

Los dos primeros comandos actualizan la imagen y levantan el servicio. Ejecuta el último por separado para detener y eliminar el servicio de Compose. Para ajustar el intervalo, cambia `REFRESH_INTERVAL` en Compose (por defecto `1h`) y vuelve a ejecutar `docker compose up -d`.

```sh
docker compose pull
docker compose up -d
```

```sh
docker compose down
```

## Solución de problemas

- **El puerto ya está en uso.** Cambia solo el puerto publicado, por ejemplo a `127.0.0.1:1081:1080/tcp`. Actualiza el puerto en la aplicación, el comando de prueba o el extremo del servidor del túnel SSH según corresponda.
- **No hay proxies verificados.** Revisa los registros. El equipo anfitrión debe poder acceder a las listas públicas y a los proxies candidatos. Los proxies públicos pueden estar temporalmente caídos. Reintenta después de que aparezca una ruta operativa. [Dahono](https://github.com/Dahono-com/free-proxy-list)
- **Solo funciona el navegador o Telegram.** Comprueba el tipo SOCKS5, el servidor y el puerto de la aplicación. En Firefox, revisa también el DNS a través del proxy. Una conexión abierta puede interrumpirse al cambiar de ruta. Algunas funciones, como las llamadas que usan UDP, pueden necesitar otra ruta.

[README](README.md) · [Idiomas](../../README.md#languages)
