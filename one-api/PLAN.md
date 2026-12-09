# one-api: one definition for every orch wire

Every message that crosses a boundary orch owns has exactly one zod definition, in the shared
layer; every TypeScript type, `rpc.schema.json` and the Go types are derived from it. Every
TypeScript client reaches orchd through one discovery, one codec and one typed call, and a check
fails when code builds or parses a wire message anywhere else.

Findings: `findings/L1`..`L9`. Each claim below names the finding it rests on.

## The cause

The wire has two sources of truth. A hand-written interface in `src/types/*.ts` or a hand-written
guard (`isBridgeDelivery`, `isLane`, `isNotifyEvent`, `parseRegistration`, `readPortPath`,
`isEnvironmentRoles`, `gateRuling`, `answerState`) is one; a zod schema is the other, bound by
`satisfies` (one-way) or not bound at all (L7). Only the method tables reach the export, so the
line envelope, the push lines and the discovery files never reach Go (L1, L5). With no one typed
client, each consumer wrote its own connect, framer and parser (L2, L3, L4, L8).

## The design

### 1. `src/protocol/`: the one definition (shared layer)
`src/daemon/client/protocol.ts` moves to `src/protocol/` and is split by job. Nothing else
defines a wire shape.

| File | Holds | From |
|---|---|---|
| `shapes/*.ts` | domain schemas: fleet, questions, bridge (message, delivery, notice), notify event, screen chunk, presence (status patch, result report), hosts, grants, queue | protocol.ts; `notify/event.ts`; `shared/bridge-message.ts` guards; `types/screen.ts` |
| `methods.ts` | `RPC_PARAMS`, `RPC_RESULTS`, `RPC_ERROR_CODES` as `z.enum` | protocol.ts |
| `lines.ts` | request `{id, method, params, once}`; reply; error; one discriminated `serverLine` for `event`, `delivery`, `monitor`, `gap`, `snapshotRequired`, `screen` | `wire.ts` zod and `RpcLine` |
| `codec.ts` | `encodeRequest`, `parseRequest`, `encodeLine`, `parseServerLine`, `daemonResult`: the only JSON in and out | `wire.ts`, protocol.ts |
| `http.ts` | envelope paths `/rpc`, `/next`, statuses, bearer header | `daemon/server/http-envelope.ts` constants |
| `discovery.ts` | `orchd.registration` and `orchd.port` file shapes | `daemon/client/process.ts`, `runtime-files.ts` guards |
| `env.ts` | `ORCH_ENVIRONMENT` JSON, held-locks list, read-only and out-dir names | `shared/environment.ts`, `commands/lock.ts`, `policy/read-only.ts` |

Rules inside it:
- Every wire type is `z.infer` of its schema, declared beside it. The interfaces in `src/types/`
  that duplicate a schema are deleted; callers import the type from `src/protocol/`.
- Every hand-written guard over a wire shape is deleted; callers use `schema.safeParse`.
- Brands are zod brands: `HOST_ID = z.string().brand<"HostId">()`, `type HostId = z.infer<...>`.
  Today the schemas carry plain `z.string()` ids, so the wire loses the brand (L7).
- No `z.custom`. `Lane` becomes a `z.string().regex(...)` so the exported JSON carries the same
  rule `isLane` checks (L7: Go would accept lanes TypeScript refuses).

### 2. The export carries the whole wire
`scripts/protocol/export.ts` writes `methods`, `lines`, `http`, `discovery`, `env` and `$defs`.
`packages/orch-go` generates all of them; `internal/protocol/wire.go` loses its hand-written
reply and error types for the generated ones.

### 3. One TypeScript client: `src/daemon/client/`
| Job | One owner | Deleted copies |
|---|---|---|
| find orchd | `discoverEndpoint()`: registration, then runtime socket, then port file | `daemonEndpoints` (socket.ts:16, skips the registration); web `connectDaemon` with `ORCH_DAEMON_HOST`/`ORCH_DAEMON_PORT` and literal `3716` (Rule 17) (L8) |
| connect | `connect(endpoint)` | web `connectEndpoint`; `openJsonLineLink` and `requestJsonLine` dials (L8) |
| frame lines | `framedLineReader` | `openJsonLineLink`/`requestJsonLine` buffers, web `readLines`, mod `exchange` split (L8) |
| one call | `call(method, params)` → `ResultOf<M>` through `daemonResult` | `daemonReply`, `reportOnce`/`requestOnce` presence checks, web `daemonRpc` cast, `control.ts:97-101`, `attach.ts:149-157` direct `safeParse` (L2, L4) |
| long link | `openLink()`: typed `request<M>`, typed `serverLine` handler | `JsonLineLink.send(payload: unknown)`, four hand-built `{id, method, params}` in `agent/daemon-client.ts` (L2) |
| HTTP envelope | `exchange(path, requests)` on the same codec | mod `exchange`/`post` hand parsing, `answerState`, `callerAgent`, `gateRuling`, mod monitor shape (L3) |

Consumers: web server (node) calls the client; the Claude hooks, codex and the agent bridge use
`call` and `openLink`; the mod uses `exchange`. Web's own SSE frames (`daemon`, `gap`, event) get
one zod schema in `packages/web/src/lib/daemon-events.ts`, used by writer and reader (L4).

### 4. Other tools' wires stay in their adapter (Rule 9)
ACP, opencode, codex JSONL, Claude hook stdin, worktrunk and garm already have one parser each
(L6). herdr has three: `backends/herdr/wire.ts` keeps the pane/tab and notification shapes;
`cli.ts:26-38` and `hud.ts:129-139,166-169` import them. `requestJsonLine` moves into the herdr
adapter as its socket call.

### 5. Checks that keep it
- `check:protocol` fails when a schema in `src/protocol/` cannot export (no `z.custom`) and when
  `rpc.schema.json` is stale; `check:go` fails when Go is stale.
- `check-layers` gains one rule: only `src/daemon/client/connect.ts`, the orchd listener and the
  herdr adapter load `node:net`; only `src/protocol/codec.ts` calls `JSON.parse` on a wire line.
- A law, `wire_has_one_definition`: no `value is X` guard for a type `src/protocol/` exports.

## Waves (each ends with `bun check` and the touched tests)
1. Lines and push-line shapes into `src/protocol/`; notify, screen, bridge schemas in; their guards
   out; export and Go carry them.
2. Types derive: `z.infer` and zod brands; delete the duplicate interfaces; `Lane` regex; error
   codes as `z.enum`.
3. One client: discovery, connect, framer, `call`, `openLink`; move `socket.ts`,
   `agent/daemon-client.ts`, `control.ts`, `attach.ts` onto it.
4. Web, the mod, hooks, codex onto it; herdr shapes into `wire.ts`.
5. Discovery and env schemas; the checks and the law.
Then Go piece 2, the Go client, on the generated types.

## Decisions for Bryan
- The mod needs zod to parse results with the protocol. `check-bridge.ts:849-857` refuses every
  bare package in the mod ("a mod has no Node API"), not only Node APIs (L9). Recommended: the
  check refuses `node:` builtins in the mod's import graph, and lets pure packages bundle.
- `protocol.ts` moves to `src/protocol/` (recommended) or stays at its path with only the split.
- The grants-cross-host job edits `protocol.ts` now, and `bun check` fails on it today. Wave 1
  starts after that job lands, or rebases onto it.

## Found in review, for the types-derive wave
- `isTaskOptions` (src/types/queue.ts) hand-checks `TaskOptions`, which `TASK_OPTIONS` in protocol.ts already defines.
