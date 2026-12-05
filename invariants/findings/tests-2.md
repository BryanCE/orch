# Invariants mined from packages/orch/test (slice 122-242: daemon-decision-trail through prerequisites)

Read-only pass. Titles were read for all 121 files. Test bodies were read in full for the files behind the sections below. Sections cite only what was read. Where a file was read by title only, its invariant is noted in Questions.

## I-tests-2-1 A question is re-asked on its interval, and the re-ask policy gives up exactly once at the limit
Statement: `reaskQuestions({questions, nowMs, intervalMs, limit, state, emit})` emits for an open question only when `nowMs - lastAskedAt >= intervalMs`; the first re-ask carries `askCount` 2; after `askCount` reaches `limit` it emits once with `gaveUp: true` and then emits nothing; a question absent from `questions` (settled) emits nothing and its `state` entry is deleted.
Kind: state-machine
Tested by: daemon-renags-questions.test.ts, "re-ask policy": "nothing due emits nothing", "an overdue question emits its first re-ask", "an emitted re-ask waits for the interval before emitting again", "a settled question emits no further re-asks", "the limit emits one final gave-up event and then stays silent"
Code under test: packages/orch/src/daemon/server/work-loop.ts (reaskQuestions)
Domain: nowMs and askedAt are integers in ms; intervalMs default 100; limit default 5 (test overrides to 3 in the limit case); questions is a set of open QuestionRow, empty or [question()].
Model (intervalMs 100, limit 5 unless noted; question askedAt = 100; state starts empty):
- run([q], 199, empty state) -> []
- run([q], 200, empty state) -> [{ id: "q1", askCount: 2, gaveUp: false }]
- same state: run([q], 200) -> 1 emission; run([q], 299) -> []; run([q], 300) -> [{ id: "q1", askCount: 3, gaveUp: false }]
- run([q], 100) -> []; then run([], 300) -> []; state is empty Map afterward
- limit 3: run([q], 100) -> []; run([q], 200, limit 3) -> [{ id: "q1", askCount: 2, gaveUp: false }]; run([q], 300, limit 3) -> [{ id: "q1", askCount: 3, gaveUp: true }]; run([q], 400, limit 3) -> []

## I-tests-2-2 Question rows keep every pending question and return options in offered order
Statement: `recordQuestion` with `supersede: false` keeps every open question for an agent in `pendingQuestions`; `questionOptionsOf` returns options in the order offered.
Kind: data
Tested by: daemon-renags-questions.test.ts, "question persistence": "keeps multiple pending questions and supersedes them on request", "returns question options in offered order"
Code under test: packages/orch/src/store/question-rows.ts (recordQuestion, pendingQuestions, questionOptionsOf, pendingQuestion)
Domain: supersede is boolean; question ids are strings; options is an array of strings in offered order.

## I-tests-2-3 The daemon lock admits one live owner and is reclaimed only when no live daemon answers
Statement: `acquireDaemonLock(orchDir, probe)` returns true for the first caller and false for a second live owner; a lock is reclaimed only when its pid is dead AND the socket probe does not answer; an unreadable lock (empty, not JSON, or missing fields) is reclaimed when the probe does not answer and refused when it does; a stale lock whose probe throws is refused; a lock that disappears during reclaim is retried and acquired.
Kind: decision
Tested by: daemon-lifecycle.test.ts, "daemon lifecycle": "acquires once and refuses a second live owner", "reclaims a dead lock only when its socket does not answer", "reclaims an unreadable lock, which a crash truncated and no daemon owns", "refuses an unreadable lock while the socket still answers", "refuses a stale lock when the socket probe cannot answer", "retries if a stale lock disappears during reclaim"
Code under test: packages/orch/src/daemon/server/ownership.ts (acquireDaemonLock, releaseDaemonLock); packages/orch/src/daemon/client/process.ts (not directly exercised in the rows above)
Domain: lock content in {valid lock with pid/codeHash/startedAt/startToken, "", "not json", {"pid":1}, {"pid":0,...}, {"pid":999999999,...}}; probe in {answers (() => false means not answering, () => true means answering), throws}.
Model:
- fresh dir, probe () => false: acquire -> true; second acquire -> false
- lock {pid: 999999999, codeHash: "old"}, probe () => false: acquire -> true
- same stale lock, probe () => true: acquire -> false
- lock "", "not json", {"pid":1}, probe () => false: acquire -> true each time (release between)
- lock "", probe () => true: acquire -> false
- lock {pid:0,...}, probe throws: acquire -> false
- lock {pid:999999999}, probe removes the lock file and returns false: acquire -> true

## I-tests-2-4 Clearing a departed daemon's runtime removes lock, socket and port and never the log
Statement: `clearDaemonRuntime(orchDir)` removes exactly `orchd.lock`, `orchd.sock`, `orchd.port` when present, returns the three removed names, keeps `orch.log`, and returns an empty array on a second call.
Kind: state-machine
Tested by: daemon-lifecycle.test.ts, "clears the lock, socket and port a departed daemon owned, keeping the log"
Code under test: packages/orch/src/daemon/client/process.ts (clearDaemonRuntime)
Domain: the four file names {orchd.lock, orchd.sock, orchd.port, orch.log}.

