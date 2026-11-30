# SocksScout — Português (Brasil)

[Idiomas](../../README.md#languages) · [English](../../README.md)

SocksScout é um proxy SOCKS5 local e leve. Ele encontra e testa proxies públicos SOCKS5 e HTTP CONNECT e troca para uma rota de reserva verificada se a rota ativa falhar. A imagem oferece suporte a Linux amd64 e arm64 e roda via Docker no macOS e no Windows.

**[Guia de instalação](setup.md)** · [Arquivo Compose](../../compose.yaml) · [GHCR](https://github.com/mlkmhd/socksscout/pkgs/container/socksscout)

```sh
curl -fsSLo compose.yaml https://raw.githubusercontent.com/mlkmhd/socksscout/main/compose.yaml
docker compose up -d
```

Selecione SOCKS5, use o host `127.0.0.1` e a porta `1080`. Deixe usuário e senha em branco.

## Seleção de rotas

Na inicialização e, por padrão, a cada hora, o SocksScout baixa as listas da Dahono e testa até 96 entradas por protocolo. Ele ordena pelo tempo de resposta HTTPS as rotas que passam na validação do certificado HTTPS e no teste MTProto do Telegram. Guarda até cinco rotas e as verifica a cada minuto. Se uma conexão TCP aberta cair, o aplicativo precisa se reconectar para usar a rota reserva. [Dahono](https://github.com/Dahono-com/free-proxy-list)

Operadores de proxies públicos podem ver os destinos e ler o tráfego sem criptografia. Este SOCKS5 transporta apenas TCP. Mantenha a porta sem autenticação no endereço de loopback.

## Desenvolvimento e publicação

```sh
go test -race ./...
docker compose -f compose.yaml -f compose.dev.yaml up -d --build
```

O arquivo adicional de Compose para desenvolvimento compila um binário estático em Go e o empacota com certificados CA em uma imagem scratch. O GitHub Actions executa os testes e publica `latest` a partir de `main`, uma tag SHA por build e uma tag de versão para tags Git como `v0.1.0`.
