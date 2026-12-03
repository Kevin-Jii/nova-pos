#!/usr/bin/env bash
# 同时启动 Nova POS 文档站和收银桌面端开发服务。
# 文档站地址：http://localhost:4321（固定端口，不自动打开浏览器，以免抢占 Wails 窗口焦点）。
# 桌面端退出，或本脚本被 Ctrl+C / SIGTERM 中断时，会一并关闭由本脚本启动的文档站进程。

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
DOCS_DIR="${ROOT}/apps/docs"
DOCS_URL="http://localhost:4321"
DOCS_PORT=4321
DOCS_PID=""
STARTED_DOCS=0

# 结束本脚本启动的文档站，以及它拉起的 Astro 子进程。
cleanup() {
	if [[ "${STARTED_DOCS}" -eq 1 && -n "${DOCS_PID}" ]]; then
		echo "正在关闭文档站（PID ${DOCS_PID}）…"
		# 先结束子进程，再结束 pnpm 本身
		pkill -P "${DOCS_PID}" 2>/dev/null || true
		kill "${DOCS_PID}" 2>/dev/null || true
		wait "${DOCS_PID}" 2>/dev/null || true
	fi
}

trap cleanup EXIT INT TERM

if [[ ! -d "${DOCS_DIR}/node_modules" ]]; then
	echo "文档站依赖尚未安装。请先执行：make docs-install"
	echo "或进入 apps/docs 目录执行：pnpm install"
	exit 1
fi

# 如果 4321 已被占用，不再抢占该端口，只提示后继续启动桌面端。
existing_pid=""
if command -v lsof >/dev/null 2>&1; then
	existing_pid="$(lsof -ti tcp:${DOCS_PORT} -sTCP:LISTEN 2>/dev/null || true)"
fi

if [[ -n "${existing_pid}" ]]; then
	echo "端口 ${DOCS_PORT} 已被占用（PID ${existing_pid}）。不再重复启动文档站。"
	echo "若占用者就是文档站，可直接打开 ${DOCS_URL}"
	echo "若不是，请先释放该端口，或使用 make docs-dev 单独排查。"
else
	echo "正在启动文档站：${DOCS_URL}"
	(
		cd "${DOCS_DIR}"
		# 端口已在 package.json / astro.config.mjs 中固定为 4321，且不自动打开浏览器
		exec pnpm dev
	) &
	DOCS_PID=$!
	STARTED_DOCS=1
	sleep 1
	if ! kill -0 "${DOCS_PID}" 2>/dev/null; then
		echo "文档站启动失败。请检查 ${DOCS_DIR} 的依赖，以及端口 ${DOCS_PORT} 是否可用。"
		exit 1
	fi
	echo "文档站已在后台运行（PID ${DOCS_PID}），地址：${DOCS_URL}"
fi

echo "正在启动收银桌面端：wails3 dev"
cd "${ROOT}/apps/cashier-desktop"
wails3 dev
