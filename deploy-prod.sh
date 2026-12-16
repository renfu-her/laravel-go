#!/usr/bin/env bash
# 正式機部署（Linux）：建 .env → 編譯二進位 → migrate／seed → 裝 systemd 服務 → 健康檢查。
# CloudPanel 先建 Reverse Proxy 站台（網域 huhu-demo.ai-tracks.com → http://127.0.0.1:8000），
# 再在伺服器專案根目錄執行本 script。
#
# 用法：
#   ./deploy-prod.sh
#   SITE_USER=ai-tracks-huhu-demo ./deploy-prod.sh        # CloudPanel 的 site user
#   SERVER_PORT=8001 ./deploy-prod.sh                      # 多開站台時換 port
#   SERVICE_NAME=huhu-demo SERVER_PORT=8000 ./deploy-prod.sh
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
APP_DIR="$ROOT/app"
BIN="$APP_DIR/huhu-server"
SERVICE_NAME="${SERVICE_NAME:-huhu-demo}"
SITE_USER="${SITE_USER:-$(id -un)}"
PORT="${SERVER_PORT:-8001}"
APP_URL_OVERRIDE="${APP_URL:-}"

case "$PORT" in
  ''|*[!0-9]*) echo "錯誤：SERVER_PORT 必須是數字，收到「$PORT」" >&2; exit 1 ;;
esac

# 先拉最新程式碼，再重新執行自己，避免 bash 讀到一半被 pull 更新的腳本內容。
if [ -z "${DEPLOY_PULLED:-}" ]; then
  echo "==> git pull --no-edit"
  git -C "$ROOT" pull --no-edit
  DEPLOY_PULLED=1 exec "$0" "$@"
fi

cd "$APP_DIR"

# 正式機 .env：不存在就用 production 範本建立。
if [ ! -f .env ]; then
  cp .env.production.example .env
  echo "==> 已建立 .env（範本：.env.production.example）"
fi

# 監聽 port 寫進 .env，和 Reverse Proxy Url 對齊。
if grep -q '^SERVER_PORT=' .env; then
  awk -v port="$PORT" 'BEGIN{FS="="} /^SERVER_PORT=/{print "SERVER_PORT=" port; next} {print}' .env > .env.tmp && mv .env.tmp .env
else
  printf 'SERVER_PORT=%s\n' "$PORT" >> .env
fi

# 有帶 APP_URL 就覆蓋 .env 裡的值。
if [ -n "$APP_URL_OVERRIDE" ]; then
  if grep -q '^APP_URL=' .env; then
    awk -v url="$APP_URL_OVERRIDE" 'BEGIN{FS="="} /^APP_URL=/{print "APP_URL=" url; next} {print}' .env > .env.tmp && mv .env.tmp .env
  else
    printf 'APP_URL=%s\n' "$APP_URL_OVERRIDE" >> .env
  fi
fi

# APP_KEY 為空就自動產生（32 bytes base64）。
if grep -q '^APP_KEY=$' .env; then
  command -v openssl >/dev/null 2>&1 || {
    echo "錯誤：.env 的 APP_KEY 為空，請先填值，或安裝 openssl 後重跑" >&2
    exit 1
  }
  KEY="$(openssl rand -base64 32)"
  awk -v key="$KEY" 'BEGIN{FS="="} /^APP_KEY=/{print "APP_KEY=base64:" key; next} {print}' .env > .env.tmp && mv .env.tmp .env
  echo "==> 已產生新的 APP_KEY"
fi

mkdir -p storage/app/public/uploads storage/framework/sessions storage/logs
rm -f public/hot

# CloudPanel 預設的 index.html／index.php 在專案根目錄（＝網站根目錄）時，
# nginx 會先回這些檔案，擋住到 Go 程式的 reverse proxy（見 specs/006）。
for stray in index.html index.php; do
  if [ -f "$ROOT/$stray" ]; then
    rm -f "$ROOT/$stray"
    echo "==> 已移除網站根目錄的預設 $stray（會擋住 reverse proxy）"
  fi
