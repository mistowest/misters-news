# MisTers News

Agregador de notícias tecnológicas em Go. Coleta RSS/Atom, classifica idioma, assunto e prioridade, remove duplicatas, armazena no SQLite e publica no Discord por webhooks. Não utiliza bot token, Gateway ou intents.

## Recursos

- Catálogo com mais de 120 fontes de notícias, blogs oficiais, laboratórios, comunidades e especialistas.
- 17 categorias temáticas com canais Discord independentes.
- Classificação local de idioma, assunto, tags, prioridade e pontuação de relevância.
- Idioma identificado automaticamente e destacado na embed: 🇧🇷 Português (Brasil), 🇺🇸 English, 🇪🇸 Español ou 🌐 não identificado.
- Cor visual própria por categoria; prioridade e relevância aparecem em campos separados.
- Deduplicação por URL e similaridade lexical de títulos recentes.
- Priorização da fila por score e data.
- Controle individual por fonte: ativar/desativar e limitar itens por ciclo.
- Migração automática do SQLite, preservando registros existentes.

## Organização dos canais Discord

Crie um canal de texto para cada categoria e configure um webhook exclusivo em cada canal. O sistema envia a notícia para o canal da categoria classificada; o idioma não muda o canal, ele fica explícito no embed.

| Categoria | Variável de ambiente |
|---|---|
| Tecnologia geral | `DISCORD_WEBHOOK_GENERAL` |
| Cibersegurança | `DISCORD_WEBHOOK_CYBERSECURITY` |
| Inteligência artificial | `DISCORD_WEBHOOK_AI` |
| Desenvolvimento | `DISCORD_WEBHOOK_DEVELOPMENT` |
| Infraestrutura | `DISCORD_WEBHOOK_INFRASTRUCTURE` |
| Linux e open source | `DISCORD_WEBHOOK_LINUX` |
| Hardware | `DISCORD_WEBHOOK_HARDWARE` |
| Ciência e engenharia | `DISCORD_WEBHOOK_SCIENCE` |
| Geotecnologia | `DISCORD_WEBHOOK_GEOTECHNOLOGY` |
| Dispositivos móveis | `DISCORD_WEBHOOK_MOBILE` |
| Startups e negócios | `DISCORD_WEBHOOK_STARTUPS` |
| Telecomunicações | `DISCORD_WEBHOOK_TELECOM` |
| Privacidade | `DISCORD_WEBHOOK_PRIVACY` |
| Dados e bancos de dados | `DISCORD_WEBHOOK_DATA` |
| Games | `DISCORD_WEBHOOK_GAMING` |
| Espaço | `DISCORD_WEBHOOK_SPACE` |
| Robótica | `DISCORD_WEBHOOK_ROBOTICS` |

## Visual das embeds

Cada embed apresenta a categoria no cabeçalho, título clicável, resumo, idioma detectado, prioridade, score de relevância, assuntos relacionados, fonte e data. A cor lateral identifica a categoria, enquanto os indicadores internos comunicam idioma e prioridade.

## Configuração

Clone o repositório, copie `.env.example` para `.env` e preencha os 17 webhooks. Nunca publique o arquivo `.env`.

Variáveis adicionais:
- `POLL_INTERVAL`: intervalo de coleta (padrão 5m).
- `PUBLISH_INTERVAL`: intervalo entre publicações por canal (padrão 1200ms).
- `DATABASE_PATH`: caminho do SQLite.
- `SOURCES_PATH`: caminho do catálogo de fontes.
- `HTTP_TIMEOUT`: timeout HTTP.

Execução local: `go mod tidy`, `go test ./...` e `go run ./cmd/misters-news`.

Docker: `docker compose up -d --build`. Logs: `docker compose logs -f`. O SQLite permanece persistido no diretório `./data`.

## Gerenciar fontes

Edite `configs/sources.json`. Cada fonte possui `name`, `url`, `category`, `type`, `enabled` e `max_items`.

- `enabled`: habilita ou desabilita a fonte.
- `max_items`: máximo de itens considerados por ciclo.
- `category`: categoria padrão caso o classificador não encontre sinais suficientes.
- `type`: official, editorial, expert, research, community ou advocacy.

## Classificação e relevância

A classificação é heurística e local, sem tradução ou API externa. A prioridade pode ser normal, high ou critical. O score varia de 0 a 100. Isso é triagem automática, não uma avaliação editorial infalível. Títulos curtos e conteúdo ambíguo podem receber categorias genéricas. Uma fonte especializada também pode cobrir assuntos fora da categoria padrão; o classificador tenta identificar o assunto pelo título e descrição.

A deduplicação semântica é uma aproximação lexical: compara títulos armazenados nas últimas 36 horas e descarta correspondências com similaridade elevada.

## Segurança

Webhooks são credenciais. Não compartilhe suas URLs; se um webhook for exposto, revogue-o e gere outro no Discord. O banco armazena notícias e metadados, não credenciais.
