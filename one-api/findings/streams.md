# L10: Which methods stream, and how the HTTP envelope carries them

Paths are inside `packages/orch/` unless they start with `packages/`.

## Summary

- Six methods push lines: `subscribe-events`, `watch`, `attach`, `attach-screen`, `host-authorize`, `peer-attach-screen`.
- Every method sends one reply or one error line. No method lacks a reply.
- The HTTP envelope routes by path only. `/rpc` ends at the last reply. `/next` ends at the first push, but only for `watch` and `attach`.
- Over HTTP, `subscribe-events` and the screen methods deliver their reply and nothing after it.
- `scripts/protocol/openapi.ts` has two defects (section 5). It also documents `POST /rpc/{method}`, which orchd does not serve.

## 1. Methods that push lines

Line schemas: `src/protocol/lines.ts`. Only `SERVER_LINE` (L27, meta `ServerLine`) is exported. The five per-line schemas below are not exported. Each has a `.meta` id, which the JSON Schema export uses as the definition name.

### subscribe-events

- Handler: `src/daemon/server/handlers/table.ts` L106 returns `{ subscribed, place }` (`RPC_RESULTS`, `src/protocol/methods.ts` L320).
- Wire path: `src/daemon/server/rpc.ts` L311 (`subscribeRequest`, L255-267). Replay runs before the reply, in `replaySubscription` (L242-247).
- Pushes before the reply: `snapshot-required` (`SNAPSHOT_REQUIRED_LINE`, `lines.ts` L24, meta `SnapshotRequiredLine`), or replayed `event` lines.
- Pushes after the reply: `event` lines (`EVENT_LINE`, `lines.ts` L21, meta `EventLine`). Each carries a `NOTIFY_EVENT` (`src/protocol/notify.ts` L45, exported, no meta id). Source: the bus loop, `rpc.ts` L415-437, write at L435.
- Ends: socket close; a subscriber too far behind (`rpc.ts` L428-433); `end-streams` (`src/daemon/server/handlers/streams.ts` L10-21) sends SIGTERM to a CLI stream's process.

### watch

- Handler: `table.ts` L107 returns `{ watching, place }` (`methods.ts` L321). The reply goes first: `rpc.ts` L227-240, reply at L235.
- Pushes after the reply: `monitor` lines (`MONITOR_LINE`, `lines.ts` L23, meta `MonitorLine`, fields `seq` and `line`). Source: `pushMonitor` (`rpc.ts` L215-225, write at L223). A replay sends the same lines (L236-239).
- Pushes when the replay place is unknown: `snapshot-required` (`rpc.ts` L238).
- Ends: not by itself on `/rpc`. On `/next`, the first monitor line ends it (`rpc.ts` L224). Socket close also ends it.

### attach

- Handler: `table.ts` L146-149 returns `{ attached, open }` (`methods.ts` L343). Setup runs first in `attachRequest` (`rpc.ts` L126-172). It sets the bridge link at L170.
- Pushes after the reply: `delivery` lines (`DELIVERY_LINE`, `lines.ts` L22, meta `DeliveryLine`). Each carries a `BRIDGE_DELIVERY` (`src/protocol/bridge.ts` L56, exported, no meta id). Source: the link `push`, `rpc.ts` L146-154, write at L148. An `abort` also pushes a delivery (L157).
- Ends: on `/next`, after the first delivery (L149-153). On `/rpc`, at the reply (`answer`, L79-86). Socket close detaches the link.

### attach-screen

- Handler: `src/daemon/server/handlers/screen.ts` L85-107. Local streaming is in `attachHeld` (L31-54).
- Pushes: `screen` lines (`SCREEN_LINE`, `lines.ts` L25, meta `ScreenLine`). Each carries a `SCREEN_CHUNK` (`src/protocol/screen.ts` L12, exported, no meta id). The order is: one `snapshot` (`screen.ts` L48), then `data` chunks (L51), then one `end` chunk with a reason (L52).
- Reply: `{ host, linked }` (`methods.ts` L463), sent after the snapshot (`rpc.ts` L204).
- Ends: the `end` chunk; `screen-detach` (`screen.ts` L73-76); socket close (`closeAll`, `rpc.ts` L332-339).
- Remote agent: the screen comes over the link (`screen.ts` L94-96).

