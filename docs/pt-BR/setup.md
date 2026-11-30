# SocksScout — Guia de instalação

[README](README.md) · [Idiomas](../../README.md#languages) · [English](../setup.md)

SocksScout é um proxy SOCKS5 local e leve. Ele encontra e testa proxies públicos SOCKS5 e HTTP CONNECT e troca para uma rota de reserva verificada se a rota ativa falhar. A imagem oferece suporte a Linux amd64 e arm64 e roda via Docker no macOS e no Windows.

## 1. Instale o Docker

No macOS ou Windows, inicie o Docker Desktop. No Linux, instale o Docker Engine e o plugin do Compose. Verifique se o Docker está rodando e o Compose está disponível. A imagem é pública e pode ser utilizada sem login no registro ou build local. [Instalação do Docker](https://docs.docker.com/compose/install/)

```sh
docker version
docker compose version
```

## 2. Inicie o SocksScout

Execute os comandos no computador ou servidor que hospedará o proxy. No Windows PowerShell, use `curl.exe` em vez de `curl`. Se preferir, baixe o arquivo Compose do GitHub e salve-o como `compose.yaml` em uma pasta vazia. [Arquivo Compose](../../compose.yaml) · [GHCR](https://github.com/mlkmhd/socksscout/pkgs/container/socksscout)

```sh
mkdir socksscout
cd socksscout
curl -fsSLo compose.yaml https://raw.githubusercontent.com/mlkmhd/socksscout/main/compose.yaml
docker compose up -d
docker compose ps
docker compose logs -f proxy
```

Aguarde uma linha de log com `selected` e o endereço de um proxy. A primeira varredura pode levar um minuto. Pressione Ctrl+C para sair dos logs. O contêiner continua rodando em segundo plano.

## 3. Conecte o Firefox ou o Telegram

Selecione SOCKS5, use o host `127.0.0.1` e a porta `1080`. Deixe usuário e senha em branco.

- **Firefox** — Abra as configurações de proxy, escolha a configuração manual, preencha o campo de servidor SOCKS, selecione **SOCKS v5** e habilite o DNS via proxy SOCKS v5. [Ajuda do Firefox](https://support.mozilla.org/en-US/kb/connection-settings-firefox)
- **Telegram Desktop** — Abra **Configurações → Avançado → Tipo de conexão**, adicione um proxy SOCKS5 e ative-o. No Telegram para macOS, procure **Usar proxy** em **Configurações → Dados e armazenamento**. [Ajuda do Telegram](https://core.telegram.org/proxy#adding-a-proxy)

## 4. Conecte-se a um servidor remoto

Mantenha a porta vinculada ao loopback do servidor. Abra o túnel SSH no computador com Firefox ou Telegram e troque `user@your-server` pelo usuário SSH e pelo endereço do servidor. Deixe o terminal aberto e use no aplicativo as mesmas configurações locais.

```sh
ssh -o ExitOnForwardFailure=yes -N -L 127.0.0.1:1080:127.0.0.1:1080 user@your-server
```

Operadores de proxies públicos podem ver os destinos e ler o tráfego sem criptografia. Este SOCKS5 transporta apenas TCP. Mantenha a porta sem autenticação no endereço de loopback.

## 5. Teste a conexão

Execute o comando no computador dos aplicativos clientes. Uma resposta HTTP 200 confirma que a solicitação HTTPS passou pelo SOCKS5, com o DNS também enviado pelo proxy.

```sh
curl --proxy socks5h://127.0.0.1:1080 --fail --include https://www.cloudflare.com/cdn-cgi/trace
```

## 6. Atualize, configure ou interrompa

Use os dois primeiros comandos para atualizar a imagem publicada. Execute o último separadamente para interromper e remover o serviço Compose. Para mudar o intervalo das listas, ajuste `REFRESH_INTERVAL` no Compose (padrão `1h`) e execute `docker compose up -d` novamente.

```sh
docker compose pull
docker compose up -d
```

```sh
docker compose down
```

## Solução de problemas

- **Porta já em uso.** Altere apenas a porta publicada, por exemplo `127.0.0.1:1081:1080/tcp`. Ajuste a porta no aplicativo, no comando de teste ou no lado do servidor do túnel SSH, conforme necessário.
- **Nenhum proxy verificado.** Confira os logs. O host precisa acessar as listas públicas e os proxies candidatos. Proxies públicos podem ficar temporariamente indisponíveis. Tente novamente após a seleção de uma rota funcional. [Dahono](https://github.com/Dahono-com/free-proxy-list)
- **Só o navegador ou o Telegram conecta.** Confira SOCKS5, host e porta no aplicativo. No Firefox, confira também o DNS pelo proxy. Conexões abertas podem cair durante uma troca de rota. Recursos como chamadas por UDP podem precisar de outra rota.

[README](README.md) · [Idiomas](../../README.md#languages)
