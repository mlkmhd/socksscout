# SocksScout — Руководство по установке

[README](README.md) · [Языки](../../README.md#languages) · [English](../setup.md)

SocksScout — лёгкий локальный SOCKS5-прокси. Он находит и проверяет общедоступные прокси SOCKS5 и HTTP CONNECT, а при сбое переключается на проверенный резервный маршрут. Образ поддерживает Linux amd64 и arm64 и работает через Docker на macOS и Windows.

## 1. Установите Docker

На macOS или Windows запустите Docker Desktop. На Linux установите Docker Engine и плагин Compose. Проверьте, что Docker запущен и Compose доступен. Образ общедоступен, вход в реестр и локальная сборка не требуются. [Установка Docker](https://docs.docker.com/compose/install/)

```sh
docker version
docker compose version
```

## 2. Запустите SocksScout

Выполните команды в терминале компьютера или сервера, на котором будет работать прокси. В Windows PowerShell используйте `curl.exe` вместо `curl`. Можно скачать файл Compose с GitHub и сохранить его под именем `compose.yaml` в пустой папке. [Файл Compose](../../compose.yaml) · [GHCR](https://github.com/mlkmhd/socksscout/pkgs/container/socksscout)

```sh
mkdir socksscout
cd socksscout
curl -fsSLo compose.yaml https://raw.githubusercontent.com/mlkmhd/socksscout/main/compose.yaml
docker compose up -d
docker compose ps
docker compose logs -f proxy
```

Дождитесь записи `selected` с адресом выбранного прокси. Первое сканирование может занять минуту. Нажмите Ctrl+C, чтобы выйти из просмотра журнала. Контейнер продолжит работать в фоне.

## 3. Подключите Firefox или Telegram

Выберите SOCKS5, укажите хост `127.0.0.1` и порт `1080`. Оставьте имя пользователя и пароль пустыми.

- **Firefox** — Откройте настройки прокси, включите ручную настройку, введите адрес в поле хоста SOCKS, выберите **SOCKS v5** и включите DNS через SOCKS v5. [Справка Firefox](https://support.mozilla.org/en-US/kb/connection-settings-firefox)
- **Telegram Desktop** — Откройте **Настройки → Продвинутые настройки → Тип соединения**, добавьте и включите прокси SOCKS5. В Telegram для macOS настройка **Использовать прокси** находится в разделе **Настройки → Данные и память**. [Справка Telegram](https://core.telegram.org/proxy#adding-a-proxy)

## 4. Подключитесь к удалённому серверу

Оставьте порт сервера на адресе обратной петли. Запустите SSH-туннель на компьютере с Firefox или Telegram, заменив `user@your-server` на имя пользователя SSH и адрес сервера. Оставьте терминал открытым и используйте те же локальные настройки прокси.

```sh
ssh -o ExitOnForwardFailure=yes -N -L 127.0.0.1:1080:127.0.0.1:1080 user@your-server
```

Операторы общедоступных прокси могут видеть адреса назначения и читать незашифрованный трафик. Этот SOCKS5 передаёт только TCP. Оставляйте порт без аутентификации привязанным к адресу обратной петли.

## 5. Проверьте соединение

Выполните команду на компьютере с клиентским приложением. Ответ HTTP 200 подтверждает, что HTTPS-запрос прошёл через SOCKS5, включая разрешение DNS через прокси.

```sh
curl --proxy socks5h://127.0.0.1:1080 --fail --include https://www.cloudflare.com/cdn-cgi/trace
```

## 6. Обновите, настройте или остановите

Первые две команды обновляют образ и запускают сервис. Последнюю команду запускайте отдельно для остановки и удаления сервиса Compose. Чтобы изменить частоту обновления списков, отредактируйте `REFRESH_INTERVAL` в Compose (по умолчанию `1h`) и снова выполните `docker compose up -d`.

```sh
docker compose pull
docker compose up -d
```

```sh
docker compose down
```

## Устранение неполадок

- **Порт уже занят.** Измените только опубликованный порт, например `127.0.0.1:1081:1080/tcp`. При необходимости измените порт в приложении, команде проверки или серверной части SSH-туннеля.
- **Нет проверенного прокси.** Проверьте журналы. Хосту нужен доступ к общедоступным спискам и проверяемым прокси. Повторите попытку после выбора рабочего маршрута. [Dahono](https://github.com/Dahono-com/free-proxy-list)
- **Работает только браузер или Telegram.** Проверьте тип SOCKS5, хост и порт. В Firefox проверьте DNS через прокси. При переключении открытое соединение может прерваться. Для функций с UDP, например некоторых звонков, может потребоваться другой маршрут.

[README](README.md) · [Языки](../../README.md#languages)
