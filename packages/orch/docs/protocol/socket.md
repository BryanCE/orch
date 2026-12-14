# Daemon socket line protocol

This protocol carries requests from a client to orchd, the orch daemon, and the replies, errors and stream lines orchd returns. The two peers are a client program and orchd on the same machine. A client is the `orch` CLI, a harness session, an agent bridge or a linked host's peer.

## Transport

orchd listens on a Unix domain socket at `orchd.sock` in the orch directory. On Windows it listens on a named pipe at the same path, and writes an empty marker file there.

The orch directory is the `ORCH_DIR` path when set. Otherwise it is `.orch` under the user's home directory.

orchd also listens on TCP at `127.0.0.1`, on the port written to `orchd.port` in the orch directory. A client uses the socket when the socket file exists, and the port otherwise. A client opens the connection, and one connection carries any number of requests.

## Framing

- The text is UTF-8. One message is one JSON object on one line, ended by one LF byte, hex 0A.
- Encoders write compact JSON, so a message holds no raw newline.
- A reader buffers bytes until LF, and parses only complete lines. A line with no LF is never parsed.
- The server strips one trailing CR from each line before it parses the line.
- A client reader drops a line that is not valid JSON or does not match its schema.
- The protocol sets no maximum line length.

## Messages

### Request

A client sends this line. Schema: `components.schemas.RequestLine`.

| Field | JSON type | Required | Meaning |
|---|---|---|---|
| `id` | integer or null | optional | The id the reply carries back. |
| `method` | string | required | The name of the method. Must not be empty. |
| `params` | any JSON value | optional | The arguments of the method, checked against that method's parameter schema. |
| `once` | string | optional | An id that makes the daemon run the request once, even when it is sent again. |

A request with no `id` gets a reply or error whose `id` is null.

### Reply

orchd sends this line when a request succeeds. Schema: `components.schemas.ReplyLine`.

| Field | JSON type | Required | Meaning |
|---|---|---|---|
| `kind` | string | required | The value `"reply"`. |
| `id` | integer or null | required | The id of the request this reply answers. |
| `result` | any JSON value | required | The value the method returned. |

### Error

orchd sends this line when a request fails. Schema: `components.schemas.ErrorLine`.

| Field | JSON type | Required | Meaning |
|---|---|---|---|
| `kind` | string | required | The value `"error"`. |
| `id` | integer or null | required | The id of the request this error answers. Null when the id could not be read. |
| `error` | object | required | The error. Its schema is `components.schemas.RPCError`. |

The `error` object has exactly `code` and `message`. `code` is a value of `components.schemas.ErrorCode`.

| Code | Sent when |
|---|---|
| `INVALID_REQUEST` | The line is not a JSON object, or its `id`, `method` or `once` has the wrong type. |
| `INVALID_PARAMS` | The `params` fail the method's parameter schema. |
| `METHOD_NOT_FOUND` | The `method` names no method. |
| `HANDLER_ERROR` | The method's handler failed. |
| `UNKNOWN_AGENT` | The agent or link named in the request is unknown. |
| `IDENTITY_REQUIRED` | The request needs the daemon token, and the token is missing or wrong. |
| `IDENTITY_UNAVAILABLE` | orchd cannot verify the caller's session or host. |
| `MONITOR_ARMED` | The caller already holds a live `monitor` stream. |

### Stream item

orchd sends these lines after a stream request's reply. Every item has `kind`. The other fields depend on it.

| Field | JSON type | Required | Meaning |
|---|---|---|---|
| `kind` | string | required | `event`, `delivery`, `monitor`, `snapshot-required` or `screen`. |
| `event` | object | required when `kind` is `event` | The event. Schema: `components.schemas.EventLine`. |
| `seq` | integer | optional when `kind` is `event`, required when `kind` is `monitor` | The sequence number of the event. |
| `delivery` | object | required when `kind` is `delivery` | One bridge delivery. Schema: `components.schemas.DeliveryLine`. |
| `line` | string | required when `kind` is `monitor` | The monitor line rendered for the watcher. Schema: `components.schemas.MonitorLine`. |
| `key` | string | required when `kind` is `screen` | The key of the agent whose screen the piece is from. |
| `chunk` | object | required when `kind` is `screen` | One piece of the screen. Schema: `components.schemas.ScreenLine`. |

The schema of each `kind` is `components.schemas.EventLine`, `DeliveryLine`, `MonitorLine`, `SnapshotRequiredLine` or `ScreenLine`. The union of all server lines is `components.schemas.ServerLine`.

