# Invariants mined from test slice tests-3

Slice: lines 243 to 358 of `ls packages/orch/test/*.test.ts`, from presence-dirs-are-reaped-not-migrated.test.ts through worktree-repository.test.ts. Read-only. Sections were drafted from the test files and their imports. Names come from those files. Four slice sub-reports (276-299, 300-319, 320-339, 340-358) were merged in, and the 243-275 sections come from direct reading.

## I-tests-3-1 A task's state is derived from its latest attempt and its cancellation, never stored
Statement: `tasks` has no `state` column. The `task_states` view, read by `taskState` and `listTasks`, derives state from `task_cancellations` and from the attempt with the highest `since`. A cancellation row gives `cancelled`. Otherwise, a task that is unclaimable with its scope gone is `unrunnable`. Unclaimable means no attempt, an open attempt, or outcome `failed`. Otherwise no attempt gives `queued`, an open attempt (`until IS NULL`) gives `claimed`, and a closed attempt gives its `outcome`. A scope is gone when its `scope_agent_id` has an `agent_endings` row, when no agent with `root_agent_id = scope_pack_id` is still running, or, for `scope_space_id`, when no running agent's pack holds an open `pack_intakes` row for that space.
Kind: state-machine
Tested by: store-rebuild-schema.test.ts "task_states derives queued claimed and outcomes"; store-task-rows.test.ts "task state precedence covers queued, claimed, failed, done and cancelled"; store-queue.test.ts "state is derived from attempts rather than stored on tasks", "agent-scoped tasks become unrunnable when their agent ends", "completed tasks stay done after their scope agent ends", "a dead orch does not make a pack task unrunnable while a member lives", "pack-scoped tasks become unrunnable when every pack member ends"; queue.test.ts "Cq1: a pack drains its queue with its orch dead and no lease in force"; queue-reaping.test.ts "unrunnable is about who is alive now — a new pack member makes it claimable again"
Code under test: packages/orch/src/db/schema.ts (taskStates), packages/orch/src/store/task-rows.ts, packages/orch/src/queue.ts
Domain: state in {queued, claimed, done, failed, cancelled, unrunnable}; outcome in {NULL, done, failed}; scope in {scopeAgentId, scopePackId, scopeSpaceId}
Model:
- no attempt, no cancellation -> queued
- open attempt -> claimed
- closed attempt, outcome done -> done
- closed attempt, outcome failed, error "bad" -> failed
- cancellation row, with or without an attempt -> cancelled
- agent-scoped task, no attempt, scope agent has agent_endings -> unrunnable
- agent-scoped task done, then scope agent ends -> done
- pack task, root "a" ended, member "b" (spawnedBy a) alive -> queued
- pack task, only member "a" ended -> unrunnable

## I-tests-3-2 Each interval table and the task-attempt and lease tables allow at most one open row per key
Statement: every interval table has a partial unique index `WHERE until IS NULL`, so a second open row for one key is rejected. The covered tables are host_plexers, agent_processes, agent_hosts, agent_handles, agent_spaces, agent_tunings, agent_forms, agent_leases, space_plexers, pack_plexers, pack_intakes and task_attempts. The index names are one_install, one_live_process, one_agent_host, one_handle, one_space, one_tuning, one_form, one_lease, one_space_home, one_pack_home, one_intake and one_open_attempt. Two connections claiming one task race, one wins, and the other fails with "UNIQUE constraint failed: task_attempts.task_id".
Kind: structural
Tested by: store-rebuild-schema.test.ts "all twelve partial unique indexes allow only one open row", "allows one open attempt only", "enforces lease checks and one lease"; store-interval-rows.test.ts "only one open interval is allowed"; store-task-rows.test.ts "two concurrent claims have one winner and one index violation", "intakes are half-open history and duplicate open intake is rejected"; store-lease-rows.test.ts "a second open lease is rejected" (throws "one_lease")
Code under test: packages/orch/src/db/schema.ts, packages/orch/src/store/interval-rows.ts, packages/orch/src/store/lease-rows.ts, packages/orch/src/store/task-rows.ts
Domain: the twelve tables above

## I-tests-3-3 Setting a new interval closes the predecessor at the successor's `since`, atomically, leaving gapless half-open history
Statement: `recordProcess`, `setSpace`, `setTuning`, `setHandle`, `setForm`, and the lease operations `handoffLease` and `adoptLease` close the open row with `until` set to the new `since` and insert the successor in the same step. Adjacent intervals are legal. If the successor insert fails, the predecessor's close is rolled back and the predecessor stays open. `clearSpace` and `endProcess` close without opening anything.
Kind: state-machine
Tested by: store-interval-rows.test.ts "half-open adjacency is legal", "clearSpace closes without opening", "form changes keep interval history and agents without forms have none", "process restart history closes at the successor since", "space move history closes at the successor since", "tuning change history closes at the successor since", "handle history preserves each renumbered handle", "process wrapper rolls back predecessor close when successor fails", "space wrapper rolls back predecessor close when successor fails"; store-lease-rows.test.ts "handoff rolls back close when successor insert fails"
Code under test: packages/orch/src/store/interval-rows.ts, packages/orch/src/store/lease-rows.ts
Domain: tables agent_processes, agent_spaces, agent_tunings, agent_handles, agent_forms, agent_leases
Model:
- setForm 1000 acp, then setForm 2000 tui -> [{since 1000, until 2000, acp}, {since 2000, until null, tui}]
- recordProcess 10 pid 7, then recordProcess 25 pid 8 -> [{10, 25, 7}, {25, null, 8}]
- setSpace 10 s, then clearSpace 20 -> currentSpace undefined, rows [{until 20}]
- recordProcess at 20 refused by a trigger -> [{since 10, until null, pid 7}]
- setSpace 20 "missing" -> [{since 10, until null, s}]

## I-tests-3-4 Lease lifecycle: close reasons match the operation, holder fencing holds, no self-lease, ids are monotonic and never reused
Statement: `agent_leases` CHECKs: `release_reason` is NULL or one of released, handoff, adopted, expired; `until IS NULL OR until > since`; `(until IS NULL) = (release_reason IS NULL)`; `orch_id <> agent_id`. `releaseLease` closes with `released`, `expireLease` with `expired` and inserts nothing. `handoffLease` closes with `handoff` and `adoptLease` with `adopted`, and each inserts a row for the new holder with a strictly greater id. `adoptLease` with no open lease is a plain acquire. Release or handoff by anyone other than the holder throws "lease_holder" and leaves the lease unchanged. Ids are AUTOINCREMENT and never reused, even after the agent is deleted. `currentLease` and `leasesByOrch` return only open rows.
Kind: state-machine
Tested by: store-lease-rows.test.ts "fencing ids are monotonic across agents and never reused after reap", "release and expiry close rows with matching reason and exact until", "handoff closes current and inserts a newer row without changing prior facts", "adoption closes prior and inserts a strictly newer adopter row", "adoption with no open lease is plain acquire and leaves closed history untouched", "wrong-holder release and handoff are rejected", "an agent cannot lease itself", "expiry inserts nothing new", "reads return only open rows"; store-rebuild-schema.test.ts "enforces lease checks and one lease", "remaining documented CHECKs and cascades are enforced"; routing-hardening.test.ts "adoption closes the prior holding in the same step that opens the new one"
Code under test: packages/orch/src/store/lease-rows.ts, packages/orch/src/db/schema.ts
Domain: release_reason in {NULL, released, handoff, adopted, expired}
Model:
- acquire 10, release 20, acquire 30, expire 40 -> [[10, 20, "released"], [30, 40, "expired"]]
- acquire o1 at 10, handoff o1 to o2 at 20 -> [{o1, 10, 20, "handoff"}, {o2, 20, null, null}]
- acquire o1 at 10, adopt o2 at 20 -> [{o1, 10, 20, "adopted"}, {o2, 20, null, null}]
- release by o2 while o1 holds -> throws lease_holder
- insert with closed until and NULL reason -> throws; reason "bogus" -> throws

## I-tests-3-5 Ending an agent never ends anything it spawned, and a lease transfer changes only the holder
Statement: writing an `agent_endings` row for an agent writes no ending for any descendant. Every child and grandchild keeps `endedAt === null`, stays in `liveAgentViews`, and keeps its `spawnedBy`. `agentViews` still lists every agent. Separately, `handoffLease` and `adoptLease` change only `agentView(...).heldBy`, which becomes `{ orchId, since }`. `environment`, `tuning`, `spawnedBy`, `rootAgentId`, `endedAt`, the `agent_processes` rows and `selectAgentStatus` output stay the same. No outbox message is written for the agent and no `push` reaches an attached `AgentLink`. The ended holding stays in `leaseHistory`, with `until` set to the transfer time.
Kind: state-machine
Tested by: work-survives-its-spawner.test.ts "ending the spawner leaves the child live, unended and still listed", "a grandchild is untouched when the middle agent ends", "closing the spawner never writes an ending for anything it spawned"; transfer-does-not-disturb.test.ts "a handoff changes the holder and leaves every other fact identical", "the agent's process is not restarted or re-attached", "no control write is delivered to the agent", "adoption of an unheld agent disturbs it no more than a handoff does", "the holding that ended is kept as history, not erased by the transfer"
Code under test: packages/orch/src/store/agent-view.ts, packages/orch/src/store/agent-rows.ts, packages/orch/src/store/lease-rows.ts, packages/orch/src/control/agent-links.ts, packages/orch/src/db/schema.ts (agentEndings)
Domain: spawn trees of depth 1 and 2 (orch to child; orch to mid to grand; orch to {a, b}), with or without a lease held by the spawner
Model:
- end "orch" -> endings = ["orch"]; agentViews = ["a", "b", "orch"]
- end "mid" -> liveAgentViews = ["grand", "orch"]
- acquire(orch-a, 20), handoff(orch-a to orch-b, 30) -> heldBy = {orchId: "orch-b", since: 30}; leaseHistory orchIds = ["orch-a", "orch-b"]; history[0].until = 30

## I-tests-3-6 The store has no lifetime or fate-sharing column, and spawn offers no flag that decides whether work outlives its spawner
Statement: no table in `src/db/schema.ts` has a column matching /^(lifetime|detached|ephemeral|transient|fate|persist|survives?)$/i. No file in `src/commands/spawn/*.ts` contains `--detached`, `--detach`, `--lifetime`, `--ephemeral`, `--transient`, `--kill-with-parent` or `--fate`.
Kind: structural
Tested by: work-survives-its-spawner.test.ts "the store has no lifetime column and no fate-sharing flag anywhere", "spawn offers no flag that decides whether work outlives its spawner"
Code under test: packages/orch/src/db/schema.ts, packages/orch/src/commands/spawn/
Domain: every table in schema; every .ts file in commands/spawn

