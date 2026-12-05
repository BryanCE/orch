## I-inv-daemon-work-1 An HTTP exchange dispatches no request line until its complete Content-Length body is available.
Verdict: confirmed
Why: `envelopeReader` returns while buffered bytes are fewer than `exchange.unread`; `readBody` runs only after that check (packages/orch/src/daemon/server/http-envelope.ts:115-119).
Model: none
Pure function: none

## I-inv-daemon-work-2 HTTP envelope requests are POSTs to `/rpc` or `/next`, with a valid Content-Length and, when configured, the matching bearer token.
Verdict: corrected
Why: Routes, method, and safe integer Content-Length are checked; authorization compares the configured token to a value that may be raw or have an optional Bearer prefix, so bearer scheme is not required (packages/orch/src/daemon/server/http-envelope.ts:50-73).
Corrected statement: Other paths receive 404, other methods 405, missing/invalid length 411, and configured-token mismatch 401; accepted routes are `/rpc` and `/next`. Authorization text is trimmed and an optional `Bearer ` prefix is stripped before exact token comparison.
Model: unknown route → 404; non-POST → 405; invalid/missing Content-Length → 411; configured token mismatch → 401; otherwise exchange accepted
Pure function: none

## I-inv-daemon-work-3 A `/rpc` exchange ends only after all body bytes are read and all nonempty request lines are answered.
Verdict: confirmed
Why: `exchangeAnswered` checks unread and owed equal zero; `/rpc` ends on this condition in envelope and RPC handling (packages/orch/src/daemon/server/http-envelope.ts:44-45,90-91; rpc.ts:81).
Model: none
Pure function: exchangeAnswered (packages/orch/src/daemon/server/http-envelope.ts)

## I-inv-daemon-work-4 Outbox delivery attempts for the same directory and message id never run concurrently.
Verdict: confirmed
Why: The composite directory/id key is checked before insertion and removed in `finally` (packages/orch/src/daemon/server/outbox.ts:52-55,103-105).
Model: none
Pure function: none

## I-inv-daemon-work-5 An outbox delivery outcome is settled as delivered, undeliverable, awaiting acknowledgement, or retryable; `gone` is terminal.
Verdict: confirmed
Why: Every `OutboxDelivery` member is handled, with `gone` terminal and failed attempts terminal at the configured limit (packages/orch/src/daemon/server/outbox.ts:61-95; packages/orch/src/types/daemon.ts:245).
Model: `acked` → delivered; `gone` → undeliverable; `failed` and attempts+1 >= maxAttempts → undeliverable; `queued` → awaiting; remaining `failed` → retried; already in flight → in-flight; closed row → skipped
Pure function: none

## I-inv-daemon-work-6 A task's `working` status settles dispatch only when its `dispatchId` is absent/null or equals the current attempt's id.
Verdict: confirmed
Why: Null status is rejected; absent/null dispatch id or equality with current attempt id is accepted (packages/orch/src/daemon/server/work-loop.ts:80-83).
Model: no status → false; status dispatch id null/undefined → true; status dispatch id equal to current attempt id (including both undefined) → true; otherwise → false
Pure function: statusSpeaksForTask (packages/orch/src/daemon/server/work-loop.ts)

## I-inv-daemon-work-7 A wake resolves every waiter parked on the current wake promise, and each waiter resolves at most once.
Verdict: confirmed
Why: `wake` resolves and replaces the shared promise; each `next` waiter uses a settled guard and resolves from wake, abort, or timeout (packages/orch/src/daemon/server/wake.ts:22-43).
Model: none
Pure function: none

## I-inv-daemon-work-8 A repeated transition/asking/closed/task event for the same signature is suppressed for the fixed repeat window.
Verdict: confirmed
Why: The event union is transition, asking, message, closed, task; signatures and the 120000ms window are applied before publishing (packages/orch/src/types/notify.ts:42-47; packages/orch/src/daemon/server/events.ts:19-57,71).
Model: event types `transition`, `asking`, `message`, `closed`, `task`; signature seen within 120000 ms → suppress; otherwise record signature and publish; message signatures use empty old-state/dispatch/task/ask/gave-up fields
Pure function: isRepeatTransition (packages/orch/src/daemon/server/events.ts)

## I-inv-daemon-work-9 A question-change notification wakes every waiter registered for that agent; a waiter unregisters itself on notification or timeout.
Verdict: confirmed
Why: Notification wakes a snapshot of the set; wake clears timer and unregisters, deleting the empty set (packages/orch/src/daemon/server/question-waiters.ts:4-22).
Model: none
Pure function: none

## I-inv-daemon-work-10 Command locks block on a matching lock held by any process whose liveness is not `dead`.
Verdict: confirmed
Why: Matching rows are selected and the first non-own row whose liveness is not dead blocks (packages/orch/src/daemon/server/handlers/command-lock.ts:91-99).
Model: own holder → ignore; other holder dead → ignore; other holder alive or unknown → block
Pure function: none