A `snapshot-required` line has only `kind`. It means the events the client asked for are no longer kept. The client must take a snapshot before the stream continues.

### Stream methods

A stream method sends its reply first, then its stream items. A method not in this table sends one reply or one error only.

| Method | Stream items | Schema of the stream |
|---|---|---|
| `subscribe-events` | event, snapshot-required | `components.schemas.SubscribeEventsLine` |
| `watch` | monitor, snapshot-required | `components.schemas.WatchLine` |
| `attach` | delivery | `components.schemas.DeliveryLine` |
| `attach-screen` | screen | `components.schemas.ScreenLine` |
| `host-authorize` | screen | `components.schemas.ScreenLine` |
| `peer-attach-screen` | screen | `components.schemas.ScreenLine` |

## Sequences

**One request, one reply.** The client writes a request with `id` N. orchd writes one reply with `id` N. The client matches the reply by `id`.

**A failed request.** orchd writes one error. Its `id` is the request's `id`, or null when that id could not be read. The connection stays open. A line that is not JSON gets `INVALID_REQUEST` with `id` null.

**A stream.** The client writes a stream request with `id` N. orchd writes the reply for N, then the stream items. The stream ends when the connection closes. See "Not yet specified".

**The connection closes mid-message.** orchd discards a partial line and any unread body, and it removes the connection's streams and subscriptions. A client drops a partial line and closes its side. A request still waiting for its reply gets no answer.

## Example

The client subscribes to monitor events, then sends a request with an unknown method. The first and fourth lines come from the client. The other lines come from orchd.

```
{"id":1,"method":"subscribe-events","params":{"verb":"monitor"}}
{"kind":"reply","id":1,"result":{"subscribed":true,"place":{"log":"log-1","seq":0}}}
{"kind":"monitor","seq":1,"line":"worker done"}
{"id":2,"method":"nope"}
{"kind":"error","id":2,"error":{"code":"METHOD_NOT_FOUND","message":"Unknown method: nope"}}
```

## Not yet specified

- A reply with a null `id` is valid in TypeScript and invalid in Go. TypeScript accepts it at `packages/orch/src/protocol/lines.ts:18-24`, and sends it for a request with no id at `packages/orch/src/protocol/codec.ts:69`. Go rejects it at `packages/orch-go/internal/protocol/wire/codec.go:43`. Defect: Go must accept a null reply id.
- The `id` range differs. TypeScript checks `z.number().int()` at `packages/orch/src/protocol/lines.ts:13`. Go parses the id as `int64` at `packages/orch-go/internal/protocol/wire/codec.go:144-150`. Unconfirmed: the safe-integer limit of the TypeScript check. Defect to fix: one range on both sides.
- The `subscribe-events` replay writes its `event` or `snapshot-required` lines before the reply. The replay runs at `packages/orch/src/daemon/server/rpc.ts:339-343`. The reply is sent after the subscription at `packages/orch/src/daemon/server/rpc.ts:412-413`. Defect: the reply must come first, as the stream rule states.
- No line ends a stream, and no schema defines one. Unconfirmed: whether the `attach` timer at `packages/orch/src/daemon/server/rpc.ts:330` ends a stream without closing the connection.
- `RPC_ERROR` has no sender. It is in `packages/orch/src/protocol/enums.ts:45` and `packages/orch-go/internal/orchd/orchd.gen.go:853`. Unconfirmed: a search of the sources outside tests found no code that sends it.
- The Go handling of `once` is unconfirmed. TypeScript passes it to the handler at `packages/orch/src/daemon/server/rpc.ts:196`. Go reads it at `packages/orch-go/internal/daemon/server/rpc.go:370-371`. What the Go server does with it was not checked.
- No maximum line length is set. The TypeScript server reader buffers without a cap at `packages/orch/src/daemon/server/http-envelope.ts:158-175`. The Go server reader at `packages/orch-go/internal/daemon/server/rpc.go:1023-1070` was not checked for a cap.
- A TCP connection can begin with an HTTP start line, which the server parses as HTTP. The envelope reader at `packages/orch/src/daemon/server/http-envelope.ts:1-2` applies to every connection, as `packages/orch/src/daemon/server/rpc.ts:441` shows. This document covers only JSON lines.
- Method parameter and result schemas are not in this document. They are in `packages/orch/src/protocol/methods.ts`.
