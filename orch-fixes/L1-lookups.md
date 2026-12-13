Read first: rest-api/orch-failures.md (the failure each lookup maps). Code is under packages/orch/src and packages/orch/extensions. Answer from the code only, with file:line for every claim. Write your one report file and nothing else.

## L1 F1 and F2: why a claude agent never acknowledges a queued task, and why a failed task is retried
Questions:
1. Where is the error `agent did not acknowledge working` raised (file:line)? What event or status must arrive, within what time (which setting), for a claimed task to count as acknowledged?
2. How does a queued task reach an agent: the call chain from the work loop's claim to the delivery the harness receives (file:line per step).
3. What does extensions/claude/mod.ts report when it takes a `dispatch` delivery: which methods, in which order, with which status state? Compare with what extensions/pi reports for the same delivery. Name the exact difference that leaves the queue waiting.
4. When a task is marked failed after the ack timeout, what happens to the delivery already sent: is it withdrawn, and what retries it on another agent (file:line)?
Answer shape: one section per question, file:line evidence, then "Root cause:" in two sentences, then "Fix:" naming each file and the change.
Write: orch-fixes/findings/L1.md
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## L2 F6: why idle agents stay idle while tasks wait, and why take-on refuses
Questions:
1. The work loop's pick: file:line of the code that matches a queued task to an idle agent. List every condition an agent must meet (state, lane, scope, holder, space, harness).
2. For an agent spawned with no `--lane` and a task loaded with no lane, which condition fails? Show the comparison.
3. Where is `task is not unrunnable` raised (file:line), what states does take-on accept, and why does a plain `queued` task fail it?
4. An agent whose `orch status` row says `done` while the queue lists a task `claimed` by it: which state does the work loop read for idleness, and does `done` count as idle?
Answer shape: one section per question, file:line evidence, then "Root cause:" and "Fix:" naming each file and the change.
Write: orch-fixes/findings/L2.md
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## L3 F4: `orch close` leaves a worktree agent's worktree and branch
Questions:
1. The close path: from the `close` command to the server handler that ends the agent (file:line per step).
2. Where `orch review approve` removes a worktree and its branch (file:line), and the function that does the removal.
3. What the store records about an agent's worktree (table, columns, file:line), and whether close can tell that a branch has no commits ahead of its base.
4. Every other place that removes a worktree today.
Answer shape: one section per question, file:line evidence, then "Fix:" naming each file and the change so close removes a worktree with nothing ahead of its base and keeps one with commits.
Write: orch-fixes/findings/L3.md
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## L4 F3 and F7: worktree agents cannot write the lead's report file; message cannot reach a worker
Questions:
1. The text that tells a worktree agent to work only inside its worktree: file:line, and the exact wording.
2. How `--out <dir>` reaches an agent today (spawn flag to the grant or instruction it gets), and whether a worktree agent's `--out` resolves inside or outside its worktree.
3. Where `orch message` resolves its target and raises `No leading orch you are paired with is live.` (file:line). What would a worker target need: the delivery kind that adds text to an agent without interrupting its turn, if one exists (bridge message actions).
Answer shape: one section per question, file:line evidence, then "Fix:" for F3 and for F7, naming each file and the change.
Write: orch-fixes/findings/L4.md
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