## I-tests-3-7 A reap takes an agent only when its process is gone and its endings are recorded, never because it is unleased or old
Statement: one pass of `sweepExpiredRows(d, retention, now)` plus `reapDeadAgentRecords(d, 0, now)` returns only agents with an `agent_endings` row, even with every `retention.*` window at 0 and `now` ten years ahead. A live agent with `currentLease === null` and state `idle` keeps `endedAt === null`, stays in `liveAgentViews`, survives repeated sweeps, and can still be taken by `adoptLease`. A reap walks the provenance tree from the leaf up and refuses to reap an agent while a live descendant exists. The `agents.spawned_by` foreign key has no ON DELETE CASCADE.
Kind: decision
Tested by: unleased-stays-adoptable.test.ts "a decade of sweeps never ages out an unleased idle agent", "and it is still adoptable afterwards", "the reap takes only agents whose process is GONE, never merely unleased ones", "repeated sweeps are stable"; reap-walks-provenance.test.ts "a dead agent with a live descendant is NOT reaped", "the tree is reaped from the LEAF up", "a LIVE descendant blocks the reap of every ancestor", "provenance has no ON DELETE CASCADE, so no reap can erase a subtree"; retention.test.ts "reaps a gone agent by identity, taking every satellite with it", "a dead parent goes in the same reap as its dead child", "a dead parent stays while a live child still points at it", "never reaps a live agent or its history regardless of age"
Code under test: packages/orch/src/daemon/server/retention.ts, packages/orch/src/presence/store.ts, packages/orch/src/store/lease-rows.ts, packages/orch/src/store/agent-view.ts
Domain: retention keys ended_agents_days, ended_agent_rows_ms, queue_days, events_days, runs_days, outbox_days, control_outcomes_days, logs_days, all 0 or a window; agents in {live unleased idle, ended, dead with live child, dead leaf}
Model:
- live, unleased, idle -> not reaped (sweep returns [])
- ended (agent_endings row) -> reaped (sweep returns ["ended"]); agentView returns null
- chain grand (dead), child (dead), orch (dead), with no live process -> reap returns ["grand", "child", "orch"]
- same chain with grand live -> reap returns []

## I-tests-3-8 An agent is an orphan exactly when it was spawned and has no live holder
Statement: `orphanAgents(dir)` lists every agent with a non-null `spawnedBy` that has no lease, or whose lease holder's process is dead. It never lists a root or session agent, and never an agent held by a live holder. It returns `{id, name}` sorted by id.
Kind: decision
Tested by: unleased-agents.test.ts "lists spawned agents with no live holder, never a root"
Code under test: packages/orch/src/policy/orphan.ts
Domain: {spawned and unheld, spawned and held by live session, spawned and held by dead session, root session}
Model:
- unheld (spawnedBy live, no lease) -> orphan
- held (lease by live) -> not orphan
- stranded (lease by dead) -> orphan
- live and dead session roots -> not orphan
- result: [{id: "stranded", name: "stranded"}, {id: "unheld", name: "unheld"}]

## I-tests-3-9 Role is derived from tree position, never stored, and every role word comes from one vocabulary map
Statement: `roleOf(agentView)` is `"orch"` for a pack root (`spawnedBy: null`) and `"slave"` for any non-root agent. `renameAgent`, `acquireLease` and `releaseLease` never change it. No table has a `role`, `is_orch` or `is_slave` column. `term(t) === VOCABULARY[t]` for t in orch, slave, pack, space. Outside `policy/vocabulary.ts`, `types/policy.ts` and `extensions/bundles.ts`, no src string literal contains "orchestrator(s)" or "slave(s)".
Kind: structural
Tested by: vocabulary.test.ts "a role is derived from the tree, never stored", "no table carries a role column", "renaming an agent or moving its lease never changes its role", "every role term orch displays comes from the one map", "no module outside the map spells a role term into a user-facing string"
Code under test: packages/orch/src/policy/vocabulary.ts, packages/orch/src/store/agent-view.ts, packages/orch/src/store/agent-rows.ts, packages/orch/src/store/lease-rows.ts
Domain: Term in {orch, slave, pack, space}; Role in {orch, slave}
Model:
- root (spawnedBy null) -> "orch"
- child (spawnedBy root) -> "slave"; still "slave" after rename, acquire and release

## I-tests-3-10 An agent's provenance root is materialized, never self-spawned, and a root is its own root
Statement: `insertAgent` sets `rootAgentId` to the spawner's root, or to the agent's own id when `spawnedBy` is null. The CHECKs `agents_not_self_spawned` (`spawned_by <> id`) and `agents_root_is_self` (`spawned_by IS NOT NULL OR root_agent_id = id`) hold. `harness_id` and `spawned_by` are foreign keys. `packMembers(root)` selects by the materialized root. `childrenOf` returns direct children only. `renameAgent` changes only `name`, by id.
Kind: structural
Tested by: store-agent-rows.test.ts "insertAgent materializes the provenance root", "packMembers selects the materialized root", "unknown harness is rejected by the foreign key", "unknown spawnedBy is rejected by the foreign key", "childrenOf returns direct descendants", "renameAgent is id-keyed and leaves identity history unchanged"; store-rebuild-schema.test.ts "enforces foreign keys and agent checks"; provenance.test.ts "ancestors are parent-first, root last", "depth counts hops to the root", "an unknown parent ends the chain instead of throwing", "a cycle terminates"
Code under test: packages/orch/src/store/agent-rows.ts, packages/orch/src/db/schema.ts, packages/orch/src/policy/provenance.ts
Domain: agents.kind in {operator, session, agent}

## I-tests-3-11 Every write path stores the right agent kind, and a session process keeps one identity
Statement: `getOrCreateSessionAgent` with `harnessId` equal to `OPERATOR_HARNESS_ID` stores kind "operator", and with any other harness stores "session". `insertAgent` for a spawned agent stores "agent". `getOrCreateSessionAgent` returns the same agent for the same (pid, startToken) and mints a new id for a different process. A session token that orch has never seen resolves to null in `agentIdBySessionToken`. Same process with a new token repoints the existing agent and keeps its lease. A process anchored by an ended agent mints a replacement instead of repointing.
Kind: decision
Tested by: store-identity.test.ts "each path that makes a row stores its kind", "reuses the live agent for the same session process and mints for another", "first sight creates a named root agent and open process row"; self-actor-identity.test.ts "the session token resolves to the id hello minted, so the actor equals its own lease holder", "a token orch has never seen resolves to nothing rather than a fabricated id", "one session keeps ONE id across calls, whatever pid the shell reports"; session-refresh-repoints-identity.test.ts "same process with a new token repoints the existing agent and preserves its lease", "same token with a new process keeps the agent and repoints its process interval", "a new token and a new process mint a new agent", "a process anchored by an ended agent mints instead of repointing"
Code under test: packages/orch/src/store/agent-rows.ts, packages/orch/src/identity/operator.ts, packages/orch/src/store/interval-rows.ts
Domain: kind in {operator, session, agent}
Model:
- harnessId OPERATOR_HARNESS_ID via getOrCreateSessionAgent -> operator
- harnessId "pi" via getOrCreateSessionAgent -> session
- insertAgent with spawnedBy set -> agent
- same pid 42 and startToken "start-a" -> same id; pid 43 with startToken "start-b" -> different id

## I-tests-3-12 One-shot facts are set once, a second set throws, and a missing row reads as null
Statement: `setLane`, `setReadOnly`, `setIntegration` and `setAgentPlexer` each write at most one row per agent, and a second call throws. `closeCouncil` and `scoreReview` settle once, and a later call is a no-op that keeps the first value. Reads with no row return null: `laneOf`, `readOnlyOf`, `worktreeOf`, and `agentView(...).form`.
Kind: data
Tested by: store-lane-rows.test.ts "a lane is set once", "an agent with no row is in no lane"; store-read-only-rows.test.ts "a read-only record is one-shot", "an agent with no row"; store-integration-rows.test.ts "an integration is set once"; store-interval-rows.test.ts "agent plexer is immutable one-shot"; store-council-rows.test.ts "closes a council once", "settles a score once"; store-agent-rows.test.ts "worktreeOf distinguishes repo agents from worktree agents"
Code under test: packages/orch/src/store/lane-rows.ts, packages/orch/src/store/read-only-rows.ts, packages/orch/src/store/integration-rows.ts, packages/orch/src/store/interval-rows.ts, packages/orch/src/store/council-rows.ts, packages/orch/src/store/agent-rows.ts
Domain: agent_lanes, agent_read_only, agent_integrations, agent_plexers and councils rows, plus council_reviews settlement

## I-tests-3-13 Integration resolution: a recorded value must be one the harness offers, and no recorded value means the harness's first
Statement: `spawnIntegration(adapter, setting, refuse)` returns the adapter's first integration when `setting` is undefined, returns the named one when the adapter offers it, and otherwise refuses with "harness <id> has no <x> integration; it offers <list>". `agentIntegration(dir, agent, adapter)` returns the harness default when no row exists, the recorded one when it is offered, and otherwise throws `Malformed integration for agent <id>: "<x>"`.
Kind: decision
Tested by: store-integration-rows.test.ts (every test in both describes)
Code under test: packages/orch/src/store/integration-rows.ts, packages/orch/src/shared/harness.ts, packages/orch/src/adapters/claude.ts, packages/orch/src/adapters/pi.ts
Domain: claude integrations {mod, hooks}; pi first integration "extension"
Model:
- claudeAdapter, undefined -> mod
- piAdapter, undefined -> extension
- claudeAdapter, "hooks" -> hooks
- claudeAdapter, "acp" -> throws "harness claude has no acp integration; it offers mod, hooks"
- recorded "extension" on claudeAdapter -> throws Malformed integration for agent a: "extension"
- recorded "hooks" -> {id: "hooks", bridge: null, hooks: {reports: ["start", "prompt"]}}

## I-tests-3-14 Thinking and tuning precedence: flag, then model suffix, then per-harness setting, then default
Statement: `resolveThinking({flag, modelSuffix, harness, settings})` returns the first valid `ThinkingLevel` in this order: `flag`, `modelSuffix`, `settings.defaults.thinking_by_harness[harness]`, `settings.defaults.thinking`. It never returns the harness's own default. `resolveTuningOrDie(flags, settings, harness, pin)` resolves the model from `modelFlag`, then `pin.model`, then `defaults.models[harness]`. Thinking comes from `thinkingFlag`, then the `:suffix` on `modelFlag`, then `pin.thinking`, then `defaults.thinking_by_harness[harness]`, then `defaults.thinking`. spawn, dispatch, reset and model resolve identically.
Kind: decision
Tested by: thinking-resolution.test.ts "resolves every rung in priority order", "per-harness override beats global default", "bare model with no setting yields harness default"; spawn-policy.test.ts "spawn, dispatch, reset, and model share one resolved tuning", "an agent's own pin outranks the default and only this command's flags outrank the pin"
Code under test: packages/orch/src/policy/thinking.ts, packages/orch/src/shared/tuning.ts
Domain: THINKING_LEVELS = ["off", "minimal", "low", "medium", "high", "xhigh", "max"]; SETTINGS_DEFAULTS.defaults.thinking = "medium"
Model (resolveThinking):
- flag max, suffix minimal, codex, by_harness codex high, default low -> max
- suffix minimal, codex -> minimal
- codex -> high
- pi -> low
- no thinking settings, pi -> medium
- by_harness claude xhigh, default low: claude -> xhigh; codex -> low
Model (resolveTuningOrDie, defaults models.pi "openai/gpt-5.6", thinking "high", thinking_by_harness.pi "medium"):
- {}, unpinned -> "openai/gpt-5.6:medium"
- {}, thinking_by_harness {} -> "openai/gpt-5.6:high"
- modelFlag "openai/gpt-5.6:low" -> "openai/gpt-5.6:low"
- modelFlag "openai/gpt-5.6:low" + thinkingFlag "xhigh" -> "openai/gpt-5.6:xhigh"
- {}, pin luna/low -> "openai/gpt-5.6-luna:low"
- thinkingFlag "xhigh", pin luna/low -> "openai/gpt-5.6-luna:xhigh"
- modelFlag "openai/gpt-5.6-sol:high", pin luna/low -> "openai/gpt-5.6-sol:high"

