Read first: orch-fixes/findings/L5.md and orch-fixes/findings/L6.md. Goal: no timer decides anything about delivering a prompt. A write answers at once with where its prompt sits, and the setting `timeouts.dispatch_ack_ms` is deleted. Code is under packages/orch/. Rule 13: no `as` casts, no `any`. Rule 8: no back-compat. Four tasks run at once in this checkout on separate files: until all land, the typecheck may fail only in another task's files. That is "pending".

The new ack values, used by every task:
- `DELIVERY_ACKS = ["queued", "sent"] as const` in src/types/control.ts. `queued`: the prompt sits in the agent's outbox and its bridge takes it from there. `sent`: orch typed it into the agent's input, or an adapter command took it; nothing reports receipt.
- `"acknowledged"` and `DeliveryWait` no longer exist.

## T3 Writes answer at once
Delete packages/orch/src/control/ack.ts and packages/orch/test/control-ack.test.ts.
Edit packages/orch/src/types/control.ts:
- Replace the `DELIVERY_ACKS` doc comment and value with:
```ts
/** What the sender of one write learns, at once. `queued`: the prompt sits in the agent's outbox and
 *  its bridge takes it from there. `sent`: orch typed it into the agent's input, or an adapter command
 *  took it; nothing reports receipt. The agent's state events say the rest. */
export const DELIVERY_ACKS = ["queued", "sent"] as const;
```
- Delete `DeliveryWait` and its doc comment.
Edit packages/orch/src/protocol/enums.ts:
- `DELIVERY_ACK`'s description becomes `"What the sender of one write learns at once: queued in the agent's outbox, or sent into its input."`
Edit packages/orch/src/daemon/server/handlers/write.ts:
- Delete the `confirmDelivery` import and the `lateAck` function.
- Add after `writeAck`:
```ts
/** What the sender learns from one delivery attempt: a channel that will take the prompt later
 *  holds it queued; one that took it already sent it. */
function deliveryAck(ack: WriteAck): DeliveryAck {
  return ack === "queued" || ack === "expected" ? "queued" : "sent";
}
```
- Replace `confirmWrite` with:
```ts
/** Deliver one outbox write and answer at once with where it sits. */
async function confirmWrite(id: string, send: () => Promise<WriteAck>): Promise<Accepted> {
  return { accepted: true, id, ack: deliveryAck(await send()) };
}
```
  and drop the `state` argument at its callers (`confirmTextWrite` and any other).
- `confirmTextWrite`'s doc comment: replace "and deliver it, waiting for its ack" with "and deliver it".
- In the answer path (about L383-399), replace the `const wait = await confirmDelivery(id, ..., async () => { ... return outcome.ack; });` block and the `return { accepted: true, id, ack: wait === "timed-out" ? "sent" : wait };` with the body of that callback run inline, ending `return { accepted: true, id, ack: deliveryAck(outcome.ack) };`. Delete the comment line "An answer has no outbox row to retry: one the reader did not ack in time was still sent."
- Drop any import left unused (`DeliveryWait`, `settings` reads of `dispatch_ack_ms`).
Edit packages/orch/src/daemon/server/outbox.ts:
- In `ackOutboxRow`, delete the `acknowledgeDelivery(id);` line and its import.
Verify: src/types/control.ts src/protocol/enums.ts src/daemon/server/handlers/write.ts src/daemon/server/outbox.ts
Verify means: the repo's typecheck over packages/orch and oxlint on those files. Run no tests.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T4 Retype a typed prompt on the harness's ready report, not a timer
Edit packages/orch/src/control/echo.ts:
- Add after `echoAwaited`:
```ts
/** The prompts typed into a target's input that it has not reported taking. */
export function heldPrompts(target: string): readonly TypedPrompt[] {
  return typed.get(target) ?? [];
}
```
Edit packages/orch/src/control/dispatch.ts:
- `typePrompt`: delete the `ackMs` parameter and the `setTimeout(() => { retypeIgnored(...); }, ackMs).unref();` line. Update its two callers: the `deliverPrompt` call (about L131) drops `timeouts.dispatch_ack_ms`, and `deliverAnswer` drops its `ackMs` parameter, with the `deliverControl` call (about L279) passing no timeout.
- Replace `retypeIgnored` and its doc comment with:
```ts
/** Type again every prompt a harness never took. Text typed while it was still starting is lost;
 *  its first status report says it is ready now. */
export function retypeOnReady(orchDir: OrchDir, agent: HereAgent): void {
  const held = heldPrompts(agent.id);
  if (held.length === 0) return;
  const route = resolveTargetRoute(orchDir, agent);
  for (const prompt of held) route?.backend.agentInput?.submit(route.handle, prompt.text);
}
```
- Import `heldPrompts` from "./echo.ts"; drop `echoAwaited` and `presenceEntry` imports if nothing else uses them.
Edit packages/orch/src/daemon/server/status-report.ts:
- In `echoedDelivery`, delete the `acknowledgeDelivery(typed.id);` line and its import.
- In `acceptStatusReport`, right after `const { previous, current } = recordAgentStatus(...)`, add:
```ts
  // A harness's first report says it is ready for input: a prompt typed before then is typed again.
  if (previous === undefined) retypeOnReady(orchDir, placeHere(orchDir, key));
```
  and import `retypeOnReady` from "../../control/dispatch.ts".
