DATABASE_URL ?= postgres://postgres:postgres@localhost:5432/movieku?sslmode=disable
TEST_DATABASE_URL ?= postgres://postgres:postgres@localhost:5432/movieku_test?sslmode=disable
IMAGE ?= movieku:latest

GOOSE_VERSION := v3.30.2
SQLC_VERSION := v1.32.0
MOCKERY_VERSION := v3.9.2
GOVULNCHECK_VERSION := v1.11.0
GOOSE_TAGS := no_sqlite3 no_libsql no_mysql no_mssql no_clickhouse no_vertica no_ydb no_duckdb no_spanner no_databricks no_turso no_starrocks no_dsql no_aurora

MIGRATIONS := migrations/db
INFRASTRUCTURE := ../infrastructure
KRATOS_KEYS := $(INFRASTRUCTURE)/kratos/keys
COMPOSE := docker compose -f $(INFRASTRUCTURE)/docker-compose.yaml
TOOLS := $(subst \,/,$(shell go env GOPATH))/bin
GOOSE := "$(TOOLS)/goose"
SQLC := "$(TOOLS)/sqlc"
MOCKERY := "$(TOOLS)/mockery"

.DEFAULT_GOAL := help

define HELP
Setup
  make tools                      install goose, sqlc and mockery
  make jwt-keys                   create the local token signing keys, once
  make infra-up                   start local infrastructure and wait until healthy
  make infra-down                 stop local infrastructure, keep its data
  make infra-logs                 follow infrastructure logs
  make infra-destroy              stop local infrastructure and DELETE its data

Develop
  make run                        run the app
  make build                      compile the app into bin/
  make fmt                        format Go code
  make generate                   regenerate Go code from SQL queries
  make mocks                      regenerate mocks from module interfaces

Database
  make migration name=add_x       create a new SQL migration
  make migrate-up                 apply all migrations
  make migrate-down               roll back the latest migration
  make migrate-status             show which migrations are applied

Verify
  make test                       run tests that need no database
  make test-db                    migrate the test database and run all tests
  make test-kratos                test registration and tokens against the running Kratos
  make vet                        run go vet
  make vuln                       scan for known vulnerabilities
  make check                      run vet, test and vuln

Release
  make image                      build the Docker image
endef

.PHONY: help tools jwt-keys infra-up infra-down infra-logs infra-destroy run build fmt generate mocks \
	migration migrate-up migrate-down migrate-status test test-db test-kratos vet vuln check image

help:
	$(info $(HELP))

tools:
	go install -tags "$(GOOSE_TAGS)" github.com/pressly/goose/v3/cmd/goose@$(GOOSE_VERSION)
	go install github.com/sqlc-dev/sqlc/cmd/sqlc@$(SQLC_VERSION)
	go install github.com/vektra/mockery/v3@$(MOCKERY_VERSION)

jwt-keys:
	go run ./tools/jwtkeys -dir $(KRATOS_KEYS)

infra-up:
	$(COMPOSE) up -d --wait postgres
	$(COMPOSE) run --rm kratos migrate sql up -e --yes
	$(COMPOSE) up -d --wait

infra-down:
	$(COMPOSE) down

infra-logs:
	$(COMPOSE) logs -f

infra-destroy:
	$(COMPOSE) down -v

run:
	go run .

build:
	go build -trimpath -o bin/ .

fmt:
	go fmt ./...

generate:
	$(SQLC) generate

mocks:
	$(MOCKERY) --log-level warn

migration:
	$(if $(name),,$(error usage: make migration name=add_something))
	$(GOOSE) -dir $(MIGRATIONS) create $(name) sql

migrate-up:
	$(GOOSE) -dir $(MIGRATIONS) postgres "$(DATABASE_URL)" up

migrate-down:
	$(GOOSE) -dir $(MIGRATIONS) postgres "$(DATABASE_URL)" down

migrate-status:
	$(GOOSE) -dir $(MIGRATIONS) postgres "$(DATABASE_URL)" status

test: export TEST_DATABASE_URL =
test:
	go test ./...

test-db: export TEST_DATABASE_URL := $(TEST_DATABASE_URL)
test-db:
	$(GOOSE) -dir $(MIGRATIONS) postgres "$(TEST_DATABASE_URL)" up
	go test -count=1 ./...

test-kratos: export TEST_VERIFICATION_KEYS := $(CURDIR)/$(KRATOS_KEYS)/verification.jwks.json
test-kratos:
	go test -count=1 ./internal/modules/users

vet:
	go vet ./...

vuln:
	go run golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSION) ./...

check: vet test vuln

image:
	docker build -t $(IMAGE) .
