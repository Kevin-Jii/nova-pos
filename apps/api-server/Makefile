ROOT_DIR    = $(shell pwd)
NAMESPACE   = "default"
DEPLOY_NAME = "template-single"
DOCKER_NAME = "nova-pos-api"

.PHONY: migrate-up migrate-down migrate-status test test-integration verify
migrate-up:
	go run ./cmd/migrate up

migrate-down:
	go run ./cmd/migrate down

migrate-status:
	go run ./cmd/migrate status

test:
	go test ./...

test-integration:
	@test -n "$(NOVA_POS_TEST_DATABASE_DSN)" || (echo "NOVA_POS_TEST_DATABASE_DSN is required" && exit 1)
	go test ./internal/service/identity ./internal/service/catalog ./internal/service/dining ./internal/service/order ./internal/service/finance -run 'TestMySQL(RepositoryLifecycle|AuthorizationRepository|UserManagementRepository|RoleManagementRepository|CatalogRepositoryVerticalSlice|DiningRepositoryVerticalSlice|OrderRepositoryIntegration|FinanceRepositoryVerticalSlice)' -count=1 -v

verify:
	go test ./... && go vet ./... && go build ./...

include ./hack/hack-cli.mk
include ./hack/hack.mk
