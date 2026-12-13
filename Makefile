SHELL := /usr/bin/env bash
.DEFAULT_GOAL := help

GO_TOOL := go tool -modfile=tools.mod
GOLANGCI_LINT := go tool -modfile=golangci-lint.mod golangci-lint
CONTAINER_ENGINE ?= $(shell command -v docker >/dev/null 2>&1 && echo docker || echo podman)

BASE_VERSION := $(shell tr -d '[:space:]' < VERSION 2>/dev/null || echo 0.0.0-dev)
GIT_COMMIT := $(shell git rev-parse --short=12 HEAD 2>/dev/null || echo unknown)
GIT_DIRTY_BOOL := $(shell if git rev-parse --is-inside-work-tree >/dev/null 2>&1 && test -n "$$(git status --porcelain 2>/dev/null)"; then echo true; else echo false; fi)
GIT_TAG := $(shell git describe --tags --exact-match 2>/dev/null)

NOW_UTC := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
MOMIJI_VERSION ?= $(if $(GIT_TAG),$(patsubst v%,%,$(GIT_TAG)),$(BASE_VERSION))
MOMIJI_COMMIT ?= $(GIT_COMMIT)
MOMIJI_DIRTY ?= $(GIT_DIRTY_BOOL)
MOMIJI_BUILD_DATE ?= $(NOW_UTC)

BUILDINFO_PKG := github.com/vulpeculaconst/momiji/internal/buildinfo
GO_LDFLAGS := -s -w \
	-X $(BUILDINFO_PKG).version=$(MOMIJI_VERSION) \
	-X $(BUILDINFO_PKG).commit=$(MOMIJI_COMMIT) \
	-X $(BUILDINFO_PKG).buildDate=$(MOMIJI_BUILD_DATE) \
	-X $(BUILDINFO_PKG).dirty=$(MOMIJI_DIRTY)

.PHONY: help dev generate assets typecheck fmt-go fmt-web fmt lint-go lint-web lint test check build release-check image hooks migrate-create clean

help: ## Show available targets
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2}'

dev: ## Start hot-reload dev environment (air Go API + Vite React SPA)
	@trap 'kill 0' EXIT INT TERM; \
	npm run dev:web & \
	MOMIJI_LOG_FORMAT=text MOMIJI_EXPOSE_OPENAPI=true MOMIJI_ALLOW_INSECURE_COOKIES=true $(GO_TOOL) air

generate: ## Run sqlc, export api/openapi.yaml, and generate TypeScript API types
	$(GO_TOOL) sqlc generate
	go run ./cmd/openapi -out api/openapi.yaml
	npm run generate:api

assets: ## Build production frontend assets (packages/core typecheck + Vite PWA bundle)
	MOMIJI_VERSION="$(MOMIJI_VERSION)" MOMIJI_COMMIT="$(MOMIJI_COMMIT)" MOMIJI_BUILD_DATE="$(MOMIJI_BUILD_DATE)" npm run build

typecheck: ## Run TypeScript type checkers across workspaces
	npm run typecheck

fmt-go: ## Format Go source files (gofumpt + goimports via golangci-lint)
	$(GOLANGCI_LINT) fmt ./...

fmt-web: ## Format frontend TS/JSX/CSS/JSON files (Biome)
	npm run fmt

fmt: fmt-go fmt-web ## Format Go and frontend source files

lint-go: ## Run go vet, golangci-lint, and verify Go formatting
	go vet ./...
	$(GOLANGCI_LINT) run ./...
	$(GOLANGCI_LINT) fmt --diff ./...

lint-web: ## Run Biome check (lint + format + import sorting) on frontend files
	npm run lint

lint: lint-go lint-web ## Run Go and frontend linters and format checks

test: ## Run Go race tests, TypeScript checks, and Vitest suites
	go test -race ./...
	npm run typecheck
	npm run test

check: lint test ## Run full lint, format, typecheck, and test verification suite

build: generate assets ## Build static production binary (CGO_ENABLED=0)
	CGO_ENABLED=0 go build -trimpath -ldflags="$(GO_LDFLAGS)" -o ./bin/momiji ./cmd/momiji

release-check: ## Verify clean git state, tag/VERSION parity, codegen sync, lint, and tests
	@test -z "$$(git status --porcelain)" || (echo "release-check: working tree is not clean" && exit 1)
	@if [ -n "$(GIT_TAG)" ]; then \
		test "$(GIT_TAG)" = "v$(BASE_VERSION)" || (echo "release-check: git tag $(GIT_TAG) does not match VERSION (v$(BASE_VERSION))" && exit 1); \
	fi
	$(MAKE) generate
	git diff --exit-code -- api/openapi.yaml internal/db/sqlcgen packages/core/src/api/schema.d.ts
	$(MAKE) check

image: ## Build multi-stage OCI container image (docker or podman via CONTAINER_ENGINE)
	$(CONTAINER_ENGINE) build \
		-f Containerfile \
		--build-arg MOMIJI_VERSION="$(MOMIJI_VERSION)" \
		--build-arg MOMIJI_COMMIT="$(MOMIJI_COMMIT)" \
		--build-arg MOMIJI_BUILD_DATE="$(MOMIJI_BUILD_DATE)" \
		--build-arg MOMIJI_DIRTY="$(MOMIJI_DIRTY)" \
		-t "momiji:$(MOMIJI_VERSION)" \
		-t "momiji:latest" \
		.

hooks: ## Enable repository Git hooks (.githooks via core.hooksPath)
	git config core.hooksPath .githooks
	chmod +x .githooks/pre-commit .githooks/pre-push
	@echo "Git hooks enabled (.githooks)."

migrate-create: ## Create a new SQL migration (usage: make migrate-create NAME=add_kanji)
	@test -n "$(NAME)" || (echo "Usage: make migrate-create NAME=<migration_name>" && exit 1)
	$(GO_TOOL) goose -dir internal/db/migrations create $(NAME) sql

clean: ## Remove build artifacts and temporary files
	rm -rf ./bin ./tmp ./web/dist/* ./build-errors.log
	touch ./web/dist/.gitkeep
