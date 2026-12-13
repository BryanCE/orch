Goal: orch drops every timer around delivering a prompt; delivery and acknowledgment become events. Code is under packages/orch/src, packages/orch/extensions and packages/orch/test. Answer from the code only, with file:line for every claim. Write your one report file and nothing else.

## L5 The write acknowledgment wait (dispatch, steer, answer, message)
Questions:
1. `confirmDelivery` in src/control/ack.ts: what it waits on, how it learns the ack arrived (event, waiter map, poll), and every caller (file:line).
2. The ack values a write can answer with (`DeliveryAck`, `WriteAck` in src/types/control.ts and the protocol schemas), and `lateAck` in src/daemon/server/handlers/write.ts: what each value means.
3. Every reader of those ack values outside the server: the CLI commands that print them (dispatch, steer, answer, message, spawn's "Delivered to"), the extensions, packages/web, and the tests that assert a specific ack value (file:line each).
4. Every read of `timeouts.dispatch_ack_ms` (src, extensions, test, packages/web): file:line and what each uses it for. Include `callDaemon` in src/commands/daemon.ts and `driveWaitMs` in src/daemon/server/handlers/host.ts.
5. How an agent's ack of an outbox row reaches orchd today (the `ack` RPC handler, file:line) and whether orchd publishes an event when it lands that `orch monitor` or `orch events` shows.
Answer shape: one section per question, file:line evidence. Then "Change list:" naming every file that must change if a write answers at once with the row's state ("queued" or "delivered") and never waits, and the ack becomes an event only.
Write: orch-fixes/findings/L5.md
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## L6 The retype timer for agents with no bridge
Questions:
1. `typePrompt` and `retypeIgnored` in src/control/dispatch.ts and the echo tracking in src/control/echo.ts: what `expectEcho` records, what clears it, and when `echoAwaited` is true.
2. Which harnesses take a typed prompt (no bridge, `echoesPrompts`): name each adapter and where its presence reports state (file:line).
3. The prompt the retype guards against losing: text typed while the harness is still starting. What presence or status event says a harness has started and is ready for input (the first `idle` report, a `register-session`, a hello)? File:line of where orchd receives it.
4. Every other `setTimeout`/`setInterval` in src/control/ and src/daemon/server/ that decides something about a delivery or an agent's state (file:line and what it decides). Leave out retention sweeps and process-exit grace timers; list them separately in one line each.
Answer shape: one section per question, file:line evidence. Then "Change list:" naming every file that must change so a typed prompt is retyped when the agent's ready event arrives, with no timer.
Write: orch-fixes/findings/L6.md
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
