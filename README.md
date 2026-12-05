# MisTers News

Agregador de notícias tecnológicas em Go. Coleta RSS/Atom, classifica idioma, assunto e prioridade, remove duplicatas, armazena no SQLite e publica em quatro canais Discord por meio de webhooks. Não utiliza bot token, Gateway ou intents.

## Recursos

- Catálogo expandido com mais de 120 fontes de notícias, blogs oficiais, laboratórios, comunidades e especialistas.
- 17 categorias temáticas, incluindo tecnologia geral, segurança, IA, desenvolvimento, cloud, Linux, hardware, geotecnologia, mobile, startups, telecom, privacidade, dados, games, espaço e robótica.
- Classificação local de idioma, assunto, tags, prioridade e pontuação de relevância.
- Deduplicação por URL e similaridade lexical de títulos recentes.
- Priorização da fila por score e data.
- Controle individual por fonte: ativar/desativar e limitar itens por ciclo.
- Migração automática do SQLite, preservando registros existentes.

## Destinos por idioma

- Português brasileiro: DISCORD_WEBHOOK_PT_BR
- Inglês: DISCORD_WEBHOOK_EN
- Espanhol: DISCORD_WEBHOOK_ES
- Não identificado/outros: DISCORD_WEBHOOK_OTHER

Todas as categorias seguem para o webhook do idioma detectado. A categoria aparece no embed, mas ainda não existe roteamento independente por assunto.

## Categorias

- general: tecnologia geral, mercado e empresas.
- cybersecurity: segurança, vulnerabilidades e incidentes.
- ai: inteligência artificial e machine learning.
- development: programação e engenharia de software.
- infrastructure: cloud, servidores, DevOps e infraestrutura.
- linux: Linux, BSD e software livre.
- hardware: CPUs, GPUs, chips e dispositivos.
- science: ciência e pesquisa.
- geotechnology: GIS, sensoriamento remoto e observação da Terra.
- mobile: smartphones, Apple, Android e plataformas móveis.
- startups: startups, venture capital e negócios de tecnologia.
- telecom: operadoras, redes móveis, fibra, 5G e conectividade.
- privacy: privacidade, proteção de dados e direitos digitais.
- data: engenharia de dados, analytics e bancos de dados.
- gaming: jogos, motores gráficos e desenvolvimento de games.
- space: exploração espacial, satélites e missões.
- robotics: robótica, drones e automação.

## Configuração

Clone o repositório, copie .env.example para .env e preencha os quatro webhooks. Nunca publique o arquivo .env.

Variáveis adicionais:
- POLL_INTERVAL: intervalo de coleta (padrão 5m).
- PUBLISH_INTERVAL: intervalo entre publicações (padrão 1200ms).
- DATABASE_PATH: caminho do SQLite.
- SOURCES_PATH: caminho do catálogo de fontes.
- HTTP_TIMEOUT: timeout HTTP.

Execução local: go mod tidy, go test ./... e go run ./cmd/misters-news.

Docker: docker compose up -d --build. Logs: docker compose logs -f. O SQLite permanece persistido no diretório ./data.

## Gerenciar fontes

Edite configs/sources.json. Cada fonte possui name, url, category, type, enabled e max_items.

- enabled: habilita ou desabilita a fonte.
- max_items: máximo de itens considerados por ciclo.
- category: categoria padrão caso o classificador não encontre sinais suficientes.
- type: official, editorial, expert, research, community ou advocacy.

As novas fontes foram selecionadas a partir de diretórios de feeds, listas de RSS e páginas oficiais de publicações. Endereços RSS podem mudar, e a disponibilidade pode variar por região ou proteção anti-bot. O coletor registra falhas por fonte e continua com as demais. Acompanhe os logs após a atualização e desative feeds que apresentarem falha persistente.

## Classificação e relevância

A classificação é heurística e local, sem tradução ou API externa. A prioridade pode ser normal, high ou critical. O score varia de 0 a 100. Isso é triagem automática, não uma avaliação editorial infalível. Títulos curtos e conteúdo ambíguo podem receber categorias genéricas. Uma fonte especializada também pode cobrir assuntos fora da categoria padrão; o classificador tenta identificar o assunto pelo título e descrição.

A deduplicação semântica é uma aproximação lexical: compara títulos armazenados nas últimas 36 horas e descarta correspondências com similaridade elevada. Ela reduz republicações entre veículos, mas não identifica todas as paráfrases.

## Segurança

Webhooks são credenciais. Não compartilhe suas URLs; se um webhook for exposto, revogue-o e gere outro no Discord. O banco armazena notícias e metadados, não credenciais.