## I-tests-3-15 The store refuses a schema that does not match its migrations and never modifies it; a recreate needs the user and nothing live
Statement: `orm(dir)` on a store with no `__drizzle_migrations` throws "does not match orch's migrations" and leaves the file byte-identical, with no orch.db-wal created. The remedy named depends on the caller. The user is told "orch daemon stop", and "live workers" when any exist. A spawned agent, identified by `LAUNCH_ENV`, is addressed as "spawned agent" and is never told "orch daemon stop". `assertStoreRecreatable` refuses while `livePresenceHolders(dir).workers` is non-empty and names each worker id, even for the user. It always refuses a spawned agent. Registered operators and sessions never block it, and dead agents do not count as live.
Kind: decision
Tested by: store-connection-guards.test.ts "a store predating the migrations is refused, not rebuilt over", "names live workers as the thing to close before rebuilding", "a spawned agent hitting a schema-mismatched store errors and mutates nothing", "a recreate is refused while a live worker exists, for the user too", "a live terminal or harness session never blocks a recreate: it registers again", "the user may recreate once nothing is live", "a spawned agent is refused a recreate even with nothing live"
Code under test: packages/orch/src/store/connection.ts, packages/orch/src/store/agent-rows.ts
Domain: caller in {user, spawned agent}; holders in {none, registered operator or session, live worker, dead agent}
Model:
- user, unmigrated, no live process -> throws /does not match orch's migrations/ and /orch daemon stop/
- user, unmigrated, live worker0001 -> throws /live workers/
- spawned agent, unmigrated -> message contains "does not match orch's migrations" and /spawned agent/, not "orch daemon stop"
- user, live worker0001 -> recreate refused; message contains "live", "worker", "worker0001"
- user, live operator and session only -> recreate allowed
- user, dead agent only -> recreate allowed
- spawned agent, nothing live -> recreate refused /spawned agent/

## I-tests-3-16 Append-only sequences and retention cutoffs: event seq is never reused, and pruning removes only rows strictly older than the cutoff
Statement: `appendEvent` assigns strictly increasing `seq`, which survives a reopen and is never reused after `deleteEventsBefore`. `selectEventsSince(after, limit)` returns seq greater than `after`, ascending, at most `limit` rows. `oldestEventSeq` is undefined on an empty table. `deleteEventsBefore`, `deleteRunsBefore`, `deleteDeliveredBefore` and `deleteSettledTasksBefore` delete strictly older rows and return the count. `deleteSettledTasksBefore` never deletes a queued task, whatever its age. `deleteDeliveredBefore` deletes only delivered outbox rows.
Kind: data
Tested by: store-events.test.ts (all tests); store-runs.test.ts "deletes only rows older than the cutoff and returns the count"; store-outbox.test.ts "deletes delivered messages older than the cutoff"; store-queue.test.ts "retention deletes only settled tasks older than the cutoff", "retention never removes a queued task based on its age"; queue-scope.test.ts "stale queued work is surfaced distinctly and never deleted by age"
Code under test: packages/orch/src/store/event-rows.ts, packages/orch/src/store/run-rows.ts, packages/orch/src/store/outbox-rows.ts, packages/orch/src/store/task-rows.ts
Domain: events seq 1..n; outbox state in {pending, delivered}

## I-tests-3-17 Settings registry and settings file schema declare the same keys, each once, and every key is shown by the CLI
Statement: the set of `SETTINGS_REGISTRY[].key` equals the set of leaf keys in `SETTINGS_FILE_SCHEMA`, excluding `schemaVersion`. No key is duplicated. For a complete settings file, `spec.read(settings)` is never undefined. Every registry key appears in `orch settings --json` and in the printed table. Every key in `INSTALL_ONLY_KEYS` is a registry key or a prefix of one, and every spec it covers has `scope: "install"`. Every other spec has `scope: "project"`.
Kind: structural
Tested by: settings-registry.test.ts "declares every schema setting exactly once", "contains no duplicate keys", "every registry read resolves against loaded settings", "every install-only key is a registered setting, or a section of registered ones, all of scope install", "every other registered setting has scope project"; settings-command.test.ts "every registered setting is reachable through --json", "every registered setting is printed in the table", "--local refuses a global-only key"
Code under test: packages/orch/src/settings/registry.ts, packages/orch/src/settings/schema.ts (INSTALL_ONLY_KEYS, isInstallOnlyKey), packages/orch/src/commands/settings.ts
Domain: scope in {install, project}; examples: fleet.max_agents_total and project.file are install; workers.verify_commands and locked_commands.commands are project; daemon.tcp_port is global only

## I-tests-3-18 A project settings file overrides the install value key by key, and an install-only key is refused in a project file
Statement: `projectSettings(dir, manager)` returns the install settings when the project file is absent. A project key overrides the install value and leaves its siblings. A list replaces the whole list, and an explicit empty list empties it. Bad JSON gives state `invalid` and leaves the install settings in place. A key in the install-only list (runtime, daemon, fleet.max_agents_total) is refused by name with "install-only". A subdirectory does not read its parent's file. `projectSettingsManager` refuses a directory with no project file. A write lands in the project file only when `--local` is used.
Kind: decision
Tested by: project-settings.test.ts "an absent file gives the install's settings", "a project key overrides the install's and leaves its siblings", "a list replaces the whole list", "an explicit empty list empties the locks", "bad JSON is invalid and leaves the install's settings", "an install-only key is refused by name", "a subdirectory does not read its parent's file", "the install's own directory has no project file", "a write leaves the install file alone and wins over it", "an install-only key is refused on write, by name", "a clear removes the project's value so the install's applies"; project-settings-orchd.test.ts "an agent's settings are its project's", "two agents of two projects read their own", "an agent that has not reported takes its spawner's project", "the worker header names the target's project commands"
Code under test: packages/orch/src/settings/project.ts, packages/orch/src/settings/manager.ts, packages/orch/src/settings/schema.ts, packages/orch/src/daemon/server/project-settings.ts
Domain: project file states {none, ok, invalid}; install-only keys runtime, daemon.tcp_port, fleet.max_agents_total

## I-tests-3-19 resolveWithSource: flag beats project beats install beats default, and a value of the wrong shape is skipped
Statement: `resolveWithSource({flag, project, install, fallback})` returns the first defined value in the order flag, project, install. project and install must pass `hasFallbackShape` against `fallback`. If none qualifies, it returns `{value: fallback, source: "default"}`. `resolveSetting` follows the same order and returns the value only.
Kind: decision
Tested by: settings.test.ts "resolveWithSource" (all three tests); settings.test.ts describe "settings precedence" ("uses the fallback when settings.json omits a setting", "uses the settings.json value over the fallback", "uses an explicit flag over settings.json")
Code under test: packages/orch/src/settings/read.ts
Domain: SettingSource in {flag, project, install, default}
Model:
- {flag: 9, project: 5, install: 3, fallback: 1} -> {value: 9, source: "flag"}
- {project: 5, install: 3, fallback: 1} -> {value: 5, source: "project"}
- {project: "wrong", install: 3, fallback: 1} -> {value: 3, source: "install"}
- {install: "not-an-object", fallback: {enabled: true}} -> {value: {enabled: true}, source: "default"}
- {install: 3, fallback: 1} -> {value: 3, source: "install"}
- {fallback: 1} -> {value: 1, source: "default"}
- resolveSetting({install: undefined, fallback: 2}) -> 2; resolveSetting({install: 4, fallback: 2}) -> 4; resolveSetting({flag: 9, install: 4, fallback: 2}) -> 9

## I-tests-3-20 The settings loader never invents a settings file: missing, invalid, wrong-schema and runtime-less files fail loudly
Statement: `fileSettingsManager(dir).current()` throws when settings.json is absent ("does not exist ... orch setup", even when a legacy config.toml exists), when the JSON is invalid ("expected valid JSON", and the error is never cached as a value), when schemaVersion is not SETTINGS_SCHEMA (1), when the top-level `runtime` is missing or not one of node, deno, bun, and when a field fails validation (the error names the dotted key path). `currentOrNull()` returns null only for an absent file. A write through an out-of-version file throws "schemaVersion". `defaults.runtime` is never read as the runtime. A `fleet` cap must be a positive integer; 0, -1 and 1.5 are rejected naming settings.json and `fleet.max_agents_total`.
Kind: data
Tested by: settings.test.ts "refuses to invent settings when settings.json is missing", "requires a top-level runtime and never defaults it", "rejects an unrecognized runtime naming the accepted values", "a runtime misplaced under defaults is not the declared runtime", "rejects a file without the current schemaVersion", "rejects invalid JSON loudly", "names the key path for invalid fields", "rejects when settings.json is absent but a legacy config.toml exists", "refuses to write through an out-of-version settings file"; settings-manager.test.ts "currentOrNull returns null and current reports an absent file", "does not cache malformed text as a value"; settings-command.test.ts "a load error surfaces loudly with no partial table"; spawn-limits.test.ts "rejects invalid cap %s with file and key"
Code under test: packages/orch/src/settings/manager.ts, packages/orch/src/settings/read.ts, packages/orch/src/settings/schema.ts
Domain: runtime in {node, deno, bun}; schemaVersion must equal SETTINGS_SCHEMA = 1; defaults.adapter must be in enabled.adapters; cap value in {0, -1, 1.5} (rejected) or a positive integer

