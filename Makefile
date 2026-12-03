.PHONY: api-run api-test api-verify api-migrate-up desktop-dev desktop-build frontend-install frontend-build verify docs-install docs-dev docs-build

# 文档站开发地址，与 Astro 默认端口一致，避免和收银前端 Vite 9245 冲突
DOCS_DIR := apps/docs
DOCS_URL := http://localhost:4321

api-run:
	cd apps/api-server && go run main.go

api-test:
	cd apps/api-server && go test ./...

api-verify:
	$(MAKE) -C apps/api-server verify

api-migrate-up:
	$(MAKE) -C apps/api-server migrate-up

# 同时启动文档站（http://localhost:4321）和收银桌面端。
# 桌面端退出或按下 Ctrl+C 时，会一并关闭文档站。
desktop-dev:
	bash scripts/desktop-dev.sh

desktop-build:
	cd apps/cashier-desktop && wails3 build

frontend-install:
	cd apps/cashier-desktop/frontend && pnpm install --frozen-lockfile

frontend-build:
	cd apps/cashier-desktop/frontend && pnpm build

# 安装文档站依赖
docs-install:
	cd $(DOCS_DIR) && pnpm install

# 只启动文档站，不自动打开浏览器
docs-dev:
	@if [ ! -d "$(DOCS_DIR)/node_modules" ]; then \
		echo "文档站依赖尚未安装。请先执行：make docs-install"; \
		echo "或进入 apps/docs 目录执行：pnpm install"; \
		exit 1; \
	fi
	@echo "文档站地址：$(DOCS_URL)"
	cd $(DOCS_DIR) && pnpm dev

# 构建文档站静态站点
docs-build:
	cd $(DOCS_DIR) && pnpm build

verify: api-verify frontend-build
	cd apps/cashier-desktop && go test . && go vet . && go build .
