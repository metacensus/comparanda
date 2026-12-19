#!/bin/bash
# Fail on any pin under operant/ that go.mod's library-agents version does not name, and on any digest still the zero placeholder.
# $1 is the Temporal image that version's e2e harness runs; `make check` passes it.

set -euo pipefail
cd "$(dirname "$0")/.."
temporal=${1:?pass the Temporal image the library harness runs}

want=$(sed -nE 's#^[[:space:]]*(require[[:space:]]+)?github\.com/metacensus/library-agents[[:space:]]+(v[^[:space:]]+).*#\2#p' go.mod)
if [ -z "$want" ]; then
    echo "go.mod requires no github.com/metacensus/library-agents" >&2
    exit 1
fi

# Every library pin, as path:line:image:tag or path:line:module@version.
pins='metacensus/(sandbox-base|worker-agents-(sandboxes|infra|sidecar)):[A-Za-z0-9_][A-Za-z0-9_.-]*|github\.com/metacensus/library-agents/cmd/operant@[A-Za-z0-9_.-]+'
stale=$(grep -rnIoE --exclude-dir=.bin "$pins" . | grep -vE "[:@]${want//./\\.}\$" || true)
# In a bump, a digest is the top-level Digest: line of `docker buildx imagetools inspect <image>:<tag>`, not a platform's.
# Nothing checks that it is fresh.
zeros=$(grep -rnIoE --exclude-dir=.bin 'sha256:0{64}' . || true)
compose=$(sed -n 's/^x-temporal-image: &temporal-image //p' compose.yaml)

if [ -n "$stale" ]; then
    echo "library pins differ from go.mod's library-agents $want:" >&2
    echo "$stale" >&2
fi
if [ "$compose" != "$temporal" ]; then
    echo "compose.yaml's x-temporal-image is '$compose', and the library harness runs '$temporal'" >&2
fi
if [ -n "$zeros" ]; then
    echo "digests still the zero placeholder:" >&2
    echo "$zeros" >&2
fi
[ -z "$stale$zeros" ] && [ "$compose" = "$temporal" ]