## I-tests-3-21 An undeclared settings key is a typo when it is near a declared key, and otherwise a newer build's key
Statement: for an undeclared key at a path, if a declared key lies within `settings_file.typo_max_edits` edits (default 2), the key is a defect with `problem: "not a settings key"` and `suggestion` set to that declared key. `parseSettingsText` and the loader throw "<key> (did you mean <declared>?)". Otherwise the key appears in `newerSettingsKeys` and `parseSettingsText(...).newer`, is not a defect, is ignored on read, and is kept on disk by writes such as `writeSettingsValue`. A wrong value on a declared key still fails. Diagnosis never writes the file.
Kind: decision
Tested by: settings-defects.test.ts "suggests a near-match for a stale key", "a key far from every declared key is a newer build's key, not a defect", "settings_file.typo_max_edits sets how near a key must be to count as a typo", "reports a wrong value type on a real key"; settings-unknown-keys.test.ts (all four tests); settings.test.ts "rejects a misspelled settings key by name", "a key far from every declared key is ignored, never read as a setting"; settings-repair-roundtrip.test.ts "reports every rejected key without touching the file"
Code under test: packages/orch/src/settings/defects.ts, packages/orch/src/settings/read.ts, packages/orch/src/settings/write.ts
Domain: undeclared key paths, compared against registry keys
Model:
- fleet.max_dpeth with typo_max_edits default -> defect, suggestion "fleet.max_depth"
- fleet.max_dpeth with typo_max_edits 0 -> newer key, no defect
- fleet.spawn_cap, future_section -> newer
- lockd_commands -> throws "lockd_commands (did you mean locked_commands?)"
- absent file -> []; valid file -> []; unparsable file -> one defect {path: "", value: undefined, problem: "not valid JSON: ..."}; schemaVersion 4 -> defect {path: "schemaVersion", value: 4, expected: 1}

## I-tests-3-22 Repair choices: each defect offers only the choices its fields support, in the fixed order rename, set, drop, leave
Statement: `repairChoicesFor(defect)` returns, in the order rename, set, drop, leave: "rename" iff `defect.suggestion !== undefined`; "set" iff `defect.expected !== undefined`; "drop" iff `defect.path !== ""`; and "leave" always. `repairReducer` with `{type: "choose", choice}` leaves the state unchanged and sets `reason` when the focused defect does not offer that choice. The repair state starts at "leave" on every defect and focus at 0. `move` keeps focus in [0, defects.length - 1] and clears `reason`. `plannedRepairs` turns each non-leave choice into one repair, in defect order: rename gives {kind: "rename", from, to}, set gives {kind: "set", path, value}, drop gives {kind: "drop", path}. With no defects every action returns the same state object.
Kind: state-machine
Tested by: settings-repair.test.ts "settings repair choices" (all four tests), "refuses choices the focused defect does not offer and reports why", "starts every defect at leave and focus at zero", "clamps focus at both ends and clears a prior reason", "maps non-leave choices to repairs in defect order", "leave produces no repair", "empty defects make every action a no-op"; settings-repair-screen.test.ts "the focused row's offered keys are shown, so no choice has to be guessed"; settings-repair-roundtrip.test.ts "a removed key is never guessed at - it offers no rename", "leaving every defect alone writes nothing at all"
Code under test: packages/orch/src/settings/repair.ts, packages/orch/src/settings/view.ts, packages/orch/src/settings/write.ts (applySettingsRepairs)
Domain: RepairChoice in {leave, rename, set, drop}; suggestion, expected present or absent; path "" or non-empty
Model:
- suggestion + expected + path -> [rename, set, drop, leave]
- suggestion only -> [rename, drop, leave]
- expected only -> [set, drop, leave]
- path "" + expected -> [set, leave]
- refusal reasons: "<path> has no suggested key to rename to", "<path> has no expected value to set", "The settings file cannot be dropped"
- [rename fleet.max_dpeth (suggestion fleet.max_depth), set fleet.max_agents_total (expected 8), drop obsolete.key] -> [{kind: "rename", from: "fleet.max_dpeth", to: "fleet.max_depth"}, {kind: "set", path: "fleet.max_agents_total", value: 8}, {kind: "drop", path: "obsolete.key"}]
- all leave -> []

## I-tests-3-23 applySettingsRepairs is atomic and value-preserving; diagnosis never writes
Statement: `settingsDefects(file)` and `newerSettingsKeys(file)` never modify the file. `applySettingsRepairs` with an empty list leaves the bytes unchanged. A rename moves the value unchanged to the target key. A rename onto a key that already holds a value throws and leaves the file byte-identical. A drop deletes the leaf but does not prune its parent. Keys the repair does not touch keep their values. Repairs apply to a file the schema rejects, without validating it first.
Kind: data
Tested by: settings-repair-write.test.ts (all six tests); settings-repair-roundtrip.test.ts "the choices a person makes leave the file loadable", "a typo keeps its value: renaming carries it to the real key"
Code under test: packages/orch/src/settings/write.ts, packages/orch/src/settings/defects.ts, packages/orch/src/settings/repair.ts
Domain: repair kinds {rename, set, drop}

## I-tests-3-24 Agent write authority: an agent writes only granted keys, never the grant itself, and never grants or revokes
Statement: a caller with `LAUNCH_ENV` set is an agent. An agent may set key K only if K is in `agents.writable_settings`. The default grant is ["workers.verify_commands", "locked_commands.commands"]. `AGENT_SETTINGS_GRANT` ("agents.writable_settings") is never agent-writable even when listed. `grant` and `revoke` are operator-only. In a project, an agent must pass `--local`. The operator, including a raw terminal with an orch row, may write any writable key. The grant list accepts only registered, writable keys other than AGENT_SETTINGS_GRANT. `grant` is idempotent and appends. `agentWritable` in --json, the table and the shell row follow the grant list.
Kind: decision
Tested by: settings-command.test.ts describe "orch settings from an agent" (all tests) and "an agent in a project writes only with --local"; settings-registry.test.ts "agents.writable_settings writes a list of registered keys", "agents.writable_settings refuses an unknown key", "agents.writable_settings refuses a read-only key", "agents.writable_settings never grants itself"; settings-shell.test.ts "the a key flips whether an agent may write the focused row"
Code under test: packages/orch/src/commands/settings.ts, packages/orch/src/policy/agent-settings.ts, packages/orch/src/settings/registry.ts, packages/orch/src/settings/shell/state.ts
Domain: caller in {operator, agent}; key in {granted, ungranted, AGENT_SETTINGS_GRANT, read-only such as runtime, unknown}
Model:
- agent sets workers.verify_commands -> ok
- agent sets fleet.max_depth (not granted) -> "fleet.max_depth is operator-only for an agent", lists what it may set, suggests "orch settings grant fleet.max_depth"
- agent sets AGENT_SETTINGS_GRANT, even when granted -> "agents.writable_settings is operator-only for an agent"
- agent runs grant or revoke -> "operator-only for an agent"
- human grant fleet.max_depth -> "agents may write: workers.verify_commands, locked_commands.commands, fleet.max_depth"
- revoke both defaults -> "agents may write: (none)"
- grant fleet.max_dept -> suggests fleet.max_depth; grant runtime -> "read-only"; grant AGENT_SETTINGS_GRANT -> "never grants itself"
- agent in a project without --local -> refused, message names "--local"

## I-tests-3-25 A CLI or editor value write is validated against the registry spec's kind, and goes through the one registry writer
Statement: `orch settings <key> <value>` calls `writeRegisteredSetting(services.settings, key, parsed)` exactly once. commands/settings.ts contains no other `writeSettings*` call. `parseSettingValue(spec, text)` and the editor commit refuse a value outside the kind. The refusal names the key and what is allowed: boolean gives "true or false"; whole number gives "integer" and respects min and max ("at most N"); choice and multi list the choices; list gives "JSON array". `none` parses to null only when the kind has `none: true`. A spec with no `write` is read-only, both on the CLI ("orch setup") and in the editor ("read-only"). An unknown key gets the nearest valid key as a suggestion.
Kind: decision
Tested by: settings-command.test.ts "single-setting set delegates to the registry writer", "sets a boolean through its registry entry", "sets an integer through its registry entry", "refuses an invalid boolean and names the allowed values", "refuses an invalid integer and names the allowed range", "refuses an invalid choice and names the allowed choices", "refuses an invalid list and names JSON as the allowed format", "refuses an unknown key and suggests nearest valid keys", "refuses read-only runtime and names the editing subcommand"; settings-registry.test.ts "fleet.max_depth rejects zero through the registered writer", "retention.ended_agents_days is an integer that accepts none", "an integer without none refuses none"; settings-editor.test.ts "refuses invalid values with a reason and stays open", "refuses opening a read-only setting with a reason"; settings-thinking.test.ts "a level orch does not know is refused, naming the valid levels"
Code under test: packages/orch/src/settings/registry.ts, packages/orch/src/settings/parse.ts, packages/orch/src/settings/editor.ts, packages/orch/src/commands/settings.ts
Domain: SettingKind in {boolean, number, choice, multi, sinks, models, lineup, prompt, text, list}; thinking levels off, minimal, low, medium, high, xhigh, max
Model:
- retention.ended_agents_days "none" -> {ok: true, value: null}; "30" -> {ok: true, value: 30}; "forever" -> not ok
- retention.queue_days "none" -> not ok
- council.target_score "8.5" -> 8.5; council.patience "1.5" -> not ok

## I-tests-3-26 The settings editor reducer: focus stays in range, cancel writes nothing, and a valid commit records exactly one pending write
Statement: `createEditorState(settings)` starts in mode "browsing". `move` keeps `focusedIndex` in [0, n-1]. `open` on a writable row moves to "editing" with `draft` equal to the current value. `open` on a row with no `write` stays in "browsing" and sets a "read-only" reason. `cancel` returns to "browsing" with the value and `pendingWrites` unchanged. A valid `commit` returns to "browsing", updates the value, and appends `{key, value}` to `pendingWrites`. An invalid `commit` stays in "editing" with a `reason`, the old draft, and no pending write.
Kind: state-machine
Tested by: settings-editor.test.ts (all seven tests)
Code under test: packages/orch/src/settings/editor.ts
Domain: mode in {browsing, editing}; actions move up/down, open, cancel, commit value
Model:
- two rows, down, down -> focusedIndex 1; then up, up -> 0
- open on fleet.cap = 2 -> editing, draft 2
- commit 5 -> browsing, value 5, pendingWrites [{key: "fleet.cap", value: 5}]
- commit 9 with max 5 -> editing, reason contains "at most 5", draft 2, pendingWrites []
- open on a read-only row -> browsing, reason contains "read-only"

