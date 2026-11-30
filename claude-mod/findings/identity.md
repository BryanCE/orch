# Identity of a harness session, and how events reach the lead

## 1. Claude hook session identity

- `packages/orch/extensions/claude/index.ts:54-58`: the shim calls `presenceSession()`, exits for `not-orch`, and takes `{ key, orchDir, settings }` from the successful session.
- `packages/orch/src/daemon/client/report-session.ts:12-20`: `presenceSession()` calls `launchCredential()`, resolves the orch directory through `envOrchDir()`, reads `settings.json`, and returns the launch id as `key`; it returns `not-orch` if there is no launch id or settings file. `packages/orch/src/orch-dir.ts:12-14` reads `ORCH_DIR` (defaulting to `~/.orch`).
- `packages/orch/src/identity/launch.ts:5-6,12-20`: the identity environment variable is `ORCH_AGENT_ID`; `launchCredential()` returns its validated agent id or null (malformed values are refused).
- `packages/orch/extensions/claude/index.ts:73-80`: the shim sends `key` in `report-status` params; `packages/orch/extensions/claude/index.ts:171-174` sends it with `report-prompt`.
- `packages/orch/extensions/claude/session-env.ts:1-2`: Claude session variables are `CLAUDECODE` (marker), `CLAUDE_CODE_SESSION_ID` (session id), and `CLAUDE_PID` (session pid). The hook's `presenceSession()` does not read these; they identify a driving session when CLI registration/credentials use `callerSession()`.
- `packages/orch/src/shared/session-env.ts:54-65`: `callerSession()` selects the marked harness, then reads its session-id and pid variables.
- `packages/orch/src/daemon/client/registration.ts:42-58`: `sessionClaim()` constructs identity RPC params from daemon token, harness/session environment, pid, cwd, optional label and space, and plexer markers.
- `packages/orch/src/daemon/client/protocol.ts:173-184`: `register-session` params schema, copied in full:

```ts
const SESSION_CLAIM = z.object({
  token: z.string(),
  pid: z.number().int().positive(),
  sessionToken: z.string().nullish(),
  harness: z.string(),
  cwd: z.string(),
  label: z.string().optional(),
  space: z.string().nullish(),
  /** The plexer env vars set in the caller's environment, raw. orchd runs plexer
   *  detection over them; the caller never probes a plexer itself. */
  plexerEnv: z.record(z.string(), z.string()),
});
```

- `packages/orch/src/daemon/client/protocol.ts:883-884`: `register-session` uses `SESSION_CLAIM`; `claim-identity` uses `SESSION_CLAIM.extend({ id: z.string(), sessionToken: z.string() })`.
- `packages/orch/src/daemon/client/reach.ts:216-220`: `rpcRegisterSession()` calls `register-session` with `sessionClaim()` for a driving CLI session.
- `packages/orch/src/daemon/server/rpc.ts:185-191`: orchd routes `register-session` to `registerSession()` and `claim-identity` to `claimIdentity()`.
- `packages/orch/src/daemon/server/session-registry.ts:87-106`: `registerSession()` verifies the daemon token and process, records/resolves the driving session, and returns its identity.
- `packages/orch/src/agent/daemon-client.ts:38-40,183-184`: the running agent's bridge prepares a `claim-identity` request and sends it after launch identity becomes available.
- `packages/orch/src/daemon/server/session-registry.ts:108-121`: `claimIdentity()` verifies token and session process, requires `id` and a session token, then claims that agent row for the session token.

## 2. How orchd identifies a lead

- `packages/orch/src/daemon/server/peer-orchs.ts:16-19`: a leading orch is a `session` row whose `spawnedBy` is null or whose spawner is an `operator` row.
- `packages/orch/src/daemon/server/peer-orchs.ts:34-39`: `leadingCallerId()` resolves the caller with `selfIdentityOf()`, checks its row with `isLeadingOrch()`, and otherwise refuses it as not a human-started leading orch.
- `packages/orch/src/identity/self.ts:16-36`: `selfIdentityOf()` resolves a launch credential directly to its agent id; otherwise resolves a registered session token to its row, or a process identity to its row/enclosing agent.
- `packages/orch/src/daemon/client/protocol.ts:47-60`: `CALLER` schema, copied in full:

```ts
const CALLER = z.object({
  launch: z.string().nullable(),
  session: CALLER_SESSION.nullable(),
  pid: z.number().int().positive(),
}) satisfies z.ZodType<CallerCredential>;
```

`CALLER_SESSION` is `z.object({ harnessId: z.string(), sessionId: z.string().nullable(), pid: z.number().int().nullable() })` at `packages/orch/src/daemon/client/protocol.ts:47`.
- `packages/orch/src/policy/caller.ts:12-25`: caller classification resolves launch/session identity and classifies the session by stored claim; an unregistered caller falls back to operator.
- `packages/orch/src/daemon/server/session-registry.ts:87-105`: `registerSession()` creates or resolves the session record, including its harness, session token and process.

## 3. A message to a lead as a prompt

