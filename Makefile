SHELL := /usr/bin/env bash
.DEFAULT_GOAL := help

GO_TOOL := go tool -modfile=tools.mod
GOLANGCI_LINT := go tool -modfile=golangci-lint.mod golangci-lint
CONTAINER_ENGINE ?= $(shell \
	if command -v docker >/dev/null 2>&1 && docker buildx version >/dev/null 2>&1; then \
		echo docker; \
	elif command -v podman >/dev/null 2>&1; then \
		echo podman; \
	else \
		echo docker; \
	fi)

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

IMAGE_NAME ?= momiji
IMAGE_TAG ?= $(MOMIJI_VERSION)
IMAGE_PLATFORM ?=
IMAGE_PLATFORMS ?= linux/amd64,linux/arm64
IMAGE_PUSH ?= false
IMAGE_OCI_OUT ?= ./bin/momiji-$(IMAGE_TAG)-oci.tar
IMAGE_BUILDER ?=

IMAGE_BUILD_ARGS := \
	--build-arg MOMIJI_VERSION="$(MOMIJI_VERSION)" \
	--build-arg MOMIJI_COMMIT="$(MOMIJI_COMMIT)" \
	--build-arg MOMIJI_BUILD_DATE="$(MOMIJI_BUILD_DATE)" \
	--build-arg MOMIJI_DIRTY="$(MOMIJI_DIRTY)"

.PHONY: help dev generate assets typecheck fmt-go fmt-web fmt lint-go lint-web lint test check build release-check image image-multiarch hooks migrate-create clean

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
	@fmt_diff="$$($(GOLANGCI_LINT) fmt --diff ./...)"; \
	if [ -n "$$fmt_diff" ]; then \
		printf '%s\n' "$$fmt_diff"; \
		echo "lint-go: unformatted Go files detected. Run 'make fmt-go'." >&2; \
		exit 1; \
	fi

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

