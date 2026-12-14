#!/bin/bash
# A library bump moves go.mod and the library's image tags together: fail on any tag under operant/ that go.mod's library-agents version does not name.

set -euo pipefail
cd "$(dirname "$0")/.."

want=$(sed -nE 's#^[[:space:]]*(require[[:space:]]+)?github\.com/metacensus/library-agents[[:space:]]+(v[^[:space:]]+).*#\2#p' go.mod)
if [ -z "$want" ]; then
    echo "go.mod requires no github.com/metacensus/library-agents" >&2
    exit 1
fi

# Every library image named with a tag, as path:line:image:tag.
images='metacensus/(sandbox-base|worker-agents-(sandboxes|infra|sidecar)):[A-Za-z0-9_][A-Za-z0-9_.-]*'
stale=$(grep -rnIoE --exclude-dir=.bin "$images" . | grep -vE ":${want//./\\.}\$" || true)
if [ -n "$stale" ]; then
    echo "library image tags differ from go.mod's library-agents $want:" >&2
    echo "$stale" >&2
    exit 1
fi

# Every go run of the library's operant CLI, as path:line:module@version.
cli='github\.com/metacensus/library-agents/cmd/operant@[A-Za-z0-9_.-]+'
stale=$(grep -rnIoE --exclude-dir=.bin "$cli" . | grep -vE "@${want//./\\.}\$" || true)
if [ -n "$stale" ]; then
    echo "library-agents/cmd/operant versions differ from go.mod's library-agents $want:" >&2
    echo "$stale" >&2
    exit 1
fi
