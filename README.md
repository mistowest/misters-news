# MisTers News

Sistema de coleta e publicação automática de notícias de tecnologia em um canal do Discord. Desenvolvido em Go, usando RSS/Atom, SQLite e Discord Webhook — sem bot token, Gateway ou intents.

## Recursos

- 10 fontes RSS/Atom iniciais: Tecnoblog, Canaltech, The Verge, Ars Technica, The Hacker News, BleepingComputer, OpenAI News, Hugging Face, GitHub Changelog e Cloudflare Blog.
- Coleta periódica (padrão: 5 minutos).
- Deduplicação persistente por URL com SQLite.
- Classificação local heurística de idioma: português brasileiro (`pt-BR`), inglês (`en`) ou não identificado (`other`).
- Filtro `NEWS_LANGUAGE=all|pt-BR|en`.
- Publicação sequencial com intervalo configurável.
- Tratamento de HTTP 429, respeitando `Retry-After` ou `retry_after`.
- Embed do Discord com link da notícia, fonte, idioma e destaque visual para termos críticos.
- Docker Compose.

> A detecção de idioma é heurística e roda localmente, sem API de IA. Manchetes curtas, nomes próprios e textos mistos podem ser classificados como `other`. Com `pt-BR` ou `en`, itens classificados como `other` são descartados.

## Requisitos

Go 1.23+ para execução local; ou Docker e Docker Compose.

## Configuração local

```bash
git clone https://github.com/mistowest/misters-news.git
cd misters-news
cp .env.example .env
```

Edite `.env` e informe o webhook do canal:

```env
DISCORD_WEBHOOK_URL=
POLL_INTERVAL=5m
PUBLISH_INTERVAL=1200ms
NEWS_LANGUAGE=all
DATABASE_PATH=./data/misters-news.db
SOURCES_PATH=./configs/sources.json
LOG_LEVEL=info
HTTP_TIMEOUT=20s
```

O programa carrega automaticamente o arquivo `.env` no diretório atual e não sobrescreve variáveis já exportadas no ambiente.

Execute:

```bash
go mod tidy
go test ./...
go run ./cmd/misters-news
```

## Idioma

| Valor | Comportamento |
|---|---|
| `all` | Publica todos os idiomas, inclusive `other`. |
| `pt-BR` | Publica somente itens classificados como português. |
| `en` | Publica somente itens classificados como inglês. |

A classificação usa palavras frequentes em cada idioma; não é tradução. Para ampliar a cobertura, edite os vocabulários em `internal/classifier/language.go`.

## Docker

```bash
cp .env.example .env
# Edite .env e configure DISCORD_WEBHOOK_URL
docker compose up -d --build
docker compose logs -f
```

O banco fica persistido em `./data`.

## Fontes RSS/Atom

Edite `configs/sources.json`. Cada entrada precisa de `name` e `url`:

```json
{"name":"Nome da fonte","url":"https://exemplo.com/feed.xml"}
```

## Segurança

- Nunca envie `.env` ao Git nem compartilhe a URL do webhook: ela funciona como credencial.
- Se um webhook for exposto, exclua-o e gere outro no Discord.
- O banco SQLite armazena metadados das notícias, não credenciais.

## Limitações conhecidas

- A qualidade do filtro de idioma depende da heurística local.
- A classificação de alerta é baseada em termos, não em análise semântica.
- Feeds podem mudar de URL, formato ou disponibilidade; erros de uma fonte são registrados e não interrompem as demais.
- A publicação é feita em uma embed por notícia. O intervalo padrão de 1,2 segundo reduz rajadas, mas o Discord continua sendo a autoridade final sobre limites de taxa.
