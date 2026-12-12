# REST lookup, L1 methods (1 of 2)

Source: `packages/orch/src/protocol/methods.ts` (RPC_PARAMS, RPC_RESULTS), `packages/orch/src/daemon/server/handlers/table.ts`, `packages/orch/src/daemon/server/rpc.ts`, streams from `RPC_STREAMS` in `packages/orch/src/protocol/lines.ts:45`.

`gov` means the GOVERNANCE fields: `caller`, `actor`, `actorSpace`, `actorIsOperator`, `steal`, `crossSpace`. Every `gov` method takes them all, all optional.

`harness extension` covers `packages/orch/extensions/*` and `packages/orch/src/agent/daemon-client.ts`, the agent-side client that a harness bridge runs.

## Table

method | does | reads or changes state | resource noun | params that name the resource | other params | result | streams | callers | who calls it
--- | --- | --- | --- | --- | --- | --- | --- | --- | ---
abort | Cancels an agent's current turn wherever it runs. A kill verb, never lease-gated. | changes | agent | target | gov | ABORTED | no | `packages/orch/src/commands/lifecycle/close.ts:129` | cli
ack | Marks one outbox delivery as acknowledged. | changes | agent | id (a delivery id, so no agent key is named) | none | OK | no | `packages/orch/extensions/claude/mod.ts:169`; `packages/orch/src/agent/daemon-client.ts:232` (from `agent/presence.ts:329`) | harness extension
admit-model | Admits a model on a harness by orch policy and orchd's catalogue, and returns the spec the model runs as. | reads | agent | agent (null for a launch) | harness, model | `{model, takesModel}` | no | `packages/orch/src/commands/spawn/models.ts:19` | cli
adopt | Records agents found in panes, named or all, as the caller's leases. | changes | agent | targets (array), or all | gov | `{results: LEASE_RESULT + adopted per target}` | no | `packages/orch/src/commands/lease.ts:49` | cli
adopt-agent | Records an agent orch did not spawn, found in a pane on this machine, as the caller's. orchd reads the pane's process. | changes | agent | backendId, handle (no agent key; it creates one) | registration fields (SPAWN_REGISTRATION minus process, placed, project), gov | OK | no | `packages/orch/src/commands/control.ts:275` | cli
agent-closed | Ends an agent where it runs and records the ending. | changes | agent | key | gov | `{outcome: SIGNAL_OUTCOME}` | no | `packages/orch/src/commands/lifecycle/close.ts:26`; `packages/orch/src/setup/smoke.ts:42` | cli
agent-pane | Works an agent's pane where it runs: a group read, or a pane action. | changes (a group read reads) | agent | target | action (PANE_ACTION), gov | PANE_OUTCOME | no | `packages/orch/src/commands/panes.ts:90`; `packages/orch/src/commands/lifecycle/rename.ts:94` | cli
agent-read | Reads an agent's result, tail, or session, here or over its host's link. | reads | agent | key | caller, read (AGENT_READ: result, tail with lines, or session) | `{host, reading: AGENT_READING}` | no | `packages/orch/src/commands/agent-read.ts:14`; `packages/orch/extensions/pi/seat/source.ts:74` | cli; harness extension
agent-status | Reads one agent's status row. | reads | agent | target | none | `{status: AGENT_STATUS_ROW or null}` | no | `packages/orch/src/commands/control.ts:240`; `packages/orch/extensions/pi/seat/source.ts:38` | cli; harness extension
agent-wait | Holds until an agent reports a given state or the timeout passes, wherever it runs. | reads (blocks) | agent | target | caller, status (AGENT_STATE), timeoutMs | WAITED | no | `packages/orch/src/commands/lifecycle/index.ts:30` | cli
agent-worktree | Lands an agent's branch on its base, or removes its worktree, on the host the worktree is on. | changes | agent (the review item is keyed by agent key) | key | action (land or remove), gov | WORKTREE_ACTED | no | `packages/orch/src/commands/review.ts:56`; `packages/orch/src/commands/review.ts:60` | cli
answer | Sends an answer to the question an agent is asking. | changes | agent | target | text, questionId, gov | ACCEPTED | no | `packages/orch/src/commands/control.ts:207`; `packages/web/src/server/orch.ts:115` | cli; web
attach | Binds this connection's delivery link for an agent key, then reports its open outbox count. | changes (connection link); reads outbox | agent | key | none | `{attached: true, open: number}` | yes | `packages/orch/src/agent/daemon-client.ts:137`; `packages/orch/extensions/claude/mod.ts:199` | harness extension
attach-screen | Streams an agent's screen on this connection, here or relayed over the host link. Snapshot first. | reads (streams the screen; holds the connection) | screen | key (an agent key) | caller, cols, rows | `{host, linked}` | yes | `packages/orch/src/commands/attach.ts:93` | cli
await-answer | Long poll for one agent question: answered, dropped, or pending. | reads (waits up to waitMs) | question | agentId, questionId | waitMs | union on state: answered `{answer, optionId}`, dropped, or pending | no | `packages/orch/extensions/claude/daemon.ts:120` | harness extension
await-pushes | Long poll for a session: the first monitor lines of its watch and the first deliveries to its attached agent, or none once waitMs passes. | reads (waits; drains the connection's deliveries) | session | watch.caller, attach.key | watch.place, waitMs | `{place, deliveries: BRIDGE_DELIVERY[], monitor: MONITOR_ENTRY[]}` | no | none in `packages/orch/src`, `packages/orch/extensions`, or `packages/web/src` | none found
capacity | Reports fleet capacity, narrowed to a pack root or pack space when given. | reads | orch | none (packRootId and packSpace narrow the view) | packRootId, packSpace | FLEET_CAPACITY | no | `packages/orch/src/commands/status/index.ts:16` | cli
catalogue-refresh | Forgets stored model catalogues on a host and asks its harnesses again. | changes | host | host (null means this machine) | none | OK | no | `packages/orch/src/commands/settings.ts:220`; `packages/orch/src/commands/setup.ts:105`; `packages/orch/src/daemon/server/handlers/harness.ts:43` (orchd forwards to a linked host) | cli; orchd itself
claim-identity | Binds this connection to a session's agent identity. rpc.ts answers it. | changes (connection identity) | session | id, sessionToken | none | `{id}` | no | `packages/orch/src/agent/daemon-client.ts:157` | harness extension
clean | Sweeps the store of stale rows and orphan worktrees. `all` also discards work an orphan still holds. | changes | daemon | none | all, worktreesIn, gov | `{malformed, closed, reaped, removed, liveHolders, worktrees}` | no | `packages/orch/src/commands/clean.ts:83` | cli
clear-session | Gives an agent a clean session where it runs, and answers once it is back. | changes | agent | target | gov | OK | no | `packages/orch/src/commands/lifecycle/reset.ts:24`; `packages/web/src/server/orch.ts:127` | cli; web
close-targets | Plans which agents a close would end, and any refusal. Preview only. | reads | agent | targets (array) | caller, all | `{targets: CLOSE_TARGET[], refusal}` | no | `packages/orch/src/commands/lifecycle/close.ts:99`; `packages/orch/src/commands/lifecycle/close.ts:113` | cli
command-lock | Asks whether a command may run now: run, wait, or gave-up. Takes the lock on run. | changes | daemon (no list noun fits a command lock; closest used) | none (agent is nullable, cwd and pid are the caller's) | command, cwd, pid, agent, held, waitingSince | union on verdict: run `{patterns}`, wait `{pattern, holder, since}`, or gave-up `{pattern, holder, waitedMs}` | no | `packages/orch/src/commands/lock.ts:24` | cli
command-unlock | Releases the command locks held by a pid. | changes | daemon (no list noun fits; closest used) | pid | none | OK | no | `packages/orch/src/commands/lock.ts:67` | cli
control-outcome | Records the outcome of a control command an agent's harness applied, such as a model change. | changes | agent | key | id, command, requested, applied, error | OK | no | `packages/orch/src/agent/daemon-client.ts:237`; `packages/orch/extensions/claude/mod.ts:164` | harness extension
council-close | Closes a council and every member still running. | changes | council | name, cwd | gov | `{closed: string[]}` | no | `packages/orch/src/commands/council.ts:148` | cli
council-convene | Launches each member read-only, in its own directory under the council's, and records the council. | changes | council | name, cwd | members (TILE_AGENT array), form, plexer, tab, space, gov | union on outcome: ENVIRONMENT_ANSWER, or convened `{directory, scale, spawned: SPAWNED}` | no | `packages/orch/src/commands/council.ts:73` | cli
council-round | Sends a council's next round onto each sitting member's conversation. | changes | council | name, cwd | subject, gov | `{round, stop, deliveries, refused}` | no | `packages/orch/src/commands/council.ts:38` | cli
council-scores | Lists every review of a council, with the model and cost of each run behind it. | reads | council | name, cwd | none | `{name, directory, scale, stop, stopped, closedAt, members, reviews: COUNCIL_REVIEW[]}` | no | `packages/orch/src/commands/council.ts:141` | cli
council-steer | Sends one instruction to every member still writing a council's current round. | changes | council | name, cwd | text | `{round, deliveries, refused, finished}` | no | `packages/orch/src/commands/council.ts:92` | cli
daemon-status | Reports orchd's pid, start time, uptime, code hash, socket, subsystem states, and held PTY count. | reads | daemon | none | none | `{pid, startedAt, uptimeSec, codeHash, socket, tcpEndpoint, subsystems, held}` | no | `packages/orch/src/commands/daemon.ts:43`; `packages/web/src/server/orch.ts:53`; `packages/orch/src/hosts/link.ts:197` (asks a linked host) | cli; web; orchd itself
detach | Releases this caller's lease on an agent. | changes | agent | target | gov, steal | `LEASE_RESULT + {released}` | no | `packages/orch/src/commands/lease.ts:25` | cli
dispatch | Queues a prompt to an agent, delivered on its link. | changes | agent | target | text, worker (WORKER_REQUEST, optional), gov | ACCEPTED | no | `packages/orch/src/commands/control.ts:252` (in dispatchToAgent); `packages/web/src/server/orch.ts:89` | cli; web

## Notes

Handlers, from `handlers/table.ts` unless marked otherwise. All paths are under `packages/orch/src/daemon/server/`.

- abort: table.ts:166, `drive.ts` abortAnywhere
- ack: table.ts:261, `outbox.ts` ackOutboxRow
- admit-model: table.ts:216, `spawn/models.ts` admitModelFor
- adopt: table.ts:174, `handlers/lease.ts` adopt
- adopt-agent: table.ts:172, `handlers/adopt.ts`
- agent-closed: table.ts:167, `handlers/drive.ts` closeAnywhere
- agent-pane: table.ts:195, `handlers/pane.ts` paneAnywhere
- agent-read: table.ts:194, `handlers/host.ts` readAgentAnywhere
- agent-status: table.ts:244, `handlers/fleet.ts` agentStatusOf
- agent-wait: table.ts:196, `handlers/wait.ts` waitAnywhere
- agent-worktree: table.ts:199, `handlers/review.ts` agentWorktree
- answer: table.ts:260, `handlers/write.ts` answer
- attach: table.ts:146 answers `{attached, open}`. rpc.ts:142 `attachRequest` binds the delivery link before the handler runs.
- attach-screen: `handlers/screen.ts:85`, spread in at table.ts:219
- await-answer: table.ts:257, `handlers/lifecycle.ts:330` awaitAnswer
- await-pushes: rpc.ts:267 `awaitPushesRequest`. Not in table.ts.
- capacity: table.ts:241, `handlers/fleet.ts` capacityOf
- catalogue-refresh: table.ts:215, `handlers/harness.ts` refreshCatalogues
- claim-identity: rpc.ts:397 answers it. It calls `session-registry.ts` claimIdentity.
- clean: table.ts:239, `handlers/clean.ts` cleanStore
- clear-session: table.ts:165, `handlers/lifecycle.ts` clearSession
- close-targets: table.ts:249, `handlers/close.ts` closeTargets
- command-lock: table.ts:142, `handlers/command-lock.ts` lockCommand
- command-unlock: table.ts:143, `handlers/command-lock.ts` unlockCommand
- control-outcome: table.ts:262, `control-outcomes.ts` recordControlOutcome
- council-close: table.ts:160, `council.ts` closeCouncilNamed
- council-convene: table.ts:157, `council.ts` conveneCouncil
- council-round: table.ts:158, `council.ts` councilRound
- council-scores: table.ts:161, `council.ts` councilScores
- council-steer: table.ts:159, `council.ts` councilSteer
- daemon-status: table.ts:93, answered inline
- detach: table.ts:173, `handlers/lease.ts` detach
- dispatch: table.ts:150, `handlers/write.ts` dispatch

Streams. Per `RPC_STREAMS`, only `attach` (DELIVERY_LINE) and `attach-screen` (SCREEN_LINE) stream in this list. `await-pushes` does not stream. It is one long-poll reply.

Callers that do not match the brief's scope. `packages/orch-go/internal/orchd/orchd.gen.go` is a generated Go client that names `await-pushes`. It is not counted as a caller above.

A row the lead should check:
- `await-pushes` has no caller in src, extensions, or web. The claude extension's `/next` poll sends `watch` and `attach` (`packages/orch/extensions/claude/mod.ts:198-199`), not `await-pushes`.

Nouns outside the list. `command-lock` and `command-unlock` have no matching noun. Both are marked `daemon` as the closest fit.
