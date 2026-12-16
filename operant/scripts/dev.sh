#!/usr/bin/env bash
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
  (umask 077 && kc config view --minify --flatten --raw > "$DEV_DIR/kubeconfig")
  kubectl --kubeconfig "$DEV_DIR/kubeconfig" config set-cluster "$cluster" \
    --server "${server/127.0.0.1/host.docker.internal}" --tls-server-name localhost >/dev/null
  echo "wrote $DEV_DIR/kubeconfig: $cluster at ${server/127.0.0.1/host.docker.internal}"
}

up() {
  kc get namespace "$NAMESPACE" >/dev/null 2>&1 || kc create namespace "$NAMESPACE"
  kubeconfig
  docker compose up
}

# The orchestrator too: a library bump leaves its old run on a nondeterminism error.
reset() {
  local runs ids id out
  # An Operant's type is its own name, so Operants are found by their queue.
  for runs in "TaskQueue='operant'" "WorkflowType='sandbox.v1.Sandbox'" "WorkflowType='sandbox.v1.ReadWriteSandbox'" "WorkflowType='sandbox.v1.SandboxOrchestrator'"; do
    # One at a time: a terminate by query starts a batch operation, and the
    # server refuses a batch while another runs.
    ids=$(tctl workflow list --query "$runs AND ExecutionStatus='Running'" --output jsonl | jq -r .execution.workflowId)
    for id in $ids; do
      if out=$(tctl workflow terminate --workflow-id "$id" --reason dev-reset 2>&1); then
        echo "$id terminated"
      elif [[ $out != *"workflow execution already completed"* ]]; then
        echo "$out" >&2
        return 1
      fi
    done
  done
  kc delete pod -n "$NAMESPACE" -l app.kubernetes.io/name=sandbox --ignore-not-found
  docker compose run --rm orchestrator >/dev/null
  echo "sandboxes started"
}

case "${1:-}" in
  up) up ;;
  reset) reset ;;
  *) echo "usage: $0 up | reset" >&2; exit 2 ;;
esac
