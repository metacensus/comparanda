.PHONY: help install-tools proto proto-check lint-proto-check fmt test tidy-check lint check sandbox-image docker-build test-integration kata-fc dev dev-check dev-image dev-down dev-reset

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

# Tagged per checkout, so worktrees testing at once never load each other's images.
TAG = test-$(shell printf %s '$(abspath ..)' | cksum | cut -d' ' -f1)
COMPARANDA_IMAGE = metacensus/sandbox-comparanda:$(TAG)
NODE_IMAGE = metacensus/e2e-node:$(TAG)

# The library at go.mod's version, downloaded so it has a directory, and the images its harness loads and starts.
# The sidecar is tagged go.mod's version, the rule scripts/library-version.sh holds every library image to.
# Each runs its shell once, on its first use, so targets that use none run none.
LIBRARY = $(eval LIBRARY := $$(shell GOTOOLCHAIN=$(GEN_TOOLCHAIN) go mod download github.com/metacensus/library-agents && \
	GOTOOLCHAIN=$(GEN_TOOLCHAIN) go list -m -f '{{.Dir}}' github.com/metacensus/library-agents))$(LIBRARY)
SIDECAR_IMAGE = $(eval SIDECAR_IMAGE := docker.io/metacensus/worker-agents-sidecar:$$(shell GOTOOLCHAIN=$(GEN_TOOLCHAIN) go list -m -f '{{.Version}}' github.com/metacensus/library-agents))$(SIDECAR_IMAGE)
SANDBOX_IMAGE = $(eval SANDBOX_IMAGE := $$(shell sed -n 's/^[[:space:]]*sandboxImage *= *"\([^"]*\)"/\1/p' $(LIBRARY)/lib/sandbox/v1/types.go))$(SANDBOX_IMAGE)
TEMPORAL_IMAGE = $(eval TEMPORAL_IMAGE := $$(shell sed -n 's/^[[:space:]]*temporalImage *= *"\([^"]*\)"/\1/p' $(LIBRARY)/e2e/harness/harness.go))$(TEMPORAL_IMAGE)

## sandbox-image — build the sandbox image, tagged per checkout
sandbox-image:
	@docker build -f extractpaper/sandbox.Dockerfile -t $(COMPARANDA_IMAGE) ..

## docker-build — build the sandbox and worker images for this machine
docker-build: COMPARANDA_IMAGE = metacensus/sandbox-comparanda:local
docker-build: sandbox-image
	@docker build -f cmd/worker/Dockerfile -t metacensus/worker-agents-comparanda-operant:local .

## test-integration — the e2e tests, on the library's published images at go.mod's version
# The harness runs the workers in-process, so only the sandbox image is built.
test-integration: sandbox-image
	@test -n "$(SANDBOX_IMAGE)" -a -n "$(TEMPORAL_IMAGE)" || (echo 'could not read the harness images from $(LIBRARY)' && exit 1)
	@for image in $(SIDECAR_IMAGE) $(SANDBOX_IMAGE) $(TEMPORAL_IMAGE); do docker pull $$image || exit 1; done
	@docker build -t $(NODE_IMAGE) $(LIBRARY)/e2e/harness
	@SIDECAR_IMAGE=$(SIDECAR_IMAGE) SANDBOX_IMAGE=$(SANDBOX_IMAGE) NODE_IMAGE=$(NODE_IMAGE) COMPARANDA_IMAGE=$(COMPARANDA_IMAGE) \
		GOTOOLCHAIN=$(GEN_TOOLCHAIN) go test -tags=integration -count=1 -timeout 15m ./...

## kata-fc — the library's Kata and kata-pool, under sudo, so test-integration runs kata-fc pods on this Linux host with KVM
kata-fc:
	@$(MAKE) -C $(LIBRARY) kata-fc

