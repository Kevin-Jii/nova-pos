.PHONY: api-run api-test api-verify api-migrate-up desktop-dev desktop-build frontend-install frontend-build verify

api-run:
	cd apps/api-server && go run main.go

api-test:
	cd apps/api-server && go test ./...

api-verify:
	$(MAKE) -C apps/api-server verify

api-migrate-up:
	$(MAKE) -C apps/api-server migrate-up

desktop-dev:
	cd apps/cashier-desktop && wails dev

desktop-build:
	cd apps/cashier-desktop && wails build

frontend-install:
	cd apps/cashier-desktop/frontend && pnpm install --frozen-lockfile

frontend-build:
	cd apps/cashier-desktop/frontend && pnpm build

verify: api-verify frontend-build
	cd apps/cashier-desktop && go test ./... && go vet ./... && go build ./...
