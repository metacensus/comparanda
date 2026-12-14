.PHONY: help install-tools proto proto-check lint-proto-check fmt test tidy-check lint check docker-build

.DEFAULT_GOAL := help

# Read out of go.mod so no copy can drift from what CI's setup-go uses.
GEN_TOOLCHAIN := go$(shell sed -n 's/^go //p' go.mod | head -1)
ifeq ($(GEN_TOOLCHAIN),go)
$(error could not read the Go version from go.mod; refusing to run unpinned)
endif
TOOL_PATH := PATH="$(CURDIR)/.bin:$$PATH"

BUF_VERSION := v1.67.0
PROTOC_GEN_GO_VERSION := v1.36.12
GOLANGCI_LINT_VERSION := v2.14.0

help:
	@awk -F' — ' '/^## /{ sub(/^## /, ""); printf "  make %-22s %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

## install-tools — install buf, protoc-gen-go and golangci-lint into .bin
# Each is rebuilt when its version changes, golangci-lint also when Go does: a build with older Go refuses the module.
install-tools:
	@mkdir -p .bin
	@$(CURDIR)/.bin/buf --version 2>/dev/null | grep -qxF "$(BUF_VERSION:v%=%)" || \
		GOTOOLCHAIN=$(GEN_TOOLCHAIN) GOBIN=$(CURDIR)/.bin go install github.com/bufbuild/buf/cmd/buf@$(BUF_VERSION)
	@$(CURDIR)/.bin/protoc-gen-go --version 2>/dev/null | grep -qxF "protoc-gen-go $(PROTOC_GEN_GO_VERSION)" || \
		GOTOOLCHAIN=$(GEN_TOOLCHAIN) GOBIN=$(CURDIR)/.bin go install google.golang.org/protobuf/cmd/protoc-gen-go@$(PROTOC_GEN_GO_VERSION)
	@$(CURDIR)/.bin/golangci-lint version 2>/dev/null | grep -qF "version $(GOLANGCI_LINT_VERSION:v%=%) built with $(GEN_TOOLCHAIN) " || \
		GOTOOLCHAIN=$(GEN_TOOLCHAIN) GOBIN=$(CURDIR)/.bin go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)

## proto — regenerate protobuf code
proto: install-tools
	@$(TOOL_PATH) buf generate

## proto-check — regenerate, then fail if gen/ or proto/ differs from git
proto-check: proto
	@test -z "$$(git status --porcelain -- gen proto | tee /dev/stderr)" || (echo 'proto gen dirty; run make proto' && exit 1)

## lint-proto-check — buf lint and format check
lint-proto-check: install-tools
	@$(TOOL_PATH) buf lint
	@$(TOOL_PATH) buf format -d --exit-code

## fmt — rewrite with gofmt (skip gen/)
fmt:
	@gofmt -w $$(git ls-files -co --exclude-standard '*.go' | grep -v '^gen/')

## test — unit tests
test:
	@GOTOOLCHAIN=$(GEN_TOOLCHAIN) go test ./...

## tidy-check — go mod tidy leaves go.mod and go.sum unchanged
tidy-check:
	@GOTOOLCHAIN=$(GEN_TOOLCHAIN) go mod tidy
	@git diff --exit-code -- go.mod go.sum || (echo 'go.mod dirty; run go mod tidy' && exit 1)

## lint — proto lint, fmt check, golangci-lint, whose standard set runs govet
lint: lint-proto-check
	@test -z "$$(gofmt -l $$(git ls-files -co --exclude-standard '*.go' | grep -v '^gen/') | tee /dev/stderr)"
	@GOTOOLCHAIN=$(GEN_TOOLCHAIN) $(TOOL_PATH) golangci-lint run ./...

## check — lint, tidy, proto freshness, unit tests, then library image tags
# The recipe runs after every prerequisite, even under -j, so library-version.sh reports last.
check: lint tidy-check proto-check test
	@scripts/library-version.sh

## docker-build — build the sandbox and worker images for this machine
# The sandbox image takes the repository's root as its context, for the engine it copies.
docker-build:
	@docker build -f extractpaper/sandbox.Dockerfile -t metacensus/sandbox-comparanda:local ..
	@docker build -f cmd/worker/Dockerfile -t metacensus/worker-agents-comparanda-operant:local .
