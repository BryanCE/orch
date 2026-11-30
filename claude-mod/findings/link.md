# T1 The bridge link inside orchd

## 1. `attach`

- Params: `{ key: nonBlank }` (`packages/orch/src/daemon/client/protocol.ts:672`). Reply: `{ attached: true, open: number }` (`packages/orch/src/daemon/client/protocol.ts:919`); handler counts open outbox rows for the key (`packages/orch/src/daemon/server/handlers/table.ts:132-135`).
- `attachRequest` reads `request.params.key`, resolves the canonical target and adapter, then creates and registers an `AgentLink` in the connection state (`packages/orch/src/daemon/server/rpc.ts:101-126`). The link stores the adapter's declared `takes` (or `[]`), null `abort` and `reset`, a `push` that writes a delivery frame to this socket, and `close` that destroys it (`rpc.ts:108-116`).
- Refusal: target normalization or adapter resolution failure returns `UNKNOWN_AGENT` with `errorMessage(error)` as the message (`rpc.ts:106-121`).
- Socket `close` or `error` removes subscriptions, stream and peer records, detaches this connection's bridge link, and closes its screens (`rpc.ts:241-253`). Detach removes the link only if it is still the registered link (`packages/orch/src/control/agent-links.ts:43-60`).

## 2. Push

- Dispatcher delivery goes through `pushToLink(agent, delivery)` (`packages/orch/src/control/agent-links.ts:71-77`); its caller builds dispatch/steer, answer, and model deliveries (`packages/orch/src/control/dispatch.ts:104-110`, `144-156`, `163-175`).
- The bridge socket writes `{ kind: "delivery", delivery }` (`packages/orch/src/daemon/server/rpc.ts:110-115`). The frame type is `{ kind: "delivery"; delivery: BridgeDelivery }` (`packages/orch/src/daemon/client/wire.ts:59-62`); `BridgeDelivery` is `{ readonly id: string; readonly message: BridgeMessage }` (`packages/orch/src/shared/bridge-message.ts:39-42`).
- Undelivered messages are kept as open outbox rows in the store; target selection reads open rows (`packages/orch/src/store/outbox-rows.ts:66-70`). On attach, `redeliverOpenRows` selects every open row for that target and attempts delivery (`packages/orch/src/daemon/server/outbox.ts:121-125`). orchd invokes it from the post-attach callback (`packages/orch/src/daemon/server/orchd.ts:166-169`).

## 3. `ack`

- Params schema: `ack: z.object({ id: nonBlank })` (`packages/orch/src/daemon/client/protocol.ts:873`). Handler: `ackOutboxRow(state, params.id)` (`packages/orch/src/daemon/server/handlers/table.ts:232`).
- It marks the row delivered, logs the acknowledgement, acknowledges any waiting delivery and wakes the work loop (`packages/orch/src/daemon/server/outbox.ts:22-34`).

## 4. Report and notice params

`report-status` (`packages/orch/src/daemon/client/protocol.ts:658`):
```ts
z.object({ key: nonBlank, status: STATUS_PATCH })
```
`STATUS_PATCH` (`packages/orch/src/daemon/client/protocol.ts:137-158`):
```ts
z.object({
  state: z.enum(AGENT_STATES).optional(),
  lastError: z.string().nullish(),
  model: z.object({ provider: z.string(), id: z.string() }).nullish(),
  thinking: z.string().nullish(),
  task: z.string().nullish(),
  dispatchId: z.string().nullish(),
  lastText: z.string().nullish(),
  currentFile: z.string().nullish(),
  filesTouched: z.array(z.string()).nullish(),
  tokens: z.object({ input: z.number(), output: z.number(), cacheRead: z.number(), cacheWrite: z.number() }).nullish(),
  cost: z.number().nullish(),
  context: z.object({ tokens: z.number(), percent: z.number().nullish() }).nullish(),
  turns: z.number().nullish(),
  sessionPath: z.string().nullish(),
  sessionId: z.string().nullish(),
  project: z.string().nullish(),
  extensionHash: z.string().nullish(),
  startedAt: z.number().nullish(),
  finishedAt: z.number().nullish(),
  blockedMessage: z.string().nullish(),
})
```
Nested type: `StatusPatch`, `packages/orch/src/types/presence.ts:67-96`. Handler: `acceptStatusReport` via the `report-status` table entry; ignored harness reports return `{ ok: true }` (`packages/orch/src/daemon/server/handlers/table.ts:125`). It records status, logs state changes, upserts an unsettled run and publishes a transition/asking event when state changes (`packages/orch/src/daemon/server/status-report.ts:87-119`).

