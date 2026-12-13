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

## F8 A queued task's result mail reads `null`
- probe-claude finished a queued task with `READY`; the result mail to the lead read `[result from probe-claude] <task>\nnull`.
- Cause: extensions/claude/daemon.ts `report` sent a batch in parallel and mod.ts sent the done status before the result; the work loop settles on done with the result stored at that moment.

## Status after the REST build (orch-fixes/)
- F1: does not reproduce. A claude probe's queued task went claimed then done on attempt 1. The old mod's /rpc reports were the cause.
- F2: fixed. The queue handoff has no timer: orchd pushes a task to an idle agent once, the task stays that agent's until its status reports settle it or it dies, an agent holding a claim takes no second task, and a status from before the claim settles nothing.
- F3: not a bug. Lookups belong on `--read-only --out <dir>`, whose header grants the out dir; `--worktree` was the wrong flag for them.
- F4: fixed. closeHere removes a closed agent's worktree when it holds no commits ahead of its base and no changes (review.ts removeEmptyWorktreeHere).
- F5: not a bug. Tasks that build on each other's new files share a checkout.
- F6: does not reproduce. An idle claude agent took an unscoped task within seconds.
- F7: fixed by the message redesign (mail/). `orch message` is the one way to put text in front of a running agent, along any edge orchd knows: down to an agent you hold (the drive gate), up to your lead, across to a paired leading orch. `steer`, `broadcast` and `answer` are gone; a message down to an asking agent is its answer.
- F8: fixed. Root cause: the work loop pushed a task straight to the agent's link with no outbox row, so orchd refused the prompt report (`requireOwnDispatch` found no row), the run never bound to the dispatch id, and the result mail carried null. A task's prompt is now a dispatch outbox row under its attempt's dispatch id (`deliverTaskPrompt` in write.ts, `WorkOptions.deliver`), delivered as `orch dispatch` delivers. The Claude mod also sends a batch in order and the result before the done status.
- Delivery is event based: dispatch, steer, message and answer answer at once, `queued` or `sent`. `acknowledged`, `timeouts.dispatch_ack_ms` and the CLI and host waits sized to it are gone. A prompt typed into a harness still starting is retyped on its first status report.