## I-tests-2-5 A runtime verdict fails only when the declared runtime disagrees with the entrypoint shebang or is absent from PATH
Statement: `checkRuntime(settings, observations)` returns id "runtime" with status "ok" when the declared runtime matches the entrypoint runtime, regardless of the running runtime; it returns "fail" when the entrypoint shebang runtime differs from the declared runtime, even if the running runtime matches; it returns "fail" with "<runtime> is not on PATH" when the declared runtime does not resolve; an unresolvable entrypoint is "ok"; a settings read that fails yields "skip".
Kind: decision
Tested by: doctor-runtime.test.ts, "doctor runtime verdict table": "declared == actual (%s) is ok, no runtime privileged" (node, deno, bun), "launching under $running while declaring $declared is fine", "entrypoint shebang mismatch fails even when the running runtime matches", "declared runtime absent from PATH fails", "an unresolvable orch entrypoint is not itself a failure", "remediation names both directions — rebuild, or re-record the declaration", "skips rather than throwing when settings cannot be read"
Code under test: packages/orch/src/daemon/server/doctor/runtime.ts (checkRuntime, shebangRuntime); packages/orch/src/runtime.ts (runningRuntime, shebangInterpreter)
Domain: runtime in {"node", "deno", "bun"}; running in {node, deno, bun}; entrypoint runtime in {node, deno, bun} or entrypoint null; resolve(bin) in {found, null for "deno"}.
Model (declared runtime, running runtime, entrypoint runtime, resolve, expected status):
- node, node, node, found -> ok
- deno, deno, deno, found -> ok
- bun, bun, bun, found -> ok
- declared node, running bun, entrypoint node -> ok
- declared bun, running node, entrypoint bun -> ok
- declared node, running node, entrypoint bun (/usr/local/bin/orch) -> fail; detail contains "bun shebang" and "/usr/local/bin/orch"
- declared deno, running deno, entrypoint deno, resolve("deno") null -> fail; detail contains "deno is not on PATH"
- declared node, running node, entrypoint null -> ok
- declared node, running bun, entrypoint bun (/usr/local/bin/orch) -> fail; detail contains "orch doctor --fix" and "orch setup --runtime bun"
- settings unreadable -> status "skip"
shebangRuntime rows: "#!/usr/bin/env node" -> node; "#!/usr/bin/env bun" -> bun; "#!/usr/bin/env deno" -> deno; "#!/usr/local/bin/node" -> node; "#!/usr/bin/env nodemon" -> null; "// plain source" (no shebang) -> null; unreadable path -> null.

## I-tests-2-6 Lease ids are a monotonic fencing token; a stale fence never releases the current lease
Statement: each `acquireLease` / `adoptLease` returns a lease id strictly greater than the previous one for that worker; `openLeaseId(worker)` equals the newest id; `releaseLease(worker, orchId, now, fence)` throws "stale_fence" when `fence` is not the open lease id, even when `orchId` is the current holder; `openLeaseId` is null when nothing is leased.
Kind: state-machine
Tested by: lease-authority.test.ts, "C4a fencing token": "lease ids are monotonic across handoff and adoption", "a stale fence cannot release the current holder's lease", "openLeaseId is null when nothing is leased"
Code under test: packages/orch/src/store/lease-rows.ts (acquireLease, adoptLease, releaseLease, openLeaseId)
Domain: holders in {o1, o2, zombie, adopter}; fence is a lease id (integer) or the open one; now is an integer.
Model: acquire o1 -> id 1 (first); adopt o2 -> id > first; adopt o1 -> id > second; openLeaseId equals third. zombie acquires -> stale; adopter adopts; zombie adopts -> current; releaseLease(zombie, stale) throws "stale_fence"; releaseLease(zombie, current) does not throw.

## I-tests-2-7 A live foreign lease refuses every driving verb, and a dead one never collides
Statement: while the lease holder is a live orch, `governWrite`, `detachAgent`, `adoptAgent` (without steal) and `renameTarget` throw an error naming the holder ("leased by live orch <id>"); `resolveTarget` still resolves the agent; when the holder's recorded process is dead, `governWrite` does not throw and `adoptAgent` returns `{adopted: true}`.
Kind: decision
Tested by: lease-authority.test.ts, "C3 foreign agents are untouchable": "every driving verb is refused while a live foreign orch holds the lease", "a DEAD foreign holder is not a collision"
Code under test: packages/orch/src/daemon/server/handlers/write.ts (governWrite); packages/orch/src/daemon/server/handlers/lease.ts (adoptAgent, detachAgent, renameTarget, resolveTarget)
Domain: holder liveness in {live (process start token matches), dead (start token mismatch)}; caller in {another orch, not holder}; verb in {governWrite, detachAgent, adoptAgent, renameTarget}.
Model:
- holder live, caller "caller-orch" -> governWrite throws /orch-a/; detachAgent, adoptAgent, renameTarget throw "leased by live orch orch-a"
- holder dead, caller "caller-orch" -> governWrite no throw; adoptAgent -> {adopted: true}

## I-tests-2-8 Only a live holder needs `--steal`; steal transfers or releases with a prior-lease reason
Statement: `adoptAgent` without steal throws "leased by live orch" when the holder is live; with `steal: true` it adopts and the prior lease row has `release_reason` "adopted"; `detachAgent` without steal throws "leased by live orch" and with `steal: true` releases the lease so `currentLease` is null.
Kind: decision
Tested by: lease-authority.test.ts, "C4 steal": "adopt refuses a live holder, and --steal takes it", "detach refuses a live holder, and --steal releases it"
Code under test: packages/orch/src/daemon/server/handlers/lease.ts (adoptAgent, detachAgent); packages/orch/src/store/lease-rows.ts (currentLease)
Domain: steal in {absent, true}; holder liveness in {live, dead}.
Model: live + no steal -> throw; live + steal -> adopted; live detach no steal -> throw; live detach steal -> {released: true}, currentLease null.

## I-tests-2-9 The composed holder is the open lease, and a released lease stays in history
Statement: `holderOf(dir, agentId)` returns `{orchId, since}` equal to the open lease, or null when none is open; after `releaseLease` it is null, and `leaseHistory` keeps the row.
Kind: data
Tested by: lease-authority.test.ts, "C3 foreign agents are untouchable": "the composed holder IS the open lease, with nothing beside it"
Code under test: packages/orch/src/store/agent-view.ts (holderOf); packages/orch/src/store/lease-rows.ts (acquireLease, releaseLease, currentLease, leaseHistory)
Domain: holder id string; since integer.

