# P2.1 CLI parity, then P3.2 machine facts at the root
One check runs every read-only command with orch and with orch-go on one seeded ORCH_DIR and fails on any difference. Then both builds get their environment, clock, output and process runner from their roots, and a guard keeps them there.

## Lanes
| Lane | Work | Agents |
|---|---|---|
| parity | the smoke and parity check (packages/orch/test/smoke.ts) | 1 |
| go | Go parity bugs and, from wave 2, the Go P3.2 edits | 2 |
| lookup | read-only site maps for P3.2 (codebase-review/p32/) | 2 |

## Start
orch queue load codebase-review/plan/W1-parity.md --lane parity
orch queue load codebase-review/plan/W1-go.md --lane go
orch queue load codebase-review/plan/W1-lookup.md --lane lookup
orch spawn parity-1 go-1 go-2 --lane ... (one spawn per lane, tab p32)

## Checkpoint 1, after wave 1
verify: bun packages/orch/test/smoke.ts; go -C packages/orch-go test ./internal/settings/ ./internal/daemon/server/ ./tools/floatverb/; go -C packages/orch-go run ./tools/floatverb
then: the lead designs wave 2 (P3.2) from codebase-review/p32/*.md and loads W2-go.md and W2-ts.md.
