# T2 The in-session bridge contract

## 1. `HarnessApi`

- `HarnessResolvedModel`: readonly `provider: string`, `id: string` — `packages/orch/src/types/agent.ts:28-31`.
- `HarnessSessionManager`: `getSessionFile(): string | undefined`, `getSessionId(): string | undefined`, `getBranch(): readonly unknown[]` — `.../types/agent.ts:34-38`.
- `HarnessContextUsage`: readonly optional `tokens?: number`, `percent?: number` — `.../types/agent.ts:41-44`.
- `HarnessModelRegistry.find(provider: string, id: string): HarnessResolvedModel | undefined` — `.../types/agent.ts:47-49`.
- `HarnessUi.notify(message: string, level: "info" | "warning" | "error`): void`; `setStatus(key: string, text: string | undefined): void`; `setWidget(key: string, content: string[] | undefined): void` — `.../types/agent.ts:52-56`.
- `HarnessEventBus.on(channel: string, handler: (data: unknown) => void): unknown` — `.../types/agent.ts:59-61`.
- `HarnessCompactOptions`: readonly optional `onComplete?: () => void`, `onError?: (error: Error) => void` — `.../types/agent.ts:64-67`.
- `HarnessContext`: readonly `hasUI: boolean`, optional `model?: HarnessResolvedModel`, `sessionManager`, `modelRegistry`, `ui`; `isIdle(): boolean`; `getContextUsage(): HarnessContextUsage | undefined`; optional `compact?(options: HarnessCompactOptions): void` — `.../types/agent.ts:70-80`.
- `HarnessEventHandler = (event: unknown, ctx: HarnessContext) => unknown` — `.../types/agent.ts:83`.
- `HarnessCommandHandler = (args: string | undefined, ctx: HarnessContext) => void | Promise<void>` — `.../types/agent.ts:86`.
- `HarnessTool`: readonly `name: string`, optional `label?: string`, readonly `description: string`, optional `promptSnippet?: string`, optional readonly `promptGuidelines?: readonly string[]`, readonly `parameters: unknown`; `execute(toolCallId: string, params: never, signal: AbortSignal | undefined, onUpdate: unknown, ctx: HarnessContext): unknown` — `.../types/agent.ts:89-103`.
- `HarnessApi.on(event: string, handler: HarnessEventHandler): void`; `registerTool(tool: HarnessTool): void`; `registerCommand(name: string, options: { description?: string; handler: HarnessCommandHandler }): void`; `sendUserMessage(content: string, options?: { deliverAs?: "steer" | "followUp" }): void`; `setModel(model: HarnessResolvedModel): Promise<boolean> | void`; `getThinkingLevel(): ThinkingLevel | undefined`; `setThinkingLevel(level: ThinkingLevel, persist?: boolean): void`; readonly `events: HarnessEventBus` — `.../types/agent.ts:106-115`.
- `HarnessBridge.ownKey: () => string | undefined` — `.../types/agent.ts:135-139`.
- `registerHarnessBridge(harness: HarnessApi, identity: HarnessIdentity, extensionHash: string, options: { orchDir: OrchDir; settings: SettingsManager }): HarnessBridge` — `packages/orch/src/agent/harness-bridge.ts:28-33`.

## 2. Deliveries

`BridgeMessage` actions are `dispatch {text}`, `steer {text}`, `answer {text, questionId, optionId: string | null}`, and `model {model}` — `packages/orch/src/shared/bridge-message.ts:9-13` (the requested `src/control/bridge-message.ts` was not found; shared file is the one imported by presence, `packages/orch/src/agent/presence.ts:17`).

`routeDelivery` first re-acks and returns if `daemon.isAcked(id)` (`packages/orch/src/agent/presence.ts:326-330`). `dispatch` and `steer` save `{id,text}` then call `deliverSteerText(text)` (`.../presence.ts:332-336`); this increments steer count and calls `harness.sendUserMessage(text)` when idle, otherwise with `{deliverAs:"steer"}` (`.../presence.ts:276-282`). `model` awaits `modelControl.applyControlCommand(message,id)` (`.../presence.ts:337-339`). `answer` settles only a pending question with matching `questionId`, resolving it with delivery id and answer text; unmatched answer returns without ack (`.../presence.ts:294-324`, `340-342`). Successful actions mark the id acked, post ack, and write status (`.../presence.ts:348-350`).

## 3. Outbound

- `register-session`: `{harness, sessionToken, pid}`; `sessionClaim(...)` supplies remaining request fields. Sent when no launch credential — `packages/orch/src/agent/daemon-client.ts:70-76`.
- `attach`: `{key}` — `.../daemon-client.ts:163-165`.
- `claim-identity`: `launchClaim` (`ParamsOf<"claim-identity">`), constructed from session claim with `id` and `sessionToken` — `.../daemon-client.ts:38,76-77,182-184`.
- `ack`: `{id}` — `.../daemon-client.ts:253`.
- `question`: `AgentNotice {notice:"question", agentId, questionId, question, askedAt}` — `packages/orch/src/shared/bridge-message.ts:32-38`; sent over link or one-shot — `.../daemon-client.ts:254-257`; agent tools constructs fields — `packages/orch/src/agent/tools.ts:130`.
- `control-outcome`: `ControlOutcomeReport` (`ControlOutcome` plus `key`; outcome has `id`, `command`, `requested`, optional `applied {model,thinking?}`, optional `error`) — `packages/orch/src/types/agent.ts:220-236`; post — `.../daemon-client.ts:258`.
- `report-status`: `{key, status: {...patch, filesTouched copied when present}}`; patch is `StatusPatch` — `.../daemon-client.ts:259-268`; presence forms it with state/error/model/thinking/task/dispatch/text/file/token/cost/context/turn/session/project/hash/timestamps/blocked fields — `packages/orch/src/agent/presence.ts:142-159`.
- `report-result`: `{key, result}`; presence result has text, dispatchId, task, model, thinking, tokens, cost, turns, sessionPath, finishedAt — `.../daemon-client.ts:269-270`, `packages/orch/src/agent/presence.ts:161-175`.
- `self`: `{caller: callerCredential()}` — `packages/orch/src/agent/presence.ts:117`.
- `environment-labels`: `{id: identity.agentId}` — `packages/orch/src/agent/harness-bridge.ts:44`.
- `notify`: `BridgeNotification` event — `.../harness-bridge.ts:58`; shape `key, space?, agent, tab, model, oldState, newState, task?, cost?, ts, lastError?` — `packages/orch/src/types/agent.ts:188-202`.
- `peer-view`: `{ownKey, keys, allSpaces, projectRoot}` — `packages/orch/src/agent/peers.ts:29,35`.
- `message`: peer-mail request includes `from: ownKey` plus resolved recipient and text — `.../peers.ts:184-193`.

RPC names for calls above are invoked via `ask`, `post` or `postOnLinkOrAsk`; these choose live link when applicable and otherwise one-shot — `packages/orch/src/agent/daemon-client.ts:86-99,237-270`.

## 4. Node surface

Import chains reaching node builtins in the pi extension's bridge composition:

- `extensions/pi/index.ts` → `node:url` (`fileURLToPath`) — `packages/orch/extensions/pi/index.ts:7`.
- `extensions/pi/index.ts` → `src/agent/harness-bridge.ts` → `node:fs`, `node:crypto` — `packages/orch/src/agent/harness-bridge.ts:9-10`.
- Bridge → `src/agent/daemon-client.ts` → `src/daemon/client/socket.ts` → `node:net`, `node:fs`; socket → `src/daemon/client/wire.ts` → type-only `node:net`, `node:stream` — `packages/orch/src/agent/daemon-client.ts:12-16`, `packages/orch/src/daemon/client/socket.ts:5-6`, `packages/orch/src/daemon/client/wire.ts:4-5`.
- Bridge → `src/agent/presence.ts` → `src/util.ts` → `node:fs`, `node:crypto`, `node:path`, `node:url` — `packages/orch/src/agent/presence.ts:11`, `packages/orch/src/util.ts:1-4`.
- Presence → `src/agent/model-control.ts` → `node:crypto` — `packages/orch/src/agent/presence.ts:12`, `packages/orch/src/agent/model-control.ts:16`.
- Bridge → `src/agent/tools.ts` → `src/policy/read-only.ts` → `node:path` — `packages/orch/src/agent/tools.ts:12`, `packages/orch/src/policy/read-only.ts:5`.

## 5. Harness roots

- `pi`: entry `packages/orch/extensions/pi/index.ts`; calls `composePiShaped`, which calls `registerHarnessBridge`; `harness` is passed in and typed `HarnessApi`, not constructed there — `.../extensions/pi/index.ts:14-17`, `.../extensions/pi/compose.ts:11-17`.
- `omp`: entry `packages/orch/extensions/omp/index.ts`; calls the same pi-shaped composition and receives its `HarnessApi` argument — `.../extensions/omp/index.ts:18-22`; bridge call in `.../extensions/pi/compose.ts:15`.
- `opencode`: no entry file found under `packages/orch/extensions/opencode/`; directory contains `session-env.ts` only.
- `codex`: `packages/orch/extensions/codex/index.ts`; no `registerHarnessBridge` call; it is a notify shim and reads argv/env then reports status/result via daemon — `.../extensions/codex/index.ts:1-25`.
- `claude`: `packages/orch/extensions/claude/index.ts`; no `registerHarnessBridge` call; hook shim reads event/stdin and reports hooks over daemon — `.../extensions/claude/index.ts:1-29`.
- No extension root explicitly constructs a `HarnessApi`; pi and omp receive it as a typed argument. `registerHarnessBridge` returns `{ownKey}` — `packages/orch/src/agent/harness-bridge.ts:75`.

## 6. Capability branches

- `shared/harness.ts:28-30`: model control true if `modelControl !== null` **or** bridge `takes` includes `model`; otherwise false.
- `shared/harness.ts:33-35`: prompt echo true if hooks `reports` includes `prompt`; otherwise false.
- `worker-prompt.ts:79`: bridge taking `answer` adds the worker ask clause; otherwise falls through.
- `control/dispatch.ts:100-101`: linked agent's negotiated `takes` (else adapter bridge `takes`) determines whether action is accepted by bridge.
- `control/dispatch.ts:107-114`: bridge taking dispatch/steer requires live agent and pushes delivery; otherwise adapter steer command or typed input path.
- `control/dispatch.ts:129-139`: without prompt hook no typed-prompt echo acknowledgement; with it records expected echo and retries ignored input after timeout.
- `control/dispatch.ts:145-149`: answer uses link when bridge takes answer; if neither bridge nor hooks echo prompts, returns no-environment-role refusal; otherwise requires live agent.
- `control/dispatch.ts:164-176`: model path refuses unsupported control; bridge-taking model pushes link delivery, otherwise adapter model command.
- `daemon/server/spawn/index.ts:61-63`: bridge presence or qualifying orchd-owned/terminal-attached form marks startup as bridge; otherwise hooks `start` report selects start wait; else no startup signal.
- `daemon/server/handlers/restart-form.ts:147`: terminal restart awaits bridge when adapter declares either bridge or hooks; false otherwise.
- `daemon/server/rpc.ts:111`: linked capabilities returned from adapter bridge `takes`, or empty list when absent.

## 7. Echo

- `expectEcho` adds prompt to target's queue; `takeEcho` matches normalized text or takes oldest — `packages/orch/src/control/echo.ts:21-37`.
- Caller `typePrompt` in `control/dispatch.ts:130` records typed dispatch/steer before setting acknowledgement retry; `openLaunchRun` in `daemon/server/status-report.ts:134` records launch prompt when `echoesPrompts(adapter)`.
- `takeEcho` is called by `acceptPromptReport` — `packages/orch/src/daemon/server/status-report.ts:139`; a found delivery is acknowledged and status updated — `.../status-report.ts:140-141`.
- `report-prompt` RPC params are `{key, prompt}` — `packages/orch/src/daemon/client/protocol.ts:660`; wire parser recognizes it — `.../client/wire.ts:296`; RPC table routes it to `acceptPromptReport` — `packages/orch/src/daemon/server/handlers/table.ts:127`.
- `expectEcho` is also called in `openLaunchRun` — `packages/orch/src/daemon/server/status-report.ts:134`; `control/dispatch.ts:130`. `takeEcho` caller: `.../status-report.ts:139`.