### host-authorize

- Handler: `src/daemon/server/handlers/host-add.ts` L44-67. It starts a login in a held PTY (L24-29), then calls `attachHeld` (L60). The reply is `{ ok: true }` (L65, `methods.ts` L446).
- Pushes: the same `screen` lines as `attach-screen`. The `end` reason is `the login exited with code N` (`host-add.ts` L10-12).
- Ends: the login exits. Or the viewer lets go, and `release` kills the login (L63).

### peer-attach-screen

- Handler: `screen.ts` L60-64. Reply `{ ok: true }` (`methods.ts` L464). It runs only on a peer connection, which carries bare lines, not HTTP (`src/hosts/link.ts` L315-359).
- Pushes and ends: as `attach-screen`.

### Methods that never reply once

None. `agent-wait` (`table.ts` L196) and `end-streams` (L197) each send one reply. Every handler error also becomes one error line (`rpc.ts` L185-188).

## 2. The HTTP envelope (`src/daemon/server/http-envelope.ts`)

- **Path served:** `/rpc` and `/next` only (L41). The check is an exact match (L58-59). A path such as `/rpc/self` gets `404`.
- **Method found:** the envelope never reads the method. It reads only the path, which picks the end rule (`answered` for `/rpc`, `delivered` for `/next`). The method is the `method` field of each request line. `parseRequest` reads it (`src/protocol/codec.ts` L59-74). `handleLine` dispatches it (`rpc.ts` L269-318).
- **Headers read:**
  - `content-length` (L68). A value that is not digits gives `411`.
  - `authorization` (L69). The `Bearer ` prefix is stripped.
  - Names are trimmed and lowercased (L66).
  - `content-type` is not read. Other headers are ignored.
- **Token:** checked only on TCP (`rpc.ts` L341). A wrong or missing token gives `401` (L75). The unix socket needs no token.
- **Status codes sent:**
  - `200` (L42, L89). Sent after the whole body is valid, before any line is dispatched.
  - `400` (L85). A line runs past `Content-Length`.
  - `401` (L75).
  - `404` (L59).
  - `405` (L60). The path is known, but the method is not `POST`.
  - `411` (L74).
  - A refusal sends `Content-Length: 0` and closes (L50).
  - A handler failure is an `error` line inside a `200` response (`rpc.ts` L208-210).
- **What it does for a stream method:**
  - `/rpc`: the response ends after the last owed reply (`answer`, `rpc.ts` L79-86, end at L85). A stream method delivers its reply and what it wrote before the reply. Later pushes are lost: the screen write is skipped (`screens.ts` L42), `pushMonitor` returns (`rpc.ts` L216), and the link push throws `LinkDetachedError` (`rpc.ts` L147).
  - `/next`: the response stays open only when the exchange holds a bridge or a watch (`rpc.ts` L84). It then ends at the first `delivery` (L149-153) or `monitor` line (L224). `subscribe-events`, `attach-screen`, `host-authorize` and `peer-attach-screen` hold neither, so their `/next` response ends at the reply.
  - A later `event` push to such a socket fails the write. `writeEncodedLine` checks only `destroyed` (`src/daemon/client/wire.ts` L56-58). The socket `error` handler then detaches it (`rpc.ts` L346).
  - The envelope comment (L2) and `openapi.ts` L77 say `/next` ends at the first push. That is true only for `watch` and `attach`.
  - `test/orchd-rpc-http.test.ts` covers `watch` and `attach` over `/next`, and `watch` over `/rpc`. It has no case for `subscribe-events` or a screen method over HTTP.

## 3. HTTP clients of orchd

- **Claude mod** (`packages/orch/extensions/claude/daemon.ts`):
  - Method: `POST`, set at L66.
  - Path `/rpc`: `report` (L91), `callerAgent` (L100), `toolRuling` (L107), `askedState` (L120).
  - Path `/next`: `nextPushes` (L164). It is called from `extensions/claude/mod.ts` L200 with a `watch` request (mod.ts L198) and an `attach` request (L199).
  - Headers on the socket path (L68): none. The mod does not set `Content-Type` or `Content-Length`. The host's `fetch` must add `Content-Length`, or orchd answers `411`.
  - Headers on the TCP fallback (L73): `authorization: Bearer <token>`.