## I-tests-3-27 A space is an environment interval, never part of identity; a missing axis is a missing row; a move closes the old interval and keeps the id
Statement: `spaceOf(orchDir, key)` reads the open `agent_spaces` interval. It returns null for an agent with no row, for any key that is not a minted agent id ("wD:p1", "session-123", "nocolon"), and for null and undefined. `registerSpawnedAgent` with a `space` writes exactly one row `{space_id, since: now, until: null}`; without a space it writes none, and `agentView(...).environment.space` is null. `setSpace(dir, key, t, newSpace)` closes the old interval at `until: t`, opens `{newSpace, since: t, until: null}`, and keeps `agentView(dir, key).id`. `setSpace` throws when the space has no `spaces` row and writes nothing, so a space is never minted. The minted key never contains the space string.
Kind: data
Tested by: space-policy.test.ts "reads the space from the environment satellite, and absence is null", "an agent placed in no space reports none, even inside a plexer workspace", "placing an agent in a space nobody created is refused, not minted", "recording a spawn never conjures the space it names", "2.7 status displays the composed space, not text sliced from a key"; space-walls.test.ts "reads space ids from the environment satellite, never from the key", "an agent that moves space keeps its identity and reports the new space", "derives an entity space from the store"; spawn-identity.test.ts "a spawn into a space writes agent_spaces, and the composer reads it back", "a spawn stating no space records NO ROW — a missing axis is a missing row", "moving an agent to another space closes the old interval and keeps its identity"
Code under test: packages/orch/src/policy/space.ts, packages/orch/src/store/spawn-registration.ts, packages/orch/src/store/interval-rows.ts, packages/orch/src/store/agent-view.ts, packages/orch/src/store/agent-rows.ts, packages/orch/src/entities/space.ts
Domain: key in {minted id with a space row, minted id with no row, non-id string, null, undefined}; space axis in {present, absent, moved}; space ids never-created and not-a-real-space

## I-tests-3-28 The space wall: same space, or cross-space override, allows; with no space on either side the repo root decides; an unplaced side allows; two different spaces deny
Statement: `checkWall(orchDir, ownKey, targetKey, {crossSpace})` returns a `WallDecision`. The rules apply in order: (1) `sameSpace(spaceOf(own), spaceOf(target))` gives `{allowed: true}`; (2) `crossSpace: true` gives `{allowed: true}`; (3) when both spaces are null, the repo roots of the two agents' cwd decide: equal roots, or a root that cannot be resolved (an agent on another host), allow; different roots deny; (4) when exactly one space is null, the call is allowed; (5) two different non-null spaces are denied, and `reason` contains both space ids. The decision never depends on the plexer.
Kind: decision
Tested by: space-policy.test.ts "two unspaced agents in the SAME repo root can reach each other", "two unspaced agents in DIFFERENT repo roots cannot", "a space still walls, and it outranks the repo root", "enforces the space wall across every plexer alike", "6.6 structured identity drives status and policy, not serialized key text"; space-walls.test.ts "allows a write within the same space", "denies a cross-space write with both spaces in the reason", "applies the same wall rule whatever plexer the agents sit in", "allows a cross-space write with an explicit override", "allows unplaced targets", "an agent on another host is never walled off by a path on this machine's disk"
Code under test: packages/orch/src/policy/space.ts, packages/orch/src/shared/space.ts
Domain: ownSpace and targetSpace in {null, w1, w2, wD, shared, server, client}; crossSpace in {true, false}; plexer in {herdr, tmux, headless}; repo root same, different or unresolvable
Model:
- wD/wD, crossSpace false -> allowed true
- w1/w2, crossSpace false -> allowed false
- w1/w2, crossSpace true -> allowed true
- null own / w2, crossSpace false -> allowed true
- shared(headless)/shared(tmux), crossSpace false -> allowed true
- unspaced/unspaced, same repo, crossSpace false -> {allowed: true}
- unspaced/unspaced, different repo, crossSpace false -> allowed false
- unspaced/unspaced, different repo, crossSpace true -> {allowed: true}
- server/client, same repo, crossSpace false -> allowed false
- caller on far host (cwd /mnt/c/dev/elsewhere), crossSpace false -> {allowed: true}
- for each plexer in {herdr, tmux, headless}: w1 to w2 gives {allowed: false} with crossSpace false and {allowed: true} with crossSpace true

## I-tests-3-29 A linked worktree and its main checkout are one repository for the space wall
Statement: `repositoryRootOf(path)` resolves a linked worktree through `.git` gitdir and `commondir` to the main repository. A submodule's `.git` file resolves to the submodule itself. A path outside any repository gives null, and `repositoryCommonRoot` throws "requires a git repository". `checkWall` is exported from exactly one module, `src/policy/space.ts`, which is also the only module containing the wall markers.
Kind: structural
Tested by: worktree-repository.test.ts "repository root" (all), "the unspaced wall" (all), "linkedWorktrees"; wall-single-owner.test.ts "keeps the wall decision primitive in one source module"
Code under test: packages/orch/src/worktrees/repository.ts, packages/orch/src/policy/space.ts
Domain: path in {main repo, linked worktree subdir, submodule, non-repo, removed worktree}; crossSpace false

## I-tests-3-30 A spawned agent's identity is an opaque minted id, distinct from its name and pane handle, and the launch env carries exactly that id
Statement: `spawnOneIntoTab` returns `agent.key` with `isAgentId(agent.key) === true`. That key equals the `opts.key` passed to `Backend.spawn`, which is the launch env, and it differs from both the name and the pane handle. Plexer, space and handle appear only in `spawnedRecords(dir).get(key).environment`. `normalizeControlTarget(dir, paneHandle)` and `normalizeControlTarget(dir, key)` both resolve to that one key. `LAUNCH_ENV === "ORCH_AGENT_ID"`.
Kind: structural
Tested by: spawn-identity.test.ts "identity is an opaque minted id — never the name, never the pane handle", "a spawned agent resolves to exactly one control-target candidate"; spawn-policy.test.ts "launch env uses the minted agent id name"; session-env.test.ts "allows the launch environment variable"
Code under test: packages/orch/src/daemon/server/spawn/placement.ts, packages/orch/src/shared/agent-id.ts, packages/orch/src/control/normalize-target.ts, packages/orch/src/identity/launch.ts
Domain: every pane spawn on any backend

## I-tests-3-31 A name is held only by a live agent in the same current space, and a dead agent releases it
Statement: `assertNameFree(views, presence, name, space)` throws /already live as <minted id>/ exactly when some agent has that `name`, its current space equals `space`, and it is live. An agent in another space never blocks the name. A process end (`endProcess`) frees the name. `spawnOneIntoTab` with a held name throws /already live/ until `endAgent` runs; after that the name is reusable under a new key. `claimSpawnNames` returns the names it was given when all are free. Moving an agent moves the name it holds.
Kind: decision
Tested by: spawn-names.test.ts "a live agent holds its name against a second spawn", "a dead agent frees its name", "another space's agent never blocks a name here", "moving an agent moves the name it holds", "the collision names the agent by its minted id"; spawn-identity.test.ts "a name freed by a dead agent is reusable, and the two agents differ in identity"; spawn-name-list.test.ts "claimSpawnNames takes the resolved names and asserts each is free"
Code under test: packages/orch/src/policy/name.ts, packages/orch/src/daemon/server/spawn/admission.ts
Domain: holder liveness in {live, dead}; holder space equal or unequal to the requested space
Model:
- live "recon" in w1, ask "recon"/w1 -> throws already live
- live "recon" in w1, ask "recon-two"/w1 -> ok
- dead "recon" in w1, ask "recon"/w1 -> ok
- live "recon" in w2, ask "recon"/w1 -> ok
- live "recon" moved w1 to w2: ask w1 -> ok; ask w2 -> throws

## I-tests-3-32 Spawn names are positional, required, unique, and each must match the naming rule
Statement: `assertValidAgentName` throws /must match \^\[a-z\]\[a-z0-9_-\]\{0,31\}\$/ for any name outside the rule. `resolveSpawnNames(SPAWN, args)` returns `args` unchanged for valid input, one pane per name. `[]` throws `UsageError` with /usage: orch spawn/. A bare count such as "4" throws /name/i. A duplicate throws a message naming the duplicate. Any invalid name throws `UsageError`. `parseSpawnFlags(["--name", ...])` throws "unknown flag --name".
Kind: decision
Tested by: spawn-names.test.ts "rejects names outside herdr's naming rule", "accepts lowercase names with hyphens and underscores"; spawn-name-list.test.ts all tests in "spawn names every agent positionally, at creation"
Code under test: packages/orch/src/policy/name.ts, packages/orch/src/commands/spawn/names.ts, packages/orch/src/commands/spawn/flags.ts
Domain: names "Reviewer", "a~b", "a" repeated 33 times, "", "review-1", "a_b2", "4", "not a valid name!"
Model:
- reject: "Reviewer", "a~b", 33 x "a", ""
- accept: "review-1", "a_b2"
- resolve ["api", "worker", "checker"] -> same
- resolve [] -> UsageError
- resolve ["4"] -> throws
- resolve ["api", "api"] -> throws
- resolve ["api", "not a valid name!"] -> UsageError

## I-tests-3-33 Spawn capacity: live plus requested must not exceed the host total, the per-space cap, the pack cap, max_depth, or the tab cap, and a refusal changes nothing
Statement: `liveSpawnCounts(views, presence)` counts per space only agents whose presence `liveness` is "alive" and that have a view. `assertHostCapacity` and `assertSpawnCapacity` refuse with `SpawnRefusalError` when (live on this host + requested) > `fleet.max_agents_total`, with the message "spawn refused: would put host <name> at N/M agents (L live + R requested; fleet.max_agents_total)". Agents on other hosts do not count toward it. `assertSpaceCapacity` refuses when (live in the space on every host + requested) > `fleet.max_agents_per_space[space]`. An uncapped space is bounded only by the total. `spawnPolicyError` returns null under the cap and an error containing "pack cap N" and "fleet.max_agents_per_pack" when the pack, counted by `rootAgentId` equal to the spawner's root, is at cap; foreign root members never count. With spawner depth at or above `fleet.max_depth` it returns "maximum spawn depth is N". `assertTabCapacity(settings, tab, placed, requested)` throws when placed + requested > `fleet.max_agents_per_tab`. A refusal throws, prints nothing, and makes no backend allocation and no registry or task mutation.
Kind: decision
Tested by: spawn-limits.test.ts "global boundary refusal data counts the whole request", "one workspace may use the full global allotment", "workspace cap is independent of global headroom", "uncapped space is bounded only by global count", "the total is this host's", "a space cap counts the space's agents on every host", "foreign pack members do not consume the caller's pack cap", "an agent whose recorded process is gone frees capacity", "foreign panes never count", "doctor reports an unsatisfiable workspace cap without a fix", "doctor accepts satisfiable limits"; spawn-policy.test.ts "allows a pack spawn while under the cap", "blocks an at-cap spawn and offers dispatch or the pack queue", "a slave may not spawn by default: fleet.max_depth is 1", "fleet.max_depth 2 lets a slave spawn and refuses its child", "reads a pack cap override from settings", "a tab holds at most fleet.max_agents_per_tab agents, counting what it already holds", "a refused cmdSpawn makes no name, registry, or queue mutation"; spawn-viewers.test.ts "a tab without room refuses the spawn before anything launches"
Code under test: packages/orch/src/daemon/server/spawn/admission.ts, packages/orch/src/policy/capacity.ts, packages/orch/src/refusal.ts, packages/orch/src/policy/spawner.ts, packages/orch/src/daemon/server/doctor/settings-file.ts
Domain: liveness in {alive, dead}; host in {this host, far}; root equal or foreign to the spawner; depth in {0, 1, 2}
Model:
- 5 live, total 6, request 2 -> "7/6 agents (5 live + 2 requested; fleet.max_agents_total)"
- 3 live in wD, total 6, request 3 -> ok
- 3 live in wD, per_space wD 4, request 2 -> "would put wD at 5/4 agents (3 live + 2 requested; fleet.max_agents_per_space.wD)"
- 2 live, total 6, space wX request 4 -> ok; request 5 -> "7/6 agents (2 live + 5 requested ...)"
- total 3, 2 local + 2 far, assertHostCapacity request 1 -> ok; request 2 -> "4/3 agents (2 live + 2 requested ...)"
- 8 root children + 2 foreign, pack 10 -> null
- 9 root children, pack 10 -> contains "pack cap 10"
- spawner "child" at depth 1, max_depth 1 -> "maximum spawn depth is 1"
- max_depth 2: child -> null; grandchild -> "maximum spawn depth is 2"
- tab cap 3: (placed 0, requested 3) ok; (2, 1) ok; (0, 4) throws "tab api at 4/3"; (3, 1) throws "3 placed + 1 requested"
- dead + live in wD -> counts {wD: 1}
- total 4, per_space wX 8 -> doctor warn with no fix; applyFixes -> {applied: []}; total 8, per_space wX 4 -> ok