## I-tests-2-10 Holder death costs the driver: the task in flight finishes, the lease closes `expired`, and the agent stays alive and unleased
Statement: after the holder has no live process, a settled attempt keeps its result and `taskState` becomes "done"; `detachAgent` by another orch clears the dead holder's lease with `releaseReason` "expired" and `until` set to the detach time; the agent's `endedAt` stays null and `heldBy` is null while it stays in `liveAgentViews`; no new lease is minted for the old holder, its spawner, or the detaching orch; `leaseHistory` keeps exactly one row with `orchId`, `since`, `until`, `releaseReason` "expired".
Kind: state-machine
Tested by: holder-death-costs-a-driver.test.ts, "holder death costs a driver, not a life (D2)": "the task in flight finishes and its result survives the holder", "the lease closes `expired` — not `released`, because no caller held it", "the agent stays alive, unleased and adoptable — nothing closes it", "it receives no new work: the death hands the agent to nobody", "expiry is recorded once and does not erase who held it"
Code under test: packages/orch/src/store/task-rows.ts (enqueueTask, insertAttempt, settleAttempt, taskState); packages/orch/src/store/lease-rows.ts (acquireLease, currentLease, leaseHistory, leasesByOrch); packages/orch/src/daemon/server/handlers/lease.ts (detachAgent); packages/orch/src/store/agent-view.ts (agentView, liveAgentViews)
Domain: holder death is a row in agent_endings; lease reason in {expired, released}; attempt settles to "done".

## I-tests-2-11 Clearing a dead holder's lease is never refused and is idempotent
Statement: `detachAgent` on a worker whose holder is dead returns `released: true` the first time and `released: false` after that, never throws, and leaves a single lease history row.
Kind: decision
Tested by: holder-death-costs-a-driver.test.ts, "clearing a dead holder's lease is never refused, and is idempotent"
Code under test: packages/orch/src/daemon/server/handlers/lease.ts (detachAgent); packages/orch/src/store/lease-rows.ts (leaseHistory)
Model: dead holder, first detachAgent -> released true; second detachAgent -> released false; leaseHistory length 1.

## I-tests-2-12 A dead agent is ended only when it owns nothing still running, and ending is applied once
Statement: `endDeadAgents(dir, nowMs)` returns the ids it ended and sets `endedAt` to nowMs; an orch is ended when its process is dead and no live agent is beneath it in its spawner tree, nor on another host, nor held by its lease; a running agent is never ended; a second pass returns an empty array.
Kind: decision
Tested by: dead-agents-end.test.ts, "a dead agent that owns nothing running is ended": "a dead orch pinned by the row of an agent that ended on another host is ended, and its rows stay", "a dead orch pinned by the ending of an agent it closed is ended", "a dead tree with nothing running ends whole in one pass", "a dead orch with an agent still running under it stays open", "a dead orch with an agent still running on another host stays open", "a dead orch that holds a running agent it adopted stays open", "a running agent is never ended"
Code under test: packages/orch/src/presence/store.ts (endDeadAgents); packages/orch/src/store/agent-rows.ts (endAgent, insertAgent via seed); packages/orch/src/store/agent-view.ts (agentView)
Domain: NOW = 1000; agents are dead (no live process) or live (seedLiveProcess); links are spawned-by, closed-by, far-host row, adopted lease.
Model (rows as in the tests; output is the list of ended ids, sorted where the test sorts):
- orch with far agent that ended on far host -> ["orch"]
- orch plus closer and far agent closed by closer -> ["closer", "orch"]
- dead tree orch > child > grand, none live -> ["child", "grand", "orch"]
- orch > child > grand (grand live) -> []
- orch with far agent still running on far host -> []
- orch holds adopted live worker -> []
- live orch -> []

## I-tests-2-13 An ended agent's rows stay for keepMs after its end, then are reaped
Statement: `reapDeadAgentRecords(dir, keepMs, nowMs)` removes an ended agent only when `nowMs - endedAt >= keepMs`.
Kind: decision
Tested by: dead-agents-end.test.ts, "an ended agent stays in the store for the retention window": "its rows stay until keepMs after it ended, then go"
Code under test: packages/orch/src/presence/store.ts (reapDeadAgentRecords, endDeadAgents)
Model: endedAt = 1000; keepMs 100; at nowMs 1099 -> reaped []; at 1100 -> ["orch"]; agentView null afterward.

## I-tests-2-14 A herdr notification counts as delivered only when herdr answers shown:true
Statement: `isNotificationShown(output)` is true only for a herdr notification answer whose `result.shown` is true; `busy`, `disabled`, `rate_limited`, `no_foreground_client`, and any non-herdr output are not delivered.
Kind: decision
Tested by: herdr-notify-busy.test.ts, "a herdr notification is delivered only when herdr says it was shown": "shown is a delivery", "busy is NOT a delivery, however herdr exited", "every other refusal herdr can answer with is also not a delivery", "output that is not a herdr answer is never read as a delivery"
Code under test: packages/orch/src/backends/herdr/notify.ts (isNotificationShown)
Domain: output in {shown:true, shown:false with reason in {busy, disabled, rate_limited, no_foreground_client}, "", "not json", "{}", '{"result":{}}', '{"result":{"shown":"true"}}'}.
Model:
- {"result":{"reason":"shown","shown":true}} -> true
- reason "busy", shown false -> false
- reason "disabled", "rate_limited", "no_foreground_client", shown false -> false
- "", "not json", "{}", '{"result":{}}', '{"result":{"shown":"true"}}' -> false

## I-tests-2-15 A busy herdr is retried after a wait, and a refusal waiting cannot fix is sent once
Statement: `deliverHerdrNotification(notification, corner, io)` returns true on the first shown answer and sends once with no wait; a busy answer causes a wait of more than 0 ms and a retry; a herdr that stays busy returns false after at most 6 sends and more than 1 send; a `disabled` refusal returns false after exactly one send; the toast is sent with `--position <corner>`.
Kind: decision
Tested by: herdr-notify-busy.test.ts, "a busy herdr is waited out, not dropped": "a toast shown on the first try is sent once and waits for nothing", "the toast shows in the configured corner", "a busy herdr is retried after a wait, and the retry is the delivery", "a herdr that stays busy gives up rather than blocking the daemon forever", "a refusal that waiting cannot fix is not retried"
Code under test: packages/orch/src/backends/herdr/notify.ts (deliverHerdrNotification, isNotificationShown)
Domain: answers in {SHOWN, BUSY, disabled}; the answer sequence is scripted.
Model:
- [SHOWN] -> true, sent 1, waited []
- [BUSY, SHOWN] -> true, sent 2, waited length 1 with value > 0
- [BUSY] (repeated) -> false, sent length between 2 and 6 inclusive
- [disabled] -> false, sent 1

