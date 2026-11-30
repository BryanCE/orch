# W2: remove the prompt echo and the hook report role

Context for every task: Claude now reports through a bridge link. No harness reports a typed
prompt back, so the echo match and the adapter role `hooks` go. Other tasks of this wave change
`src/daemon/server/status-report.ts`, `src/daemon/client/protocol.ts`,
`src/daemon/server/handlers/table.ts` and `src/adapters/claude.ts` at the same time. Do not
edit those four files. A check error that names only those four files, or a symbol this wave
removes from them, is another task's: report `pending`.
All paths are inside `packages/orch/`.

## T1 Delete the prompt echo
Edit `src/control/dispatch.ts`:
- L4: the import becomes `import { takesModel } from "../shared/harness.ts";`.
- Delete the L17 import of `./echo.ts`.
- Replace `typePrompt` and delete `retypeIgnored`. The new function, with its comment:
  ```ts
  /** Type the text into the agent's input. Nothing acks typed text. */
  function typePrompt(orchDir: OrchDir, agent: HereAgent, kind: string, text: string): ControlBoundaryOutcome {
    const route = resolveTargetRoute(orchDir, agent);
    // Input is the capability, not a pane: an environment that holds the agent's terminal
    // types into it as a pane would.
    const input = route?.backend.agentInput ?? null;
    if (route === undefined || (input === null && route.backend.placementInventory === null)) return { outcome: "answer", reason: "not-placed", text: `${agent.id} is placed nowhere; ${kind} does not apply.` };
    if (!input) return { outcome: "answer", reason: "no-environment-role", text: `this environment does not provide ${kind}` };
    input.submit(route.handle, text);
    return { outcome: "invoke", ack: "none" };
  }
  ```
- `deliverPrompt`: its last line becomes `return typePrompt(orchDir, agent, action.kind, action.text);`.
- `deliverAnswer`: drop the `ackMs` parameter. Its comment becomes
  `/** A link applies the answer: to the blocked tool call, or as the agent's next prompt. */`.
  Its body becomes:
  ```ts
  if (!takesLinkAction(agent, adapter, "answer")) {
    return { outcome: "answer", reason: "no-environment-role", text: `cannot answer ${agent.id}: adapter ${adapter.id} takes no answers` };
  }
  requireLiveAgent(orchDir, agent, adapter, "answer");
  const questionId = pendingQuestion(orchDir, agent.id)?.id;
  if (questionId === undefined) return { outcome: "answer", reason: "not-asking", text: `${agent.id} is not asking a question` };
  pushToLink(agent, { id: action.id, message: { action: "answer", text: action.text, questionId, optionId: action.optionId } });
  return { outcome: "invoke", ack: "expected" };
  ```
- `deliverControl`: the answer call becomes `deliverAnswer(orchDir, agent, adapter, action)`.
- Remove each import that is now unused.
Edit `src/types/control.ts`:
- `ControlAck` becomes `"expected" | "none"`. In its comment, delete the clause about `echo`.
Edit `src/daemon/server/handlers/write.ts`:
- Delete the L10 import of `echoAwaited`.
- In `writeAck`, the last line becomes `return "none";`.
- `lateAck` becomes, with its comment:
  ```ts
  /** The ack once the wait timed out: a bridge ack can land just after the timer. */
  function lateAck(directory: OrchDir, id: string): "acknowledged" | "unavailable" {
    return outboxMessageState(directory, id) === "delivered" ? "acknowledged" : "unavailable";
  }
  ```
Edit `src/presence/store.ts`:
- Delete the L14 import of `forgetEchoes` and its call in `reapAgentRecord` (L90).
Delete the file `src/control/echo.ts`.
Then search `packages/orch/src` and `packages/web/src` for `"echo"` as a `ControlAck` value,
`echoAwaited`, `expectEcho`, `takeEcho`, `forgetEchoes` and `TypedPrompt`. Report each hit
outside the four files named at the top as `path:line`, and fix it when the fix is to delete
a dead branch.
Verify: src/control/dispatch.ts src/types/control.ts src/daemon/server/handlers/write.ts src/presence/store.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T2 Remove the adapter role `hooks`, add how a bridge asks
Edit `src/types/adapter.ts`:
- Delete the type `HookReport`, the interface `HookReportRole`, and both of their comments.
- Delete the line `readonly hooks: HookReportRole | null;` in `AgentAdapter`.
- `BridgeRole` becomes:
  ```ts
  /** The harness runs orch's bridge: it attaches to orchd at start and applies deliveries
   * pushed down that link. `takes` lists the actions this bridge applies. */
  export interface BridgeRole {
    readonly takes: readonly BridgeAction[];
    /** How the agent asks its orch: through the `orch_ask` tool, or as the last line of its turn. */
    readonly asks: "tool" | "turn";
  }
  ```
Edit `src/shared/harness.ts`:
- Delete `echoesPrompts` and its comment.
Edit `src/adapters/pi.ts`:
- L304 becomes `readonly bridge: BridgeRole = { takes: ["dispatch", "steer", "answer", "model"], asks: "tool" };`.
- Delete L305 `readonly hooks = null;`.
Edit `src/adapters/codex.ts` and `src/adapters/opencode.ts`:
- Delete the line `readonly hooks = null;`.
Edit `src/worker-prompt.ts`:
- Delete the import of `echoesPrompts`.
- The comment of `WORKER_HEADER_TURN_ASK_CLAUSE` becomes
  `/** Appended for a bridge whose agent asks by ending its turn: the answer arrives as the next prompt. */`.
- `askClause` becomes:
  ```ts
  function askClause(adapter: AgentAdapter | undefined): string {
    const bridge = adapter?.bridge;
    if (bridge === null || bridge === undefined || !bridge.takes.includes("answer")) return "";
    return bridge.asks === "tool" ? WORKER_HEADER_ASK_CLAUSE : WORKER_HEADER_TURN_ASK_CLAUSE;
  }
  ```
Edit `src/daemon/server/spawn/index.ts`:
- In `harnessTraits`, L63 becomes `const startup = linked ? "bridge" : null;`.
Edit `src/commands/spawn/report.ts`:
- `startupSignal` becomes, with its comment:
  ```ts
  /** What says an agent came up: its link attached. Null when the harness gives no start-up signal at all. */
  function startupSignal(traits: HarnessTraits): ((row: StatusWireRow) => boolean) | null {
    return traits.startup === "bridge" ? (row) => row.bridgeAttached === true : null;
  }
  ```
Edit `src/daemon/server/handlers/restart-form.ts`:
- L147 becomes `return { awaitBridge: adapter.bridge !== null };`.
Edit `test/helpers/adapter.ts`: delete the line `hooks: null,` (L20).
Edit `test/adapter-pi.test.ts` (L62) and `test/codex-adapter.test.ts` (L80): delete the line
`expect(adapter.hooks).toBeNull();`.
Edit `test/worker-prompt.test.ts` (L171): the bridge becomes
`bridge: { takes: ["dispatch", "steer", "model"], asks: "tool" },`.
Then search `packages/orch/src`, `packages/orch/test` and `packages/orch/extensions` for
`.hooks` on an adapter, `hooks: null`, `HookReportRole`, `HookReport` and a `bridge: {` or
`BridgeRole = {` literal with no `asks`. Fix each one outside `src/adapters/claude.ts` and the
Claude test files (`test/claude-*.test.ts`, `test/doctor-claude-hooks.test.ts`,
`test/helpers/settings.ts`), and report each as `path:line`.
Verify: src/types/adapter.ts src/shared/harness.ts src/worker-prompt.ts src/daemon/server/spawn/index.ts src/commands/spawn/report.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
