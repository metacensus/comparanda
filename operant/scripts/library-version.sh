#!/bin/bash
# A library bump moves go.mod, the library's image tags and its operant CLI together: fail on any tag or `go run` version under operant/ that go.mod's library-agents version does not name, and on any digest still the zero placeholder.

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
zeros=$(grep -rnIoE --exclude-dir=.bin 'sha256:0{64}' . || true)
if [ -n "$stale" ]; then
    echo "library image tags differ from go.mod's library-agents $want:" >&2
    echo "$stale" >&2
fi
if [ -n "$zeros" ]; then
    echo "digests still the zero placeholder:" >&2
    echo "$zeros" >&2
fi

# Every go run of the library's operant CLI, as path:line:module@version.
cli='github\.com/metacensus/library-agents/cmd/operant@[A-Za-z0-9_.-]+'
clis=$(grep -rnIoE --exclude-dir=.bin "$cli" . | grep -vE "@${want//./\\.}\$" || true)
if [ -n "$clis" ]; then
    echo "library-agents/cmd/operant versions differ from go.mod's library-agents $want:" >&2
    echo "$clis" >&2
fi
[ -z "$stale$zeros$clis" ]