## I-tests-3-34 Spawn placement: orch's space and the plexer's workspace are separate facts, and a home is opened only for an outside pack, once, after a grant
Statement: `resolveSpawnPlacement` returns `{space, workspace, homeToOpen}`. `space` is the named orch space id or null, never a plexer coordinate. A named space with a home recorded for this plexer gives that coordinate as workspace, with nothing created or asked. A named space whose home is on another plexer only gives workspace undefined. A caller inside the plexer gets the coordinate of its recorded handle as workspace, or undefined when that handle is gone, and nothing is opened or asked. A caller outside, with `spaceHome !== null`, is asked for the grant once, and `homeToOpen` is `{subject: {kind: "pack", id: root}, grant}`. A later spawn by the same pack reuses the recorded home with no ask. `spaceHome === null` gives `{space: null, workspace: undefined, homeToOpen: null}` with no ask. `spawnBackend` picks the backend as below. The grant is spent only by a successful `openFleetHome`; `admitHome` does not spend it; a failed open leaves it approved; a spent grant refuses with "already spent" and records no home.
Kind: decision
Tested by: spawn-placement.test.ts "outside every plexer, spawn is headless unless the human chose one", "spawn resolves orch's space and the plexer's workspace apart (E8, E9, E10)", "a human's approval to open a home is spent only by a home that opened"
Code under test: packages/orch/src/daemon/server/spawn/placement.ts, packages/orch/src/daemon/server/home.ts, packages/orch/src/daemon/server/handlers/grant.ts, packages/orch/src/store/grant-rows.ts, packages/orch/src/store/home-rows.ts
Domain: inside in {true, false}; self in {orch id, null}; space in {null, named with home here, named with home on another plexer}; spaceHome in {role, null}; backendChosen in {true, false}; callerPlexer in {null, herdr}; grant in {approved, spent}
Model (spawnBackend):
- herdr probed, not chosen, outside, no space -> "headless"
- chosen, outside, home role -> "herdr"
- chosen, outside, spaceHome null -> "headless"
- not chosen, callerPlexer "herdr" -> "herdr"
- not chosen, space "team" -> "herdr"
Model (resolveSpawnPlacement):
- space00001 with herdr home -> space "space00001", workspace "w1", created 1, asked 0
- null space, inside, handle wF:p1 -> space null, workspace "wF", homeToOpen null, asked 0
- null space, inside, handle wZ:p9 (gone) -> {space: null, workspace: undefined, homeToOpen: null}
- null space, outside, approved -> asked 1, homeToOpen {pack subject, HOME_ACTION}; after openFleetHome, label "orch/work", homeHandle "w1", grantIsApproved false
- second resolve -> {space: null, workspace: opened.coordinate, homeToOpen: null}, created 1, asked 1
- spaceHome null -> {space: null, workspace: undefined, homeToOpen: null}, asked 0
- space00002 with tmux home only -> space "space00002", workspace undefined

## I-tests-3-35 Spawn registration writes one open interval per stated axis, none for an absent axis, and an unknown spawner makes a root of one with no lease
Statement: `registerSpawnedAgent` writes, in one transaction: the `agents` row (spawned_by, root_agent_id, harness_id, name); exactly one open `agent_forms` row `{form, since: now, until: null}`; a location `{host, cwd, since}`; an `agent_plexers` row only when `backendId` is stated; a handle interval only when `handle` is stated; a tuning interval `{model, thinking}`; an `agent_worktrees` row only for a worktree launch; and a lease `{agentId, orchId: spawner}` when the spawner is registered. An unregistered or absent spawner gives `spawned_by: null`, `root_agent_id: key`, and `currentLease` null.
Kind: structural
Tested by: spawn-registry.test.ts "records exactly one open form interval in the registration transaction", "writes the hub, environment, tuning, and lease", "an agent that states no plexer and no handle gets neither row", "worktree row is present only for a worktree launch", "an unknown or absent spawner produces a root pack of one and no lease"; spawn-identity.test.ts "a spawn stating no space records NO ROW"
Code under test: packages/orch/src/store/spawn-registration.ts, packages/orch/src/store/interval-rows.ts, packages/orch/src/store/lease-rows.ts
Domain: form in {tui, acp, oneshot, ...}; backendId present or absent; worktree present or absent; spawner in {registered, "not-registered", null}

## I-tests-3-36 Status row visibility: hidden states drop, a dead row drops unless --agent names it, and --all never revives a dead row
Statement: `scopeFleetRows(rows, opts)` filters through `keepsFleetRow`. A row whose `state` is in `opts.hide` is always dropped, even when `agentKey` names it. A row with exited true and alive false is dropped whether or not it recorded a result, and `all: true` does not keep it. A dead row named by `opts.agentKey` is kept. A live row is kept. The caller's own row sorts first.
Kind: decision
Tested by: status-headless.test.ts "drops an exited agent that finished, however much it recorded", "--hide removes the states it names; --agent brings one dead agent back", "--hide drops live rows in the states it names", "drops a dead row with no result or terminal state", "keeps a live row", "--all widens the scope without resurrecting empty dead rows"; status-filter-columns.test.ts "a hidden owner column leaves no shared-owner footer"
Code under test: packages/orch/src/commands/status/options.ts
Domain: alive/exited in {live, dead}; state in {working, done, exited}; agentKey set or unset; hide set; all in {true, false}
Model:
- dead, done, lastText "finished" -> []
- dead, exited, agentKey = key -> [row]
- dead, exited, agentKey = key, hide {exited} -> []
- [working, done], hide {done} -> [working]
- dead, working, lastText "" -> []
- live, working -> [row]
- dead, working, all true -> []

## I-tests-3-37 A linked-host agent's state is unknown until the host reports, is kept and marked unconfirmed when the link drops, and is never reaped
Statement: `buildFleetStatus` gives an agent registered via `registerHostedAgent` on a far host a row with `pid: null`, `alive: true` and `host.name` set to the host's name. `state` is "unknown" until a `transition` host event is applied through `applyHostEvent`, and then it is the reported `newState`. While the link is down or was never opened, `hostOffline` is `{lastSeen}`, where lastSeen is null if the host was never reached, and `exited` is false. A state reported before the drop is kept and rendered with "?". `startLivenessTick` never emits an event for that agent, never changes its stored state, and never reaps it.
Kind: state-machine
Tested by: status-linked-host.test.ts all six tests; process-place.test.ts "reads unknown while its link is down, never dead", "reads alive while its link is up, and unknown once it drops", "is dead only once its ending is recorded"
Code under test: packages/orch/src/daemon/server/fleet-status.ts, packages/orch/src/daemon/server/host-events.ts, packages/orch/src/daemon/server/status-report.ts, packages/orch/src/store/host-rows.ts
Domain: link in {never opened, open, dropped}; reported state in {none, working}
Model:
- open, no report -> state "unknown", alive true, pid null, hostOffline undefined
- open, report working -> "working", alive true
- never opened -> "unknown", hostOffline {lastSeen: null}, rendered "far never reached"
- dropped, no report -> "unknown", alive true, exited false, hostOffline {lastSeen}, rendered "far offline, last seen 4m ago"
- report working then dropped -> "working", hostOffline defined, rendered "working?"
- dropped, then tick three times -> events []; stored state "working"; view not null

## I-tests-3-38 A process is placed by its host: local processes are asked of the OS here, a linked host's process is never asked here, and a host with no link is unreachable
Statement: `placeProcess(orchDir, process)` returns kind "local" for a process on this machine, asked of the OS here by `processLiveness`, which returns "alive" or "dead". A process whose host has a link returns kind "linked" with the host and reads "unknown" from `processLiveness` and never "dead" from a local pid check. A process on a host orch has no link to returns kind "unreachable" and liveness "unknown". `placeAgent` for an agent a linked orchd runs gives a reference with no process row, and `agentLiveness` reads "unknown" while the link is down, "alive" while it is up, and "dead" only once the ending is recorded.
Kind: decision
Tested by: process-place.test.ts "is placed here and asked of the OS here", "is placed on that host, never here, even when its pid is alive here", "is unreachable and unknown, never asked of the OS here", "leaves a reference here and no process row", "reads unknown while its link is down, never dead", "reads alive while its link is up, and unknown once it drops", "is dead only once its ending is recorded"
Code under test: packages/orch/src/process-place.ts, packages/orch/src/local-process.ts, packages/orch/src/store/host-rows.ts, packages/orch/src/store/agent-rows.ts
Domain: host in {this host, linked far host, unlinked stranger}; link in {open, dropped}; ending in {none, recorded}

## I-tests-3-39 Owner label: a live holder by name (falling back to id), a dead holder as "no orch driving it (holder gone)", no lease as "no orch driving it"
Statement: `deriveDriveState(key, ...).owner`, `ownerLabel(row, fleetNames(...))` and the rendered OWNER cell agree. A lease with a live holder shows the holder's name from `names.agents`, or `holderId` when unnamed, and `row.lease` is `{holderId, holderAlive: true}`. A dead holder shows "no orch driving it (holder gone)" with `row.lease` `{holderId, holderAlive: false}`. No lease shows "no orch driving it" with `row.lease` null and `leaseKnown` true. The caller's own OWNER cell is "-". When all rows share one owner, the OWNER column becomes a footer "owner: <label>"; the column and footer are omitted when every other row is held and owned by the caller. A `stateFallback` "unknown" renders as "-" on the caller row and "unknown?" on others.
Kind: decision
Tested by: status-unleased.test.ts "leased by a live holder shows that holder", "a dead holder is shown as unleased with the holder gone", "an agent never leased shows no orch driving it"; status-owner-column.test.ts all tests
Code under test: packages/orch/src/agent/drive-state.ts, packages/orch/src/daemon/server/fleet-rows.ts, packages/orch/src/commands/status/table.ts
Domain: lease in {null, {holderAlive: true}, {holderAlive: false}}; holder named or unnamed; row is the caller or not
Model:
- live holder "live" -> "live"
- dead holder "dead" -> "no orch driving it (holder gone)"
- no lease -> "no orch driving it"
- holder orch00001 named "captain" -> "captain"; unnamed -> "orch00001"
- single dead-holder row -> no OWNER column; footer "owner: no orch driving it (holder gone)"

