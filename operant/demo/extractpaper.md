# Watch ExtractPaper work

About fifteen minutes.
You start the ExtractPaper Operant on the fixture paper, watch it extract, see the builder reject a draft (in step 6, or by hand in 6a when none of the Agent's drafts was rejected), and wake it with a message.

Run every command at the root of a comparanda checkout, in one terminal, unless the step says otherwise.

## Before you start

Untimed; the first build takes the longest.

| # | Step | Success |
|---|---|---|
| 0.1 | `docker pull alpine:3.25` | completes; a hang stops the whole loop |
| 0.2 | `go version` | a `go version go1.` line |
| 0.3 | `operant() { TEMPORAL_NAMESPACE=comparanda go run github.com/metacensus/library-agents/cmd/operant@v0.1.0 "$@"; }`, then `operant` | `usage: operant start <Name> <charter.json> ...`, once the CLI is built |
| 0.4 | `make -C operant dev`, in a terminal of its own | the workers log `polling task queue` |
| 0.5 | `make -C operant dev-reset`, in a second terminal, after 0.4's workers poll | exits 0; each leftover Operant and sandbox, and the orchestrator `sandboxes`, prints `<id> terminated`, then a fresh orchestrator starts |

## The demo

| # | Step | Success |
|---|---|---|
| 1 | `cat operant/demo/extractpaper.json` | the Charter |
| 2 | `ID=$(operant start ExtractPaper operant/demo/extractpaper.json)`, then `echo $ID` | `ExtractPaper-<YYYYMMDD-HHMMSS UTC>` |
| 3 | open `http://localhost:8233/namespaces/comparanda/workflows/<ID>`, with `<ID>` the value `echo $ID` printed | the run's Event History: the sandbox lease, prepare's unpack, `agent.v1.CallModel` turns, and `sandbox.v1.Run`s carrying the Agent's commands |
| 4 | the Event History, refreshed until a `1 day` timer follows the last `CallModel` | asleep: Pending Activities 0, and a `1 day` timer, Summary `AwaitWithTimeout`, started after the last `CallModel` |
| 5 | `POD=$(kubectl --context docker-desktop -n comparanda get pods -l app.kubernetes.io/name=sandbox -o name)`, then `echo $POD` | one `pod/sandbox-<id>` |
| 6 | `docker compose -f operant/compose.yaml exec -T temporal temporal workflow show --address localhost:7233 --namespace comparanda -w $ID --output json \| jq -r '.. \| .data? \| strings \| @base64d' \| grep -c 'does not appear in any of its cited quotes'` | 0: no draft was rejected for a value missing from its quote, so do 6a · above 0: the builder rejected a draft; skip 6a |
| 7 | `operant result $ID` | JSON: `output` with a `summary`, and `artifacts` holding the extraction file's path |
| 8 | `kubectl --context docker-desktop -n comparanda exec $POD -c sandbox -- cat <path>`, the path from step 7 | the extraction's rows, then the engine's meta line |
| 9 | `operant send $ID "Amend the summary to say which values the paper does not state."` | no other output, exit 0 |
| 10 | the Event History, refreshed until a `1 day` timer follows the last `CallModel` | a `Message` signal, one or more `agent.v1.CallModel` turns and the gate's `sandbox.v1.Run` again, then asleep again, as in step 4 |
| 11 | `operant result $ID` | the same `artifacts`, its `summary` now amended |

### 6a · The seeded miss, by hand

Step 7 follows.

| # | Step | Success |
|---|---|---|
| 6a.1 | `kubectl --context docker-desktop -n comparanda exec -i $POD -c sandbox -- sh -c 'cat > /tmp/rejected.py' < operant/testdata/fixture/drafts/rejected.py` | no output |
| 6a.2 | `kubectl --context docker-desktop -n comparanda exec $POD -c sandbox -- sh -c 'cd /opt/comparanda && uv run --script scripts/extraction/run_extraction_build.py --project /workspace/project --paper-id suntrupkrueger_2023_37789340 --bundle /workspace/project/data/processed/suntrupkrueger_2023_37789340 --schema /workspace/project/schema/v001.yaml --finalize --script /tmp/rejected.py --staging-dir /tmp/rejected --out /tmp/rejected.jsonl'` | the builder rejects the draft, naming `value_not_in_quote` and `n_total`, since the letter states no arm's size and the draft asserts `n_total` 30; the Agent's extraction is untouched, and `kubectl` reports `command terminated with exit code 3` |

## After

`make -C operant dev-reset` ends the Operant and its sandbox; the loop stays up.
`make -C operant dev-down` stops it.
