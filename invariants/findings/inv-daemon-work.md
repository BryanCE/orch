## I-inv-daemon-work-1 An HTTP exchange dispatches no request line until its complete Content-Length body is available.
Statement: `envelopeReader` retains an incomplete body; `readBody` dispatches only after `buffer.length >= exchange.unread`.
Kind: protocol
Enforced at: packages/orch/src/daemon/server/http-envelope.ts:104, packages/orch/src/daemon/server/http-envelope.ts:81
Relied on at: packages/orch/src/daemon/server/http-envelope.ts:92
Tested by: none
Strength: enforced

## I-inv-daemon-work-2 HTTP envelope requests are POSTs to `/rpc` or `/next`, with a valid Content-Length and, when configured, the matching bearer token.
Statement: Other paths receive 404, other methods 405, missing/invalid length 411, and token mismatch 401; accepted routes are `/rpc` and `/next`.
Kind: protocol
Enforced at: packages/orch/src/daemon/server/http-envelope.ts:37, packages/orch/src/daemon/server/http-envelope.ts:53, packages/orch/src/daemon/server/http-envelope.ts:72
Relied on at: packages/orch/src/daemon/server/http-envelope.ts:104
Tested by: none
Strength: enforced
Domain: paths `/rpc`, `/next`; method `POST`; token null or exact bearer match

## I-inv-daemon-work-3 A `/rpc` exchange ends only after all body bytes are read and all nonempty request lines are answered.
Statement: `exchangeAnswered` is true iff `unread === 0 && owed === 0`; `/rpc` closes after that condition.
Kind: protocol
Enforced at: packages/orch/src/daemon/server/http-envelope.ts:44, packages/orch/src/daemon/server/http-envelope.ts:91
Relied on at: packages/orch/src/daemon/server/rpc.ts:75
Tested by: none
Strength: enforced

## I-inv-daemon-work-4 Outbox delivery attempts for the same directory and message id never run concurrently.
Statement: `attemptDelivery` returns `in-flight` if `${orchDir}\u0000${message.id}` is already in the module-level `inFlight` set, and removes the key in `finally`.
Kind: protocol
Enforced at: packages/orch/src/daemon/server/outbox.ts:17, packages/orch/src/daemon/server/outbox.ts:52
Relied on at: packages/orch/src/daemon/server/outbox.ts:120
Tested by: none
Strength: enforced

## I-inv-daemon-work-5 An outbox delivery outcome is settled as delivered, undeliverable, awaiting acknowledgement, or retryable; `gone` is terminal.
Statement: `acked` marks delivered; `gone` marks undeliverable; failed attempts at `maxAttempts` mark undeliverable; queued outcomes become awaiting; other retryable outcomes bump attempt and retry time.
Kind: state-machine
Enforced at: packages/orch/src/daemon/server/outbox.ts:52
Relied on at: packages/orch/src/daemon/server/outbox.ts:123
Tested by: none
Strength: enforced
Domain: `OutboxDelivery` outcomes `acked`, `gone`, `failed`, `queued`; attempt result `delivered`, `retried`, `awaiting`, `undeliverable`, `in-flight`, `skipped`
Model: `acked → delivered`; `gone → undeliverable`; `failed` and attempts+1 >= maxAttempts → undeliverable; `queued → awaiting`; remaining failed/retryable outcomes → retried; already in flight → in-flight; closed row → skipped

## I-inv-daemon-work-6 A task's `working` status settles dispatch only when its `dispatchId` is absent/null or equals the current attempt's id.
Statement: `statusSpeaksForTask` rejects null status; accepts missing/null `dispatchId` or equality with `currentAttempt(task)?.dispatchId`.
Kind: decision
Enforced at: packages/orch/src/daemon/server/work-loop.ts:80
Relied on at: packages/orch/src/daemon/server/work-loop.ts:91
Tested by: none
Strength: enforced
Domain: status null or `dispatchId` absent, null, or string; current attempt optional
Model: no status → false; status dispatch id null/undefined → true; status dispatch id equal to current attempt id → true; otherwise → false

## I-inv-daemon-work-7 A wake resolves every waiter parked on the current wake promise, and each waiter resolves at most once.
Statement: `wake()` resolves and replaces the pending promise; `next()` resolves on wake, abort, or timeout, with a settled guard.
Kind: protocol
Enforced at: packages/orch/src/daemon/server/wake.ts:21
Relied on at: packages/orch/src/daemon/server/wake.ts:7
Tested by: none
Strength: enforced

## I-inv-daemon-work-8 A repeated transition/asking/closed/task event for the same signature is suppressed for the fixed repeat window.
Statement: `emitAndNotify` returns without delivery when `isRepeatTransition` reports a repeat; the signature includes key, old/new state, dispatch id, task, ask count, and gave-up marker as applicable.
Kind: decision
Enforced at: packages/orch/src/daemon/server/events.ts:21, packages/orch/src/daemon/server/events.ts:63
Relied on at: packages/orch/src/daemon/server/events.ts:95
Tested by: none
Strength: enforced
Domain: event types `transition`, `asking`, `closed`, `task`, `message`; repeat window 120000 ms
Model: signature seen within 120000 ms → suppress; otherwise record signature and publish; `message` signatures use empty old-state/dispatch/task/ask/gave-up fields

## I-inv-daemon-work-9 A question-change notification wakes every waiter registered for that agent; a waiter unregisters itself on notification or timeout.
Statement: `questionsChanged` invokes a snapshot of the agent's waiter set; each `nextQuestionChange` wake clears its timer and removes itself, deleting the empty set.
Kind: protocol
Enforced at: packages/orch/src/daemon/server/question-waiters.ts:4, packages/orch/src/daemon/server/question-waiters.ts:9
Relied on at: packages/orch/src/daemon/server/question-waiters.ts:4
Tested by: none
Strength: enforced

## I-inv-daemon-work-10 Command locks block on a matching lock held by any process whose liveness is not `dead`.
Statement: `lockCommand` selects matching rows and treats every non-own row whose `processLiveness` is not `dead` as blocking.
Kind: decision
Enforced at: packages/orch/src/daemon/server/handlers/command-lock.ts:86
Relied on at: packages/orch/src/daemon/server/handlers/command-lock.ts:48
Tested by: none
Strength: enforced
Domain: process liveness `dead` or any other result
Model: own holder → ignore; other holder dead → ignore; other holder not dead (including unknown) → block

## Questions
- The remaining T5 modules and their directly owning tests were not inspected in this pass.
