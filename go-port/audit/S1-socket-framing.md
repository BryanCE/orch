# S1: daemon socket line protocol

## Format

- The connection carries UTF-8 text as a sequence of JSON objects, one object per line, terminated by `\n`. Readers buffer chunks and decode only complete newline-terminated lines; Go drops a final unterminated line. TypeScript server/client framing: `packages/orch/src/protocol/codec.ts:8-18,25-27`, `packages/orch/src/daemon/client/wire.ts:65-78`, `packages/orch/src/daemon/server/rpc.ts:455-462`; Go: `packages/orch-go/internal/protocol/wire/codec.go:15-25,63-77` and `packages/orch-go/internal/daemon/client/wire.go:153-174`.
- Request line: JSON object `{id?, method, params?, once?}`. `id` is an integer or null when present; `method` is a nonempty string; `params` is method-specific JSON and optional; `once` is an optional string. The TypeScript request schema declares these fields at `packages/orch/src/protocol/lines.ts:10-15`; `parseRequest` validates the envelope and method parameters at `packages/orch/src/protocol/codec.ts:59-88`. Go parses these fields and validates params at `packages/orch-go/internal/protocol/wire/codec.go:119-198`; its generated request shape is `packages/orch-go/internal/orchd/orchd.gen.go:7899`.
- Successful reply: `{kind:"reply", id:<integer|null>, result:<JSON>}`; all fields required. TypeScript schema: `packages/orch/src/protocol/lines.ts:18-24`; Go generated shape: `packages/orch-go/internal/orchd/orchd.gen.go:7824-7832`.
- Error reply: `{kind:"error", id:<integer|null>, error:{code:<ErrorCode>, message:<string>}}`; all fields required, and `error` has exactly `code` and `message`. TypeScript schemas: `packages/orch/src/protocol/lines.ts:7-16,25-30`; Go generated shapes: `packages/orch-go/internal/orchd/orchd.gen.go:5075-5084,7582-7589`.
- Stream lines share the same JSON-line framing and have these variants: `event` has required `event` and optional integer `seq`; `delivery` has `delivery`; `monitor` has integer `seq` and string `line`; `snapshot-required` has only `kind`; `screen` has string `key` and `chunk`. Schemas: `packages/orch/src/protocol/lines.ts:31-57`; Go generated shapes: `packages/orch-go/internal/orchd/orchd.gen.go:4879-4885,5090-5099,5961-5970,8147-8156,8510-8514`. `event`/`delivery` payload types are `NotifyEvent`/`BridgeDelivery` (`lines.ts:31-42`); `screen.chunk` is `ScreenChunk` (`lines.ts:53-57`). Stream method line sets are declared at `packages/orch/src/protocol/lines.ts:66-73` and `packages/orch-go/internal/protocol/wire/lines.go:4-15`.
- Unix sockets and Windows named pipes use these same line bytes. TCP fallback uses the same JSON-line RPC after its HTTP envelope/authentication handling; `answer` preserves line responses for stream methods and uses the HTTP response envelope for non-stream calls: `packages/orch/src/daemon/server/rpc.ts:82-95`; Go equivalent: `packages/orch-go/internal/daemon/server/rpc.go:389-405`.

## Example

`{"kind":"monitor","seq":3,"line":"worker done"}\n` — a concrete encoded stream item in `packages/orch/test/orchd-rpc-http.test.ts:118-119`.

## Writers and readers

| file:line | Language | Writes or reads |
|---|---|---|
| `packages/orch/src/protocol/codec.ts:8-27,59-88` | TypeScript | Writes encoded request/server lines; parses request lines and decodes server lines |
| `packages/orch/src/daemon/client/rpc.ts:147-150,177-185,218-225` | TypeScript | Writes requests; reads reply, error, and stream lines |
| `packages/orch/src/daemon/client/socket.ts:67-69,107-109,154-186` | TypeScript | Writes requests/JSON lines; reads one framed response or persistent stream lines |
| `packages/orch/src/daemon/client/wire.ts:65-88` | TypeScript | Reads newline-framed lines and decodes RPC lines |
| `packages/orch/src/daemon/server/rpc.ts:82-95,411-418,455-462,518-519` | TypeScript | Writes replies, errors, events, deliveries and other stream lines; reads request lines |
| `packages/orch/src/daemon/server/screens.ts:100` | TypeScript | Writes screen stream lines |
| `packages/orch-go/internal/protocol/wire/codec.go:15-25,63-77,85-116` | Go | Reads server/request lines; writes encoded server/request lines |
| `packages/orch-go/internal/daemon/client/rpc.go:87-105,115-133` | Go | Writes request; reads reply/error and stream lines |
| `packages/orch-go/internal/daemon/client/wire.go:153-174` | Go | Reads newline-framed lines and decodes RPC lines |
| `packages/orch-go/internal/daemon/client/socket.go:138-159,224-235` | Go | Writes requests; reads a framed response |
| `packages/orch-go/internal/daemon/server/rpc.go:389-405,854-884,1017,1118-1122` | Go | Writes replies, errors, events, deliveries and other stream lines; reads request lines |
| `packages/orch-go/internal/daemon/server/screens.go:137` | Go | Writes screen stream lines |

## Existing schemas

| Schema | Source | OpenAPI component |
|---|---|---|
| Request envelope | `packages/orch/src/protocol/lines.ts:10-15` (`REQUEST_LINE`) | `RequestLine` (`packages/orch/src/protocol/openapi.json:20249-20281`) |
| Reply | `packages/orch/src/protocol/lines.ts:18-24` (`REPLY_LINE`) | `ReplyLine` (`openapi.json:20150-20181`) |
| Error and nested error payload | `packages/orch/src/protocol/lines.ts:7-16,25-30` (`RPC_ERROR`, `ERROR_LINE`) | `RPCError`, `ErrorLine` (`openapi.json:20183-20214,20216-20247`) |
| All server lines | `packages/orch/src/protocol/lines.ts:59-64` (`SERVER_LINE`) | `ServerLine` (`openapi.json:20283-20308`) |
| Event, delivery, monitor, snapshot-required, screen | `packages/orch/src/protocol/lines.ts:31-57` | `EventLine`, `DeliveryLine`, `MonitorLine`, `SnapshotRequiredLine`, `ScreenLine` (`openapi.json:20309`, `21008`, `21027`, `21054`, `21069`; component definitions follow each line) |

## TypeScript / Go differences

- TypeScript `SERVER_LINE` is a strict discriminated union and requires a reply `id` whose value may be null (`packages/orch/src/protocol/lines.ts:18-24,59-64`). Go `wire.ParseRpcLine` requires reply `Id != nil`, rejecting a reply with `"id":null` (`packages/orch-go/internal/protocol/wire/codec.go:36-40`).
- TypeScript's request schema accepts safe-integer JavaScript numbers (`packages/orch/src/protocol/lines.ts:9-12`); Go parses IDs as signed `int64` (`packages/orch-go/internal/protocol/wire/codec.go:135-147`).
- Go `EncodeRequest` omits `params` when its raw message is empty (`packages/orch-go/internal/protocol/wire/codec.go:97-111`); TypeScript `encodeRequest` includes `params` as provided, while `parseRequest` permits it to be absent (`packages/orch/src/protocol/codec.ts:40-42,59-67`).

Not checked: method-specific parameter/result schemas; HTTP envelope framing details beyond how it selects line versus HTTP responses.
