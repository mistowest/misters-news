#!/bin/sh
set -eu

DATABASE_PATH="${DATABASE_PATH:-/app/data/misters-news.db}"
DATABASE_DIR="$(dirname "$DATABASE_PATH")"

# O bind mount pode ocultar as permissões preparadas na imagem.
# Corrige somente o diretório e os arquivos SQLite conhecidos, sem
# percorrer todo o volume nem apagar dados existentes.
mkdir -p "$DATABASE_DIR"
chown 10001:10001 "$DATABASE_DIR"

for suffix in "" "-wal" "-shm"; do
    file="${DATABASE_PATH}${suffix}"
    if [ -e "$file" ]; then
        chown 10001:10001 "$file"
    fi
done

exec su-exec 10001:10001 /usr/local/bin/misters-news
