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

if [ -n "$(docker compose ps -q "$SERVICE" 2>/dev/null)" ]; then
  # コンテナが起動中の場合はdocker compose cpで直接取得
  echo "起動中の${SERVICE}コンテナからコピーします..."
  docker compose cp "${SERVICE}:${DB_PATH_IN_CONTAINER}" "$DEST_FILE"
else
  # 停止中の場合は名前付きボリュームを一時コンテナでマウントして取得
  VOLUME_NAME="$(docker volume ls --format '{{.Name}}' | grep -E '(^|_)api-data$' | head -n1)"
  if [ -z "$VOLUME_NAME" ]; then
    echo "エラー: api-dataという名前のDockerボリュームが見つかりません" >&2
    exit 1
  fi
  echo "停止中のため、ボリューム(${VOLUME_NAME})から一時コンテナ経由でコピーします..."
  docker run --rm \
    -v "${VOLUME_NAME}:/data:ro" \
    -v "${BACKUP_DIR}:/backup" \
    alpine cp "/data/$(basename "$DB_PATH_IN_CONTAINER")" "/backup/$(basename "$DEST_FILE")"
fi

echo "バックアップ完了: ${DEST_FILE}"
