# MisTers News

Agregador de notícias tecnológicas em Go. Coleta RSS/Atom, classifica idioma, assunto e prioridade, remove duplicatas, armazena no SQLite e publica no Discord por webhooks. Não utiliza bot token, Gateway ou intents.

## Recursos

- Catálogo com mais de 120 fontes de notícias, blogs oficiais, laboratórios, comunidades e especialistas.
- 17 categorias temáticas com canais Discord independentes.
- Classificação local de idioma, assunto, tags, prioridade e pontuação de relevância.
- Idioma identificado automaticamente e destacado na embed: Português (Brasil), English, Español ou não identificado.
- Cor visual própria por categoria; prioridade e relevância aparecem em campos separados.
- Imagem de destaque extraída de RSS/Atom (Media RSS, enclosure e imagens HTML do conteúdo).
- Fallback Open Graph/Twitter Card quando o feed não fornece imagem; limitado a 8 consultas por ciclo e timeout de 2,5 segundos por página.
- Notícias sem imagem são publicadas normalmente, sem imagem quebrada ou bloqueio da fila.
- Deduplicação por URL e similaridade lexical de títulos recentes.
- Priorização da fila por score e data.
- Controle individual por fonte: ativar/desativar e limitar itens por ciclo.
- Migração automática do SQLite, preservando registros existentes e adicionando image_url.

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

Cada embed apresenta categoria no cabeçalho, título clicável, resumo, idioma detectado, prioridade, score de relevância, assuntos relacionados, fonte e data. Quando há uma imagem editorial válida, ela aparece como imagem principal da embed. A cor lateral identifica a categoria, enquanto os indicadores internos comunicam idioma e prioridade.

### Como as imagens são obtidas

1. O coletor procura imagens no próprio feed: Media RSS, enclosure e tags img do conteúdo RSS/Atom.
2. Se o feed não trouxer imagem, o sistema tenta ler og:image ou twitter:image da página original.
3. A busca Open Graph é limitada a 8 páginas por ciclo, com timeout de 2,5 segundos e resposta limitada a 512 KiB para não sobrecarregar a VPS.
4. Se nenhuma imagem estiver disponível, a notícia é publicada no layout padrão. A imagem é opcional e nunca impede a publicação.

O endereço da imagem é armazenado no SQLite. A migração da coluna image_url é automática e preserva o banco já existente.

## Configuração

Clone o repositório, copie .env.example para .env e preencha os 17 webhooks. Nunca publique o arquivo .env.

Variáveis adicionais:
- `POLL_INTERVAL`: intervalo de coleta (padrão 5m).
- `PUBLISH_INTERVAL`: intervalo entre publicações por canal (padrão 1200ms).
- `DATABASE_PATH`: caminho do SQLite.
- `SOURCES_PATH`: caminho do catálogo de fontes.
- `HTTP_TIMEOUT`: timeout HTTP.

Execução local: `go mod download`, `go test ./...` e `go run ./cmd/misters-news`.

## Docker e Docker Compose

A imagem usa build multi-stage: o Go é compilado em uma etapa separada e a imagem final contém apenas o binário, certificados CA e dados de fuso horário. O processo principal roda como UID/GID `10001`, com filesystem raiz somente leitura, remoção de capabilities desnecessárias, `no-new-privileges`, limites de CPU/memória/PIDs e rotação de logs.

### SQLite e permissões do volume

O banco é persistido em `./data/misters-news.db`, montado em `/app/data`. A aplicação roda diretamente como UID/GID `10001:10001`, sem iniciar como root, sem `su-exec` e sem depender das chamadas `setgroups()` ou de capabilities adicionais.

**Antes do primeiro deploy ou após migrar de uma versão anterior**, o diretório persistente no host precisa pertencer ao UID/GID `10001:10001`. Execute no host Docker/Dorkploy, ajustando o caminho para o diretório real usado pelo volume:

```bash
mkdir -p /caminho/real/do/projeto/data
chown -R 10001:10001 /caminho/real/do/projeto/data
chmod 0750 /caminho/real/do/projeto/data
```

Se o diretório já for `./data` no diretório do projeto, execute os comandos a partir dele:

```bash
mkdir -p ./data
chown -R 10001:10001 ./data
chmod 0750 ./data
```

O `chown` deve ser feito no host, não no console do container. Em instalações rootless, NFS ou CIFS, o administrador do armazenamento pode precisar mapear o UID/GID corretamente. Não apague nem recrie `./data` durante atualizações: o banco SQLite existente é preservado.

O container mantém o filesystem raiz somente leitura; a escrita fica restrita ao volume persistente e ao tmpfs de `/tmp`. O Compose remove todas as capabilities e mantém `no-new-privileges`.


Para construir e iniciar:

```bash
docker compose up -d --build
docker compose logs -f --tail=100
```

Para atualizar uma instalação existente:

```bash
git pull origin main
docker compose up -d --build
docker compose logs -f --tail=100
```

O Compose aplica limites de 0,75 CPU, 384 MB de RAM e 64 processos. Monitore o consumo com `docker stats misters-news` e ajuste se houver reinícios por falta de memória. A coleta ocorre no intervalo definido em `POLL_INTERVAL`, padrão de 5 minutos.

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