done

# 編譯二進位；伺服器沒裝 Go 時，改用預先編好的 huhu-server。
if command -v go >/dev/null 2>&1; then
  echo "==> 編譯二進位 huhu-server"
  CGO_ENABLED=0 go build -o "$BIN" .
elif [ -x "$BIN" ]; then
  echo "==> 找不到 go，使用既有二進位 $BIN"
else
  echo "錯誤：找不到 go（需要 Go 1.27+），或先放好預編的 app/huhu-server" >&2
  exit 1
fi
chmod +x "$BIN"

echo "==> migrate（建表／套用 migration）"
"$BIN" migrate

echo "==> db:seed（種子資料，可重複執行）"
"$BIN" db:seed

# 產生 systemd unit 並安裝啟動。
UNIT_TMP="$(mktemp)"
trap 'rm -f "$UNIT_TMP"' EXIT
sed -e "s#__APP_DIR__#$APP_DIR#g" \
    -e "s#__SITE_USER__#$SITE_USER#g" \
    -e "s#__PORT__#$PORT#g" \
    "$ROOT/deploy/huhu-demo.service" > "$UNIT_TMP"

SUDO=""
if [ "$(id -u)" -ne 0 ] && command -v sudo >/dev/null 2>&1; then
  SUDO="sudo"
fi

# sudo 存在不代表這個帳號被允許（CloudPanel site user 常常只有部分權限，
# 或根本不在 sudoers），裝失敗時不中斷，改產生 unit 檔交給 root 裝。
INSTALLED=0
if [ "$(id -u)" -eq 0 ] || [ -n "$SUDO" ]; then
  echo "==> 安裝 systemd 服務 $SERVICE_NAME"
  # shellcheck disable=SC2086
  if $SUDO install -m 644 "$UNIT_TMP" "/etc/systemd/system/$SERVICE_NAME.service" \
    && $SUDO systemctl daemon-reload \
    && $SUDO systemctl enable --now "$SERVICE_NAME" \
    && $SUDO systemctl restart "$SERVICE_NAME"; then
    INSTALLED=1
  else
    echo "警告：安裝 systemd 服務失敗（這個帳號可能沒有 sudo 權限），改由 root 安裝" >&2
  fi
fi

if [ "$INSTALLED" != "1" ]; then
  cp "$UNIT_TMP" "$ROOT/$SERVICE_NAME.service"
  echo "警告：unit 已產生在 $ROOT/$SERVICE_NAME.service，程式本身已部署完成，只剩服務安裝" >&2
  echo "請用 root 執行以下三行：" >&2
  echo "  install -m 644 $ROOT/$SERVICE_NAME.service /etc/systemd/system/$SERVICE_NAME.service" >&2
  echo "  systemctl daemon-reload && systemctl enable --now $SERVICE_NAME && systemctl restart $SERVICE_NAME" >&2
  echo "  curl -fsS http://127.0.0.1:$PORT/up" >&2
  exit 0
fi

# 健康檢查：最多等 10 秒。
echo "==> 健康檢查 http://127.0.0.1:$PORT/up"
OK=0
for _ in 1 2 3 4 5 6 7 8 9 10; do
  if curl -fsS "http://127.0.0.1:$PORT/up" >/dev/null 2>&1; then
    OK=1
    break
  fi
  sleep 1
done

if [ "$OK" != "1" ]; then
  echo "錯誤：服務沒有起來，請看 log：journalctl -u $SERVICE_NAME -n 50 --no-pager" >&2
  exit 1
fi

APP_URL_FINAL="$(sed -n 's/^APP_URL=//p' .env | tail -n 1)"
APP_URL_FINAL="${APP_URL_FINAL:-http://127.0.0.1:$PORT}"
echo "==> 完成"
echo "    網站：${APP_URL_FINAL%/}"
echo "    後台：${APP_URL_FINAL%/}/backend/login（預設 admin@admin.com / Admin@123，上線後請改密碼）"
echo "    CloudPanel Reverse Proxy Url：http://127.0.0.1:$PORT"
