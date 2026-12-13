SHELL := /usr/bin/env bash
.DEFAULT_GOAL := help

GO_TOOL := go tool -modfile=tools.mod

.PHONY: help dev generate assets typecheck test build migrate-create clean

help: ## Show available targets
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2}'

dev: ## Start hot-reload dev environment (air Go API + Vite React SPA)
	@trap 'kill 0' EXIT INT TERM; \
	npm run dev:web & \
	MOMIJI_LOG_FORMAT=text MOMIJI_EXPOSE_OPENAPI=true $(GO_TOOL) air

generate: ## Run sqlc, export api/openapi.yaml, and generate TypeScript API types
	$(GO_TOOL) sqlc generate
	go run ./cmd/openapi -out api/openapi.yaml
	npm run generate:api

assets: ## Build production frontend assets (packages/core typecheck + Vite PWA bundle)
	npm run build

typecheck: ## Run TypeScript type checkers across workspaces
	npm run typecheck

test: ## Run Go race tests, TypeScript checks, and Vitest suites
	go test -race ./...
	npm run typecheck
	npm run test

build: generate assets ## Build static production binary (CGO_ENABLED=0)
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o ./bin/momiji ./cmd/momiji

migrate-create: ## Create a new SQL migration (usage: make migrate-create NAME=add_kanji)
	@test -n "$(NAME)" || (echo "Usage: make migrate-create NAME=<migration_name>" && exit 1)
	$(GO_TOOL) goose -dir internal/db/migrations create $(NAME) sql

clean: ## Remove build artifacts and temporary files
	rm -rf ./bin ./tmp ./web/dist/* ./build-errors.log
	touch ./web/dist/.gitkeep