Verify: src/control/echo.ts src/control/dispatch.ts src/daemon/server/status-report.ts
Verify means: the repo's typecheck over packages/orch and oxlint on those files. Run no tests.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T5 Delete the timeouts.dispatch_ack_ms setting
Edit packages/orch/src/daemon/server/handlers/host.ts:
- In `driveWaitMs`, the `case "dispatch": case "steer": case "answer":` group no longer returns `timeouts.dispatch_ack_ms`: move those three cases into the group that returns 0 (with `rename` and `close`). If that group returns something else, give the three their own `return 0;` with the comment `// They answer at once: nothing waits on the agent there.`
Edit packages/orch/src/commands/daemon.ts:
- In `callDaemon`, delete the `if (timeoutMs === undefined && (method === "steer" || method === "answer" || method === "message")) { ... }` block.
Edit packages/orch/src/types/settings.ts (L76), packages/orch/src/settings/schema.ts (the default at L102 and the field at L283), packages/orch/src/settings/registry.ts (L242):
- Delete `dispatch_ack_ms` from the type, the default, the schema field and its help line.
Edit these test fixtures: delete `dispatch_ack_ms: <value>, ` from every `timeouts` literal:
- packages/orch/test/worker-tools.test.ts, packages/orch/test/settings-registry.test.ts, packages/orch/test/settings.test.ts, packages/orch/test/helpers/far-orchd.ts (there `timeouts: { dispatch_ack_ms: 50, ...options.timeouts }` becomes `timeouts: { ...options.timeouts }`; if `options.timeouts` can be undefined and that fails a type, write `...(options.timeouts ?? {})`).
Verify: src/daemon/server/handlers/host.ts src/commands/daemon.ts src/types/settings.ts src/settings/schema.ts src/settings/registry.ts test/worker-tools.test.ts test/settings-registry.test.ts test/settings.test.ts test/helpers/far-orchd.ts
Verify means: the repo's typecheck over packages/orch and oxlint on those files. Run no tests.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T6 The CLI and the tests read the new ack values
Edit packages/orch/src/commands/delivery.ts:
- In `deliveryLine`, delete the `case "acknowledged":` branch. The `queued` line becomes:
  `return \`Queued for ${name} ${write}: ${name} takes it from its outbox; orch monitor shows it start${suffix}\`;`
  Keep the `sent` line.
Edit packages/orch/src/agent/peers.ts (about L201):
- Replace the two return lines with:
```ts
  return response.ack === "sent" ? `sent to ${label}` : `queued for ${label}; it takes it from its outbox`;
```
Edit the tests that assert an ack value: packages/orch/test/delivery-report.test.ts, packages/orch/test/peer-identity.test.ts, packages/orch/test/held-drive.test.ts, packages/orch/test/daemon-rpc.test.ts, packages/orch/test/answer-dispatch.test.ts.
- A write to an agent whose bridge takes it from the outbox now answers `"queued"` at once, even when the fake bridge acks it right away. A typed prompt, an adapter command, or an answer that no outbox holds answers `"sent"`. Replace every `"acknowledged"` with the value that rule gives for that test's setup.
- A test whose subject is the wait itself (an ack that lands before or after a timer, a late ack, a timed-out wait) is deleted.
- Delete `dispatch_ack_ms: <value>` from every `timeouts` option in daemon-rpc.test.ts (`{ timeouts: { dispatch_ack_ms: 10 } }` with nothing else becomes no `timeouts` key at all).
- In delivery-report.test.ts, delete the case for the `acknowledged` line and update the `queued` case's expected text to the new line above.
Verify: src/commands/delivery.ts src/agent/peers.ts test/delivery-report.test.ts test/peer-identity.test.ts test/held-drive.test.ts test/daemon-rpc.test.ts test/answer-dispatch.test.ts
Verify means: the repo's typecheck over packages/orch and oxlint on those files. Run no tests: the lead runs them once every task has landed.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
