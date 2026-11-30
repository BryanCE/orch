# Claude mods API: next steps

Source for every citation: `/tmp/claude-1000/-mnt-c-dev-personal-orch/19d268e1-7298-40d2-8d4e-809c988538e7/scratchpad/mods-types/claude-code.d.ts`.

## 1. `turn.step`

- Streaming hook type contract: `CatchHandler` says “On a streaming event the handler is a generator too, continuing the stream.” (1689–1693). `TurnStepChunk` is the chunk union: `TurnStepTextChunk | TurnStepThinkingChunk | TurnStepToolChunk | TurnStepInputChunk | TurnStepStopChunk | TurnStepEngineChunk` (21552). `TurnStepInput` (21579–21627):
  ```ts
  export type TurnStepInput = {
      turnId: string;
      index: number;
      model: string;
      effort?: 'low' | 'medium' | 'high' | 'xhigh' | 'max' | number;
      messageCount: number;
      agentId?: string;
  };
  ```
- Full hook signature (18849–18859):
  ```ts
  export type StreamHook<N extends StreamingEventName> = ($: EngineInterface, e: Frozen<Args<N>>, next: StreamNext<N>) => StreamHookBody<Chunk<N>, EventResult<N>>;
  ```
  Full contract (18849–18856): “The hook a streaming event takes: `async function* ($, e, next) {}`, yielding the event's chunks and returning its result. `return yield* next(e)` passes; `for await (const c of next(e)) yield f(c)` transforms; yielding without `next` answers alone. A chunk yielded stays: a hook that fails mid-stream is left, the rest from beneath it.” Complete example from these comments: `on('turn.step', async function* ($, e, next) { const r = yield* next(e); return { ...r } })` (18856–18857). `StreamHookBody<C, R>` is `AsyncGenerator<C, R | void> & { readonly result?: never }` (18862–18872); a plain function is a type error, and returning nothing leaves the last `next(e)` result standing (18862–18872).
- `next(e)` passes the request onward unchanged; the bottom sends it. Rewrite `model` or `effort` going down; other fields are pinned (21579–21589). `model` is a string (alias or full model id); `effort` is `'low' | 'medium' | 'high' | 'xhigh' | 'max' | number`, optional. Effort may be absent without model effort support, on unset/auto without a cap; a rewrite lasts one step (21596–21618).
- Complete example in the comments (findings target note): no complete `turn.step` example was found in the adjacent type comments. The documented generator form is `async function* ($, e, next) {}` (18849); do not infer additional behavior from memory.

## 2. `turn.start` and `$.turn.abort`

- `TurnStartInput` (21510–21534):
  ```ts
  export type TurnStartInput = {
      text: string;
      turnId: string;
      agentId?: string;
  };
  ```
  Text is the turn's prompt, or empty for continuation; `agentId` is absent on main loop. `TurnStartResult` is `{ turnId: string }` (21540–21546).
- `$.turn.abort` signature: `abort: (input: OpEventOf['turn.abort']) => Promise<void>` (4028); the input is `{ turnId: string }` (10018–10020).
- Doc contract (4014–4024): cancels the main loop's running turn, stops its running tools, and inserts no interruption marker. The `turn.abort` event is seen by hooks; the next prompt this plugin submits is the context. It rejects, naming both ids, if `turnId` is not the running turn's; a hook may end its own turn.

## 3. `tool.check`

- Input type `ToolCheckInput` (20526–20627):
  ```ts
  type ToolCheckInput = {
      tool: string;
      input: unknown;
      tool_use_id?: string;
      agentId?: string;
      ceiling?: ToolCheckDecision;
      isCeilingUnread?: true;
      op?: 'fs.read' | 'fs.list' | 'fs.stat' | 'fs.exists' | 'fs.write' | 'process.run' | 'process.spawn';
      approver?: ToolCheckApprover;
      isReadOnly?: true;
  };
  ```
  `ToolCheckDecision = 'allow' | 'ask' | 'deny'` (20516–20518). Result is `{ decision: ToolCheckDecision; reason?: string; ... }` (20629 onward). A hook may return any decision in either direction (20629–20638): allow runs, ask hands to mode decider/person, deny refuses with reason.