`report-result` (`packages/orch/src/daemon/client/protocol.ts:659`):
```ts
z.object({ key: nonBlank, result: RESULT_REPORT })
```
`RESULT_REPORT` (`packages/orch/src/daemon/client/protocol.ts:160-171`):
```ts
z.object({
  text: z.string(),
  dispatchId: z.string().nullish(),
  task: z.string().nullish(),
  model: z.object({ provider: z.string(), id: z.string() }).nullish(),
  thinking: z.string().nullish(),
  tokens: z.object({ input: z.number(), output: z.number(), cacheRead: z.number(), cacheWrite: z.number() }).nullish(),
  cost: z.number().nullish(),
  turns: z.number().nullish(),
  sessionPath: z.string().nullish(),
  finishedAt: z.number(),
})
```
Nested type: `ResultReport`, `packages/orch/src/types/presence.ts:100-116`. Handler: `acceptResultReport` via the `report-result` table entry; ignored harness reports return `{ ok: true }` (`packages/orch/src/daemon/server/handlers/table.ts:126`). It writes result history and upserts a run when a dispatch id exists in the result or status (`packages/orch/src/daemon/server/status-report.ts:144-161`).

`question` (`packages/orch/src/daemon/client/protocol.ts:871`):
```ts
z.custom<AgentNotice>(isAgentNotice)
```
Nested type `AgentNotice`, `packages/orch/src/shared/bridge-message.ts:32-38`:
```ts
export interface AgentNotice {
  readonly notice: "question";
  readonly agentId: string;
  readonly questionId: string;
  readonly question: string;
  readonly askedAt: number;
}
```
Handler: `recordAgentQuestion` via the `question` table entry (`packages/orch/src/daemon/server/handlers/table.ts:230-231`, `packages/orch/src/daemon/server/handlers/lifecycle.ts:303-308`). It checks agent existence and records the question, superseding prior questions.

`control-outcome` (`packages/orch/src/daemon/client/protocol.ts:874-881`):
```ts
z.object({
  id: nonBlank,
  key: nonBlank,
  command: nonBlank,
  requested: z.record(z.string(), z.unknown()).optional(),
  applied: z.object({ model: z.string(), thinking: z.custom<ThinkingLevel>(isThinkingLevel).optional() }).optional(),
  error: z.string().optional(),
})
```
Nested type: `ControlOutcomeReport`, `packages/orch/src/types/agent.ts:265-277`. Handler builds that report, defaulting `requested` to `{}`, then calls `recordControlOutcome` (`packages/orch/src/daemon/server/handlers/table.ts:233-245`). It inserts the outcome, appends outcome history and settles a waiter (`packages/orch/src/daemon/server/control-outcomes.ts:9-19`).

## 5. Negotiated capabilities

The bridge attach stores `adapter?.bridge?.takes ?? []` as its live link capabilities (`packages/orch/src/daemon/server/rpc.ts:108-114`). Dispatcher checks the attached link's `takes` first and otherwise the adapter bridge's declared `takes` (`packages/orch/src/control/dispatch.ts:100-102`). It branches on those capabilities for dispatch/steer, answer and model (`dispatch.ts:104-110`, `144-156`, `163-175`).

## 6. Startup

`harnessTraits` marks startup as `bridge` for bridge-backed or orchd-held sessions; otherwise it marks `start` when the adapter hooks report `start`, else null (`packages/orch/src/daemon/server/spawn/index.ts:59-65`). Spawn reporting chooses bridge attachment (`bridgeAttached === true`) or a non-fallback status report as its startup signal (`packages/orch/src/commands/spawn/report.ts:30-35`). It polls status until all agents come up or deadline, sleeping between polls (`report.ts:43-63`). Settings: `timeouts.spawn_attach_ms` (deadline) and `timeouts.spawn_attach_poll_ms` (poll interval) (`report.ts:46-63`; setting declarations `packages/orch/src/types/settings.ts:64`).

## 7. Agent link type and implementations

`AgentLink`, copied in full (`packages/orch/src/control/agent-links.ts:7-15`):
```ts
export interface AgentLink {
  readonly takes: readonly BridgeAction[];
  push(delivery: BridgeDelivery): void;
  /** Aborts the agent's current turn, null when the link cannot. */
  readonly abort: (() => void) | null;
  /** Starts a fresh conversation in place of the current one, null when the link cannot. */
  readonly reset: (() => Promise<void>) | null;
  /** End the link. Whoever owns it attaches again. */
  close(): void;
}
```
Dispatch, steer, answer and model use `push` with action-specific `BridgeMessage`; reset and abort use the optional `reset` and `abort` functions (`packages/orch/src/control/dispatch.ts:104-110`, `144-156`, `163-175`, `210-235`). Implementations:
- Bridge socket link in `attachRequest`: `rpc.ts:108-116`; it declares `takes` from the adapter, and has null abort/reset.
- ACP session link: `packages/orch/src/acp/link.ts:98-155`; takes dispatch/steer/answer, plus model when the session offers a model option, and implements push, reset, abort and close.
- OpenCode held-session link: `packages/orch/src/adapters/opencode-session.ts:328-385`; takes dispatch/steer/answer/model and implements push, abort, reset and close.
