#!/usr/bin/env bash
# Nova POS 桌面端发布打包：版本号与后端自动生成的下一版对齐并注入二进制，
# 打包产物（macOS .dmg）随后在平台超管「版本发布」页上传发布。
#
# 用法：
#   ./build-release.sh            # 自动取服务器最新版本 +1 作为本次版本号
#   ./build-release.sh 0.2.0      # 指定版本号（须与发布时后端生成的一致）
#   API_BASE=https://tower.usove.online ./build-release.sh
set -euo pipefail
cd "$(dirname "$0")"

API_BASE="${API_BASE:-https://tower.usove.online}"
VERSION="${1:-}"

if [ -z "${VERSION}" ]; then
  LATEST="$(curl -fsS "${API_BASE}/nova/pos/v1/system/version" \
    | sed -n 's/.*"desktopLatestVersion":"\([^"]*\)".*/\1/p' || true)"
  if [ -z "${LATEST}" ]; then
    VERSION="0.1.1"
  else
    MAJOR="$(echo "${LATEST}" | cut -d. -f1)"
    MINOR="$(echo "${LATEST}" | cut -d. -f2)"
    PATCH="$(echo "${LATEST}" | cut -d. -f3)"
    VERSION="${MAJOR}.${MINOR}.$((PATCH + 1))"
  fi
fi

echo "==> 打包桌面端 v${VERSION}（发布时后端将生成同一版本号）"
export APP_VERSION="${VERSION}"

case "$(uname -s)" in
  Darwin)
    wails3 task darwin:package:dmg
    ARTIFACT="$(ls -t bin/*.dmg 2>/dev/null | head -1 || true)"
    ;;
  *)
    wails3 package
    ARTIFACT=""
    ;;
esac

echo "==> 打包完成：v${VERSION}"
if [ -n "${ARTIFACT:-}" ]; then
  echo "    更新包：${ARTIFACT}"
  echo "    下一步：平台超管登录收银台 → 版本发布 → 写说明 → 选择该文件发布"
fi
