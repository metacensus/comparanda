#!/bin/bash
# Fail on any library image tag or operant CLI version under operant/ that go.mod's library-agents version does not name, on any temporalio/temporal tag that version's e2e harness does not run, and on any digest still the zero placeholder.
#
# To bump library-agents, by hand:
#   1. go get github.com/metacensus/library-agents@<tag> && go mod tidy
#   2. Run this script, and move each pin it names.
#   3. Replace the digest beside each moved image tag with the one `docker buildx imagetools inspect <image>:<tag>` prints.
#      Nothing checks that a digest belongs to its tag: this script reads no registry.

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

# A module lookup prints no Dir until the module is downloaded.
go mod download github.com/metacensus/library-agents
harness=$(go list -m -f '{{.Dir}}' github.com/metacensus/library-agents)/e2e/harness/harness.go
temporal=$(sed -nE 's/^[[:space:]]*temporalImage *= *"([^"]*)".*/\1/p' "$harness")
if [ -z "$temporal" ]; then
    echo "$harness names no temporalImage" >&2
    exit 1
fi
drift=$(grep -rnIoE --exclude-dir=.bin 'temporalio/temporal:[A-Za-z0-9_][A-Za-z0-9_.-]*' . | grep -vE ":${temporal//./\\.}\$" || true)

if [ -n "$stale" ]; then
    echo "library pins differ from go.mod's library-agents $want:" >&2
    echo "$stale" >&2
fi
if [ -n "$drift" ]; then
    echo "Temporal images differ from the library harness's $temporal:" >&2
    echo "$drift" >&2
fi
if [ -n "$zeros" ]; then
    echo "digests still the zero placeholder:" >&2
    echo "$zeros" >&2
fi
[ -z "$stale$drift$zeros" ]
