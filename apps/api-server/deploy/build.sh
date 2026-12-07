#!/usr/bin/env bash
# 在 Mac 上交叉编译 Linux 版 api-server 到 dist/（服务器架构不同时用 GOARCH=arm64 覆盖）。
set -euo pipefail
cd "$(dirname "$0")/.."
GOARCH="${GOARCH:-amd64}"
mkdir -p dist
CGO_ENABLED=0 GOOS=linux GOARCH="$GOARCH" go build -trimpath -ldflags "-s -w" -o dist/api-server .
echo "built dist/api-server (linux/$GOARCH)"
