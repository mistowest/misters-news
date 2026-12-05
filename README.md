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

### SQLite e persistência no Dokploy

O banco SQLite usa o volume nomeado `misters-news-data`, gerenciado pelo Docker. **Não use bind mount relativo ao repositório para o banco.** Em deploys Git/AutoDeploy, o Dokploy atualiza a pasta do código; além disso, um bind mount criado automaticamente pode pertencer a root e impedir a escrita do processo não-root.

A imagem prepara `/app/data` com proprietário `10001:10001`. Quando o Docker cria o volume nomeado pela primeira vez, ele copia por padrão o conteúdo e as permissões do diretório da imagem para o volume vazio. Por isso, o Compose não usa `volume.nocopy: true`.

O serviço continua executando como UID/GID `10001:10001`, com filesystem raiz somente leitura e sem capabilities adicionais. O volume persiste entre recriações e atualizações do container. Não execute `docker compose down -v` nem remova `misters-news-data`: isso apagaria o banco.

#### Migração de uma instalação antiga com bind mount

Se você já executava uma versão anterior que montava `./data` em `/app/data`, migre o banco **antes de fazer o próximo deploy**. O volume novo começa vazio; não altere a montagem sem copiar o banco existente.

No host Docker/Dokploy, descubra o caminho antigo e pare o container para garantir que o SQLite esteja fechado:

```bash
DATA_DIR="$(docker inspect misters-news --format '{{range .Mounts}}{{if eq .Destination "/app/data"}}{{.Source}}{{end}}{{end}}')"
test -n "$DATA_DIR" || { echo "Volume antigo não encontrado"; exit 1; }

docker stop misters-news

BACKUP="/root/misters-news-$(date +%Y%m%d-%H%M%S).db"
cp "$DATA_DIR/misters-news.db" "$BACKUP"
echo "Backup criado em: $BACKUP"

docker volume create misters-news-data

docker run --rm \
  -v "$DATA_DIR:/from:ro" \
  -v misters-news-data:/to \
  alpine:3.23 sh -ec '
    if [ -n "$(find /to -mindepth 1 -maxdepth 1 -print -quit)" ]; then
      echo "ERRO: o volume misters-news-data não está vazio; migração cancelada."
      exit 1
    fi
    cp -a /from/. /to/
    chown -R 10001:10001 /to
    ls -lah /to
  '
```

Depois que a cópia terminar, faça o redeploy do projeto no Dokploy. O Compose passará a montar o volume `misters-news-data`. O container antigo fica parado durante a migração para evitar divergência entre os dois bancos. Se a migração falhar, inicie novamente o container antigo com `docker start misters-news` e investigue antes de tentar de novo.

O backup em `/root` é uma cópia adicional de segurança. Guarde-o até confirmar que a nova implantação iniciou e preservou os dados.

Para uma instalação nova, basta configurar os webhooks no ambiente do Dokploy e implantar o repositório: não é necessário criar pasta `data`, executar `chown` ou preparar permissões manualmente.

O Compose aplica limites de 0,75 CPU, 384 MB de RAM e 64 processos. Monitore o consumo com `docker stats misters-news`. A coleta ocorre no intervalo definido em `POLL_INTERVAL`, padrão de 5 minutos.

## Tech Trends — monitoramento de tendências

O módulo Tech Trends funciona de forma independente do coletor RSS de notícias e não altera o intervalo de coleta tradicional.

Fontes monitoradas:
- Hacker News (front page via Algolia API).
- GitHub (repositórios recentes com crescimento de estrelas).
- Hugging Face (modelos em alta).
- DEV Community (artigos populares).
- Lobsters (RSS).
- Reddit (feeds públicos de tecnologia, programação e machine learning).
- Google Trends (feed de tendências de pesquisa, filtrado pela taxonomia tecnológica).

Os sinais são agrupados em assuntos como AI Agents, LLMs, IA generativa, cibersegurança, Rust, Python, JavaScript/TypeScript, WebAssembly, Kubernetes, cloud, Linux, open source, bancos de dados, GPUs, computação quântica, passkeys, criptografia pós-quântica, robótica e tecnologia espacial.

O Trend Score (0–100) combina diversidade de fontes independentes, volume de menções e popularidade disponível em cada fonte. É um indicador heurístico de atenção, não uma previsão nem uma métrica universal. A variação em relação à coleta anterior é exibida como novo, alta, queda ou estável.

Os snapshots são persistidos no SQLite e mantidos por 45 dias. O relatório consolidado apresenta até 10 assuntos e é publicado no intervalo configurado. **Todas as publicações de tendências usam exclusivamente `DISCORD_WEBHOOK_GENERAL`**, sem webhook ou canal adicional. O relatório padrão é enviado a cada 6 horas; a coleta ocorre a cada 30 minutos.

Variáveis:
- `TREND_INTERVAL`: intervalo independente de coleta de tendências (padrão `30m`).
- `TREND_REPORT_INTERVAL`: intervalo entre relatórios no Discord (padrão `6h`).

As fontes externas podem impor limites, mudar endpoints ou ficar indisponíveis. O módulo continua coletando das demais fontes; se todas falharem, o ciclo registra erro e tenta novamente no próximo intervalo.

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
