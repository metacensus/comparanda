#!/usr/bin/env bash
# The parts of the dev loop that need the host's tools; compose.yaml holds the rest.
#   up     create the namespace, write .dev/kubeconfig for the infra container, start compose on the images dev-image built
#   reset  terminate running Operants and sandboxes, delete their pods, start a fresh orchestrator
set -euo pipefail
cd "$(dirname "$0")/.."

NAMESPACE=comparanda
CONTEXT=docker-desktop
DEV_DIR=.dev

# Through the loop's own Temporal container: it cannot reach any other server.
tctl() { docker compose exec -T temporal temporal --address localhost:7233 --namespace "$NAMESPACE" "$@"; }
kc() { kubectl --context "$CONTEXT" "$@"; }

# Docker Desktop's kubeconfig names the API server as 127.0.0.1 on a port
# that changes whenever the cluster resets. A container reaches it through
# host.docker.internal, and the server's certificate also names localhost.
kubeconfig() {
  local server cluster
  server=$(kc config view --minify -o jsonpath='{.clusters[0].cluster.server}')
  cluster=$(kc config view --minify -o jsonpath='{.clusters[0].name}')
  mkdir -p "$DEV_DIR"
  rm -rf "$DEV_DIR/kubeconfig"
  kc config view --minify --flatten --raw > "$DEV_DIR/kubeconfig"
  chmod 600 "$DEV_DIR/kubeconfig"
  kubectl --kubeconfig "$DEV_DIR/kubeconfig" config set-cluster "$cluster" \
    --server "${server/127.0.0.1/host.docker.internal}" --tls-server-name localhost >/dev/null
  echo "wrote $DEV_DIR/kubeconfig: $cluster at ${server/127.0.0.1/host.docker.internal}"
}

up() {
  kc get namespace "$NAMESPACE" >/dev/null 2>&1 || kc create namespace "$NAMESPACE"
  kubeconfig
  docker compose up
}

# Terminates the orchestrator too, since editing its code leaves the old run
# stuck on a nondeterminism error, then starts a fresh one.
reset() {
  # An Operant's type is its own name, so Operants are found by their queue.
  for runs in "TaskQueue='operant'" "WorkflowType='sandbox.v1.Sandbox'" "WorkflowType='sandbox.v1.ReadWriteSandbox'" "WorkflowType='sandbox.v1.SandboxOrchestrator'"; do
    tctl workflow terminate --query "$runs AND ExecutionStatus='Running'" --reason dev-reset --yes
  done
  kc delete pod -n "$NAMESPACE" -l app.kubernetes.io/name=sandbox --ignore-not-found
  docker compose run --rm orchestrator >/dev/null
}

case "${1:-}" in
  up) up ;;
  reset) reset ;;
  *) echo "usage: $0 up | reset" >&2; exit 2 ;;
esac