- `packages/orch/src/commands/orchs.ts:70-77`: `cmdMessage()` resolves the caller id and target lead, then sends the `message` RPC with `{ from, target, text }`.
- `packages/orch/src/daemon/client/protocol.ts:676`: `message` params are `GOVERNANCE.extend({ from: nonBlank, target: nonBlank, text: nonBlank })`.
- `packages/orch/src/daemon/server/handlers/table.ts:139`: the `message` RPC handler is wrapped with `governed()` and calls `message(state, params)`.
- `packages/orch/src/daemon/server/handlers/write.ts:353-365`: `message()` accepts mail into the outbox and starts/awaits delivery confirmation.
- `packages/orch/src/daemon/server/mail.ts:64-76`: `acceptMail()` checks admission, creates the mail id, and inserts an outbox row with `{ action: "mail", from, text }`.
- `packages/orch/src/daemon/server/outbox.ts:102-107`: `deliverOutboxMessage()` picks up the row and invokes the common delivery attempt.
- `packages/orch/src/daemon/server/handlers/write.ts:104-150`: `deliverWrite()` chooses the route; for prompt delivery it constructs the text form, then sends control through `deliverControl()` with kind `steer` (or uses the available input route).
- `packages/orch/src/daemon/server/handlers/write.ts:336-350`: `writeForms()` prefixes mail with `mailHeader()`; `mailHeader()` gives a leading orch the sender name and `orch message <name> "<text>"` reply instruction.
- `packages/orch/src/daemon/server/mail.ts:28-35`: `mailDelivery()` selects `events` or `prompt` for `prompt-unless-focused`; a watched target pane focused by the human selects events, otherwise prompt.
- `packages/orch/src/control/dispatch.ts:80-110`: the control dispatcher routes the steer action to the attached agent link or its delivery route.

## 4. How `orch monitor` gets its lines

- `packages/orch/src/daemon/client/protocol.ts:649`: `subscribe-events` params schema is `z.object({ since: z.number().int().optional(), log: z.string().optional(), stream: z.number().int().positive().optional(), caller: CALLER.optional() })`.
- `packages/orch/src/commands/events.ts:112-126`: `cmdMonitor()` filters with `monitor.on`, then `streamEvents()` passes `monitor.summary_chars` to its event writer.
- `packages/orch/src/commands/events.ts:368-393`: `startEventsTransport()` calls `subscribeEvents()` with caller identity and `stream: process.pid`.
- `packages/orch/src/daemon/client/rpc.ts:246-251`: the client sends `subscribe-events` with `since`, optional stream id, and caller.
- `packages/orch/src/daemon/server/rpc.ts:202-219`: orchd adds the socket to `shared.subscriptions`; for a stream id it records `{ pid: stream, watcher: selfIdentityOf(caller)?.id }` in `shared.streams`.
- `packages/orch/src/daemon/server/rpc.ts:482`: `watching(agentId)` is true when any `shared.streams` watcher matches that agent id.
- `packages/orch/src/settings/schema.ts:100`: default `monitor` settings include `on: MONITOR_DEFAULT_ON` and `summary_chars: 400`.
- `packages/orch/src/settings/registry.ts:234-235`: settings help describes `monitor.on` and `monitor.summary_chars`.
- `packages/orch/src/commands/events.ts:93-100`: `onMonitor()` always includes messages and includes state events selected by `monitor.on`.
- `packages/orch/src/commands/events.ts:284-305`: `renderEvent()` delegates readable output to `renderEventLine()`; message events become mail lines.
- `packages/orch/src/commands/events.ts:314-316`: `mailLine()` formats `MESSAGE <code> from <name>: <text>` and truncates text to `summaryChars`.
- `packages/orch/src/commands/events.ts:334-340`: `eventWriter()` applies the filter, renders the line and writes it to stdout.
- `packages/orch/src/daemon/server/handlers/write.ts:62-69`: session-stream delivery publishes a `message` event to the target's stream.

## 5. How a client finds orchd and TCP identity

- `packages/orch/src/daemon/client/runtime-files.ts:21-27`: daemon runtime endpoints are `orchd.sock`, `orchd.port`, and `orchd.token` under the orch directory.
- `packages/orch/src/daemon/client/wire.ts:138-143`: `endpointPaths()` uses the live registration if present, otherwise those runtime paths.
- `packages/orch/src/daemon/client/rpc.ts:105-115`: `connectDaemon()` tries the Unix socket first, then the advertised TCP port.
- `packages/orch/src/daemon/client/rpc.ts:34-40`: TCP clients connect to `127.0.0.1` and the recorded port.
- `packages/orch/src/daemon/server/rpc.ts:304-365`: `startRpcServer()` prefers Unix socket; if binding it fails, it binds TCP on `127.0.0.1`, port `options.tcpPort ?? 0`, and writes the chosen port to `orchd.port`.
- `packages/orch/src/daemon/server/rpc.ts:342-343`: orchd creates a random daemon token and writes it to the token file with mode `0600`.
- `packages/orch/src/daemon/client/registration.ts:42-54`: `sessionClaim()` reads the token and includes it in session registration; `packages/orch/src/daemon/server/session-registry.ts:77-82` verifies it.
- `packages/orch/src/daemon/client/protocol.ts:886-887`: `peer-hello` params are `{ origin: HOST_ID, token: z.string().min(1) }`.
- `packages/orch/src/daemon/client/serve.ts:33-34`: the linked-host server reads the token and sends `peer-hello` with its origin.
- `packages/orch/src/daemon/server/rpc.ts:55-68`: `peerHello()` rejects a token mismatch with `IDENTITY_REQUIRED` and otherwise binds the connection to the supplied origin host.
- `packages/orch/src/daemon/server/rpc.ts:57-60`: refusal text is `peer-hello requires this orchd's token`.