image: ## Build single-arch OCI container image (set IMAGE_PLATFORM=linux/arm64 or arm64)
	@set -euo pipefail; \
	platform="$(IMAGE_PLATFORM)"; \
	platform="$${platform//[[:space:]]/}"; \
	if [[ "$$platform" == *,* ]]; then \
		echo "image: multiple platforms require 'make image-multiarch IMAGE_PLATFORMS=$$platform'" >&2; \
		exit 1; \
	fi; \
	if [ -n "$$platform" ] && [[ "$$platform" != */* ]]; then \
		platform="linux/$$platform"; \
	fi; \
	args=(-f Containerfile $(IMAGE_BUILD_ARGS) -t "$(IMAGE_NAME):$(IMAGE_TAG)"); \
	if [ "$(IMAGE_TAG)" != "latest" ]; then \
		args+=(-t "$(IMAGE_NAME):latest"); \
	fi; \
	if [ -n "$$platform" ]; then \
		args+=(--platform "$$platform"); \
	fi; \
	engine_bin="$$(basename "$(CONTAINER_ENGINE)")"; \
	if [ "$$engine_bin" = "docker" ] && "$(CONTAINER_ENGINE)" buildx version >/dev/null 2>&1; then \
		bx_args=(); \
		if [ -n "$(IMAGE_BUILDER)" ]; then \
			bx_args+=(--builder "$(IMAGE_BUILDER)"); \
		fi; \
		"$(CONTAINER_ENGINE)" buildx build "$${bx_args[@]}" --load "$${args[@]}" .; \
	else \
		"$(CONTAINER_ENGINE)" build "$${args[@]}" .; \
	fi

image-multiarch: ## Build multi-arch OCI image index (IMAGE_PLATFORMS=linux/amd64,linux/arm64)
	@set -euo pipefail; \
	case "$(IMAGE_PUSH)" in \
		true|false) ;; \
		*) echo "image-multiarch: IMAGE_PUSH must be true or false (got: $(IMAGE_PUSH))" >&2; exit 1 ;; \
	esac; \
	IFS=',' read -ra raw_platforms <<< "$(IMAGE_PLATFORMS)"; \
	norm_platforms=(); \
	for p in "$${raw_platforms[@]}"; do \
		p="$${p//[[:space:]]/}"; \
		[ -n "$$p" ] || continue; \
		if [[ "$$p" != */* ]]; then \
			p="linux/$$p"; \
		fi; \
		norm_platforms+=("$$p"); \
	done; \
	if [ "$${#norm_platforms[@]}" -eq 0 ]; then \
		echo "image-multiarch: IMAGE_PLATFORMS must list at least one platform" >&2; \
		exit 1; \
	fi; \
	platforms="$$(IFS=','; echo "$${norm_platforms[*]}")"; \
	if [ "$(IMAGE_PUSH)" = "true" ] && [[ "$(IMAGE_NAME)" != */* ]]; then \
		echo "image-multiarch: IMAGE_PUSH=true requires IMAGE_NAME to include a registry/repository (e.g. ghcr.io/org/momiji)" >&2; \
		exit 1; \
	fi; \
	engine_bin="$$(basename "$(CONTAINER_ENGINE)")"; \
	case "$$engine_bin" in \
		podman) \
			if "$(CONTAINER_ENGINE)" manifest exists "$(IMAGE_NAME):$(IMAGE_TAG)" >/dev/null 2>&1; then \
				"$(CONTAINER_ENGINE)" manifest rm "$(IMAGE_NAME):$(IMAGE_TAG)"; \
			elif "$(CONTAINER_ENGINE)" image exists "$(IMAGE_NAME):$(IMAGE_TAG)" >/dev/null 2>&1; then \
				"$(CONTAINER_ENGINE)" rmi "$(IMAGE_NAME):$(IMAGE_TAG)"; \
			fi; \
			"$(CONTAINER_ENGINE)" build \
				-f Containerfile \
				--platform "$$platforms" \
				--manifest "$(IMAGE_NAME):$(IMAGE_TAG)" \
				$(IMAGE_BUILD_ARGS) \
				.; \
			if [ "$(IMAGE_TAG)" != "latest" ]; then \
				"$(CONTAINER_ENGINE)" tag "$(IMAGE_NAME):$(IMAGE_TAG)" "$(IMAGE_NAME):latest"; \
			fi; \
			if [ "$(IMAGE_PUSH)" = "true" ]; then \
				"$(CONTAINER_ENGINE)" manifest push --all "$(IMAGE_NAME):$(IMAGE_TAG)" "docker://$(IMAGE_NAME):$(IMAGE_TAG)"; \
				if [ "$(IMAGE_TAG)" != "latest" ]; then \
					"$(CONTAINER_ENGINE)" manifest push --all "$(IMAGE_NAME):latest" "docker://$(IMAGE_NAME):latest"; \
				fi; \
			fi ;; \
		docker) \
			if ! "$(CONTAINER_ENGINE)" buildx version >/dev/null 2>&1; then \
				echo "image-multiarch: docker buildx is required for multi-arch builds (install docker-buildx or run with CONTAINER_ENGINE=podman)" >&2; \
				exit 1; \
			fi; \
			bx_args=(-f Containerfile --platform "$$platforms" $(IMAGE_BUILD_ARGS) -t "$(IMAGE_NAME):$(IMAGE_TAG)"); \
			if [ "$(IMAGE_TAG)" != "latest" ]; then \
				bx_args+=(-t "$(IMAGE_NAME):latest"); \
			fi; \
			if [ -n "$(IMAGE_BUILDER)" ]; then \
				bx_args=(--builder "$(IMAGE_BUILDER)" "$${bx_args[@]}"); \
			fi; \
			if [ "$(IMAGE_PUSH)" = "true" ]; then \
				"$(CONTAINER_ENGINE)" buildx build "$${bx_args[@]}" --push .; \
			else \
				mkdir -p "$$(dirname "$(IMAGE_OCI_OUT)")"; \
				"$(CONTAINER_ENGINE)" buildx build "$${bx_args[@]}" --output "type=oci,dest=$(IMAGE_OCI_OUT)" .; \
				echo "image-multiarch: wrote multi-arch OCI archive to $(IMAGE_OCI_OUT)"; \
			fi ;; \
		*) \
			echo "image-multiarch: unsupported CONTAINER_ENGINE '$$engine_bin' (expected docker or podman)" >&2; \
			exit 1 ;; \
	esac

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
