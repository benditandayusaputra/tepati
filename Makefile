SHELL := bash
.SHELLFLAGS := -eu -o pipefail -c

BIN := $(CURDIR)/.bin
GOLANGCI := "$(BIN)/golangci-lint"
GITLEAKS := "$(BIN)/gitleaks"
GOLANGCI_VERSION := v2.15.0
GITLEAKS_VERSION := v8.30.1
SQLC_IMAGE := sqlc/sqlc:1.31.1
TEST_DATABASE_URL ?= postgres://tepati:tepati@127.0.0.1:54329/tepati_test?sslmode=disable

.PHONY: setup tools hooks dev db-up migrate sqlc sqlc-check check fmt lint lint-go lint-web \
	nocomments secrets test test-go test-web test-scripts integration e2e prod-binary-check \
	coverage-domain coverage-usecase demo-reset deploy-api

setup: tools hooks
	pnpm install
	cd api && go mod download
	cd e2e && pnpm exec playwright install chromium webkit firefox

tools:
	GOBIN="$(BIN)" go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_VERSION)
	GOBIN="$(BIN)" go install github.com/zricethezav/gitleaks/v8@$(GITLEAKS_VERSION)
	go -C scripts build -o "$(BIN)/commitmsg" ./commitmsg
	go -C scripts build -o "$(BIN)/nocomments" ./nocomments

hooks:
	git config core.hooksPath .githooks

db-up:
	docker compose up -d --wait db

migrate: db-up
	set -a && . api/.env && set +a && go -C api run ./cmd/migrate

demo-reset: db-up
	set -a && . api/.env && set +a && DEMO_RESET_ALLOWED=true go -C api run ./cmd/api demo

deploy-api:
	sh scripts/vps/kirim-api.sh

dev: migrate
	set -a && . api/.env && set +a && go -C api run ./cmd/api & pnpm --dir app exec vite dev

sqlc:
	MSYS_NO_PATHCONV=1 docker run --rm -v "$(CURDIR)/api:/src" -w /src $(SQLC_IMAGE) generate

sqlc-check:
	MSYS_NO_PATHCONV=1 docker run --rm -v "$(CURDIR)/api:/src" -w /src $(SQLC_IMAGE) diff

check: lint nocomments secrets test prod-binary-check

fmt:
	cd api && $(GOLANGCI) fmt ./...
	pnpm --dir app exec prettier --ignore-path .prettierignore --ignore-path ../.gitignore --write . ../e2e

lint: lint-go lint-web

lint-go:
	cd api && $(GOLANGCI) fmt --diff ./... && $(GOLANGCI) run ./...
	go -C scripts vet ./...
	test -z "$$(gofmt -l scripts)"

lint-web:
	pnpm --dir app run check
	pnpm --dir app exec prettier --ignore-path .prettierignore --ignore-path ../.gitignore --check . ../e2e
	pnpm --dir app exec eslint .
	pnpm --dir e2e run check

nocomments:
	go -C scripts build -o "$(BIN)/nocomments" ./nocomments
	"$(BIN)/nocomments"
	pnpm --dir scripts/nocomments/web exec node check.mjs

secrets:
	$(GITLEAKS) dir . --no-banner --redact

test: test-scripts test-go test-web

test-scripts:
	go -C scripts test ./...

test-go:
	cd api && go test ./...

test-web:
	pnpm --dir app run test:coverage
	pnpm --dir scripts/nocomments/web run test

integration: db-up
	cd api && TEST_DATABASE_URL="$(TEST_DATABASE_URL)" go test -tags integration ./...

e2e: db-up
	pnpm --dir e2e exec playwright test

TESTHOOK_MARKER := factory/user

prod-binary-check:
	go -C api build -o "$(BIN)/tepati-api" ./cmd/api
	go -C api build -tags testhooks -o "$(BIN)/tepati-api-testhooks" ./cmd/api
	LC_ALL=C grep -aq "$(TESTHOOK_MARKER)" "$(BIN)/tepati-api-testhooks"
	! LC_ALL=C grep -aq "$(TESTHOOK_MARKER)" "$(BIN)/tepati-api"

coverage-domain:
	cd api && go test -coverprofile=../.bin/domain.out ./internal/auth/domain/...
	go -C api tool cover -func=../.bin/domain.out | awk '/^total:/ { sub("%", "", $$3); print "cakupan domain " $$3 "%"; if ($$3 + 0 < 90) exit 1 }'

coverage-usecase:
	go -C api tool cover -func=../coverage-integration.out | grep '/usecase/' | awk '{ sub("%", "", $$NF); total += $$NF; count++ } END { avg = total / count; printf "cakupan usecase %.1f%%\n", avg; if (avg < 70) exit 1 }'
