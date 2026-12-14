# Watch ExtractPaper work

About fifteen minutes.
You start the ExtractPaper Operant on the fixture paper, watch it extract, see the builder reject a draft (in step 7, or by hand in 7a when none of the Agent's drafts was rejected), and wake it with a message.

Run every command at the root of a comparanda checkout, in one terminal, unless the step says otherwise.

## Before you start

Untimed; the first build takes the longest.

| # | Step | Success |
|---|---|---|
| 0.1 | `docker pull alpine:3.25` | completes; a hang stops the whole loop |
| 0.2 | `grep -c '^ANTHROPIC_API_KEY=.' operant/dev/operant.local.env` | `1`; if not, write `ANTHROPIC_API_KEY=<your key>` to that file, which git ignores |
| 0.3 | `go version` | a `go version go1.` line |
| 0.4 | `operant() { TEMPORAL_NAMESPACE=comparanda go run github.com/metacensus/library-agents/cmd/operant@v0.0.0-20261214094243-bbc5ecc2f36c "$@"; }`, then `operant` | `usage: operant start <Name> <charter.json> ...`, once the CLI is built |
| 0.5 | `make -C operant dev`, in a terminal of its own | the workers log `polling task queue` |
| 0.6 | `make -C operant dev-reset`, in a second terminal, after 0.5's workers poll | exits 0; each leftover Operant and sandbox, and the orchestrator `sandboxes`, prints `<id> terminated`, then a fresh orchestrator starts |

## The demo

| # | Step | Success |
|---|---|---|
| 1 | `cat operant/demo/extractpaper.json` | the Charter |
| 2 | `ID=$(operant start ExtractPaper operant/demo/extractpaper.json)`, then `echo $ID` | `ExtractPaper-<YYYYMMDD-HHMMSS UTC>` |
| 3 | open `http://localhost:8233/namespaces/comparanda/workflows/<ID>`, with `<ID>` the value `echo $ID` printed | the run's Event History, newest first, where an activity row truncates its input and result until you expand it: the sandbox lease, prepare's unpack (a `Run`, `sandbox.v1.Send` rows and usually an `Output`), `agent.v1.CallModel` turns, and `sandbox.v1.Run`s carrying the Agent's commands, with filesystem rows such as `Read` and `List` between; expand a row to read the unpack or a command |
| 4 | the Event History, refreshed until it stops changing | asleep: Pending Activities 0, and a `Timer Started`, `1 day`, after the last `CallModel`, the Operant's own timer, Summary `AwaitWithTimeout`, which also starts before the first `CallModel`; a lease renewal every ten minutes adds a `LeaseRequest` sent, a `SandboxLeaseGrant` signal, a 5-minute timer cancelled when the grant arrives, and a `Sleep` timer of just under 10 minutes above it, none of them the Operant asleep |
| 5 | `POD=$(kubectl --context docker-desktop -n comparanda get pods -l app.kubernetes.io/name=sandbox -o name)`, then `echo $POD` | one `pod/sandbox-<id>` |
| 6 | `docker compose -f operant/compose.yaml exec -T temporal temporal workflow show --address localhost:7233 --namespace comparanda -w $ID --output json > /tmp/history.json`, then `ls -s /tmp/history.json` | a non-empty file |
| 7 | `jq -r '.. \| .data? \| strings \| @base64d' /tmp/history.json \| grep -c 'does not appear in any of its cited quotes'` | 0: no draft was rejected for a value missing from its quote, so do 7a · above 0: the builder rejected a draft, so expand the row whose output carries that text and the field it names, in the Agent's own `Run` or a `Gate extraction build failed:` message, then a later `Run` or `Output` whose output carries `[run_extraction_build] ok`, and skip 7a |
| 8 | `operant result $ID` | JSON: `output` with a `summary`, and `artifacts` holding the extraction file's path |
| 9 | `kubectl --context docker-desktop -n comparanda exec $POD -c sandbox -- cat <path>`, the path from step 8 | the extraction's rows, then the engine's meta line |
| 10 | `operant send $ID "Amend the summary to say which values the paper does not state."` | no other output, exit 0 |
| 11 | the Event History, refreshed until it stops changing | a `Message` signal, one or more `agent.v1.CallModel` turns and the gate's `sandbox.v1.Run` again, then asleep again, as in step 4 |
| 12 | `operant result $ID` | the same `artifacts`, its `summary` now amended |

### 7a · The seeded miss, by hand

Step 8 follows.

| # | Step | Success |
|---|---|---|
| 7a.1 | `kubectl --context docker-desktop -n comparanda exec -i $POD -c sandbox -- sh -c 'cat > /tmp/rejected.py' < operant/testdata/fixture/drafts/rejected.py` | no output |
| 7a.2 | `kubectl --context docker-desktop -n comparanda exec $POD -c sandbox -- sh -c 'cd /opt/comparanda && uv run --script scripts/extraction/run_extraction_build.py --project /workspace/project --paper-id suntrupkrueger_2023_37789340 --bundle /workspace/project/data/processed/suntrupkrueger_2023_37789340 --schema /workspace/project/schema/v001.yaml --finalize --script /tmp/rejected.py --staging-dir /tmp/rejected --out /tmp/rejected.jsonl'` | the builder rejects the draft, naming `value_not_in_quote` and `n_total`, since the letter states no arm's size and the draft asserts `n_total` 30; the Agent's extraction is untouched, and `kubectl` reports `command terminated with exit code 3` |

## After

`make -C operant dev-reset` ends the Operant and its sandbox; the loop stays up.
`make -C operant dev-down` stops it.