## I-tests-2-16 The outbox settles a row on ack or on a permanent refusal, and retries a failed row until the attempt cap
Statement: `drainOutbox(dir, deps)` marks a row undeliverable on the first attempt when the target is gone (`AgentGoneError`) with attempts 0; a row that reports "failed" settles as undeliverable once its attempts reach `maxAttempts` and is retried otherwise; a settled undeliverable event logs `dispatch.undeliverable` with `attempts` and `reason` "attempts-exhausted"; the drain returns `{retried, awaiting}`.
Kind: state-machine
Tested by: outbox-ack.test.ts, "socket outbox acknowledgements": "an ack settles an awaiting row and later delivery skips it", "a gone agent settles its row as undeliverable on the first attempt", "failed delivery at the cap settles, while one attempt earlier retries"
Code under test: packages/orch/src/daemon/server/outbox.ts (drainOutbox, deliverOutboxMessage); packages/orch/src/store/outbox-rows.ts (insertOutboxMessage, markOutboxDelivered, markOutboxUndeliverable, bumpOutboxAttempt, outboxMessageState)
Domain: delivery results in {ack, "failed", AgentGoneError}; maxAttempts in the test is 3 (and 10 for redelivery).
Model (maxAttempts 3):
- AgentGoneError on attempts 0 -> state "undeliverable", attempts 0
- attempts 2 + "failed" -> undeliverable (log attempts 3, reason "attempts-exhausted")
- attempts 1 + "failed" -> pending, attempts 2, result {retried: 1, awaiting: 0}

## I-tests-2-17 Redelivery covers every open row for one target, regardless of its next attempt time
Statement: `redeliverOpenRows(dir, target, deps)` delivers every open (not delivered and not undeliverable) row for that target in insertion order, ignoring `nextAttemptAt`, and never delivers rows for another target; `selectOpenOutboxForTarget` returns only open rows for the target.
Kind: decision
Tested by: outbox-ack.test.ts, "socket outbox acknowledgements": "redelivery covers every open row for one target, regardless of nextAttemptAt", "open-row selection excludes settled rows"
Code under test: packages/orch/src/daemon/server/outbox.ts (redeliverOpenRows); packages/orch/src/store/outbox-rows.ts (selectOpenOutboxForTarget)
Model: rows old, new (target "target") and other (target "other"), all with far-future nextAttemptAt -> delivered ["old", "new"]; open rows for "target" = ["old", "new"]; for "other" = ["other"]. A delivered row and an undeliverable row are excluded from selectOpenOutboxForTarget.

## I-tests-2-18 A stored outbox payload must be a known action shape or it is rejected
Statement: `selectOutboxMessage` throws "invalid outbox payload for <id>" when the stored payload's `action` is not a known BridgeMessage action.
Kind: data
Tested by: outbox-ack.test.ts, "socket outbox acknowledgements": "malformed stored payloads are rejected"
Code under test: packages/orch/src/store/outbox-rows.ts (selectOutboxMessage); packages/orch/src/shared/bridge-message.ts (BridgeMessage)
Domain: action in {"dispatch", "mail", ..., "unknown"}; "unknown" is refused.

## I-tests-2-19 The replay buffer numbers events monotonically and reports a gap exactly when the requested sequence predates retained history
Statement: `ReplayBuffer.push(event)` returns `{event, seq}` with seq strictly increasing from 1; `since(n)` returns events with seq > n; `since(n)` sets `gap` true only when n is before the oldest retained seq; after `deleteEventsBefore`, a `since(1)` with oldest retained seq 2 has `gap: false`, while `since(0)` has `gap: true`; `since(0)` on an untrimmed buffer returns all 3 events.
Kind: state-machine
Tested by: orchd-rpc-replay.test.ts, "orchd RPC replay buffer": "assigns monotonic sequence numbers and replays after a sequence", "replays from inside the surviving range without a gap", "reports a gap when the requested sequence predates retained history", "empty history has no gap or oldest sequence"
Code under test: packages/orch/src/daemon/server/replay.ts (ReplayBuffer, eventLogId, REPLAY_WINDOW)
Domain: seq integers; three events pushed; events older than a cut are deleted via deleteEventsBefore.
Model:
- fresh buffer, push 1,2,3 -> seq 1,2,3; since(1) -> gap false, events seq [2,3]; since(0) -> 3 events
- after deleteEventsBefore(2024-01-02): since(1) -> {events: [seq 2, seq 3], gap: false, oldestSeq: 2}; since(2) -> {events: [seq 3], gap: false, oldestSeq: 2}; since(0) -> {events: [seq 2, seq 3], gap: true, oldestSeq: 2}

## I-tests-2-20 A linked host resumes only from a place in this log and only for events about its own agents
Statement: `ReplayBuffer.resume({seq, log}, askedBy)` returns only events whose agent was registered with `origin.askedBy` equal to the asking host, after `seq`; a place whose `log` is not `eventLogId(dir)` is refused by the buffer rather than replayed.
Kind: decision
Tested by: orchd-rpc-replay.test.ts, "orchd RPC replay buffer": "a linked host resumes from a place in this log, and only with events about its own agents", "a place that does not continue in this log is refused: another log, a sequence never issued, pruned events"
Code under test: packages/orch/src/daemon/server/replay.ts (ReplayBuffer.resume, eventLogId); packages/orch/src/store/spawn-registration.ts or the agent-rows path via registerSpawnedAgent (not imported directly in the test)
Model: asker host "asker-host"; buffer holds event for another agent (filtered out) and event for the asker's agent (seq 2): resume({seq: 0, log}) -> [{event: mine, seq: 2}]; resume({seq: 2, log}) -> [].