# The images the dev loop's sandboxes run, as dev/sandboxes.env names them.
DEV_COMPARANDA_IMAGE = $(shell sed -n 's/^SANDBOX_TYPE_COMPARANDA_IMAGE=//p' dev/sandboxes.env)
DEV_SIDECAR_IMAGE = $(shell sed -n 's/^SANDBOX_SIDECAR_IMAGE=//p' dev/sandboxes.env)

## dev — check the machine and build the images, then run the dev loop on Docker Desktop's Kubernetes; Ctrl-C stops it
dev: dev-check dev-image
	@./scripts/dev.sh up

.NOTPARALLEL: dev

## dev-check — refuse to start when the machine cannot run the loop
dev-check:
	@docker info >/dev/null 2>&1 || (echo 'Docker is not running; start Docker Desktop' && exit 1)
	@v=$$(docker compose version --short 2>/dev/null) && printf '%s\n' 2.24.0 "$${v#v}" | sort -V -C || (echo 'docker compose 2.24 or later is not available; update Docker Desktop' && exit 1)
	@kubectl --context docker-desktop get nodes >/dev/null 2>&1 || (echo 'the docker-desktop cluster is not reachable; enable Kubernetes in Docker Desktop' && exit 1)
	@docker exec desktop-control-plane true >/dev/null 2>&1 || (echo 'the cluster node is not the desktop-control-plane container, which dev-image loads images into; choose the kind cluster in Docker Desktop' && exit 1)
	@grep -q '^ANTHROPIC_API_KEY=.' dev/operant.local.env 2>/dev/null || (echo 'operant/dev/operant.local.env holds no key; write ANTHROPIC_API_KEY=<your key> to it (git-ignored)' && exit 1)
	@command -v jq >/dev/null || (echo 'jq is not installed, and dev-reset reads workflow ids with it; install jq' && exit 1)
	@busy="$$(lsof -nP -iTCP:7233 -iTCP:8233 -sTCP:LISTEN 2>/dev/null | awk 'NR>1 && $$1 != "com.docke" {print $$1 "(" $$2 ")"}' | sort -u | tr '\n' ' ')"; \
		busy="$$busy$$(docker ps --filter publish=7233 --filter publish=8233 --format '{{.Names}} {{.Label "com.docker.compose.project"}}' | awk '$$2 != "comparanda" {print $$1}' | sort -u | tr '\n' ' ')"; \
		test -z "$$busy" || (echo "ports 7233/8233 are held by $$busy; stop it, since the loop runs its own Temporal" && exit 1)

## dev-image — build the sandbox and worker images, load the sandbox image into the cluster node, prove a pod can run the sidecar
# The sandbox image takes the repository's root as its context, for the engine it copies.
dev-image:
	@docker build -f extractpaper/sandbox.Dockerfile -t $(DEV_COMPARANDA_IMAGE) ..
	@docker compose build operant
	@docker save $(DEV_COMPARANDA_IMAGE) | docker exec -i desktop-control-plane ctr -n k8s.io images import - >/dev/null
	@kubectl --context docker-desktop delete pod sidecar-smoke --ignore-not-found --wait >/dev/null && \
		kubectl --context docker-desktop run sidecar-smoke --restart=Never --image $(DEV_SIDECAR_IMAGE) --command -- true >/dev/null && \
		kubectl --context docker-desktop wait --for=jsonpath='{.status.phase}'=Succeeded pod/sidecar-smoke --timeout=120s >/dev/null \
		|| { kubectl --context docker-desktop describe pod sidecar-smoke | tail -5; exit 1; }
	@kubectl --context docker-desktop delete pod sidecar-smoke --wait=false >/dev/null
	@echo '$(DEV_SIDECAR_IMAGE) runs in the cluster'

## dev-down — stop the containers; Temporal's state stays in its volume
dev-down:
	@docker compose down

## dev-reset — terminate running Operants and sandboxes and delete their pods
dev-reset:
	@./scripts/dev.sh reset
