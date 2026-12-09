# Wave 0: lookups. Read only. Each writes one report file.

Context for every lookup. orch's one RPC definition is the zod tables `RPC_PARAMS`,
`RPC_RESULTS` and `RPC_ERROR_CODES` in `packages/orch/src/daemon/client/protocol.ts`.
`packages/orch/scripts/protocol/export.ts` writes them to `packages/orch/protocol/rpc.schema.json`.
A "crossing" is one place in code where a message is written to, or read from, another process
(a socket, an HTTP body, stdin/stdout, a pipe, SSE). We want every crossing whose shape is NOT
taken from that one definition.

Report format, for every lookup: a markdown table, one row per crossing:
| file:line | writes or reads | other end (orchd, a harness, the browser, herdr, garm, ...) | message shape (field names) | shape defined at (protocol.ts / zod at file:line / TS type at file:line / type guard at file:line / nowhere) | parsed with (zod / guard / JSON.parse + isRecord / not parsed) |
Below the table: one line per shape that is defined in more than one place, as "<shape>: file:line, file:line".
Give exact file:line for every row. Read the code; do not guess. No proposals, no fixes.

## L1 Push lines orchd writes
Scope: packages/orch/src/daemon/server/ and packages/orch/src/daemon/client/wire.ts.
Question: every line orchd writes to a connection that is not the reply or error to a request:
`event`, `delivery`, `monitor`, `gap`, `snapshot-required`, `screen`, and any other. For each,
the writer (file:line), the reader(s) anywhere in packages/, and where its shape is defined.
Start at `RpcLine` and `parseRpcLine` in wire.ts, `lineResponse` callers in
daemon/server/rpc.ts, and daemon/server/screens.ts. Also list every HTTP response orchd writes
in daemon/server/http-envelope.ts (status lines, paths `/rpc` and `/next`).
Write: one-api/findings/L1-push-lines.md

## L2 Hand-built requests and hand-parsed lines in src/
Scope: packages/orch/src/ except daemon/server/ and hosts/.
Question: every place that builds a request line without `encodeRequest`, sends an untyped
payload (`JsonLineLink.send`, `daemonReply`, `requestJsonLine`, a raw `socket.write` of
`JSON.stringify`), or reads a reply/line without `parseRpcLine` + `daemonResult`. Start at
packages/orch/src/daemon/client/socket.ts and packages/orch/src/agent/daemon-client.ts and
packages/orch/src/commands/attach.ts. Also list every result read with `isRecord` checks in
place of `daemonResult`.
Write: one-api/findings/L2-src-clients.md

## L3 Harness extensions to orchd
Scope: packages/orch/extensions/ (claude, pi, codex, and any other folder).
Question: every message an extension sends to orchd or reads from orchd, and how. Start at
extensions/claude/daemon.ts (`exchange`, `post`, `answerState`, `callerAgent`, `toolRuling`)
and extensions/claude/tool-gate.ts `gateRuling`. List each result read by hand
(isRecord / typeof checks) in place of the protocol's zod result.
Write: one-api/findings/L3-extensions.md

## L4 Web to orchd
Scope: packages/web/.
Question: every message packages/web sends to or reads from orchd, and every frame its server
sends to the browser. Start at packages/web/src/server/daemon.ts (`daemonRpc`, the
subscribe-events bridge near L171-L213), packages/web/src/server/orch.ts,
packages/web/src/routes/api/events*, packages/web/src/lib/daemon-events.ts (EventSource
`/api/events`). Note each place web has its own connect, framing or parse code.
Write: one-api/findings/L4-web.md

## L5 orchd to orchd peer link
Scope: packages/orch/src/hosts/, packages/orch/src/daemon/client/serve.ts, and the peer-*
handlers under packages/orch/src/daemon/server/.
Question: every message on the link between two orchds: `peer-hello` and its greeting, every
`peer-*` method, events relayed, screens relayed, `once` receipts, anything sent over
`orch host serve` stdin/stdout. Which are typed by protocol.ts and which are not.
Write: one-api/findings/L5-peer-link.md

## L6 Every other process boundary
Scope: all of packages/orch/src and packages/orch/extensions.
Question: every boundary that is not the orchd socket: herdr and other plexer sockets
(src/backends/herdr/hud.ts `requestJsonLine`, src/backends/herdr/notify.ts), garm's command
line and JSON protocol (src/grants/garm/), Claude hook stdin/stdout
(extensions/claude/hooks.ts), codex events (extensions/codex/events.ts), ACP (src/acp/), any
file another process reads, any env var that carries data between processes. For each, add a
column "owner": orch (orch defines the shape) or external (another tool defines it).
Write: one-api/findings/L6-other-boundaries.md

## L7 Types on the wire that protocol.ts does not define in zod
Scope: packages/orch/src/daemon/client/protocol.ts and every module it imports.
Question: every `z.custom`, every `z.lazy`, every TS-only type or interface and every type
guard (`isX(value): value is X`) that a params or result schema leans on, and every type in
packages/orch/src/types/ that crosses the wire (examples to check: NotifyEvent,
BridgeDelivery, BridgeMessage, AgentNotice, ScreenChunk, PendingQuestionView, StatusPatch,
ResultReport). For each: where its zod schema is (if any), where its TS type is, where its
guard is, and whether the three can disagree.
Write: one-api/findings/L7-types-outside-zod.md

## L8 Copies of connect and line framing
Scope: packages/orch/src, packages/orch/extensions, packages/web/src.
Question: every function that connects to orchd (unix socket, loopback port with token, HTTP
envelope) and every function that splits a stream into newline-delimited JSON lines. Start at
`connect` and `connectDaemon` in daemon/client/rpc.ts, `openJsonLineLink` and
`requestJsonLine` in daemon/client/socket.ts, `readJsonMessages` in daemon/client/wire.ts,
hosts/link.ts, extensions/claude/daemon.ts `post`, packages/web/src/server/daemon.ts. Answer
as a table: | file:line | function | job (connect / frame lines / both) | endpoint discovery it uses |.
Write: one-api/findings/L8-connect-framing.md

## L9 Can the Claude mod and the Claude hooks load zod?
Scope: packages/orch/extensions/claude/, the `build:mod` and `build:hooks` scripts in
packages/orch/package.json, packages/orch/scripts/check-bridge.ts, docs/rules/harness-plexer.md.
Question: the mod (`extensions/claude/mod.ts`, built with `--target=browser`) and the hooks
parse orchd results by hand (`gateRuling`, `answerState`, `callerAgent`) and import only types
from `src/daemon/client/protocol.ts`. Find the reason, with file:line for each fact:
1. Does any rule, comment, check (check-bridge.ts, laws) or build flag forbid a value import of
   zod or of protocol.ts in the mod or the hooks? Quote it.
2. What runtime runs the mod (read mod-api.ts): can it run a bundled npm package?
3. Does the mod or the hooks bundle already contain zod through another import? Answer from
   the import graph of mod.ts and hooks.ts (read the imports; do not build).
4. Which modules in src/ that the mod imports as values today (list them).
Answer each of the four as a short paragraph with file:line. No proposals.
Write: one-api/findings/L9-mod-zod.md