## I-tests-2-21 A link's redial wait grows by attempt and stays inside its configured band
Statement: after the Nth consecutive failed dial, the link's `backoff` state has `retryAt - at` in the band for N: attempt 1 in [retry_after_loss_ms/2, retry_after_loss_ms], attempt 2 in [retry_floor_ms, 2*retry_floor_ms], attempt 3 in [2*retry_floor_ms, retry_cap_ms] (values as set by the test).
Kind: decision
Tested by: hosts-link.test.ts, "a link's stages, heartbeat and redials": "a working link that drops redials soon, and a host that stays unreachable waits longer each time"
Code under test: packages/orch/src/hosts/link.ts (HostLinks, link.current(), link.connect(), link.close())
Domain: attempt in {1, 2, 3}; settings used: retry_after_loss_ms 80, retry_floor_ms 100, retry_cap_ms 400, retry_reset_after_ms 60000.
Model (attempt -> accepted wait ms):
- 1 -> [40, 80]
- 2 -> [100, 200]
- 3 -> [200, 400]

## I-tests-2-22 A link whose uptime reaches retry_reset_after_ms starts its waits over; a shorter uptime keeps climbing
Statement: after a drop, the attempt counter restarts at 1 when the link had been up for at least `links.retry_reset_after_ms`; when it dropped sooner, the next wait is attempt 2.
Kind: state-machine
Tested by: hosts-link.test.ts, "a link's stages, heartbeat and redials": "a link that stayed up for links.retry_reset_after_ms starts its waits over; one that dropped sooner keeps climbing"
Code under test: packages/orch/src/hosts/link.ts (HostLinks)
Domain: retry_reset_after_ms 300 in the test; retry_after_loss_ms 80; floor 100; cap 400.
Model: first drop -> attempt 1 wait <= 80; reconnect; drop again quickly -> attempt 2 wait in [100, 200]; reconnect; stay up 320 ms; drop -> attempt 1 wait <= 80.

## I-tests-2-23 A link that goes silent past links.silence_timeout_ms is dropped and redialed; a closed link never dials again
Statement: when the far side sends nothing for longer than `links.silence_timeout_ms`, the link enters `backoff` with attempt 1 and a reason naming the timeout, then redials and returns to `up`; `link.close()` on a link waiting to redial moves it to `down` and it makes no further dials.
Kind: state-machine
Tested by: hosts-link.test.ts, "a link's stages, heartbeat and redials": "a far side that sends nothing for links.silence_timeout_ms is dropped, then redialed", "closing a link that waits to redial ends the wait: it is down and never dials again"
Code under test: packages/orch/src/hosts/link.ts (HostLinks; states: synchronizing, up, backoff, down)
Domain: link states in {synchronizing, up, backoff, down}; silence_timeout_ms 250; retry_after_loss_ms 300 in the silence case; retry floor 200 and cap 400 in the close case.
Model: silence past 250 ms -> state backoff, attempt 1, reason matches "^box sent nothing for \d+ms, past the 250ms links\.silence_timeout_ms allows$"; close while backoff -> state down; dials stay at 1 after 50 ms.

## I-tests-2-24 A link is up only after its host's agents are reloaded, and events wait for that reload
Statement: `link.connect()` settles only after the far side's `peer-status` answer, the link is `synchronizing` before that and an alive query made meanwhile is refused with "box is not linked, so orch cannot ask it"; the event cursor is stored as `{seq, log}` from the reload answer; events arriving during the reload are held and applied after the reload in order, with events already in the reloaded state dropped.
Kind: protocol
Tested by: hosts-link.test.ts, "a link's stages, heartbeat and redials": "a link synchronizes before it is up: connect settles only once the state of this host's agents there is reloaded", "events sent while the state reloads wait for it: what it already holds is dropped, the rest follow it in order"
Code under test: packages/orch/src/hosts/link.ts (HostLinks, HostAgentsSink, HostEventSink); packages/orch/src/hosts/identity.ts (hostIdentity, not exercised in these rows)
Domain: link states {synchronizing, up}; event stream seq values 5, 6, 7.
Model: before reload answer -> kind "synchronizing"; after answer seq 5, log "log-a" -> kind "up", cursor {seq: 5, log: "log-a"}. Events during reload: order ["reload", "event:done"] with the far transition to "done" delivered after reload; then seq 7 event delivered as order[2] = "event:working".

## I-tests-2-25 Liveness of a pid: EPERM and a live process are alive, ESRCH is dead, and a non-positive or non-numeric pid is refused without signalling
Statement: `pidAlive(pid)` returns true when `process.kill(pid, 0)` throws EPERM, false when it throws ESRCH, true for `process.pid`, and false without signalling for pid 0, negative pids, or non-numeric input.
Kind: decision
Tested by: pid-liveness.test.ts, "pidAlive liveness contract (shared by pi peers)": "EPERM means the process exists under another user — alive", "ESRCH means no such process — dead", "the current process is alive", "non-positive and non-numeric pids are rejected without signalling"
Code under test: packages/orch/src/util.ts (pidAlive)
Domain: kill error code in {EPERM, ESRCH, ok}; pid in {process.pid, 4321, 0, -1, non-numeric}.
Model:
- kill throws EPERM, pid 4321 -> true
- kill throws ESRCH, pid 4321 -> false
- pid process.pid -> true
- pid 0 -> false; pid -1 -> false; no kill call made (signalled stays false)

## I-tests-2-26 errnoCode returns a code only when the value is an object whose `code` is a string, and isAgentState accepts only declared states
Statement: `errnoCode(value)` returns the string `code` of a thrown object and `undefined` for a plain Error, a non-object, or a `code` that is not a string; `isAgentState(value)` returns true only for members of the declared agent-state list and false for anything else, including non-strings.
Kind: data
Tested by: errno-guard.test.ts, "errnoCode reads a syscall error code, and only a real one": "returns the code of a real node syscall error", "a plain Error carries no code, so there is none to report", "a non-object never yields a code instead of crashing on it", "a code-shaped field of the wrong type is not a code"; and "isAgentState verifies the state rather than asserting it": "accepts a declared state", "rejects anything not declared, including non-strings"
Code under test: packages/orch/src/util.ts (errnoCode); packages/orch/src/agent-state.ts (isAgentState)
Domain: errnoCode inputs in {real ENOENT error, new Error("boom"), null, undefined, "ENOENT", 42, [], {code: 404}}; isAgentState inputs in {"idle", "working", declared-or-not strings, non-strings}.
Model: errnoCode(real ENOENT) -> "ENOENT"; errnoCode(Error("boom")) -> undefined; errnoCode in {null, undefined, "ENOENT", 42, []} -> undefined; errnoCode({code: 404}) -> undefined. isAgentState("idle") and ("working") -> true.

