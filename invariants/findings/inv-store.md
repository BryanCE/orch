## I-store-1 Every task has exactly one scope
Statement: `tasks` has exactly one of `scopeAgentId`, `scopePackId`, and `scopeSpaceId` non-NULL.
Kind: data
Enforced at: `packages/orch/src/db/schema.ts:480`
Relied on at: `packages/orch/src/queue.ts:88`
Tested by: none
Strength: enforced

## I-store-2 A task has at most one open attempt, and a closed attempt has an outcome
Statement: `task_attempts` has at most one row per `taskId` with `until IS NULL`; `until` is NULL iff `outcome` is NULL.
Kind: data
Enforced at: `packages/orch/src/db/schema.ts:500`
Relied on at: `packages/orch/src/queue.ts:242`
Tested by: none
Strength: enforced
Domain: outcomes `done`, `failed`, NULL

## I-store-3 Failed attempts require an error; results belong only to done attempts
Statement: A `task_attempts` row with outcome `failed` has non-NULL `error`; a row whose outcome is not `done` has NULL `result`.
Kind: data
Enforced at: `packages/orch/src/db/schema.ts:503`
Relied on at: `packages/orch/src/queue.ts:269`
Tested by: none
Strength: enforced
Domain: outcomes `done`, `failed`, NULL

## I-store-4 Agent timeline satellites have at most one open row per agent and strictly positive closed intervals
Statement: `agent_hosts`, `agent_processes`, `agent_handles`, `agent_spaces`, `agent_tunings`, and `agent_forms` enforce unique open rows per agent; each closed interval has `until > since`.
Kind: data
Enforced at: `packages/orch/src/db/schema.ts:294`, `packages/orch/src/db/schema.ts:311`, `packages/orch/src/db/schema.ts:324`, `packages/orch/src/db/schema.ts:335`, `packages/orch/src/db/schema.ts:346`, `packages/orch/src/db/schema.ts:407`
Relied on at: `packages/orch/src/store/interval-rows.ts:1`
Tested by: none
Strength: enforced

## I-store-5 A host has at most one current plexer installation and host-link interval
Statement: `host_plexers` has at most one row per `(hostId, plexerId)` with `until IS NULL`; `host_links` has at most one open row per `hostId`; both closed intervals satisfy `until > since`.
Kind: data
Enforced at: `packages/orch/src/db/schema.ts:128`, `packages/orch/src/db/schema.ts:153`
Relied on at: `packages/orch/src/store/host-rows.ts:1`
Tested by: none
Strength: enforced

## I-store-6 A lease is either open with no release reason, or closed with a permitted reason
Statement: `agent_leases` has at most one open lease per `agentId`; closed rows have `until > since` and a non-NULL `releaseReason` in `released`, `handoff`, `adopted`, `expired`; open rows have NULL reason; `orchId` differs from `agentId`.
Kind: data
Enforced at: `packages/orch/src/db/schema.ts:426`
Relied on at: `packages/orch/src/store/lease-rows.ts:1`
Tested by: none
Strength: enforced
Domain: release reasons `released`, `handoff`, `adopted`, `expired`, NULL

## I-store-7 An event-log cursor is valid only for its originating log and retained contiguous range
Statement: `ReplayBuffer.resume` returns NULL if log identity differs, cursor exceeds newest sequence, cursor predates the retained contiguous range, or more than `REPLAY_WINDOW` events are missed; otherwise it returns the buffered valid events.
Kind: decision
Enforced at: `packages/orch/src/daemon/server/replay.ts:54`
Relied on at: `packages/orch/src/daemon/server/replay.ts:48`
Tested by: none
Strength: enforced
Domain: conditions `log mismatch`, `seq > newest`, `seq < oldest - 1`, missed count `> REPLAY_WINDOW`, otherwise
Model: mismatch → NULL; future cursor → NULL; gap → NULL; missed count > 1,000 → NULL; otherwise → buffered events

## I-store-8 Task state is derived with cancellation precedence
Statement: `task_states.state` resolves in order: cancellation → `cancelled`; unclaimable and gone scope → `unrunnable`; no attempt → `queued`; open latest attempt → `claimed`; otherwise latest outcome.
Kind: state-machine
Enforced at: `packages/orch/src/db/schema.ts:551`
Relied on at: `packages/orch/src/queue.ts:43`
Tested by: none
Strength: enforced
Domain: `cancelled`, `unrunnable`, `queued`, `claimed`, `done`, `failed`
Model: cancellation present → cancelled; else unclaimable and scope gone → unrunnable; else no attempt → queued; else open attempt → claimed; else latest outcome (`done` or `failed`)

## I-store-9 Grant state is derived from spend, denial, then approval
Statement: `grant_states.state` is `spent` if a spend exists, otherwise `denied` if a denial exists, otherwise `pending` if no approval exists, otherwise `approved`.
Kind: decision
Enforced at: `packages/orch/src/db/schema.ts:581`
Relied on at: `packages/orch/src/store/grant-rows.ts:1`
Tested by: none
Strength: enforced
Domain: `spent`, `denied`, `pending`, `approved`
Model: spend → spent; else denial → denied; else no approval → pending; else approved

## I-store-10 Outbox deliveries are retried, awaited, or made undeliverable according to outcome
Statement: An acknowledged delivery closes as delivered; `gone` and exhausted failed attempts close as undeliverable; other failures and queued deliveries are rescheduled, with queued deliveries marked awaiting acknowledgement.
Kind: state-machine
Enforced at: `packages/orch/src/daemon/server/outbox.ts:57`
Relied on at: `packages/orch/src/daemon/server/outbox.ts:125`
Tested by: none
Strength: enforced
Domain: delivery outcomes `acked`, `gone`, `failed`, `queued`; attempt results `delivered`, `retried`, `awaiting`, `undeliverable`, `in-flight`, `skipped`
Model: `acked` → delivered; `gone` → undeliverable; `failed` and attempts + 1 ≥ maxAttempts → undeliverable; otherwise bump attempt; `queued` → awaiting; otherwise → retried

## I-store-11 Receipt requests execute once while their receipt remains retained
Statement: `Receipts.once` returns the existing promise for a retained request id and invokes `run` only for a request id not currently retained.
Kind: protocol
Enforced at: `packages/orch/src/daemon/server/receipts.ts:19`
Relied on at: `packages/orch/src/daemon/server/state.ts:55`
Tested by: none
Strength: enforced

## I-store-12 Store rebuild invalidates database connections and bridge links
Statement: `reopenReplacedStore` closes all store connections and drops all bridge links so future reads use the replacement store and bridges reattach.
Kind: structural
Enforced at: `packages/orch/src/daemon/server/store-recovery.ts:9`
Relied on at: `packages/orch/src/daemon/server/store-recovery.ts:7`
Tested by: none
Strength: enforced

## Questions
- Which tests directly exercise these schema constraints and daemon decision tables?
