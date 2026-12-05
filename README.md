# MisTers News

Sistema de coleta e publicação automática de notícias de tecnologia em quatro canais do Discord, desenvolvido em Go com RSS/Atom, SQLite e Discord Webhooks. Não utiliza bot token, Gateway ou intents.

## Destinos por idioma

Cada idioma possui seu próprio webhook e canal:

| Idioma | Variável de ambiente | Destino |
|---|---|---|
| Português brasileiro | `DISCORD_WEBHOOK_PT_BR` | Canal PT-BR |
| Inglês | `DISCORD_WEBHOOK_EN` | Canal EN |
| Espanhol | `DISCORD_WEBHOOK_ES` | Canal ES |
| Não identificado/outros | `DISCORD_WEBHOOK_OTHER` | Canal Other |

O sistema classifica cada notícia e publica somente no webhook correspondente. Idiomas não identificados ou não suportados são enviados para `other`.

## Recursos

- 10 fontes RSS/Atom iniciais: Tecnoblog, Canaltech, The Verge, Ars Technica, The Hacker News, BleepingComputer, OpenAI News, Hugging Face, GitHub Changelog e Cloudflare Blog.
- Coleta periódica (padrão: 5 minutos).
- Deduplicação persistente por URL com SQLite.
- Classificação local heurística em `pt-BR`, `en`, `es` e `other`.
- Quatro webhooks independentes, um por canal.
- Publicação sequencial com intervalo configurável e controle de 429 por webhook.
- Embed com link da notícia, fonte, idioma e destaque visual para termos críticos.
- Docker Compose.

> A detecção de idioma é heurística local, sem API de IA ou tradução. Manchetes curtas, nomes próprios e textos mistos podem cair em `other`.

## Configuração local

```bash
git clone https://github.com/mistowest/misters-news.git
cd misters-news
cp .env.example .env
nano .env
```

Preencha os quatro webhooks no arquivo `.env`:

```env
DISCORD_WEBHOOK_PT_BR=
DISCORD_WEBHOOK_EN=
DISCORD_WEBHOOK_ES=
DISCORD_WEBHOOK_OTHER=

POLL_INTERVAL=5m
PUBLISH_INTERVAL=1200ms
DATABASE_PATH=./data/misters-news.db
SOURCES_PATH=./configs/sources.json
HTTP_TIMEOUT=20s
```

O programa carrega automaticamente o `.env` do diretório atual e não sobrescreve variáveis já exportadas no ambiente. Os quatro webhooks são obrigatórios.

Execute:

```bash
go mod tidy
go test ./...
go run ./cmd/misters-news
```

## Docker

```bash
cp .env.example .env
# Configure os quatro webhooks no .env
docker compose up -d --build
docker compose logs -f
```

O banco SQLite fica persistido em `./data`.

## Fontes RSS/Atom

Edite `configs/sources.json`. Cada entrada precisa de `name` e `url`:

```json
{"name":"Nome da fonte","url":"https://exemplo.com/feed.xml"}
```

## Segurança

- Nunca envie `.env` ao Git nem compartilhe URLs de webhook: cada URL funciona como credencial de publicação no canal correspondente.
- Se um webhook for exposto, exclua-o e gere outro no Discord.
- O banco SQLite armazena metadados das notícias, não credenciais.

## Limitações conhecidas

- A classificação de idioma é lexical e pode errar em títulos curtos ou conteúdo multilíngue.
- `other` é o destino de fallback para textos sem sinais suficientes de português, inglês ou espanhol.
- A classificação de alerta é baseada em termos, não em análise semântica.
- Feeds podem mudar de URL, formato ou disponibilidade; falhas de uma fonte não interrompem as demais.
