#!/usr/bin/env bash
# 构建并发布到服务器：同步二进制与配置、备份旧二进制、重启 systemd 服务。
# 首次部署先按 deploy/README.md 完成服务器初始化（目录、.env、systemd、nginx）。
set -euo pipefail
SERVER="${SERVER:-root@47.120.27.64}"
REMOTE_DIR="${REMOTE_DIR:-/opt/nova-pos}"
cd "$(dirname "$0")/.."

./deploy/build.sh

ssh "$SERVER" "mkdir -p $REMOTE_DIR/manifest/config"
rsync -az dist/api-server "$SERVER:$REMOTE_DIR/api-server.new"
rsync -az manifest/config/config.yaml "$SERVER:$REMOTE_DIR/manifest/config/config.yaml"
ssh "$SERVER" "cd $REMOTE_DIR && [ -f api-server ] && cp -f api-server api-server.bak || true; mv -f api-server.new api-server && chmod +x api-server && systemctl restart nova-pos-api && sleep 2 && systemctl status nova-pos-api --no-pager | head -12"
echo "deployed to $SERVER:$REMOTE_DIR"