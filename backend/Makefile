GO_VERSION := 1.24.4
MIGRATE_VERSION := v4.18.3
SQLC_VERSION := v1.29.0
TOOLS := $(CURDIR)/.tools

.PHONY: migrate-up migrate-version sqlc check build

$(TOOLS)/migrate:
	GOBIN="$(TOOLS)" go install -tags postgres github.com/golang-migrate/migrate/v4/cmd/migrate@$(MIGRATE_VERSION)

$(TOOLS)/sqlc:
	GOBIN="$(TOOLS)" go install github.com/sqlc-dev/sqlc/cmd/sqlc@$(SQLC_VERSION)

sqlc: $(TOOLS)/sqlc
	"$(TOOLS)/sqlc" version

migrate-up: $(TOOLS)/migrate
	@"$(TOOLS)/migrate" -path db/migrations -database "$$DATABASE_URL" up

migrate-version: $(TOOLS)/migrate
	@"$(TOOLS)/migrate" -path db/migrations -database "$$DATABASE_URL" version

check:
	test "$$(go env GOVERSION)" = "go$(GO_VERSION)"
	test -z "$$(gofmt -l cmd internal)"
	go vet ./...
	go test -race ./...
	$(MAKE) build

build:
	go build -o .tools/api ./cmd/api
