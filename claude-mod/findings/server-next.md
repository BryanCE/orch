# Server-side next-step facts

## 1. Questions

- `src/db/schema.ts:47-65` defines `questions` with `id`, `agent_id`, `question`, `asked_at`, nullable `answered_at` and `answer`; `question_options` stores each choice by `question_id`, ordered `position`, `option_id`, `label`, and `kind`. An unanswered row has `answered_at IS NULL` (`src/db/schema.ts:47-65`; `src/store/question-rows.ts:49-58,63-67`).
- `src/store/question-rows.ts:9-33` `recordQuestion` inserts the question and each offered option in order. For stored choices, `optionId` is the choice's stable `id`; `kind` is one of `allow-once`, `allow-always`, `reject-once`, `reject-always` (`src/types/question.ts:1-15`).
- `src/daemon/server/handlers/lifecycle.ts:303-308` `recordAgentQuestion` validates the agent and records a plain question with no options, superseding its prior open questions. The `question` RPC params are the `AgentNotice` shape (`src/daemon/client/protocol.ts:875`); the `questions` RPC takes `{ caller, all? }` (`src/daemon/client/protocol.ts:876`).
- `src/daemon/server/handlers/write.ts:371-399` `answerHere` picks the oldest pending question; if it has options, the answer must be a 1-based number, then orch selects that option, sets `optionId` to its `id`, and changes answer text to its label. It passes `{ text, optionId }` through control delivery (`src/control/dispatch.ts:123-133`).
- An answer is marked answered only after delivery succeeds: `settleQuestion` updates `answeredAt` and `answer` only if the row is still open, and returns false on late/duplicate answers (`src/store/question-rows.ts:49-58`). Open questions closed/superseded without an answer also get `answeredAt`, with `answer: null` (`src/store/question-rows.ts:36-47`).

## 2. Abort

- `AgentLink.abort` is an optional synchronous callback; `AgentLink.reset` is an optional async callback (`src/control/agent-links.ts:7-16`). The link interface declares the roles; its registry stores/retrieves links (`src/control/agent-links.ts:37-88`).
- `src/control/dispatch.ts:218-233` `deliverAbort` calls the attached link's `abort()` when available. Otherwise it resolves the backend input, plans Escape keys, sends Escape, waits `abort_gap_ms`, and sends Escape again; if no valid boundary exists, it returns that answer. `deliverControl` routes `{ kind: "abort" }` there (`src/control/dispatch.ts:236-240`).
- CLI path: `src/commands/lifecycle/close.ts:118-138` resolves the target and calls daemon RPC `abort`; `src/daemon/client/protocol.ts:714` defines abort params and `:960` its result. Server handler table routes it to governed `abortAnywhere` (`src/daemon/server/handlers/table.ts:154`); `src/daemon/server/handlers/drive.ts:30-44` calls `deliverControl` locally, while `abortAnywhere` routes a remote agent over `driveOnHost` (`src/daemon/server/handlers/drive.ts:42-48`).

## 3. Model

- `src/control/outcome.ts:14-34` `awaitControlOutcome(id, timeoutMs)` waits for the matching report, times out with an error, removes its pending waiter, and throws if the report has `error`.
- `src/daemon/server/control-outcomes.ts:9-21` `recordControlOutcome` persists the report, appends outcome history, then settles that waiter. The `control-outcome` RPC params are `id`, `key`, `command`, optional `requested`, optional `applied: { model, thinking? }`, and optional `error` (`src/daemon/client/protocol.ts:878-885`); the RPC handler records the report (`src/daemon/server/handlers/table.ts:235-245`).
- `src/agent/model-control.ts:82-89` builds `applied` as `model: "<provider>/<id>"` and optional `thinking` read from the harness after application. `applyControlCommand` applies the model, then reports `{ id, command: "model", requested: { model: message.model }, applied? , error? }` (`src/agent/model-control.ts:142-158`). `requested` names the requested model; `applied` appears only after successful apply; `error` appears on failure.

## 4. The lead

- A human's CLI session builds `sessionClaim` from caller process/environment, including `callerSession()`'s harness/session token (`src/daemon/client/registration.ts:42-58`; `src/shared/session-env.ts:54-70`). `rpcRegisterSession` sends that claim as `register-session` (`src/daemon/client/reach.ts:215-229`). The server verifies it and creates/resolves the session agent using `sessionToken`, pid, harness, cwd, and `spawnedBy` (`src/daemon/server/session-registry.ts:48-78,87-106`). If the process is already inside an agent and has no harness marker, it resolves to that enclosing agent instead of minting a human session (`src/daemon/server/session-registry.ts:90-95`).
- `src/daemon/client/protocol.ts:648` defines `subscribe-events` with optional `caller`; its comment says caller identifies who watches, so orchd knows which agent has a stream open (`src/daemon/client/protocol.ts:642-648`). The client sends the caller credential with the subscription (`src/commands/events.ts:369-395`). The server resolves it to the watcher identity and stores it with the stream pid (`src/daemon/server/rpc.ts:231-237`); `watching(agentId)` checks that identity (`src/daemon/server/rpc.ts:502`).
- `src/commands/events.ts:62-78` `eventAcceptor` filters event keys against caller scope and targets; the session's own key accepts only its mail events, while agents in scope can pass. `orch monitor` adds `onMonitor(settings.monitor.on)` and `passesStates` (`src/commands/events.ts:118-126`). `onMonitor` always passes messages and applies configured state filtering (including the waiting transition rule) (`src/commands/events.ts:91-101`).
- `src/commands/events.ts:300-317` `renderEventLine` renders event title plus state change; message events use `mailLine`, which prints `MESSAGE <id-prefix> [from sender]: <single-line, truncated text>`.
- `src/daemon/server/mail.ts:28-35` `mailDelivery` uses configured direction unless set to `prompt-unless-focused`; then it chooses `events` only when the recipient is watched and its pane is focused, otherwise `prompt`. `src/daemon/server/handlers/write.ts:110-124` sends mail to the session stream on the `events` route, and likewise routes raw sessions lacking a bridge/input through their stream.

## 5. `bridgeAttached` / `linkAttached`

- `src/daemon/server/state.ts:59-65` is the only `row.bridgeAttached` assignment/read: fleet status sets it from `linkAttached(row.key)`.
- `src/commands/spawn/report.ts:28-33` is the only other `row.bridgeAttached` read: bridge-startup harnesses count as up only when it is `true`; non-bridge startup has no such signal.
- `src/control/agent-links.ts:58-64` defines `linkAttached(key)` as whether the link registry has that key.
- `src/daemon/server/handlers/write.ts:121-124` calls `linkAttached(canonicalTarget)` to decide whether an unbridged raw session without a backend input must receive delivery on its session stream. No other `linkAttached` calls exist in `src/` (`src/control/agent-links.ts:58-64`; `src/daemon/server/state.ts:65`; `src/daemon/server/handlers/write.ts:123`).