- **Go client** (`packages/orch-go/internal/client/client.go`):
  - Method: `POST`, path `/rpc` only (L85). It never uses `/next`.
  - Headers: `Content-Type: application/x-ndjson` (L89). `Authorization: Bearer <token>` when the token file is not empty (L90-92). `Host` is `orchd`.
  - Reads the body until EOF (L102-127).
  - Only caller: `packages/orch-go/cmd/orch-status/main.go` L46 (`daemon-status`).
  - Endpoint: L46 hardcodes `"127.0.0.1"`. It does not use `LOOPBACK_HOST`.
- **Not HTTP:**
  - `packages/orch/src/daemon/client/rpc.ts` writes bare request lines (L149, L218). `packages/web/src/server/daemon.ts` L1 uses it.
  - `text/event-stream` at `packages/web/src/server/daemon.ts` L70 goes to the browser, not to orchd.
  - `src/adapters/opencode-server.ts` (L131, L188) calls opencode, not orchd. `src/notify/sinks.ts` (L131) calls a webhook.
- **Tests that post over HTTP:** `test/claude-mod-daemon.test.ts` (L130-190) and `test/orchd-rpc-http.test.ts`.

## 4. `CONTENT_TYPES`

Value (`packages/orch/src/protocol/http.ts` L6): `CONTENT_TYPES = { lines: "application/x-ndjson" }`. The only key is `lines`.

Readers:

- `src/daemon/server/http-envelope.ts` L42. Sets the `Content-Type` of the `200` response.
- `scripts/protocol/openapi.ts` L71-72. Media type of the two line paths. Correct.
- `scripts/protocol/openapi.ts` L53, L59, L60. Reads `CONTENT_TYPES.json`. The key does not exist (see section 5).
- `scripts/protocol/export.ts` L24 (import) and L205 (writes it into the schema). Result: `protocol/rpc.schema.json` L21-23, under `x-orch-constants.contentTypes`.
- `packages/orch-go/internal/protocol/rpc_gen.go` L3784 (`ContentTypesLines`). Generated by `internal/protogen/generate.go` `constants()` (L101-130). Do not edit. Regenerate with `bun run protocol` (the message at `export.ts` L229).
- `packages/orch-go/internal/client/client.go` L89. Sets the request `Content-Type`.
- `packages/orch-go/internal/client/client_test.go` L49, L99 and `packages/orch-go/cmd/orch-status/main_test.go` L44. Set the fake servers' `Content-Type`.
- `packages/orch/test/orchd-rpc-http.test.ts` L28. Uses the literal `application/x-ndjson`, not the constant.

## 5. Defects and gaps found

Defects. This task edits only this file, so none is fixed here.

1. `scripts/protocol/openapi.ts` L53, L59, L60 read `CONTENT_TYPES.json`. `CONTENT_TYPES` (`src/protocol/http.ts` L6) has no `json` key. This is a type error, found by reading. A typecheck should show it; it was not run here. The emitted document would also carry an `undefined` media-type key.
2. `scripts/protocol/openapi.ts` L84 documents `POST /rpc/{method}` for every method. orchd serves none of these paths. The envelope answers `404` (`http-envelope.ts` L58-59).
3. `openapi.ts` L77 and `http-envelope.ts` L2 say `/next` ends at the first push. That is wrong for `subscribe-events`, `attach-screen`, `host-authorize` and `peer-attach-screen` (section 2).
4. `packages/orch-go/internal/client/client.go` L46 hardcodes `"127.0.0.1"`. The W9 T41 search covers `src`, `extensions` and `bin` only, so it does not catch this.

Gap, for Bryan's decision: the document's per-method paths need a route per method. orchd routes by the method name inside the body, through one dispatcher. That fits the one-dispatcher rule in `CLAUDE.md` (Rule 9). Recommendation: the document describes `/rpc` and `/next` with the line schemas, and drops `/rpc/{method}`. The method list stays in the schema.