## I-tests-3-40 Tile placement is deterministic: the biggest pane splits its longer side, ties go to the top-left pane
Statement: `planTilePlacement(layout, policy)` with one pane follows `TileFirstSplit`: `rows` gives `down`, `columns` gives `right`, `longest-edge` gives the pane's longer edge. `openingPlacement(policy)` gives the same answer with no geometry, with `longest-edge` giving `right`. With two or more panes, every policy gives the same answer: the largest pane is `targetHandle`, ties go to the top-left pane, and it splits along its longer side, where a terminal cell is twice as tall as it is wide. The final grid does not depend on the order the plexer reports panes in.
Kind: decision
Tested by: tiling.test.ts, every test in describe "planTilePlacement"
Code under test: packages/orch/src/shared/tiling.ts, packages/orch/src/types/backend.ts
Domain: TileFirstSplit in {rows, columns, longest-edge}; split in {down, right}; pane counts 2 to 6; screens SCREEN 200x50, ULTRAWIDE 400x50, TALL 80x60
Model:
- one pane, rows -> down; columns -> right (every screen shape)
- one pane, longest-edge: ULTRAWIDE -> right; TALL -> down
- openingPlacement: rows -> {split: "down"}; columns -> {split: "right"}; longest-edge -> {split: "right"}
- stacked 200x25 x2, any policy -> {targetHandle: "%1", split: "right"}
- side-by-side 80x60 x2, any policy -> {targetHandle: "%1", split: "down"}
- %1 100x25, %2 100x25, %3 100x50, rows -> {targetHandle: "%3", split: "down"}
- equal panes %9@100,0 and %1@0,0, either order -> target "%1"
- fill SCREEN to 4 with rows: ["100x25@0,0", "100x25@0,25", "100x25@100,0", "100x25@100,25"]
- fill ULTRAWIDE to 4 with rows: ["200x25@0,0", "200x25@0,25", "200x25@200,0", "200x25@200,25"]
- fill SCREEN to 2: rows ["200x25@0,0", "200x25@0,25"]; columns ["100x50@0,0", "100x50@100,0"]
- fill ULTRAWIDE to 4 with longest-edge: ["100x50@0,0", "100x50@100,0", "100x50@200,0", "100x50@300,0"]

## I-tests-3-41 A tool call's retry is limited to what the caller marks retryable, within a fixed attempt budget
Statement: `runTool(bin, args, {attempts, delayMs, backoff, retryable}, plexerExecOptions(), executor)` returns the first successful output. A failure where `retryable(error)` is false is thrown on the first attempt. Failures that stay retryable use up `attempts` calls, and the thrown error names "N attempts". `observeToolExec` sees each attempt once, as `{attempt, ok, elapsedMs}`. The policy never names a harness. Under `TMUX_RETRY`, tmux's "error connecting to ... (No such file or directory)" is not retryable: `runToolBestEffort` gives up after one call and returns null, while "server busy" is retried.
Kind: decision
Tested by: tool-exec-retry.test.ts, all six tests in describe "every command into a harness or plexer retries on timing, not on being wrong"
Code under test: packages/orch/src/backends/tool-exec.ts, packages/orch/src/backends/tmux/cli.ts
Domain: outcome sequence of string or Error; retryable true or false; attempts = 4
Model:
- [busy, "started"], retryable -> "started"; observed [{1, false}, {2, true}]
- [busy, busy, "started"] -> "started", 3 calls
- [duplicate_name, ...], not retryable -> throws /duplicate_name/, 1 call
- 4 x busy, retryable -> throws /4 attempts/, 4 calls
- tmux no-server under TMUX_RETRY, best effort -> null, 1 call; tmux "server busy" -> "%3"

## I-tests-3-42 The tool gate decides run, lock or refuse from agent existence, read-only mode and locked commands, in that order
Statement: `gateToolCall(dir, settings, {key, cwd, tool, input, command, env})` returns `{ruling: "refuse", reason: "agent <key> does not exist"}` for an unknown key, and checks this before any read-only ruling. With `env.ORCH_READ_ONLY`, the ruling is `refuse` for Bash, `run` for reads, `run` for writes under `ORCH_OUT_DIR`, and `refuse` for every other write. A command matching `locked_commands.commands` gets `{ruling: "lock", lockWaitMs: settings.timeouts.lock_wait_ms, command: "...lock -- '<cmd>'"}`. Everything else is `run`. The read-only gate itself (`readOnlyRefusal`) refuses any write outside the output directory, with the refusal naming the file.
Kind: decision
Tested by: tool-gate-rpc.test.ts, all six tests in describe "tool-gate RPC handler"; read-only.test.ts "a write inside the output directory runs", "a write to the output directory itself or outside it is refused, and the refusal names the file", "with an output directory, a tool that is neither a read nor a write of one file is refused"
Code under test: packages/orch/src/daemon/server/handlers/tool-gate.ts, packages/orch/src/policy/read-only.ts
Domain: ruling in {run, lock, refuse}; tool in {Bash, Write, Read}; ORCH_READ_ONLY set or unset; ORCH_OUT_DIR set or unset; locked_commands ["bun test"]
Model:
- unknown key, Write, read-only -> refuse "agent <key> does not exist"
- Bash "ls", no env -> run
- Bash "bun test a.test.ts" -> lock, lockWaitMs = timeouts.lock_wait_ms
- Bash "ls", read-only -> refuse "orch refused this tool: this agent is read-only."
- Write /out/a.md, read-only, out /out -> run; Write /w/a.md -> refuse
- Read, read-only -> run

## I-tests-3-43 The work loop claims only as a registered live agent, reports to whoever enqueued, and a task's dispatch id must match its current attempt
Statement: `runWorkLoop` writes `attemptsOf(task).agentId` as the runner's minted agent id. It never hands work to an idle presence that has no live registered agent row: no attempt and no event. It drains the queue even when the enqueuer has ended and no lease is open. Every task `NotifyEvent` it publishes has `key` equal to the enqueuer and `newState` going through `claimed` then `done`. `statusSpeaksForTask(status, task)` is false for null, true for `{}` or a matching `dispatchId`, and false for a different `dispatchId`.
Kind: protocol
Tested by: work-loop-identity.test.ts "a claim records the minted agent id, not the presence key", "an idle process with no registered agent row is never handed pack work", "Cq1: the pack drains its own queue with its orch dead and no lease in force"; work-loop-binding.test.ts "statusSpeaksForTask verifies the current attempt dispatch id", "every task event the work loop publishes is keyed to whoever enqueued it"; work-survives-its-spawner.test.ts (work loop facet)
Code under test: packages/orch/src/daemon/server/work-loop.ts, packages/orch/src/queue.ts, packages/orch/src/store/task-rows.ts
Domain: task states claimed, done; status dispatchId in {absent, mine, other}, or a null status
Model:
- statusSpeaksForTask(null) -> false; ({}) -> true; ({dispatchId: "mine"}) -> true; ({dispatchId: "other"}) -> false
- events: newState ["claimed", "done"], key ["enq", "enq"]

## I-tests-3-44 The worker header is composed from capabilities and always strips back to the bare task
Statement: `stripWorkerHeader(workerPrompt(task, false, integration, opts))` returns `task` for any adapter and any opts, including `readOnly` and `appendedEntries`. `workerPrompt(task, false, i)` equals `${workerHeaderFor(i)}\n\ntask`. Each header clause depends only on its capability. `maySpawn` picks "you may orch spawn" or "never spawn". `readOnly` omits the verify, gated and worktree clauses, and `readOnly.out` replaces "You change no file" with "You write files only inside <out>". `orch_send` appears only when `spawnerRepliable` is true and the worker has peer tools (`workerPeerTools`, or `maySpawn` on pi). `orch_ask` appears only when the bridge `takes` includes `answer` and `asks` is "tool"; with `asks: "turn"`, or hooks that report `prompt`, the header says "end your turn with the question as your last line". `appendedEntries` always end the header, in order. The header never contains "orch lock", "pane" or "workspace". `workerHeaderContextOf` carries no `verifyCommands` and no `gatedCommands`.
Kind: decision
Tested by: worker-prompt.test.ts all tests in "worker prompt capability composition" and "the user's prompt entries"
Code under test: packages/orch/src/worker-prompt.ts, packages/orch/src/policy/spawner.ts, packages/orch/src/daemon/server/status-events.ts, packages/orch/src/settings/append-system.ts
Domain: ADAPTER_IDS claude, codex, pi; bridge.takes a subset of {dispatch, steer, answer, model}; asks in {tool, turn}; hooks.reports a subset of {start, prompt}
Model:
- spawnerRepliable false or absent, pi -> no orch_send
- spawnerRepliable true, no peer tools, pi -> no orch_send
- spawnerRepliable true plus workerPeerTools, pi -> contains `orch_send target "spawner"`
- spawnerRepliable true plus maySpawn, pi -> orch_send; claude -> no orch_send
- spawnerRepliable true, codex -> no orch_send
- bridge takes without answer, asks tool -> no orch_ask
- verifyCommands [] -> "Run the tests and typechecks this repository already has."; non-empty -> "Verify with, over only the files you edited: <list>."
- gatedCommands [] -> no "approval"

## I-tests-3-45 The worker tool allowlist always carries orch's own tools, and peer tools appear only when the fleet enables them
Statement: `policyTools(workerPolicyFrom(settings))` is `undefined` when `workers.allow_tools` is empty. Otherwise it is allow_tools plus `orch_ask`, plus `orch_agents`, `orch_send` and `orch_read` when `fleet.worker_peer_tools` is set. `readOnlyPolicy(settings, {out}, tools)` gives `allowTools` = reads, plus writes when `out` is not null, plus the same orch tools, with `inheritMcp` false and `builtinTools` true. `workerPolicyFrom(settings).readOnly` is null. `contextArgv(switches, {workers, worker})` emits the `mcp` switch unless `inheritMcp`, the `skills` switch unless `inheritSkills`, and the `lead` switch only when `worker` is true and a policy is present; with no policy it emits nothing.
Kind: decision
Tested by: worker-tools.test.ts all tests in describe "worker tool policy"
Code under test: packages/orch/src/policy/workers.ts
Domain: worker_peer_tools in {false, true}; allow_tools in {[], [read], [read, bash]}; out in {null, /repo/out}
Model:
- allowlist() and allowlist(true) -> undefined
- allowlist(false, [read, bash]) -> "read,bash,orch_ask"
- allowlist(true, [read]) -> "read,orch_ask,orch_agents,orch_send,orch_read"
- readOnly out null, peer -> [read, grep, orch_ask, orch_agents, orch_send, orch_read]; no peer -> [read, grep, orch_ask]
- readOnly out "/repo/out" -> [read, grep, edit, write, orch_ask]
- contextArgv default policy -> ["--no-mcp", "--no-skills"]; inheritSkills -> ["--no-mcp"]; both inherit -> []; both inherit plus worker -> ["--no-monitor"]; worker without policy -> []

