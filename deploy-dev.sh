#!/usr/bin/env bash
# 本機開發啟動腳本：建表 → 種子資料 → 開站
# 用法：在專案根目錄執行 ./deploy-dev.sh（Git Bash／WSL／Linux／macOS）
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
APP_DIR="$ROOT/app"
cd "$APP_DIR"

command -v go >/dev/null 2>&1 || {
  echo "錯誤：找不到 go，請先安裝 Go 1.27+" >&2
  exit 1
}

if [ ! -f .env ]; then
  echo "警告：找不到 app/.env，改用 .env.example 建立（DATABASE_URL 預設 Postgres，本機 SQLite 請自行改）"
  cp .env.example .env
fi

# 有 laravel CLI 用它，沒裝就用 go run .（見 app/AGENTS.md）
if command -v laravel >/dev/null 2>&1; then
  RUN=(laravel)
else
  echo "提示：找不到 laravel CLI，改用 go run ."
  RUN=(go run .)
fi

echo "==> migrate（建表／套用 migration）"
"${RUN[@]}" migrate

echo "==> db:seed（種子資料，可重複執行）"
"${RUN[@]}" db:seed

APP_URL="$(sed -n 's/^APP_URL=//p' .env | tail -n 1)"
APP_URL="${APP_URL:-http://localhost:8000}"

echo "==> 啟動網站 ${APP_URL}"
echo "    後台登入：${APP_URL%/}/backend/login（admin@admin.com / Admin@123）"
echo "    按 Ctrl+C 停止"
if [ "${RUN[0]}" = "laravel" ]; then
  exec laravel dev
else
  exec go run .
fi