## I-tests-2-27 An agent id is a minted id only, and identity keys carry no plexer or grouping
Statement: `isAgentId(value)` is true only for a value produced by `mintAgentId()`; it is false for the empty string, composite keys (`herdr~wF~p2`, `headless~local~42`), short or malformed strings, numbers, null, undefined, and objects; `parseIdentity` and `serializeIdentity` treat a key as the minted id verbatim, one flat segment with nothing to split.
Kind: data
Tested by: identity.test.ts, "serializeIdentity / parseIdentity": "a key is the minted id verbatim", "round-trips a minted id", "a key is one flat filesystem-safe segment with nothing to split", "two spawns never collide, so no plexer is needed to namespace them"; "isAgentId": "accepts a minted id", "rejects everything that is not one"; "malformed input": "rejects malformed ids"; identity-is-not-environment.test.ts, "A1 — identity carries no environment": "a key is the minted id itself, with no separator to split", "minted ids are unique per spawn"
Code under test: packages/orch/src/shared/agent-id.ts (mintAgentId, isAgentId); packages/orch/src/identity/ (serializeIdentity, parseIdentity; module named in identity.test.ts imports)
Domain: values in {"", "herdr~wF~p2", "headless~local~42", "ABCDEFGHIJ", "short", "eleven_char", "%5", 42, null, undefined, {}, "herdr~wF~p2", "headless~local~worker0001", "audit-1", "worker"}.
Model: isAgentId(mintAgentId()) -> true. isAgentId in {"", "herdr~wF~p2", "headless~local~42", "ABCDEFGHIJ", "short", "eleven_char", "%5", 42, null, undefined, {}} -> false. parseIdentity round-trips each minted id.

## I-tests-2-28 The spawn memory floor refuses a spawn below fleet.min_free_memory_mb and allows one at or above it
Statement: `memoryRefusal(settings, availableMb)` is null when `availableMb >= fleet.min_free_memory_mb` and otherwise names the available MiB, the setting `fleet.min_free_memory_mb (<n> MiB)`, and the way out `orch close <name>`; `formatMemoryLine` appends " LOW: spawns refused" below the floor; `availableMemoryMb()` returns an integer.
Kind: decision
Tested by: memory.test.ts, "spawn memory floor": "refuses a spawn under the floor and names the setting and the way out", "allows a spawn at or over the floor", "the capacity line marks memory under the floor", "reads a whole number of MiB from the machine"
Code under test: packages/orch/src/policy/memory.ts (memoryRefusal, formatMemoryLine, availableMemoryMb)
Domain: fleet.min_free_memory_mb = 2048 in the fixture; availableMb in {512, 2048, 4096, 100}.
Model: memoryRefusal(settings, 512) -> string containing "512 MiB", "fleet.min_free_memory_mb (2048 MiB)", "orch close <name>"; memoryRefusal(settings, 2048) -> null; formatMemoryLine(settings, 4096) -> "memory 4096/2048 MiB available/floor"; formatMemoryLine(settings, 100) -> "memory 100/2048 MiB available/floor LOW: spawns refused".

## I-tests-2-29 Version comparison is numeric and a version floor admits every version at or above it
Statement: `versionInRange(version, ">=X")` is true for every version >= X and false below; `compareVersions` compares numeric segments so "0.10.0" > "0.9.0"; a leading "v" is ignored; `backendVersionsVerdict` returns "fail" for an installed plexer below its range, naming the plexer, the installed version, the range and "update <plexer>", "ok" for an in-range install, and "ok" with "<plexer>: not installed" for an uninstalled one.
Kind: decision
Tested by: plexer-versions.test.ts, "plexer version support": "a floor admits every version at or above it", "compares numeric versions rather than lexical strings", "doctor names both versions and tells the operator to update the plexer", "a supported plexer the user never installed is not a complaint", "an in-range install reports ok with the version it read"
Code under test: packages/orch/src/shared/versions.ts (versionInRange, compareVersions); packages/orch/src/daemon/server/doctor/backends.ts (backendVersionsVerdict)
Domain: floor ">=0.8.0"; versions in {0.8.0, 0.9.0, 1.4.2, 0.7.99, 0.10.0, v0.8.0}; installed in {0.7.9, 0.8.4, null}.
Model: versionInRange(0.8.0) true; 0.9.0 true; 1.4.2 true; 0.7.99 false. compareVersions(0.10.0, 0.9.0) > 0; compareVersions(v0.8.0, 0.8.0) = 0. backendVersionsVerdict(installed 0.7.9, detected true) -> status fail; installed 0.8.4 -> ok; detected false, installed null -> ok with "herdr: not installed".

## I-tests-2-30 A retry policy waits its declared backoff and stops after exactly its attempt count
Statement: `retryingAsync` and `retryingSync` call the operation until it succeeds, sleep the declared backoff schedule between tries (the test shows [10, 20] for three calls), and after `attempts` failures throw the last error.
Kind: state-machine
Tested by: one-retry-policy.test.ts, "one retry policy": "retries flaky async and sync operations through the shared helper", "uses the policy's declared backoff schedule", "surfaces the last error after exactly attempts tries"
Code under test: packages/orch/src/retry.ts (retryingAsync, retryingSync)
Domain: the operation fails n times then succeeds; the test's POLICY has a declared backoff schedule of [10, 20] for the flaky case.
Model: operation fails on calls 1 and 2, succeeds on call 3 -> result "ok" with 3 calls; sleeps recorded [10, 20]. The exactly-attempts case throws the last error after the declared number of tries.