## I-tests-3-46 Worktree providers never merge destructively: a failed landing aborts, and only discard forces
Statement: for `worktreeProvider(id)` with id in {git, worktrunk}: `land` returns "fast-forward" or "rebase". On failure it runs `merge --abort` for git or `rebase --abort` for worktrunk, then throws with "both branches were left untouched". Git lands in the checkout that holds the base; when no checkout holds the base, git uses `fetch . <branch>:<base>`, which is fast-forward only. `remove` with `discard: false` uses `worktree remove` and `branch -d`, or `--foreground` for worktrunk. With `discard: true` it adds `--force` and `-D`, or `--force --force-delete` for worktrunk. `create` refuses a name that is a path ("Invalid worktree name") and passes `timeout_ms` to every exec. `resolveWorktreeIntent` returns null when nothing asked for a worktree; a named provider wins over the setting; an unknown provider throws an error that lists "git, worktrunk". The worktrunk binary is WORKTRUNK_BIN first, then the first name in `worktrunk_commands` found on PATH. WindowsApps/wt is never taken; when nothing is found, `unavailable()` names "worktrees.worktrunk_commands" and nothing runs.
Kind: decision
Tested by: worktree-providers.test.ts "git provider" (all), "worktrunk provider" (all), "whether a launch wants a worktree" (all), "finding the worktrunk binary" (all)
Code under test: packages/orch/src/worktrees/registry.ts, packages/orch/src/worktrees/git.ts, packages/orch/src/commands/spawn/flags.ts
Domain: WorktreeProviderId in {git, worktrunk}; discard in {false, true}
Model:
- intent {wanted: false, provider: undefined} -> null
- {wanted: true}, worktrees.provider worktrunk -> "worktrunk"
- {wanted: false}, defaults.worktree true -> "git"
- {wanted: false, provider: "worktrunk"} -> "worktrunk"
- provider "svn" -> throws "git, worktrunk"

## I-tests-3-47 The worker and session logs are ordered and parse strictly: a malformed line is refused with its line number, and an agent's log is read only through the one reader
Statement: `appendSessionEntries(path, entries)` appends across calls, and `parseSessionLog(text)` returns the entries in order. A malformed JSON line, a `null` line, an unknown role, a bad `isError` type, or a tool call with no `arg` throws with "line N", where N is the 1-based line number. An empty log parses to []. A final line without a newline is accepted. A blank line in the middle is refused. `readAgent(reader, agent, {kind: "session" | "tail" | "result"})` reads the orchd transcript for a recorded form and returns `found` with the view entries, the sessionPath, and the result payload `{text, task}`.
Kind: data
Tested by: session-log.test.ts "appends entries across calls and parses them in order", "reports the line number of malformed JSON and malformed entries", "accepts every entry field, an empty log and a final line without a newline", "readAgent reads an orchd transcript for a recorded form"; transcript.test.ts (single-example parse checks, see Questions)
Code under test: packages/orch/src/agent/session-log.ts, packages/orch/src/agent/read.ts
Domain: entries role in {user, assistant, tool}; malformed inputs "{", "null", {"role":"other"}, {"role":"tool","isError":"yes"}, a tool call with no arg

## I-tests-3-48 A rename sets orch's name and the plexer's pane chrome in one command; a plexer refusing the chrome never unwrites the name
Statement: `cmdRename` sets the agent's name in orch and the pane border through the labeling role in one command. The response reports the two outcomes separately: `{renamed: true, chrome: "renamed"}`, or `{renamed: true, chrome: "failed", chromeError}` when the plexer refuses. A chrome failure never undoes the orch name. `--pane` changes only the border, leaving the orch name as it was.
Kind: protocol
Tested by: rename-syncs-the-pane-border.test.ts "one rename sets orch's name AND the plexer chrome", "the response states the two outcomes SEPARATELY", "a plexer that refuses the chrome never unwrites orch's own name", "--pane still gives the border something DIFFERENT, and leaves the name alone"
Code under test: packages/orch/src/commands/lifecycle/rename.ts, packages/orch/src/store/agent-view.ts
Domain: chrome in {renamed, failed}; flag --pane present or absent

## I-tests-3-49 A restart in another form ends the old form before starting the new one, and a refused switch leaves the open form unchanged
Statement: `switchForm(state, agent, adapter, form)` and `restartPipes(state, agent, adapter)` refuse, before anything is ended, when the harness lacks the role the form needs, when the backend does not run the form, when no session id is recorded, when the binding does not share sessions with its TUI, or when the binding offers neither `load` nor `resume`. A refusal leaves `formOf` unchanged. A successful switch to acp ends the PTY, loads the session and replays the log. A switch to tui ends the pipes and runs the adapter's resume argv in a PTY, for the same agent id. A binding offering `resume` and not `load` receives `session/resume`. A start that throws during a switch leaves the form as it was. A rejected `session/load` leaves the session log holding what it held.
Kind: state-machine
Tested by: restart-form.test.ts "an acp agent restarted to tui ends its session, releases its pipes and runs the resume argv in a PTY, same agent", "that agent restarted back to acp ends the PTY, loads the session and replays the whole log", "a binding that offers resume and not load receives session/resume", "a restart with no form on an acp agent starts the binding again on its session id", "a harness without the role the form needs", "a backend that does not offer the stdio the form needs", "an agent with no recorded session id", "a binding that does not share sessions with its TUI", "a binding that offers neither load nor resume", "restarting an acp agent whose binding offers neither load nor resume, with a session id recorded", "a start that throws during a switch leaves the open form the old one", "a session/load the agent rejects leaves the session log holding what it held", "a tui agent on a backend with no pipes, restarted to acp, is refused and keeps running in tui"
Code under test: packages/orch/src/daemon/server/handlers/restart-form.ts, packages/orch/src/daemon/server/handlers/lifecycle.ts, packages/orch/src/daemon/server/handlers/relaunch.ts, packages/orch/src/agent/session-log.ts, packages/orch/src/store/agent-view.ts
Domain: form in {acp, tui}; binding offers in {load, resume, neither}; sharesSessions in {true, false}; session id in {recorded, absent}; backend runs the form in {yes, no}
Model:
- acp -> tui: refused with "harness pi has no tui form" when adapter resume is null; formOf stays "acp"
- tui -> acp, backend headless without acp: refused "cannot switch switcher to acp: its backend headless does not run that form"; no PTY, no pipes
- tui, no session id, switch to acp: refused "cannot switch switcher to acp: no session id is recorded"
- tui, sharesSessions false, switch to acp: refused "cannot switch switcher to acp: the pi binding does not share sessions with its TUI"
- tui, neither load nor resume, switch to acp: refused "cannot switch switcher to acp: the pi binding does not offer session load"; the spawned pipe is killed; formOf stays "tui"
- acp -> tui, pty spawn rejects "pty start failed": reason "pty start failed"; formOf stays "acp"

## I-tests-3-50 A request sent with the same id runs once and gets the first answer again, and a receipt is forgotten after its time to live
Statement: `Receipts.once(id, run)` runs `run` at most once per id while the receipt lives. A second call with the same id, whether the first has finished or still runs, gets the same answer, including a refusal, and does not start a second run. Different ids each run. A receipt older than its time to live is forgotten, so the next call with that id runs again. `subscriberBehind(behind, limit)` is false when no limit is set, and true only when `behind` exceeds `limit`.
Kind: protocol
Tested by: receipts.test.ts "the same id runs once and gets the first answer again", "a request sent again while the first still runs waits for it", "a refusal is the answer too: it is given again and nothing runs twice", "two ids both run", "a receipt older than its time to live is forgotten", "nothing bounds it when no limit is set", "it is behind only past the limit"
Code under test: packages/orch/src/daemon/server/receipts.ts, packages/orch/src/daemon/server/rpc.ts
Domain: id reused or new; run outcome in {resolved, pending then resolved, rejected}; ttl boundary at 100 ms (receipt at 1000, expired at 1101, live at 1100); subscriber behind counts 10, 11, 1000000 with limits 10, undefined

## Questions
- Merged from the 340-358 slice report, the 320-339 report and the 276-299 and 300-319 reports. Those four were written by subagents that read the test files and grepped src. I did not re-read every src file they cite. Statements about exact src behaviour (for example the step order inside `checkWall`, and the `selectRuns` sort order) should be checked against the source.
- Section I-tests-3-27 (space interval) claims `setSpace` throws and writes nothing for an unknown space. The source of that claim is the space-policy and spawn-identity tests. Confirm the code path.
- Section I-tests-3-33 covers the doctor warning inside a capacity section. This merges two concerns. Split it if the reviewer wants a single law per section.
- Sections I-tests-3-47 and I-tests-3-48 are data and protocol laws with few general rules. They are the weakest of the set.
- transcript.test.ts law that empty text parts never contribute and the last non-empty assistant wins was not given its own section. It belongs in I-tests-3-47 if wanted.
- thinking-resolution.test.ts title "bare model with no setting yields harness default" contradicts the resolveThinking doc comment ("the harness's own default is never an answer"). The "medium" the test gets comes from SETTINGS_DEFAULTS.defaults.thinking. Treat I-tests-3-14 as stated by the tests, with this conflict unresolved.
- store-queue.test.ts "retention deletes only settled tasks" uses an `as {until: number}` cast, which breaks CLAUDE.md Rule 13. Not an invariant; noted only.
- store-task-rows.test.ts "two concurrent claims" comment refers to an interval trigger, while the schema inventory test says there are no triggers. The comment looks stale.
- store-rebuild-schema.test.ts says "all twelve partial unique indexes", but the inventory lists more one_* indexes (one_open_link, one_agent_per_session). Whether every partial index is covered is unconfirmed; I-tests-3-2 lists only the twelve.
- settings-watch.test.ts tests `watchSettings`, an fs watcher on settings.json. CLAUDE.md Rule 18 forbids fs.watch for state, but settings.json is config, so it may be exempt. Not made into an invariant.
- The orphan sort order "by id" in unleased-agents.test.ts is inferred from one example, where id and name are equal. It could be by name.
- Eleven test files in tests-3 yield no general invariant and are omitted: reset-build-safety, shell, setup-io, setup-flags (kept only as lesser laws in the 276-299 report, not as sections), setup-smoke, setup-wizard, skill-store-and-links, spawn-preferred-models, spawn-tab-label, status-live (refresh controller), and status-renders-one-row-shape (formatting). Ask if you want any of them.
- Not in the 48 sections: the lesser laws from the 276-299 slice (skills install and links, setup wizard pickers, shellCommand quoting, editor-mode TTY rule, model-assignment flags), and the 340-358 notes on the viewer planner and spawn-preferred-models.
