#!/bin/bash
# Fail on any library image tag or operant CLI version under operant/ that go.mod's library-agents version does not name, and on any digest still the zero placeholder.

set -euo pipefail
cd "$(dirname "$0")/.."

want=$(sed -nE 's#^[[:space:]]*(require[[:space:]]+)?github\.com/metacensus/library-agents[[:space:]]+(v[^[:space:]]+).*#\2#p' go.mod)
if [ -z "$want" ]; then
    echo "go.mod requires no github.com/metacensus/library-agents" >&2
    exit 1
fi

# Every library pin, as path:line:image:tag or path:line:module@version.
pins='metacensus/(sandbox-base|worker-agents-(sandboxes|infra|sidecar)):[A-Za-z0-9_][A-Za-z0-9_.-]*|github\.com/metacensus/library-agents/cmd/operant@[A-Za-z0-9_.-]+'
stale=$(grep -rnIoE --exclude-dir=.bin "$pins" . | grep -vE "[:@]${want//./\\.}\$" || true)
zeros=$(grep -rnIoE --exclude-dir=.bin 'sha256:0{64}' . || true)
if [ -n "$stale" ]; then
    echo "library pins differ from go.mod's library-agents $want:" >&2
    echo "$stale" >&2
fi
if [ -n "$zeros" ]; then
    echo "digests still the zero placeholder:" >&2
    echo "$zeros" >&2
fi
[ -z "$stale$zeros" ]