## I-tests-2-31 Mail between two leading orchs needs fleet.orch_peers on, and obeys the space wall for workers
Statement: `acceptMail(dir, settings, from, to, text)` throws "orch peers are off. The user turns them on with: orch settings fleet.orch_peers true" when `fleet.orch_peers` is off; with it on, a mail to a peer orch is accepted and queued as `{action: "mail", from, text}`; mail from one orch to another orch's worker throws "space wall: actor space web cannot write to target space api (apiworker)".
Kind: decision
Tested by: peer-orchs.test.ts, "mail between two leading orchs": "is refused while fleet.orch_peers is off", "passes the space wall while fleet.orch_peers is on", "to another orch's worker still obeys the space wall"
Code under test: packages/orch/src/daemon/server/mail.ts (acceptMail)
Domain: fleet.orch_peers in {false, true}; target in {peer orch, the other orch's worker}; spaces web and api.
Model: orch_peers false -> throw; orch_peers true and peer orch -> accepted; orch_peers true and api worker from web -> throw space wall.

## I-tests-2-32 Mail to a leading orch lands on mail.to_orch, and only the pane state decides between a prompt and the monitor
Statement: `mailDelivery(dir, mailSettings, from, toPlace, watching)` returns `mail.to_orch` when the recipient is a leading orch (never `mail.to_worker`); for `prompt-unless-focused` it returns "events" when the recipient's pane is focused and the sender's recipient watches, and "prompt" when the pane is focused and nothing watches, or when the pane is not in view.
Kind: decision
Tested by: peer-orchs.test.ts, "where mail between two leading orchs lands": "follows mail.to_orch, never mail.to_worker", "goes to the monitor while the human is in the other orch's pane and it watches", "types into the other orch's input while the human is in its pane and it watches nothing", "types into the other orch's input while its pane is not in view"
Code under test: packages/orch/src/daemon/server/mail.ts (mailDelivery)
Domain: mail.to_orch in {events, prompt, prompt-unless-focused}; pane focused in {true, false}; watching in {true, false}.
Model (to_orch, pane focused, watching -> landing):
- "events", pane not focused, watching true -> "events"
- "prompt-unless-focused", focused true, watching true -> "events"
- "prompt-unless-focused", focused true, watching false -> "prompt"
- "prompt-unless-focused", focused false, watching true -> "prompt"

## I-tests-2-33 Every agent sits in exactly one pack, and membership is inherited from the spawner at any depth
Statement: a registered session is a pack of one orch; an agent spawned by a member joins that member's pack at any depth; no lease or move changes its pack; every agent belongs to exactly one pack, and no two packs share a member; a spawn by a non-existent agent is refused.
Kind: structural
Tested by: pack-membership.test.ts, "a pack is the provenance root": "a registered session is an orch of a pack of one", "membership is inherited from the spawner at any depth, never re-rooted", "every agent is in exactly one pack, and two packs never share a member", "a pack of one grows without re-rooting, and the root stays the orch", "a lease or a move never changes which pack an agent is in", "an agent cannot be spawned by someone who does not exist"
Code under test: packages/orch/src/store/agent-rows.ts (insertAgent, packMembers); packages/orch/src/policy/vocabulary.ts (roleOf); packages/orch/src/store/agent-view.ts (agentViews)
Domain: spawnedBy is null or an existing agent id; depth is any integer >= 0.

## I-tests-2-34 A spawn with no user-supplied name is refused, and a self-registered session takes <harness>-<first 8 of its id>
Statement: a nameless spawn is refused; a self-registering session with harness h and id x is named `<h>-<first 8 chars of x>`. (Read from the title list; test bodies not read in full. See Questions.)
Kind: data
Tested by: lease-authority.test.ts, "C4e naming at creation": "a nameless spawn is refused", "a self-registering session gets <harness>-<first 8 of its id>"
Code under test: packages/orch/src/commands/spawn/names.ts (resolveSpawnNames), per the test import
Domain: name in {absent, present}; harness in {pi, claude, codex}; id any minted id.

## I-tests-2-35 A governed write carries the actor from its launch credential, and a forged actor is dropped when nobody resolves
Statement: `stampGovernance(state, params)` returns `params` unchanged when there is no caller; with a launch credential it sets `actor` to the launch id and `actorIsOperator` true; when the caller resolves to nobody the `actor` key is removed; `steal` from a driving session is refused.
Kind: decision
Tested by: governance-stamp.test.ts, "stampGovernance": "returns the same params when caller is absent", "stamps a launch credential as an operator", "drops a forged actor when the caller resolves to nobody", "rejects steal from a driving session"
Code under test: packages/orch/src/daemon/server/governance.ts (stampGovernance)
Domain: caller in {absent, launch set and session null, launch null and session null}; actor in {absent, "x"}.
Model: caller absent -> same object returned; launch id set -> actor = id, actorIsOperator true; launch null, session null, actor "x" -> no "actor" key.

## I-tests-2-36 Lifecycle targets resolve to one live agent over dead ones with the same name, and a pane is environment, not identity
Statement: `resolveAgentView(views, panes, presence, target)` returns the single live agent when dead agents share its name; when several live agents share a name it throws naming the target and the disambiguating ids; with no live match a dead agent is still resolved for cleanup; an agent is addressed by id, name, or pane handle; moving the pane changes no other address; an agent on another host has no pane here so no handle addresses it.
Kind: decision
Tested by: lifecycle-targets.test.ts, "lifecycle target resolution": "prefers one live agent over dead ones sharing its name", "reports the target and disambiguating ids for live ambiguity", "cleanup can still resolve a dead agent when no live match exists", "an agent is addressable by its id, its name, or its pane handle", "the pane is environment: moving it leaves every other address intact", "an agent on another host has no pane here, so no handle addresses it"
Code under test: packages/orch/src/entities/lifecycle.ts (resolveAgentView, agentTargetMatches)
Domain: liveness in {live, dead} per agent; pane in {present on plexer herdr with handle, absent}.
Model: views [live "live" named "worker", dead "dead" named "worker"] with presence liveness live/dead -> id "live".

## I-tests-2-37 Log level comes from ORCH_LOG_LEVEL when it is a known level, else from settings, and every logger honours it
Statement: the level for every logger is `ORCH_LOG_LEVEL` when set to a recognised level; an unrecognised env value falls back to the configured `logging` level; with the env unset it uses settings.json; a record below the level is not written.
Kind: decision
Tested by: log-level.test.ts, "the configured log level reaches every logger": "the env var wins over settings.json", "settings.json is used when the env var is unset", "an unrecognised env value falls back to the configured level", "the CLI logger honours the configured level", "the CLI logger drops records below the configured level", "the daemon logger resolves through the same helper", "setLevel updates existing children"; log-record.test.ts, "a record below the configured level is not written at all"
Code under test: packages/orch/src/settings/read.ts (logLevelFor); packages/orch/src/log.ts (createLogger, isLogRecord); packages/orch/src/services.ts (createServices)
Domain: LOG_LEVELS from src/types/core.ts (ordered, lowest to highest); env in {unset, recognised level, unrecognised string}.

## I-tests-2-38 Settings reads never carry a literal fallback, and the host OS spelling is one value everywhere
Statement: no file under `src/` contains a settings read of the form `<config>.<section>.<key> ?? <literal>` for the listed sections; the stored host OS for an injected win32 platform is "windows", matching `hostOsOf`.
Kind: structural
Tested by: one-spelling-per-fact.test.ts, "one spelling per shared fact": "host OS and the store agree for an injected Windows platform", "settings reads have no literal fallbacks", "the shared record guard rejects arrays and null"
Code under test: packages/orch/src/host.ts (hostOsOf); packages/orch/src/util.ts (isRecord); every file under packages/orch/src/ (text scan)
Domain: platform in {win32, linux}; section in {fleet, queue, retention, timeouts, daemon, doctor, tiling, skills, workers, models, defaults, logging}.
Model: hostOsOf("win32") -> "windows"; hostOsOf("linux") -> "linux"; isRecord([]) and isRecord(null) -> false; isRecord({answer: 42}) -> true.

## I-tests-2-39 There is exactly one control dispatcher, and it lives in src/control
Statement: no module outside `src/control/` exports a function or const named `dispatchStrategies` or `dispatchControl`; no module exports a `dispatch*` const aliased to another `dispatch*` name.
Kind: structural
Tested by: one-control-dispatcher.test.ts, "there is exactly one control dispatcher": "no module outside src/control declares a control dispatcher", "no dispatcher is exported under two names"
Code under test: packages/orch/src/control/ (dispatch module); text scan over packages/orch/src
Domain: file set = sourceFiles(src).

## I-tests-2-40 Runtime source never writes to process.stderr
Statement: no `.ts` or `.tsx` file under `packages/orch/src` or `packages/orch/extensions` contains a `process.stderr.write(` call.
Kind: structural
Tested by: no-stderr-writes.test.ts, "orch has one diagnosis channel (the logger) and one output channel (stdout)": "no runtime source writes to process.stderr", "the scan actually covers the tree it claims to"
Code under test: text scan of packages/orch/src and packages/orch/extensions (helpers/sources.ts)
Domain: SCANNED = ["src", "extensions"].

## I-tests-2-41 The environment port declares capability by composition, never by optional methods
Statement: `src/types/backend.ts` and `src/types/adapter.ts` declare no optional method (a line matching `name?(`); the interface `BackendCapabilities` and a `readonly canPruneLogs:` declaration are absent from backend.ts.
Kind: structural
Tested by: port-no-optional-methods.test.ts, "the environment port declares capability by composition, never by optionality": "src/types/backend.ts has no optional methods on any port interface", "the deleted capability flags bag is gone, not merely unimplemented", "src/types/adapter.ts has no optional methods on the harness port either"
Code under test: packages/orch/src/types/backend.ts; packages/orch/src/types/adapter.ts (text scan)
Domain: the two files.

## I-tests-2-42 A backend port call never exposes a shell, and the workspace shell is gone from src
Statement: the backend types contain neither a deleted workspace declaration; no file under `src` calls `workspaceNames` or references `BackendWorkspace`. (Title and first assertions only read; see Questions.)
Kind: structural
Tested by: port-has-no-shell.test.ts, "the backend port has no dead workspace shell": "backend types contain neither deleted declaration", "src contains no workspaceNames calls or BackendWorkspace references"
Code under test: packages/orch/src/types/backend.ts; text scan of packages/orch/src
Domain: the two identifiers.

## Questions
- Sections I-tests-2-34, I-tests-2-37 (partly), and I-tests-2-42 rest on test titles and the first assertions; the full bodies of the named tests were not read. Treat their statements as provisional until a body check.
- I-tests-2-37 merges log-level.test.ts with log-record.test.ts; log-record's invariant ("one JSONL record per call, epoch-millis instant") was not read in full.
- I-tests-2-38 cites `one-spelling-per-fact` for settings and host OS; the body that enforces the listed sections was read, but the import of hostOsOf path (src/host.ts) was inferred from the test's own host helper usage, not from a grep.
- I-tests-2-27 names packages/orch/src/identity/ for serializeIdentity and parseIdentity without reading the import line.
- The unread files in this slice (titles only): daemon-events, daemon-rpc, doctor-*, hosts-serve, hosts-ssh, held-*, opencode-*, outbox, peer-identity, peer-lease-visibility, peer-project-scope, pi-*, port-seam-*, prerequisites, notify-*, orchd-rpc-http and others. Their titles state laws the same way, and a second pass should read them for models.
- Rules 13 and 19 of the repo CLAUDE.md about casts and `--all` were not applied as invariants here.
- Statement of I-tests-2-29 says a floor "admits every version at or above it"; the test uses ">=0.8.0" only, so the claim is limited to that operator.
- I-tests-2-21 band boundaries use the test's own numbers (80, 100, 200, 400) and the stated formulas are inferred from them, not from src/hosts/link.ts, which was not read.

done: invariants/findings/tests-2.md, 42 invariants
