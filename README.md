# MisTers News

Agregador de notícias tecnológicas em Go. Coleta RSS/Atom, classifica idioma, assunto e prioridade, remove duplicatas, armazena no SQLite e publica em quatro canais Discord por meio de webhooks. Não utiliza bot token, Gateway ou intents.

## Recursos

- Catálogo inicial ampliado para 70 fontes, incluindo jornalismo, blogs oficiais e especialistas.
- Nove categorias: tecnologia geral, cibersegurança, IA, desenvolvimento, infraestrutura, Linux/open source, hardware, ciência/engenharia e geotecnologia.
- Classificação local de idioma, assunto, tags, prioridade e pontuação de relevância.
- Deduplicação por URL e similaridade lexical de títulos recentes.
- Priorização da fila por score e data.
- Controle por fonte: ativar/desativar e limitar itens por ciclo.
- Migração automática do SQLite, preservando registros existentes.

## Destinos por idioma

- Português brasileiro: DISCORD_WEBHOOK_PT_BR
- Inglês: DISCORD_WEBHOOK_EN
- Espanhol: DISCORD_WEBHOOK_ES
- Não identificado/outros: DISCORD_WEBHOOK_OTHER

A distribuição por assunto ainda não está vinculada a canais específicos. Todas as categorias seguem para o webhook do idioma detectado. Assim você pode decidir depois quais canais temáticos criar e como rotear cada assunto.

## Categorias

- general: tecnologia geral, mercado e empresas.
- cybersecurity: segurança, vulnerabilidades e incidentes.
- ai: inteligência artificial e machine learning.
- development: programação e engenharia de software.
- infrastructure: cloud, servidores, DevOps e bancos de dados.
- linux: Linux, BSD e software livre.
- hardware: CPUs, GPUs, chips e dispositivos.
- science: ciência, engenharia, espaço e pesquisa.
- geotechnology: GIS, sensoriamento remoto e observação da Terra.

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
- type: official, editorial ou expert.

As fontes são candidatas de integração e podem mudar de URL, formato ou disponibilidade. O coletor registra falhas por fonte e continua com as demais. Recomenda-se revisar os feeds periodicamente e desativar os que falharem continuamente.

## Classificação e relevância

A classificação é heurística e local, sem tradução ou API externa. A prioridade pode ser normal, high ou critical. O score varia de 0 a 100. Isso é triagem automática, não uma avaliação editorial infalível. Títulos curtos e conteúdo ambíguo podem receber categorias genéricas.

A deduplicação semântica é uma aproximação lexical: compara títulos armazenados nas últimas 36 horas e descarta correspondências com similaridade elevada. Ela reduz republicações entre veículos, mas não identifica todas as paráfrases.

## Segurança

Webhooks são credenciais. Não compartilhe suas URLs; se um webhook for exposto, revogue-o e gere outro no Discord. O banco armazena notícias e metadados, não credenciais.
