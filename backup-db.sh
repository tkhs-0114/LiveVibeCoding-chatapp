#!/usr/bin/env bash
# Dockerボリューム(api-data)内のSQLiteデータベースをローカルのbackup/にコピーする
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"

SERVICE="api"
DB_PATH_IN_CONTAINER="/app/data/chat.db"
BACKUP_DIR="${SCRIPT_DIR}/backup"
TIMESTAMP="$(date +%Y%m%d_%H%M%S)"
DEST_FILE="${BACKUP_DIR}/chat_${TIMESTAMP}.db"

mkdir -p "$BACKUP_DIR"

# コンテナが起動中の場合はdocker compose cpで直接取得
echo "起動中の${SERVICE}コンテナからコピーします..."
docker compose cp "${SERVICE}:${DB_PATH_IN_CONTAINER}" "$DEST_FILE"

echo "バックアップ完了: ${DEST_FILE}"