- `tool.check` runs after `tool.call` and PreToolUse, before mode settles an ask; `next(e)` resolves the verdict and runs no tool. `$.tool.check` runs the same chain, executing nothing (5675–5687). In contrast, `tool.call` is the call envelope and can rewrite the call; `{ result }` can answer in place of running, `{ deny }` makes an error (5716 onward).

## 4. `AskUserQuestion`

- Built-in result interface is open for declaration merging and empty in this source: `export interface BuiltinToolResults {}` (1561–1576). The docs say the result of `next(e)` is the tool's record when its name is declared; otherwise `unknown` (1559–1568).
- Render props are not the tool input type: `RenderPropsOf['AskUserQuestion']` has `tool: string`, `questions: unknown[]`, optional `metadataSource` and `tool_use_id` (14648–14682). The `questions` value is the tool's questions input as drawn; rewrite must fit tool schema.
- `tool.call` can supply its own result: `{ result, context? }` answers in place of the tool and is treated as success; `{ deny }` errors (5716–5723). The API notes this specifically for AskUserQuestion: a call is drawn by `ui.render` on `AskUserQuestion` (3165–3169).

## 5. `$.tool.register`

- Signature: `register: (tool: ToolSpec) => Promise<{ tool: string; dispose: () => Promise<void> }>` (4227 onward).
- Full `ToolSpec` (21219–21257):
  ```ts
  export type ToolSpec = {
      name: string;
      description: string;
      inputSchema?: Record<string, unknown>;
      isDeferred?: ToolDeferral;
      isReadOnly?: true;
      isConcurrencySafe?: true;
      isDestructive?: true;
      runsCode?: true;
      searchHint?: string;
      whenToUse?: string;
      title?: string;
  };
  ```
- The registered full name is `mcp__<plugin>__<name>` (or name alone as engine permits). Serve it with a `{ tool: "mcp__<plugin>__<name>" }` hook returning the result at `tool.run` after allow, or `tool.call` before permission check. If no hook answers, call fails (4205–4215). `tool.call` result form: `{ result, context? }` (5716–5723).

## 6. UI signatures

- `$.ui.status`: `status: (text: string | undefined) => void` (3249); undefined clears line. Hook event args: `{ text: string | undefined }` (10084–10088).
- `$.ui.toast`: `toast: (text: string | undefined, options?: ToastOptions) => void` (3190–3200). Event args `{ text: string; timeoutMs?: number; place?: ToastOptions['place']; key?: string; priority?: ToastOptions['priority']; isRemoval?: true }` (10071–10082). Default timeout is 4000ms; `place`, `key`, `priority` are options (3169–3182).

## 7. `session.receive` and `$.session.send`

- `SessionReceiveInput` (17611–17646):
  ```ts
  export type SessionReceiveInput = {
      origin: SessionReceiveOrigin;
      text: string;
      event?: SessionReceiveEvent;
      agentId?: string;
  };
  ```
  It is sanitized inbound delivery before queueing. A hook may rewrite text with `next({ ...e, text })`, pass it through, or consume it by returning `{ consumed: reason }`; without `next`, nothing is queued or written to transcript/model (17714 onward).
- `$.session.send` signature is `send: EventCalls['session']['send']` (3947 onward). Its args type `SessionSendArgs` (17813–17827):
  ```ts
  export type SessionSendArgs = {
      to: SessionSendAddress;
      text: string;
  };
  ```
  `SessionSendInput` (17829–17865) has `to: string`, `text: string`, `origin: SessionSendOrigin`, `agentId?: string`. Hooks may rewrite recipient or text via `next({ ...e, to })` / `next({ ...e, text })`; recipient is judged again, and rewritten text is sent without new approval (17829–17853).
- `SessionSendResult` (17898 onward) is `{ isDelivered: true; reason?: undefined } | { isDelivered: false; reason: string }`. Delivery means queued, not read (17898–17913).