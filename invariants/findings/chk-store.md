## I-store-1 Every task has exactly one scope
Verdict: confirmed
Why: `tasks_exactly_one_scope` CHECK enforces sum of the three non-NULL predicates equals 1 (`packages/orch/src/db/schema.ts:470-473`); task writer supplies those scope columns in `packages/orch/src/store/task-rows.ts:80-82`.
Corrected statement: —
Model: —
Pure function: none

## I-store-2 A task has at most one open attempt, and a closed attempt has an outcome
Verdict: confirmed
Why: partial unique index and paired-null CHECK enforce these properties; outcome domain is constrained (`packages/orch/src/db/schema.ts:489-495`).
Model: —
Pure function: none

## I-store-3 Failed attempts require an error; results belong only to done attempts
Verdict: confirmed
Why: CHECK constraints require an error for `failed` and NULL result except for `done` (`packages/orch/src/db/schema.ts:496-497`); outcome domain is `done`, `failed`, NULL (`:492`).
Model: —
Pure function: none

## I-store-4 Agent timeline satellites have at most one open row per agent and strictly positive closed intervals
Verdict: confirmed
Why: Each named satellite has a partial unique index on agent id where `until IS NULL`, and its interval CHECK requires `until > since` when closed (`packages/orch/src/db/schema.ts:294-348`, `396-407`).
Model: —
Pure function: none

## I-store-5 A host has at most one current plexer installation and host-link interval
Verdict: confirmed
Why: Partial unique indexes and interval CHECKs enforce both claims (`packages/orch/src/db/schema.ts:128-132`, `153-158`).
Model: —
Pure function: none

## I-store-6 A lease is either open with no release reason, or closed with a permitted reason
Verdict: confirmed
Why: Constraints enforce uniqueness, allowed reasons, positive closed interval, NULL pairing, and distinct agent/orch ids (`packages/orch/src/db/schema.ts:410-418`). Domain: `released`, `handoff`, `adopted`, `expired`, NULL.
Model: —
Pure function: none

## I-store-7 An event-log cursor is valid only for its originating log and retained contiguous range
Verdict: confirmed
Why: `resume` rejects changed log, future sequence, pruned gap, or more than `REPLAY_WINDOW` missed events (`packages/orch/src/daemon/server/replay.ts:54-59`); it requests one extra event to detect overflow. `REPLAY_WINDOW` is 1,000 (`:29`).
Model: log mismatch → NULL; seq > newest → NULL; seq < oldest - 1 → NULL; missed events > 1,000 → NULL; otherwise → buffered valid events.
Pure function: none (`ReplayBuffer.resume` is a method and reads store state)

## I-store-8 Task state is derived with cancellation precedence
Verdict: confirmed
Why: The view's CASE order and latest-attempt join implement the stated precedence (`packages/orch/src/db/schema.ts:607-651`).
Model: cancellation → cancelled; else unclaimable and scope gone → unrunnable; else no attempt → queued; else open latest attempt → claimed; else latest outcome (`done` or `failed`).
Pure function: none (SQL view)

## I-store-9 Grant state is derived from spend, denial, then approval
Verdict: confirmed
Why: The grant-state view CASE applies spend, denial, missing approval, then approved (`packages/orch/src/db/schema.ts:656-671`).
Model: spend → spent; else denial → denied; else no approval → pending; else approved.
Pure function: none (SQL view)

## I-store-10 Outbox deliveries are retried, awaited, or made undeliverable according to outcome
Verdict: confirmed
Why: `attemptDelivery` handles ack, gone, exhausted failure, queued, and remaining failure in that order (`packages/orch/src/daemon/server/outbox.ts:67-108`).
Model: acked → delivered; gone → undeliverable; failed with attempts + 1 ≥ maxAttempts → undeliverable; otherwise bump attempt; queued → awaiting; other failed → retried. Attempt results additionally include `in-flight` and `skipped` (`:19`, `:54`). Delivery domain: `acked`, `gone`, `failed`, `queued`.
Pure function: none (`attemptDelivery` performs I/O)

## I-store-11 Receipt requests execute once while their receipt remains retained
Verdict: confirmed
Why: `Receipts.once` returns the stored promise for a retained id and calls `run` only on a miss (`packages/orch/src/daemon/server/receipts.ts:19-31`). Expired entries are pruned before lookup.
Model: retained id → return existing promise; absent/expired id → invoke run and retain promise.
Pure function: none (`Receipts.once` mutates instance state)

## I-store-12 Store rebuild invalidates database connections and bridge links
Verdict: confirmed
Why: `reopenReplacedStore` calls `closeAllStores()` and `dropLinks()` (`packages/orch/src/daemon/server/store-recovery.ts:8-11`).
Model: —
Pure function: none
