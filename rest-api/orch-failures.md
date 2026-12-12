# orch failures seen while running the rest-api job

Each entry: what happened, the evidence, and what orch should have done. Fix these in orch later.

## F1 The queue never acknowledges a claude-harness agent
- Spawned haiku-1..4 with `--harness claude --model haiku --lane haiku --worktree`; loaded 4 tasks into lane haiku.
- `orch queue list`: task e1f42976 `failed`, attempts 2, error `agent did not acknowledge working`; task 8b4aef7a `claimed` by the same agent, attempts 2. Two lane tasks went to haiku-1 and none to haiku-2..4.
- `orch status` showed all four haiku agents `idle` while `orch peek haiku-1` showed it working (thinking, 1m49s).
- Expected: the claude bridge reports `working` when it takes a dispatch; the queue spreads lane tasks over the lane's idle agents.
- Workaround: cancelled the queued copies and sent them with `orch dispatch`, which delivered.

## F2 A failed lane task was still done by the agent, and then dispatched again
- haiku-1 wrote both methods-1.md and methods-2.md, though the queue marked the first `failed`. The lead re-dispatched the same section to haiku-2, so two agents did one task.
- Expected: a task the agent is doing is not marked failed and retried; a retry goes only to an agent that never received it.

## F3 Worktree agents refuse to write outside their worktree
- Every luna agent (`--worktree`) stopped and asked, because orch's worktree instructions say to work only inside the worktree while the task named an absolute findings path in the main checkout.
- luna-2 asked the same question twice after it had been answered.
- Expected: a lookup has a way to write its one report file where the lead reads it, e.g. `--out <dir>` honoured for worktree agents, or the report delivered through `orch result`.

## F4 `orch close` leaves a worktree agent's worktree and branch behind
- `orch close luna-4` (spawned with `--worktree`, no commits) closed the agent; `.orch-worktrees/luna-4` and branch `orch/luna-4` stayed. Only `orch review approve` removes a worktree, and it needs commits to list the agent.
- Expected: closing a worktree agent with nothing ahead of its base removes its worktree and branch.

## F5 Worktree agents cannot build on each other within one wave
- R2 in luna-3's worktree reported `blocked: ENOENT: routes.ts and route-table.ts do not exist in this worktree`: R1 writes routes.ts on luna-1's branch. A plan with tasks that state the shape of another task's new file only works in a shared checkout.

## F6 The queue leaves idle agents idle while tasks wait
- Agents spawned with no lane, in the shared checkout. `orch status`: route-test (pi, luna) `done`, desc-caller and desc-enums (claude, haiku) `done`. `orch queue list` at the same moment: two tasks `queued`, unassigned, for over a minute.
- desc-reports (claude) shows `done` while the queue lists task 8cf00f70 as `claimed` by it: the claim never reached the agent, or its start was never acknowledged (see F1).
- Workaround: `orch queue take-on <id> --agent <name>`.
- Expected: an idle agent in scope takes the next queued task within one work tick.
- take-on refused both waiting tasks with `task is not unrunnable`; cancelled them and used `orch dispatch`.

## F7 `orch message` cannot reach a worker
- `orch message envelope-cut ...` answered `No leading orch you are paired with is live.`: message only reaches orchestrators. A lead must use `orch steer` to send a worker a note, which interrupts its turn.
