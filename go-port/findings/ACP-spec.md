# Agent Client Protocol: client-side spec for a Go implementation

This file is the single source a standard-library Go package `acp` is written from. It covers the client side of ACP: the side that launches an agent process and drives it over stdio. Every wire shape comes from the JSON schema bundled with the installed TypeScript SDK; prose rules come from the protocol docs.

Source abbreviations used below:

- `SDK` = `/home/bryan/orch/node_modules/@agentclientprotocol/sdk/`, version 2.6.0. `SDK/dist/...` paths are compiled JS and `.d.ts` files.
- `SCHEMA` = `SDK/schema/v1/schema.json`. `USCHEMA` = `SDK/schema/v1/schema.unstable.json`.
- `REPO` = shallow clone of `https://github.com/agentclientprotocol/agent-client-protocol` at commit `6cfd016aa671d049c7ae35a0354f09b68168050c`, 2026-12-11. `REPO/docs/protocol/v1/<page>.mdx` is the source of `https://agentclientprotocol.com/protocol/v1/<page>`.
- `ORCH` = `/home/bryan/orch/packages/orch/`.

How to read the type tables: "required" means the key must be present. "optional" means the key may be absent. "nullable" means the schema also allows JSON `null`; for patch-style updates `null` means "clear the value", so absent and `null` are different. "lenient" marks the schema annotation `x-deserialize-default-on-error`: a receiver that finds a malformed value there substitutes the default (or treats the field as absent) instead of rejecting the message. "skip-invalid-items" marks `x-deserialize-skip-invalid-items`: array items that fail to decode are dropped one by one. "null-is-empty" marks `x-deserialize-default-on-null`: an explicit `null` decodes as an empty array or object. The TS SDK implements all three in `SDK/dist/core/schema-deserialize.js:3-125` (`defaultOnError`, `vecSkipError`, `defaultOnNull`).

---

## 1. Versions

| Item | Value | Source |
|---|---|---|
| Installed SDK | `@agentclientprotocol/sdk` 2.6.0, published to npm 2026-11-10 | `SDK/package.json:3`; `https://registry.npmjs.org/@agentclientprotocol/sdk` |
| Default entry point | `dist/v1/stable/acp.js`, the stable v1 surface | `SDK/package.json` `exports["."]` |
| `PROTOCOL_VERSION` | `1` (integer, `uint16` on the wire) | `SDK/dist/v1/schema/index.js:33`; `ProtocolVersion` in `SCHEMA` |
| Schema bundled | `schema-v1.31.0`, both `schema.json` and `schema.unstable.json` byte-for-byte equal as parsed JSON to that tag | compared against `git show schema-v1.31.0:schema/v1/schema.json` in `REPO`; tags 1.30.0 to 1.33.0 have the same stable schema, only 1.31.0 matches the unstable one too |
| Schema `$defs` count | 183 stable, 257 unstable | `SCHEMA`, `USCHEMA` |
| Latest SDK on npm | 2.15.0, 2026-12-11 | npm registry |
| Latest schema in the repo | `schema-v1.38.0`, 2026-12-11 | `REPO/schema/v1/CHANGELOG.md:10` |
| Other entry points in 2.6.0 | `/unstable` (v1 with unstable features), `/experimental/v2` and `/experimental/v2/unstable` with `PROTOCOL_VERSION = 2`, all draft | `SDK/MIGRATION_STABLE_UNSTABLE.md:14-24`; `SDK/dist/v2/schema/index.js:26` |

The project imports only the default entry point, so the Go package targets **protocol version 1, stable schema 1.31.0**. Unstable methods are documented in section 3.5 and marked, so the package can grow into them.

### 1.1 Differences between the installed SDK and the current online spec

Computed by diffing `SCHEMA` against `REPO/schema/v1/schema.json` (1.38.0) and reading `REPO/schema/v1/CHANGELOG.md:10-80`. Everything below moved from unstable to stable after 1.31.0, or is new, so a current agent may use it. All of it is capability-gated: an agent may only use it when the client advertised the matching capability, so a client that advertises none of these stays wire-compatible.

| Change in 1.32 to 1.38 | Gate | Changelog |
|---|---|---|
| Stable `auth/status` request, `auth/status_update` notification, `AuthState`, `AuthAccount`, `agentCapabilities.auth.status` | agent capability `auth.status` | 1.36.0 "stabilize authentication status" |
| Stable `session/set_title`, `sessionCapabilities.title` | agent capability `sessionCapabilities.title` | 1.37.0 "stabilize session titles" |
| Stable `plan_update` and `plan_removed` session updates, `PlanCapabilities`, client capability `plan` | client capability `plan` | 1.34.0 "stabilize plan operations" |
| Stable subagents: `subagent_update`, `session_message`, `session_message_chunk` updates, `ToolCallContent` variant `session`, client capability `subagents`, `StateUpdate`, `ErrorStopReason` inside `IdleStateUpdate` | client capability `subagents` | 1.34.0 "stabilize subagent sessions" |
| `SessionConfigOptionCategory` gains `"speed"` | none; the category is an open string with an `other` catch-all, so 1.31 decoders already accept it | 1.36.0 |
| v1 boolean config setters reject string payloads | none | 1.35.0 fix |
| Unstable only: `session/rewind`, `quota/status`, session cursors, prompt suggestions | n/a | 1.33.0 to 1.38.0 |

Unchanged between 1.31 and 1.38: the stdio framing, JSON-RPC envelope, error codes, `initialize`, `session/new|load|resume|close|list|delete|prompt|cancel|set_mode|set_config_option`, every `session/update` variant that 1.31 defines, permission requests, fs and terminal methods, and `StopReason`.

`session/set_model` does not exist in this version. It was never stabilized and was removed; model selection goes through a config option with `category: "model"` (`REPO/docs/rfds/updates.mdx:490`).

---

## 2. Transport and framing

### 2.1 stdio rules from the spec

From `REPO/docs/protocol/v1/transports.mdx:6-24` (`https://agentclientprotocol.com/protocol/v1/transports`):

- "JSON-RPC messages **MUST** be UTF-8 encoded."
- The client launches the agent as a subprocess. The agent reads messages on stdin and writes messages on stdout.
- "Messages are individual JSON-RPC requests, notifications, or responses." No batches.
- "Messages are delimited by newlines (`\n`), and **MUST NOT** contain embedded newlines." A JSON encoder never emits a raw newline inside a string; it writes `\n` as the two characters backslash and `n`. So one message is one call to a JSON encoder followed by one `0x0A` byte.
- "The agent **MAY** write UTF-8 strings to its standard error (`stderr`) for logging purposes. Clients **MAY** capture, forward, or ignore this logging."
- "The agent **MUST NOT** write anything to its `stdout` that is not a valid ACP message." "The client **MUST NOT** write anything to the agent's `stdin` that is not a valid ACP message."
- Shutdown is the client closing stdin and terminating the subprocess (`transports.mdx:37`). There is no shutdown or exit method in the protocol.

### 2.2 How the SDK frames: `ndJsonStream`

`ndJsonStream(output, input)` takes the agent's stdin as `output` and the agent's stdout as `input` (`SDK/dist/v1/stable/acp.d.ts:28`). It delegates to `SDK/dist/core/stream.js:14-123`. Write side, `stream.js:21-34`:

```js
const writeJson = (message) => {
    const content = JSON.stringify(message) + "\n";
    const write = outputWrite.then(async () => {
        const writer = output.getWriter();
        try {
            await writer.write(textEncoder.encode(content));
        }
        finally {
            writer.releaseLock();
        }
    });
    outputWrite = write.catch(() => { });
    return write;
};
```

Writes are serialized through one promise chain, so two messages never interleave on the pipe. The Go equivalent is one mutex around "encode, append `\n`, write".

Read side, `stream.js:38-62`:

```js
const enqueueLine = async (lineBytes) => {
    const trimmedLine = textDecoder.decode(lineBytes).trim();
    if (!trimmedLine) {
        return;
    }
    let message;
    try {
        message = JSON.parse(trimmedLine);
    }
    catch {
        await writeJson(protocolErrorResponse(RequestError.parseError()));
        return;
    }
    // ACP does not use JSON-RPC batches: answer a JSON array with a
    // single -32600 response with `id: null`, without processing it.
    if (Array.isArray(message)) {
        await writeJson(protocolErrorResponse(RequestError.invalidRequest(undefined, "JSON-RPC batches are not supported")));
    }
    else if (isRecord(message)) {
        controller.enqueue(message);
    }
    else {
        await writeJson(protocolErrorResponse(RequestError.invalidRequest(message)));
    }
};
```

and the loop, `stream.js:65-91`:

```js
while (true) {
    const { value, done } = await reader.read();
    ...
    for (const line of lines.push(value)) {
        await enqueueLine(line);
        ...
    }
}
...
const lastLine = lines.flush();
if (lastLine) {
    await enqueueLine(lastLine);
}
```

Line splitting is `LineBuffer` in `SDK/dist/core/line-buffer.js` (constructed with `splitOnCarriageReturn = false`, `stream.js:37`). Its behaviour, from `line-buffer.js:152-229`:

- A line ends at byte `0x0A`. Bytes are scanned per chunk; a line split across any number of reads is reassembled from a pending buffer (`#pending`).
- One trailing `0x0D` before the `0x0A` is stripped (`stripCarriageReturn`), so CRLF framing is accepted. A lone CR is not a terminator in ndjson mode.
- At EOF, a final unterminated line is still parsed (`flush()`).
- A line longer than `maxMessageBytes` throws `MessageTooLargeError` (`line-buffer.js:91-100`). The default is `DEFAULT_MAX_MESSAGE_BYTES = 32 * 1024 * 1024` (`SDK/dist/core/stream-limits.js:1`). The error propagates to `controller.error(err)` (`stream.js:96`), which ends the stream and closes the connection. Callers can pass `{ maxMessageBytes }` as a third argument.

What happens to each kind of input line:

| Input line | SDK behaviour | Source |
|---|---|---|
| empty or whitespace only | ignored | `stream.js:40-42` |
| bytes that are not valid UTF-8 | decoded with replacement characters `U+FFFD`, then parsed | `TextDecoder` default, `stream.js:17,39` |
| not valid JSON | writes `{"jsonrpc":"2.0","id":null,"error":{"code":-32700,"message":"Parse error"}}`, continues reading | `stream.js:46-49`; `jsonrpc.js:893-895,996-1002` |
| JSON array | writes one `-32600` error with `id: null`, message `Invalid request: JSON-RPC batches are not supported`, does not process the elements | `stream.js:53-55` |
| JSON scalar or `null` | writes `-32600` with `id: null`, `data` = the value | `stream.js:59-61` |
| JSON object | handed to the connection layer, section 2.4 | `stream.js:56-58` |
| over 32 MiB | connection closes with `MessageTooLargeError` | `line-buffer.js:96-99` |

### 2.3 JSON-RPC 2.0 envelope

ACP is JSON-RPC 2.0 (`https://www.jsonrpc.org/specification`). Every message carries `"jsonrpc": "2.0"`; the SDK rejects an object without it as not JSON-RPC (`SDK/dist/core/jsonrpc.js:53-55`). Shapes, from `SCHEMA` top-level `anyOf` and `SDK/dist/core/jsonrpc.d.ts:5-60`:

```text
{"jsonrpc":"2.0","id":0,"method":"initialize","params":{...}}          // request
{"jsonrpc":"2.0","id":0,"result":{...}}                                 // success response
{"jsonrpc":"2.0","id":0,"error":{"code":-32601,"message":"...","data":{...}}} // error response
{"jsonrpc":"2.0","method":"session/update","params":{...}}              // notification: no "id" key
```

- Request `id`: string, integer (`int64`) or `null` (`RequestId` in `SCHEMA`). The SDK accepts any finite number (`jsonrpc.js:56-60`) and itself sends integers counting up from 0 per connection (`jsonrpc.js:471`, `nextRequestId = 0`). Responses echo the id exactly. A Go client should send integers, and store incoming ids as raw JSON so a string id `"7"` and the number `7` stay distinct.
- A message with `method` and an `id` key is a request. With `method` and no `id` key it is a notification (`jsonrpc.js:25-49`). Without `method` but with `id` it is a response; exactly one of `result` and `error` must be present (`jsonrpc.js:31-44`).
- `params` is an object for every ACP method. The SDK treats absent `params` as `{}` before validating (`SDK/dist/v1/stable/acp.js:599`, "Match Rust's empty-payload handling").
- Methods whose result type is empty (`authenticate`, `logout`, `session/load`, `session/delete`, `session/close`, `session/set_mode`, `fs/write_text_file`, `terminal/release`, `terminal/kill`) may answer `"result": null` or `{}`; the SDK maps `null` to `{}` (`acp.js:65-67` `emptyObjectResponse`, applied at `acp.js:613-639`). A handler that returns nothing is sent as `"result": null` (`jsonrpc.js:218-220`).
- The `Error` object (`SCHEMA` `Error`): `code` integer, required; `message` string, required; `data` any JSON, optional. `Error` has no `_meta`.

### 2.4 Error codes

From `ErrorCode` in `SCHEMA` and `REPO/docs/protocol/v1/error.mdx:26-37`:

| Code | Name | Meaning in ACP |
|---|---|---|
| -32700 | Parse error | The line is not valid JSON. |
| -32600 | Invalid request | Not a valid request object, a JSON-RPC batch, or "a request other than `initialize` arrived before initialization". |
| -32601 | Method not found | The receiver does not implement the method, or it is capability-gated and the receiver did not advertise it. |
| -32602 | Invalid params | Malformed params or an unsupported value: unknown `configId` or value in `session/set_config_option`, unknown mode in `session/set_mode`, invalid `session/list` cursor, a `systemPrompt` the agent cannot apply. |
| -32603 | Internal error | The receiver failed unexpectedly. |
| -32800 | Request cancelled | The request was cancelled through `$/cancel_request` or internally. |
| -32000 | Authentication required | Call `authenticate` first. May come from `session/new`. |
| -32002 | Resource not found | Unknown session (set `data.sessionId`), unknown file in `fs/read_text_file`, unknown terminal id. |
| other | | "Receivers **MUST** treat an unrecognized code as a generic failure" (`error.mdx:37`). |

Rules that matter to a client (`error.mdx:39-65`):

- A session-scoped request naming a session that does not exist or is not active on this connection gets `-32002` with `data.sessionId`. A session is active once it was created, loaded or resumed on this connection, until it is closed.
- "Closing or deleting a session that does not exist still succeeds." The SDK enforces this on the client side: a `-32002` answer to `session/close` or `session/delete` resolves as `{}` (`SDK/dist/core/jsonrpc.js:9-19`, used at `acp.js:261-264`).
- A client **SHOULD** answer `fs/read_text_file` for a missing file, and `terminal/*` with an unknown terminal id, with `-32002`.

What the SDK sends when a handler fails (`jsonrpc.js:144-158`, `627-678`):

- No handler registered for an incoming request: `-32601`, message `"Method not found": <method>`, `data: {"method": <method>}` (`jsonrpc.js:905-909`).
- No handler for an incoming notification: dropped silently.
- Params fail schema validation in a request: `-32602`, `data` = the formatted validation error. In a notification: the error is logged with `console.error` and the notification is dropped (`jsonrpc.js:665-676`).
- Handler throws a `RequestError`: that code, message and data. Any other throw: `-32603` with `data` = `JSON.parse(error.message)` if that parses, else `{"details": message}`.
- Handler aborted because the request was cancelled: `-32800` (`jsonrpc.js:165-174`).

### 2.5 Concurrency, pipelining and ordering

- Requests may be pipelined in both directions and answered in any order; correlation is by id only (`jsonrpc.js:712-734` looks the id up in `pendingResponses`). A response with an id that has no pending request is logged and dropped (`jsonrpc.js:731-733`).
- Both peers send requests: the client calls `session/prompt`, and while that request is open the agent calls `session/request_permission`, `fs/*` and `terminal/*` on the client. A client must keep reading and dispatching while it waits for any of its own responses.
- Incoming messages are dispatched in arrival order, but the SDK does not wait for an async handler to finish before dispatching the next message, so handlers can overlap. `SDK/dist/v1/stable/acp.d.ts:736-743`: "Handlers start in the order notifications arrive, but the connection does not wait for an async handler to settle before dispatching the next message ... To apply a session's `session/update` notifications in the order they are received, a handler that awaits before applying an update must serialize that work itself."
- The agent sends every `session/update` of a turn before it answers `session/prompt` (`REPO/docs/protocol/v1/prompt-turn.mdx:663`: updates after `session/cancel` "**MUST** ensure that it does so before responding to the `session/prompt` request"). The Go design in section 8 turns this into a guarantee: a response is released to its caller only after every notification that arrived before it was handled.

### 2.6 `$/cancel_request`

A protocol-level notification either side may send to cancel one of its own outstanding requests (`REPO/docs/protocol/v1/cancellation.mdx:10-26`; `CancelRequestNotification` in `SCHEMA`). Params: `requestId` (`RequestId`, required), `_meta` optional. Support is optional: "If an agent or client receives notifications starting with '$/' it is free to ignore the notification" (`SCHEMA` top-level `ProtocolLevel` description). A receiver that honours it **MUST** still answer the original request, either with a normal result that means cancelled (for example `stopReason: "cancelled"`, or the `cancelled` permission outcome) or with error `-32800`.

SDK behaviour: an incoming `$/cancel_request` aborts the `AbortSignal` of the matching in-flight handler (`jsonrpc.js:735-748`). Outgoing, a request sent with `options.cancellationSignal` sends `$/cancel_request` when the signal aborts; with `stopWaitingOnCancel: true` the call rejects at once with `-32800` and the late response is matched and dropped (`jsonrpc.js:470-513`; `SDK/dist/core/jsonrpc.d.ts:64-90`).

Prompt turns are cancelled with the ACP notification `session/cancel`, not with `$/cancel_request` (section 5.4).

### 2.7 Connection close

- Close is local: `connection.close(error?)` aborts the connection signal, rejects every pending outgoing request with `error` or `new Error("ACP connection closed")`, aborts every in-flight incoming handler, and cancels the reader (`jsonrpc.js:517-533`).
- EOF on the agent's stdout ends the receive loop, which calls `close()` with no error, so pending requests reject with `Error("ACP connection closed")` (`jsonrpc.js:557-587`). A read error or a failed write closes with that error (`jsonrpc.js:581-586`, `769-772`).
- After close, every send rejects with the close reason (`jsonrpc.js:444-446`, `465-467`).
- The SDK knows nothing about the agent process. The project learns about exit through `connection.closed` (`ORCH/src/acp/session.ts:207`).

### 2.8 Extension methods and `_meta`

From `REPO/docs/protocol/v1/extensibility.mdx:8-136`:

- Many objects have an optional `_meta` field: an object with arbitrary keys (`{ [key: string]: unknown }`), nullable, lenient. "Implementations **MUST NOT** make assumptions about values at these keys." Root keys `traceparent`, `tracestate`, `baggage` are reserved for W3C trace context. `Error` has no `_meta`.
- "Implementations **MUST NOT** add any custom fields at the root of a type that's part of the specification." Custom data goes in `_meta`.
- Method names starting with `_` are reserved for extensions, for example `_com.example/workspace/buffers`. An unknown extension request **SHOULD** get `-32601`; an unknown extension notification **SHOULD** be ignored.
- Custom capabilities are advertised under `_meta` inside capability objects, for example `agentCapabilities._meta["com.example/workspace"] = true`.

---

## 3. Every method and notification

Method names come from `SDK/dist/v1/schema/index.js:2-32` and `SCHEMA` `x-method` annotations. Each params or result type is the schema def named in the heading; its field table follows. Optional fields may be omitted entirely; send `_meta` only when you have something to put in it.

Summary of the stable surface, 25 methods:

| Direction | Method | Kind | Params | Result | Gate |
|---|---|---|---|---|---|
| client to agent | `initialize` | request | `InitializeRequest` | `InitializeResponse` | none, must be first |
| client to agent | `authenticate` | request | `AuthenticateRequest` | `AuthenticateResponse` | `authMethods` non-empty |
| client to agent | `logout` | request | `LogoutRequest` | `LogoutResponse` | `agentCapabilities.auth.logout` |
| client to agent | `session/new` | request | `NewSessionRequest` | `NewSessionResponse` | baseline |
| client to agent | `session/load` | request | `LoadSessionRequest` | `LoadSessionResponse` | `agentCapabilities.loadSession` |
| client to agent | `session/resume` | request | `ResumeSessionRequest` | `ResumeSessionResponse` | `sessionCapabilities.resume` |
| client to agent | `session/list` | request | `ListSessionsRequest` | `ListSessionsResponse` | `sessionCapabilities.list` |
| client to agent | `session/delete` | request | `DeleteSessionRequest` | `DeleteSessionResponse` | `sessionCapabilities.delete` |
| client to agent | `session/close` | request | `CloseSessionRequest` | `CloseSessionResponse` | `sessionCapabilities.close` |
| client to agent | `session/set_mode` | request | `SetSessionModeRequest` | `SetSessionModeResponse` | agent returned `modes` |
| client to agent | `session/set_config_option` | request | `SetSessionConfigOptionRequest` | `SetSessionConfigOptionResponse` | agent returned `configOptions` |
| client to agent | `session/prompt` | request | `PromptRequest` | `PromptResponse` | baseline |
| client to agent | `session/cancel` | notification | `CancelNotification` | none | baseline |
| agent to client | `session/update` | notification | `SessionNotification` | none | baseline |
| agent to client | `session/request_permission` | request | `RequestPermissionRequest` | `RequestPermissionResponse` | baseline |
| agent to client | `fs/read_text_file` | request | `ReadTextFileRequest` | `ReadTextFileResponse` | `clientCapabilities.fs.readTextFile` |
| agent to client | `fs/write_text_file` | request | `WriteTextFileRequest` | `WriteTextFileResponse` | `clientCapabilities.fs.writeTextFile` |
| agent to client | `terminal/create` | request | `CreateTerminalRequest` | `CreateTerminalResponse` | `clientCapabilities.terminal` |
| agent to client | `terminal/output` | request | `TerminalOutputRequest` | `TerminalOutputResponse` | `clientCapabilities.terminal` |
| agent to client | `terminal/wait_for_exit` | request | `WaitForTerminalExitRequest` | `WaitForTerminalExitResponse` | `clientCapabilities.terminal` |
| agent to client | `terminal/kill` | request | `KillTerminalRequest` | `KillTerminalResponse` | `clientCapabilities.terminal` |
| agent to client | `terminal/release` | request | `ReleaseTerminalRequest` | `ReleaseTerminalResponse` | `clientCapabilities.terminal` |
| agent to client | `elicitation/create` | request | `CreateElicitationRequest` | `CreateElicitationResponse` | `clientCapabilities.elicitation` |
| agent to client | `elicitation/complete` | notification | `CompleteElicitationNotification` | none | `clientCapabilities.elicitation.url` |
| either | `$/cancel_request` | notification | `CancelRequestNotification` | none | optional to honour |

Unstable methods, available only through the SDK's `/unstable` entry point, are in 3.5: 14 more, 39 in total.

### 3.1 Client to agent requests

#### 3.1.1 `initialize`

Request. Must be the first request on a connection. An SDK agent rejects any other request before it with `-32600` (`SDK/dist/v1/stable/acp.js:31-60`). Negotiates protocol version and capabilities; see `REPO/docs/protocol/v1/initialization.mdx`.

##### `InitializeRequest`

Request parameters for the initialize method.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `protocolVersion` | `ProtocolVersion` | required | The latest protocol version supported by the client. |
| `clientCapabilities` | `ClientCapabilities` | optional, default {"fs": {"readTextFile": false, "writeTextFile": false}, "terminal": false, "auth": {"terminal": false}}, lenient | Capabilities supported by the client. |
| `clientInfo` | `Implementation` | optional, nullable, lenient | Information about the Client name and version sent to the Agent. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

##### `InitializeResponse`

Response to the `initialize` method.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `protocolVersion` | `ProtocolVersion` | required | The protocol version the client specified if supported by the agent, or the latest protocol version supported by the agent. |
| `agentCapabilities` | `AgentCapabilities` | optional, default {"loadSession": false, "promptCapabilities": {"image": false, "audio": false, "embeddedContext": false}, "mcpCapabilities": {"http": false, "sse": false}, "sessionCapabilities": {}, "auth": {}}, lenient | Capabilities supported by the agent. |
| `authMethods` | array of `AuthMethod` | optional, default [], lenient, skip-invalid-items | Authentication methods supported by the agent. |
| `agentInfo` | `Implementation` | optional, nullable, lenient | Information about the Agent name and version sent to the Client. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |


```json
{"jsonrpc":"2.0","id":0,"method":"initialize","params":{"protocolVersion":1,"clientCapabilities":{"fs":{"readTextFile":true,"writeTextFile":true},"terminal":true},"clientInfo":{"name":"my-client","title":"My Client","version":"1.0.0"}}}
{"jsonrpc":"2.0","id":0,"result":{"protocolVersion":1,"agentCapabilities":{"loadSession":true,"promptCapabilities":{"image":true,"audio":false,"embeddedContext":true},"mcpCapabilities":{"http":true,"sse":false},"sessionCapabilities":{"resume":{},"close":{}}},"agentInfo":{"name":"my-agent","version":"1.0.0"},"authMethods":[]}}
```

#### 3.1.2 `authenticate`

Request. Uses one of the `authMethods` the agent returned from `initialize`. Only methods of type `agent` (no `type`, or any type other than `terminal`) are passed here; a `terminal` method means the client runs the agent binary itself in an interactive terminal with the method's `args` and `env` (`AuthMethodTerminal`). After success, `session/new` no longer fails with `-32000`.

##### `AuthenticateRequest`

Request parameters for the authenticate method.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `methodId` | `AuthMethodId` | required | The ID of the authentication method to use. Must be one of the methods advertised in the initialize response. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

##### `AuthenticateResponse`

Response to the `authenticate` method.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |


```json
{"jsonrpc":"2.0","id":1,"method":"authenticate","params":{"methodId":"oauth"}}
{"jsonrpc":"2.0","id":1,"result":{}}
```

#### 3.1.3 `logout`

Request. Gated on `agentCapabilities.auth.logout`. "After a successful logout, all new sessions will require authentication. There is no guarantee about the behavior of already running sessions." (`SCHEMA` `ClientRequest` description of `LogoutRequest`).

##### `LogoutRequest`

Request parameters for the logout method.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

##### `LogoutResponse`

Response to the `logout` method.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |


```json
{"jsonrpc":"2.0","id":2,"method":"logout","params":{}}
{"jsonrpc":"2.0","id":2,"result":{}}
```

#### 3.1.4 `session/new`

Request. Creates a conversation. `cwd` must be absolute. `mcpServers` is required; send `[]` for none. `additionalDirectories` requires `sessionCapabilities.additionalDirectories`; `systemPrompt` requires `sessionCapabilities.systemPrompt`, and mode `override` requires `sessionCapabilities.systemPrompt.mode.override`. May fail with `-32000` when the agent needs authentication. The agent may send `session/update` notifications for the new session (for example `available_commands_update`) before or after it answers, so a client must buffer updates for a session id it has not learned yet; the project does this (`ORCH/src/acp/session.ts:171-174,234-237`).

##### `NewSessionRequest`

Request parameters for creating a new session.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `cwd` | string | required | The working directory for this session. Must be an absolute path. |
| `additionalDirectories` | array of string | optional, null-is-empty | Additional workspace roots for this session. Each path must be absolute. |
| `mcpServers` | array of `McpServer` | required, null-is-empty | List of MCP (Model Context Protocol) servers the agent should connect to. |
| `systemPrompt` | `SystemPrompt` | optional, nullable | System-level instructions for the new session. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

##### `NewSessionResponse`

Response from creating a new session.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `sessionId` | `SessionId` | required | Unique identifier for the created session. |
| `modes` | `SessionModeState` | optional, nullable, lenient | Initial mode state if supported by the Agent |
| `configOptions` | array of `SessionConfigOption` | optional, nullable, lenient, skip-invalid-items | Initial session configuration options if supported by the Agent. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |


```json
{"jsonrpc":"2.0","id":3,"method":"session/new","params":{"cwd":"/home/user/project","mcpServers":[]}}
{"jsonrpc":"2.0","id":3,"result":{"sessionId":"sess_abc123","modes":{"currentModeId":"ask","availableModes":[{"id":"ask","name":"Ask"},{"id":"code","name":"Code"}]},"configOptions":[{"id":"model","name":"Model","category":"model","type":"select","currentValue":"fast","options":[{"value":"fast","name":"Fast"},{"value":"smart","name":"Smart"}]}]}}
```

#### 3.1.5 `session/load`

Request. Only when `agentCapabilities.loadSession` is `true`. The agent replays the whole conversation as `session/update` notifications and answers only after the last one (`REPO/docs/protocol/v1/session-setup.mdx:108-196`). Compactions are replayed with the same semantics as live delivery; notices are not replayed.

##### `LoadSessionRequest`

Request parameters for loading an existing session.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `mcpServers` | array of `McpServer` | required, null-is-empty | List of MCP servers to connect to for this session. |
| `cwd` | string | required | The working directory for this session. Must be an absolute path. |
| `additionalDirectories` | array of string | optional, null-is-empty | Additional workspace roots to activate for this session. Each path must be absolute. |
| `sessionId` | `SessionId` | required | The ID of the session to load. |
| `systemPrompt` | `SystemPrompt` | optional, nullable | System-level instructions for the loaded session. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

##### `LoadSessionResponse`

Response from loading an existing session.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `modes` | `SessionModeState` | optional, nullable, lenient | Initial mode state if supported by the Agent |
| `configOptions` | array of `SessionConfigOption` | optional, nullable, lenient, skip-invalid-items | Initial session configuration options if supported by the Agent. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |


```json
{"jsonrpc":"2.0","id":4,"method":"session/load","params":{"sessionId":"sess_789xyz","cwd":"/home/user/project","mcpServers":[]}}
{"jsonrpc":"2.0","method":"session/update","params":{"sessionId":"sess_789xyz","update":{"sessionUpdate":"user_message_chunk","messageId":"msg_u1","content":{"type":"text","text":"What's the capital of France?"}}}}
{"jsonrpc":"2.0","method":"session/update","params":{"sessionId":"sess_789xyz","update":{"sessionUpdate":"agent_message_chunk","messageId":"msg_a1","content":{"type":"text","text":"The capital of France is Paris."}}}}
{"jsonrpc":"2.0","id":4,"result":{}}
```

#### 3.1.6 `session/resume`

Request. Only when `agentCapabilities.sessionCapabilities.resume` is present and not `null`. Same params as load; the agent "**MUST NOT** replay the conversation history" (`session-setup.mdx:205-268`).

##### `ResumeSessionRequest`

Request parameters for resuming an existing session.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `sessionId` | `SessionId` | required | The ID of the session to resume. |
| `cwd` | string | required | The working directory for this session. Must be an absolute path. |
| `additionalDirectories` | array of string | optional, null-is-empty | Additional workspace roots to activate for this session. Each path must be absolute. |
| `mcpServers` | array of `McpServer` | optional, null-is-empty | List of MCP servers to connect to for this session. |
| `systemPrompt` | `SystemPrompt` | optional, nullable | System-level instructions for the resumed session. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

##### `ResumeSessionResponse`

Response from resuming an existing session.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `modes` | `SessionModeState` | optional, nullable, lenient | Initial mode state if supported by the Agent |
| `configOptions` | array of `SessionConfigOption` | optional, nullable, lenient, skip-invalid-items | Initial session configuration options if supported by the Agent. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |


```json
{"jsonrpc":"2.0","id":5,"method":"session/resume","params":{"sessionId":"sess_789xyz","cwd":"/home/user/project","mcpServers":[]}}
{"jsonrpc":"2.0","id":5,"result":{"configOptions":[]}}
```

#### 3.1.7 `session/list`

Request. Gated on `sessionCapabilities.list`. Cursor pagination: pass `nextCursor` back as `cursor` until the response omits it (`REPO/docs/protocol/v1/session-list.mdx`).

##### `ListSessionsRequest`

Request parameters for listing existing sessions.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `cwd` | string | optional, nullable | Filter sessions by working directory. Must be an absolute path. |
| `cursor` | string | optional, nullable | Opaque cursor token from a previous response's nextCursor field for cursor-based pagination |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

##### `ListSessionsResponse`

Response from listing sessions.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `sessions` | array of `SessionInfo` | required, lenient, skip-invalid-items | Array of session information objects |
| `nextCursor` | string | optional, nullable, lenient | Opaque cursor token. If present, pass this in the next request's cursor parameter to fetch the next page. If absent, there are no more results. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |


```json
{"jsonrpc":"2.0","id":6,"method":"session/list","params":{"cwd":"/home/user/project"}}
{"jsonrpc":"2.0","id":6,"result":{"sessions":[{"sessionId":"sess_789xyz","cwd":"/home/user/project","title":"Capital cities","updatedAt":"2026-12-01T10:00:00Z"}],"nextCursor":"c2"}}
```

#### 3.1.8 `session/delete`

Request. Gated on `sessionCapabilities.delete`. Removes a session from `session/list`. Idempotent: treat `-32002` as success (`REPO/docs/protocol/v1/session-delete.mdx`; `SDK/dist/core/jsonrpc.js:9-19`).

##### `DeleteSessionRequest`

Request parameters for deleting an existing session from `session/list`.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `sessionId` | `SessionId` | required | The ID of the session to delete. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

##### `DeleteSessionResponse`

Response from deleting a session.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |


```json
{"jsonrpc":"2.0","id":7,"method":"session/delete","params":{"sessionId":"sess_789xyz"}}
{"jsonrpc":"2.0","id":7,"result":{}}
```

#### 3.1.9 `session/close`

Request. Gated on `sessionCapabilities.close`. The agent cancels ongoing work for the session "as if `session/cancel` had been called", then frees it. Idempotent: treat `-32002` as success (`session-setup.mdx:270-329`).

##### `CloseSessionRequest`

Request parameters for closing an active session.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `sessionId` | `SessionId` | required | The ID of the session to close. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

##### `CloseSessionResponse`

Response from closing a session.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |


```json
{"jsonrpc":"2.0","id":8,"method":"session/close","params":{"sessionId":"sess_abc123"}}
{"jsonrpc":"2.0","id":8,"result":{}}
```

#### 3.1.10 `session/set_mode`

Request. Switches to one of `modes.availableModes`. Unknown mode: `-32602`. The agent may also change mode itself and announce it with `current_mode_update`. Config options supersede modes; agents that offer both keep them in sync, and "Clients that support config options **SHOULD** use `configOptions` exclusively and ignore `modes`" (`REPO/docs/protocol/v1/session-config-options.mdx:475-484`).

##### `SetSessionModeRequest`

Request parameters for setting a session mode.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `sessionId` | `SessionId` | required | The ID of the session to set the mode for. |
| `modeId` | `SessionModeId` | required | The ID of the mode to set. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

##### `SetSessionModeResponse`

Response to `session/set_mode` method.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |


```json
{"jsonrpc":"2.0","id":9,"method":"session/set_mode","params":{"sessionId":"sess_abc123","modeId":"code"}}
{"jsonrpc":"2.0","id":9,"result":{}}
```

#### 3.1.11 `session/set_config_option`

Request. Sets one config option. For a `select` option, `value` is one of the option's values, sent as a bare string with no `type`. For a `boolean` option, send `"type": "boolean"` and a JSON boolean; boolean options exist only when the client advertised `session.configOptions.boolean`. The response carries the complete, current option list, which the client must adopt because one change can change other options (`session-config-options.mdx:290-330`). This is how models and thinking levels are chosen: find the option with `category: "model"` or `"thought_level"`.

##### `SetSessionConfigOptionRequest`

Request parameters for setting a session configuration option.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `sessionId` | `SessionId` | required | The ID of the session to set the configuration option for. |
| `configId` | `SessionConfigId` | required | The ID of the configuration option to set. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

Union. Discriminator: `type`.

| Tag | Payload type | Meaning |
|---|---|---|
| `"boolean"` | fields: `value` boolean (required) | A boolean value (`type: "boolean"`). |
| (no tag: value_id) | fields: `value` `SessionConfigValueId` (required) | A `SessionConfigValueId` string value. |

##### `SetSessionConfigOptionResponse`

Response to `session/set_config_option` method.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `configOptions` | array of `SessionConfigOption` | required, lenient, skip-invalid-items | The full set of configuration options and their current values. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |


```json
{"jsonrpc":"2.0","id":10,"method":"session/set_config_option","params":{"sessionId":"sess_abc123","configId":"model","value":"smart"}}
{"jsonrpc":"2.0","id":10,"result":{"configOptions":[{"id":"model","name":"Model","category":"model","type":"select","currentValue":"smart","options":[{"value":"fast","name":"Fast"},{"value":"smart","name":"Smart"}]}]}}
{"jsonrpc":"2.0","id":11,"method":"session/set_config_option","params":{"sessionId":"sess_abc123","configId":"web","type":"boolean","value":true}}
```

#### 3.1.12 `session/prompt`

Request. Starts a turn. `prompt` is an array of content blocks; `text` and `resource_link` are always allowed, `image`, `audio` and `resource` need the matching `promptCapabilities` flag. The agent streams `session/update` notifications, may call the client's request methods, and finally answers with a `StopReason`. One turn at a time per session; the spec does not define concurrent prompts on one session (section 9).

##### `PromptRequest`

Request parameters for sending a user prompt to the agent.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `sessionId` | `SessionId` | required | The ID of the session to send this user message to |
| `prompt` | array of `ContentBlock` | required | The blocks of content that compose the user's message. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

##### `PromptResponse`

Response from processing a user prompt.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `stopReason` | `StopReason` | required | Indicates why the agent stopped processing the turn. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |


```json
{"jsonrpc":"2.0","id":12,"method":"session/prompt","params":{"sessionId":"sess_abc123","prompt":[{"type":"text","text":"Fix the failing test"},{"type":"resource_link","uri":"file:///home/user/project/test.go","name":"test.go"}]}}
{"jsonrpc":"2.0","id":12,"result":{"stopReason":"end_turn"}}
```

### 3.2 Client to agent notifications

#### 3.2.1 `session/cancel`

Notification. Cancels the running prompt turn of a session. See section 5.4 for what the client must do around it.

##### `CancelNotification`

Notification to cancel ongoing operations for a session.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `sessionId` | `SessionId` | required | The ID of the session to cancel operations for. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |


```json
{"jsonrpc":"2.0","method":"session/cancel","params":{"sessionId":"sess_abc123"}}
```

### 3.3 Agent to client notifications

#### 3.3.1 `session/update`

Notification. Every streamed event of a session. `update.sessionUpdate` selects the variant. All 14 variants of schema 1.31 follow, each with one example `update` object.

##### `SessionNotification`

Notification containing a session update from the agent.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `sessionId` | `SessionId` | required | The ID of the session this update pertains to. |
| `update` | `SessionUpdate` | required | The actual update content. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

##### `SessionUpdate`

Different types of updates that can be sent during session processing.

Union. Discriminator: `sessionUpdate`.

| Tag | Payload type | Meaning |
|---|---|---|
| `"user_message_chunk"` | `ContentChunk` | A chunk of the user's message being streamed. |
| `"agent_message_chunk"` | `ContentChunk` | A chunk of the agent's response being streamed. |
| `"agent_thought_chunk"` | `ContentChunk` | A chunk of the agent's internal reasoning being streamed. |
| `"tool_call"` | `ToolCall` | Notification that a new tool call has been initiated. |
| `"tool_call_update"` | `ToolCallUpdate` | Update on the status or results of a tool call. |
| `"plan"` | `Plan` | The agent's execution plan for complex tasks. |
| `"available_commands_update"` | `AvailableCommandsUpdate` | Available commands are ready or have changed |
| `"current_mode_update"` | `CurrentModeUpdate` | The current mode of the session has changed |
| `"config_option_update"` | `ConfigOptionUpdate` | Session configuration options have been updated. |
| `"session_info_update"` | `SessionInfoUpdate` | Session metadata has been updated (title, timestamps, custom metadata) |
| `"usage_update"` | `UsageUpdate` | Context window and cost update for the session. |
| `"notice"` | `Notice` | Information for the user that is not part of session history. |
| `"compaction_update"` | `CompactionUpdate` | A context compaction has been created or updated. |
| `"compaction_summary_chunk"` | `CompactionSummaryChunk` | A content block appended to a context compaction's retained summary. |


Variant payloads. The variant object is the payload's fields plus the `sessionUpdate` tag at the same level.

| `sessionUpdate` | Payload def | Gate | Example `update` |
|---|---|---|---|
| `user_message_chunk` | `ContentChunk` | none | `{"sessionUpdate":"user_message_chunk","messageId":"m1","content":{"type":"text","text":"hi"}}` |
| `agent_message_chunk` | `ContentChunk` | none | `{"sessionUpdate":"agent_message_chunk","messageId":"m2","content":{"type":"text","text":"Hello"}}` |
| `agent_thought_chunk` | `ContentChunk` | none | `{"sessionUpdate":"agent_thought_chunk","content":{"type":"text","text":"Thinking about..."}}` |
| `tool_call` | `ToolCall` | none | `{"sessionUpdate":"tool_call","toolCallId":"call_1","title":"Reading main.go","name":"read_file","kind":"read","status":"pending","locations":[{"path":"/p/main.go"}],"rawInput":{"path":"/p/main.go"}}` |
| `tool_call_update` | `ToolCallUpdate` | none | `{"sessionUpdate":"tool_call_update","toolCallId":"call_1","status":"completed","content":[{"type":"content","content":{"type":"text","text":"package main"}}]}` |
| `plan` | `Plan` | none | `{"sessionUpdate":"plan","entries":[{"content":"Write tests","priority":"high","status":"in_progress"}]}` |
| `available_commands_update` | `AvailableCommandsUpdate` | none | `{"sessionUpdate":"available_commands_update","availableCommands":[{"name":"plan","description":"Make a plan","input":{"hint":"what to plan"}}]}` |
| `current_mode_update` | `CurrentModeUpdate` | none | `{"sessionUpdate":"current_mode_update","currentModeId":"code"}` |
| `config_option_update` | `ConfigOptionUpdate` | none | `{"sessionUpdate":"config_option_update","configOptions":[...]}`; the full list, replacing the previous one |
| `session_info_update` | `SessionInfoUpdate` | none | `{"sessionUpdate":"session_info_update","title":"Fix tests"}`; partial: absent = unchanged, `null` = cleared |
| `usage_update` | `UsageUpdate` | none | `{"sessionUpdate":"usage_update","used":53000,"size":200000,"cost":{"amount":0.42,"currency":"USD"}}` |
| `notice` | `Notice` | client `session.notices` | `{"sessionUpdate":"notice","severity":"warning","title":"Rate limited","description":"Retrying in 10s"}` |
| `compaction_update` | `CompactionUpdate` | client `session.compaction` | `{"sessionUpdate":"compaction_update","compactionId":"cmp_1","status":"in_progress"}` |
| `compaction_summary_chunk` | `CompactionSummaryChunk` | client `session.compaction` | `{"sessionUpdate":"compaction_summary_chunk","compactionId":"cmp_1","content":{"type":"text","text":"Summary so far"}}` |

Semantics a client needs:

- Chunks with the same `messageId` belong to one message; a changed `messageId` starts a new one. `messageId` is optional; without it, consecutive chunks of the same kind are one message (`REPO/docs/protocol/v1/prompt-turn.mdx:273-294`).
- `tool_call` creates a tool call; `tool_call_update` patches it by `toolCallId`. In an update, absent fields are unchanged; `content` and `locations`, when present, replace the whole collection (`ToolCallUpdate` field descriptions in `SCHEMA`). The spec does not say what to do with a `tool_call_update` for a `toolCallId` never announced; the project falls back to the update's `title` or the id (`ORCH/src/acp/entries.ts:43`), and section 9 lists it.
- `plan` always carries the complete plan; each update replaces the previous one (`REPO/docs/protocol/v1/agent-plan.mdx:159-167`).
- `compaction_update` is an upsert by `compactionId`; the first one fixes its timeline position; `compaction_summary_chunk` appends content to that compaction's summary, and a first-seen id creates an in-progress compaction (`CompactionUpdate`, `CompactionSummaryChunk` descriptions).
- `notice` is live only and not part of history.

#### 3.3.2 `elicitation/complete`

Notification. Ends a URL-mode elicitation started with `elicitation/create`. Only sent when the client advertised `elicitation.url`.

##### `CompleteElicitationNotification`

Notification sent by the agent when a URL-based elicitation is complete.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `elicitationId` | `ElicitationId` | required | The ID of the elicitation that completed. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |


```json
{"jsonrpc":"2.0","method":"elicitation/complete","params":{"elicitationId":"el_1"}}
```

### 3.4 Agent to client requests

A client that does not implement one of these answers `-32601` and must not advertise its capability. The project implements only `session/request_permission`.

#### 3.4.1 `session/request_permission`

Request. Asks the user to approve a tool call. `toolCall` is a `ToolCallUpdate`: the tool call as it is now, or a new one. The client answers with the chosen `optionId`, or with outcome `cancelled` when the turn was cancelled (section 5.4). Clients **MAY** answer automatically from user settings (`REPO/docs/protocol/v1/tool-calls.mdx:137-251`).

##### `RequestPermissionRequest`

Request for user permission to execute a tool call.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `sessionId` | `SessionId` | required | The session ID for this request. |
| `toolCall` | `ToolCallUpdate` | required | Details about the tool call requiring permission. |
| `options` | array of `PermissionOption` | required | Available permission options for the user to choose from. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

##### `RequestPermissionResponse`

Response to a permission request.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `outcome` | `RequestPermissionOutcome` | required | The user's decision on the permission request. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

##### `RequestPermissionOutcome`

The outcome of a permission request.

Union. Discriminator: `outcome`.

| Tag | Payload type | Meaning |
|---|---|---|
| `"cancelled"` | inline | The prompt turn was cancelled before the user responded. |
| `"selected"` | `SelectedPermissionOutcome` | The user selected one of the provided options. |

##### `SelectedPermissionOutcome`

The user selected one of the provided options.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `optionId` | `PermissionOptionId` | required | The ID of the option the user selected. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

##### `PermissionOption`

An option presented to the user when requesting permission.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `optionId` | `PermissionOptionId` | required | Unique identifier for this permission option. |
| `name` | string | required | Human-readable label to display to the user. |
| `kind` | `PermissionOptionKind` | required | Hint about the nature of this permission option. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

##### `PermissionOptionKind`

The type of permission option being presented to the user.

| Value | Meaning |
|---|---|
| `"allow_once"` | Allow this operation only this time. |
| `"allow_always"` | Allow this operation and remember the choice. |
| `"reject_once"` | Reject this operation only this time. |
| `"reject_always"` | Reject this operation and remember the choice. |


```json
{"jsonrpc":"2.0","id":0,"method":"session/request_permission","params":{"sessionId":"sess_abc123","toolCall":{"toolCallId":"call_2","title":"Run go test","kind":"execute","status":"pending"},"options":[{"optionId":"allow","name":"Allow once","kind":"allow_once"},{"optionId":"always","name":"Always allow go test","kind":"allow_always"},{"optionId":"reject","name":"Reject","kind":"reject_once"}]}}
{"jsonrpc":"2.0","id":0,"result":{"outcome":{"outcome":"selected","optionId":"allow"}}}
{"jsonrpc":"2.0","id":0,"result":{"outcome":{"outcome":"cancelled"}}}
```

Note the agent's ids are its own counter, independent of the client's; both sides may use `id: 0` at the same time.

#### 3.4.2 `fs/read_text_file`

Request. Gated on `clientCapabilities.fs.readTextFile`. `path` is absolute. `line` is 1-based; `limit` is a line count. The client returns the editor's view of the file, unsaved changes included (`REPO/docs/protocol/v1/file-system.mdx`). Missing file: `-32002`.

##### `ReadTextFileRequest`

Request to read content from a text file.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `sessionId` | `SessionId` | required | The session ID for this request. |
| `path` | string | required | Absolute path to the file to read. |
| `line` | integer (uint32, min 0) | optional, nullable | Line number to start reading from (1-based). |
| `limit` | integer (uint32, min 0) | optional, nullable | Maximum number of lines to read. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

##### `ReadTextFileResponse`

Response containing the contents of a text file.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `content` | string | required | Content payload returned by this response. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |


```json
{"jsonrpc":"2.0","id":1,"method":"fs/read_text_file","params":{"sessionId":"sess_abc123","path":"/home/user/project/main.go","line":10,"limit":20}}
{"jsonrpc":"2.0","id":1,"result":{"content":"func main() {\n..."}}
```

#### 3.4.3 `fs/write_text_file`

Request. Gated on `clientCapabilities.fs.writeTextFile`. "The Client **MUST** create the file if it doesn't exist." (`file-system.mdx:103`).

##### `WriteTextFileRequest`

Request to write content to a text file.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `sessionId` | `SessionId` | required | The session ID for this request. |
| `path` | string | required | Absolute path to the file to write. |
| `content` | string | required | The text content to write to the file. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

##### `WriteTextFileResponse`

Response to `fs/write_text_file`

| Field | Type | Presence | Notes |
|---|---|---|---|
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |


```json
{"jsonrpc":"2.0","id":2,"method":"fs/write_text_file","params":{"sessionId":"sess_abc123","path":"/home/user/project/out.txt","content":"hello\n"}}
{"jsonrpc":"2.0","id":2,"result":null}
```

#### 3.4.4 `terminal/create`

Request. Gated on `clientCapabilities.terminal`. Starts `command` with `args`, `env`, `cwd` and returns at once with a terminal id; it does not wait for the command. `outputByteLimit` caps retained output; truncation drops from the start and "**MUST** ensure truncation happens at a character boundary" (`REPO/docs/protocol/v1/terminals.mdx:60-110`). The agent **MUST** eventually call `terminal/release`.

##### `CreateTerminalRequest`

Request to create a new terminal and execute a command.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `sessionId` | `SessionId` | required | The session ID for this request. |
| `command` | string | required | The command to execute. |
| `args` | array of string | optional, null-is-empty | Array of command arguments. |
| `env` | array of `EnvVariable` | optional, null-is-empty | Environment variables for the command. |
| `cwd` | string | optional, nullable | Working directory for the command. Must be an absolute path. |
| `outputByteLimit` | integer (uint64, min 0) | optional, nullable | Maximum number of output bytes to retain. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

##### `CreateTerminalResponse`

Response containing the ID of the created terminal.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `terminalId` | `TerminalId` | required | The unique identifier for the created terminal. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

##### `EnvVariable`

An environment variable to set when launching an MCP server.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `name` | string | required | The name of the environment variable. |
| `value` | string | required | The value to set for the environment variable. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |


```json
{"jsonrpc":"2.0","id":3,"method":"terminal/create","params":{"sessionId":"sess_abc123","command":"go","args":["test","./..."],"env":[{"name":"CGO_ENABLED","value":"0"}],"cwd":"/home/user/project","outputByteLimit":1048576}}
{"jsonrpc":"2.0","id":3,"result":{"terminalId":"term_1"}}
```

#### 3.4.5 `terminal/output`

Request. Current output without waiting; `exitStatus` is present once the command exited.

##### `TerminalOutputRequest`

Request to get the current output and status of a terminal.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `sessionId` | `SessionId` | required | The session ID for this request. |
| `terminalId` | `TerminalId` | required | The ID of the terminal to get output from. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

##### `TerminalOutputResponse`

Response containing the terminal output and exit status.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `output` | string | required | The terminal output captured so far. |
| `truncated` | boolean | required | Whether the output was truncated due to byte limits. |
| `exitStatus` | `TerminalExitStatus` | optional, nullable, lenient | Exit status if the command has completed. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

##### `TerminalExitStatus`

Exit status of a terminal command.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `exitCode` | integer (uint32, min 0) | optional, nullable, lenient | The process exit code (may be null if terminated by signal). |
| `signal` | string | optional, nullable, lenient | The signal that terminated the process (may be null if exited normally). |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |


```json
{"jsonrpc":"2.0","id":4,"method":"terminal/output","params":{"sessionId":"sess_abc123","terminalId":"term_1"}}
{"jsonrpc":"2.0","id":4,"result":{"output":"ok  \tpkg\t0.01s\n","truncated":false,"exitStatus":{"exitCode":0,"signal":null}}}
```

#### 3.4.6 `terminal/wait_for_exit`

Request. Blocks until the command exits.

##### `WaitForTerminalExitRequest`

Request to wait for a terminal command to exit.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `sessionId` | `SessionId` | required | The session ID for this request. |
| `terminalId` | `TerminalId` | required | The ID of the terminal to wait for. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

##### `WaitForTerminalExitResponse`

Response containing the exit status of a terminal command.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `exitCode` | integer (uint32, min 0) | optional, nullable, lenient | The process exit code (may be null if terminated by signal). |
| `signal` | string | optional, nullable, lenient | The signal that terminated the process (may be null if exited normally). |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |


```json
{"jsonrpc":"2.0","id":5,"method":"terminal/wait_for_exit","params":{"sessionId":"sess_abc123","terminalId":"term_1"}}
{"jsonrpc":"2.0","id":5,"result":{"exitCode":1,"signal":null}}
```

#### 3.4.7 `terminal/kill`

Request. Kills the command; the terminal stays valid for `terminal/output` until released.

##### `KillTerminalRequest`

Request to kill a terminal without releasing it.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `sessionId` | `SessionId` | required | The session ID for this request. |
| `terminalId` | `TerminalId` | required | The ID of the terminal to kill. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

##### `KillTerminalResponse`

Response to `terminal/kill` method

| Field | Type | Presence | Notes |
|---|---|---|---|
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |


```json
{"jsonrpc":"2.0","id":6,"method":"terminal/kill","params":{"sessionId":"sess_abc123","terminalId":"term_1"}}
{"jsonrpc":"2.0","id":6,"result":{}}
```

#### 3.4.8 `terminal/release`

Request. Kills the command if still running and frees the terminal; the id is invalid afterwards. A terminal embedded in a tool call (`ToolCallContent` type `terminal`) should keep displaying its output after release (`terminals.mdx:240-282`).

##### `ReleaseTerminalRequest`

Request to release a terminal and free its resources.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `sessionId` | `SessionId` | required | The session ID for this request. |
| `terminalId` | `TerminalId` | required | The ID of the terminal to release. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

##### `ReleaseTerminalResponse`

Response to terminal/release method

| Field | Type | Presence | Notes |
|---|---|---|---|
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |


```json
{"jsonrpc":"2.0","id":7,"method":"terminal/release","params":{"sessionId":"sess_abc123","terminalId":"term_1"}}
{"jsonrpc":"2.0","id":7,"result":{}}
```

#### 3.4.9 `elicitation/create`

Request. Gated on `clientCapabilities.elicitation`; each mode needs its own non-null field, `form` or `url`, and "Unlike MCP, ACP does not treat `{}` as form support" (`initialization.mdx:158-166`). Asks the user for structured input (form mode, with a restricted JSON Schema) or sends them to a URL (url mode). The request is scoped either to a session, with `sessionId` and optional `toolCallId`, or to a JSON-RPC request outside a session, with `requestId`. See `REPO/docs/protocol/v1/elicitation.mdx`.

##### `CreateElicitationRequest`

Request from the agent to elicit structured user input.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `message` | string | required | A human-readable message describing what input is needed. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

Union. Discriminator: `mode`.

| Tag | Payload type | Meaning |
|---|---|---|
| `"form"` | `ElicitationFormMode` | Form-based elicitation where the client renders a form from the provided schema. |
| `"url"` | `ElicitationUrlMode` | URL-based elicitation where the client directs the user to a URL. |
| (no tag: other) | `ElicitationSessionScope` \| `ElicitationRequestScope`; fields: `mode` string (required); plus exactly one of: `ElicitationSessionScope`, `ElicitationRequestScope` | Custom or future elicitation mode. |

##### `CreateElicitationResponse`

Response from the client to an elicitation request.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

Union. Discriminator: `action`.

| Tag | Payload type | Meaning |
|---|---|---|
| `"accept"` | `ElicitationAcceptAction` | The user accepted and provided content. |
| `"decline"` | inline | The user declined the elicitation. |
| `"cancel"` | inline | The elicitation was cancelled. |
| (no tag: other) | fields: `action` string (required) | Custom or future elicitation action. |

##### `ElicitationFormMode`

Form-based elicitation mode where the client renders a form from the provided schema.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `requestedSchema` | `ElicitationSchema` | required | A JSON Schema describing the form fields to present to the user. |

Union without a discriminating field; select by shape.

| Tag | Payload type | Meaning |
|---|---|---|
| (no tag: Session) | `ElicitationSessionScope` | Tied to a session, optionally to a specific tool call within that session. |
| (no tag: Request) | `ElicitationRequestScope` | Tied to a specific JSON-RPC request outside of a session (e.g., during auth/configuration phases before any session is started). |

##### `ElicitationUrlMode`

URL-based elicitation mode where the client directs the user to a URL.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `elicitationId` | `ElicitationId` | required | The unique identifier for this elicitation. |
| `url` | string | required | The URL to direct the user to. |

Union without a discriminating field; select by shape.

| Tag | Payload type | Meaning |
|---|---|---|
| (no tag: Session) | `ElicitationSessionScope` | Tied to a session, optionally to a specific tool call within that session. |
| (no tag: Request) | `ElicitationRequestScope` | Tied to a specific JSON-RPC request outside of a session (e.g., during auth/configuration phases before any session is started). |

##### `ElicitationSessionScope`

Session-scoped elicitation, optionally tied to a specific tool call.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `sessionId` | `SessionId` | required | The session this elicitation is tied to. |
| `toolCallId` | `ToolCallId` | optional, nullable, lenient | Optional tool call within the session. |

##### `ElicitationRequestScope`

Request-scoped elicitation, tied to a specific JSON-RPC request outside of a session (e.g., during auth/configuration phases before any session is started).

| Field | Type | Presence | Notes |
|---|---|---|---|
| `requestId` | `RequestId` | required | The request this elicitation is tied to. |

##### `ElicitationAcceptAction`

The user accepted the elicitation and provided content.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `content` | object map of string to `ElicitationContentValue` | optional, nullable | The user-provided content, if any, as an object matching the requested schema. |


```json
{"jsonrpc":"2.0","id":8,"method":"elicitation/create","params":{"message":"Which branch?","mode":"form","sessionId":"sess_abc123","requestedSchema":{"type":"object","properties":{"branch":{"type":"string","title":"Branch"}},"required":["branch"]}}}
{"jsonrpc":"2.0","id":8,"result":{"action":"accept","content":{"branch":"main"}}}
```

#### 3.4.10 `$/cancel_request` (either direction)

##### `CancelRequestNotification`

Notification to cancel an ongoing request.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `requestId` | `RequestId` | required | The ID of the request to cancel. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |


```json
{"jsonrpc":"2.0","method":"$/cancel_request","params":{"requestId":3}}
```

### 3.5 Unstable methods (not in the stable entry point)

All marked **UNSTABLE** in `USCHEMA`. The SDK exposes them only through `@agentclientprotocol/sdk/unstable` (`SDK/dist/v1/unstable/schema/index.js:2-55`; handler maps in `SDK/dist/v1/acp.d.ts`). A Go client does not need them for wire compatibility; an agent may only use them after a capability the client did not send. Several are stable in schema 1.38 (section 1.1). Field tables are in section 4.3.

| Direction | Method | Kind | Params | Result | Gate |
|---|---|---|---|---|---|
| client to agent | `providers/list` | request | `ListProvidersRequest` | `ListProvidersResponse` | `agentCapabilities.providers` |
| client to agent | `providers/set` | request | `SetProviderRequest` | `SetProviderResponse` | `agentCapabilities.providers` |
| client to agent | `providers/disable` | request | `DisableProviderRequest` | `DisableProviderResponse` | `agentCapabilities.providers` |
| client to agent | `session/fork` | request | `ForkSessionRequest` | `ForkSessionResponse` | `sessionCapabilities.fork` |
| client to agent | `session/archive` | request | `ArchiveSessionRequest` | `ArchiveSessionResponse` | `sessionCapabilities.archive` |
| client to agent | `session/unarchive` | request | `UnarchiveSessionRequest` | `UnarchiveSessionResponse` | `sessionCapabilities.archive` |
| client to agent | `session/status` | request | `SessionStatusRequest` | `SessionStatusResponse` | `sessionCapabilities.status` |
| client to agent | `session/options` | request | `SessionOptionsRequest` | `SessionOptionsResponse` | `sessionCapabilities.options` |
| client to agent | `session/set_title` | request | `SetSessionTitleRequest` | `SetSessionTitleResponse` | `sessionCapabilities.title` |
| client to agent | `auth/status` | request | `AuthStatusRequest` | `AuthStatusResponse` | `agentCapabilities.auth.status` |
| client to agent | `mcp/message` | notification | `MessageMcpNotification` | none | `mcpCapabilities.acp` |
| agent to client | `mcp/message` | request | `MessageMcpRequest` | `MessageMcpResponse` | client declared an `acp` MCP server |
| agent to client | `auth/status_update` | notification | `AuthStatusUpdateNotification` | none | `agentCapabilities.auth.status` |
| proxy chain | `proxy/initialize`, `proxy/successor` | request and notification | `InitializeProxyRequest`, `ProxySuccessorRequest`, `ProxySuccessorNotification` | `InitializeProxyResponse`, `ProxySuccessorResponse` | conductor only; the SDK generates types but does not route them (`SDK/dist/v1/unstable/schema/index.js:46-54`) |

Unstable additions to stable types in `USCHEMA`:

| Type | Added |
|---|---|
| `SessionUpdate` | variants `plan_update`, `plan_removed`, `subagent_update`, `session_message`, `session_message_chunk` |
| `ToolCallContent` | variant `session` |
| `McpServer` | variant `acp` |
| `ClientCapabilities` | `plan`, `subagents` |
| `AgentCapabilities` | `providers` |
| `AgentAuthCapabilities` | `status` |
| `SessionCapabilities` | `fork`, `archive`, `status`, `options`, `title` |
| `McpCapabilities` | `acp` |
| `NewSessionRequest`, `LoadSessionRequest`, `ResumeSessionRequest` | `configOptions`: initial values, `InitialSessionConfigOption` |
| `ListSessionsRequest` | `archived` filter |
| `SessionInfo` | `archived` |
| `PromptResponse` | `usage`: `Usage` token counts |

---

## 4. Every shared type

Every stable `$defs` entry of `SCHEMA` not already shown in section 3 is below, rendered field by field from the schema. Envelope defs (`AgentRequest`, `AgentResponse`, `AgentNotification`, `ClientRequest`, `ClientResponse`, `ClientNotification`, `ExtRequest`, `ExtResponse`, `ExtNotification`) only describe the JSON-RPC wrappers in section 2.3 and are left out.

### 4.1 Unions and how to decode them

| Union | Discriminator | Variants | Unknown tag |
|---|---|---|---|
| `SessionUpdate` | `sessionUpdate` | 14, section 3.3.1 | SDK rejects the notification (no catch-all in 1.31) |
| `ContentBlock` | `type` | `text`, `image`, `audio`, `resource_link`, `resource` | rejected |
| `ToolCallContent` | `type` | `content`, `diff`, `terminal` | inside `ToolCall.content` the item is skipped (skip-invalid-items) |
| `RequestPermissionOutcome` | `outcome` | `cancelled`, `selected` | rejected |
| `SessionConfigOption` | `type`, alongside the common fields `id`, `name`, `description`, `category`, `_meta` | `select`, `boolean` | the option is skipped from `configOptions` arrays (skip-invalid-items); the spec says clients **SHOULD** ignore an option of unknown `type` (`session-config-options.mdx:264`) |
| `SessionConfigSelectOptions` | none; by item shape | flat array of `SessionConfigSelectOption`, or array of `SessionConfigSelectGroup` (items have `group`) | n/a |
| `SetSessionConfigOptionRequest` value | `type` present and `"boolean"` means boolean; absent means a value id string | `boolean`, `value_id` | n/a |
| `McpServer` | `type`; absent means stdio | `http`, `sse`, stdio | n/a |
| `AuthMethod` | `type`; absent or any value other than `terminal` means `agent` | `terminal`, `agent` | `agent` |
| `EmbeddedResourceResource` | none; `text` key means text, `blob` key means blob | `TextResourceContents`, `BlobResourceContents` | n/a |
| `AvailableCommandInput` | none | `UnstructuredCommandInput` only | n/a |
| `CreateElicitationRequest` | `mode` | `form`, `url`, other string with an extensible payload | kept as custom |
| `CreateElicitationResponse` | `action` | `accept`, `decline`, `cancel`, other | kept as custom |
| `ElicitationPropertySchema` | `type` | `string`, `number`, `integer`, `boolean`, `array` | see def |
| elicitation scope | by required key | `sessionId` means session scope, `requestId` means request scope; exactly one | n/a |
| Open string enums: `CompactionStatus`, `NoticeSeverity`, `SessionConfigOptionCategory` | n/a | listed values plus any other string | accepted as-is |
| Closed string enums: `StopReason`, `ToolKind`, `ToolCallStatus`, `PlanEntryStatus`, `PlanEntryPriority`, `PermissionOptionKind`, `Role`, `SystemPromptMode` | n/a | listed values | rejected, or defaulted where the field is lenient |

### 4.2 Stable types, alphabetical

#### `AgentAuthCapabilities`

Authentication-related capabilities supported by the agent.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `logout` | `LogoutCapabilities` | optional, nullable, lenient | Whether the agent supports the logout method. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `AgentCapabilities`

Capabilities supported by the agent.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `loadSession` | boolean | optional, default false, lenient | Whether the agent supports `session/load`. |
| `promptCapabilities` | `PromptCapabilities` | optional, default {"image": false, "audio": false, "embeddedContext": false}, lenient | Prompt capabilities supported by the agent. |
| `mcpCapabilities` | `McpCapabilities` | optional, default {"http": false, "sse": false}, lenient | MCP capabilities supported by the agent. |
| `sessionCapabilities` | `SessionCapabilities` | optional, default {}, lenient | Session lifecycle and prompt capabilities advertised by the agent. |
| `auth` | `AgentAuthCapabilities` | optional, default {}, lenient | Authentication-related capabilities supported by the agent. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `Annotations`

Optional annotations for the client. The client can use annotations to inform how objects are used or displayed

| Field | Type | Presence | Notes |
|---|---|---|---|
| `audience` | array of `Role` | optional, nullable, lenient, skip-invalid-items | Intended recipients for this content, such as the user or assistant. |
| `lastModified` | string | optional, nullable, lenient | Timestamp indicating when the underlying resource was last modified. |
| `priority` | number | optional, nullable, lenient | Relative importance of this content when clients choose what to surface. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `AudioContent`

Audio provided to or from an LLM.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `annotations` | `Annotations` | optional, nullable, lenient | Optional annotations that help clients decide how to display or route this content. |
| `data` | string | required | Base64-encoded media payload. |
| `mimeType` | string | required | MIME type describing the encoded media payload. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `AuthCapabilities`

Authentication capabilities supported by the client.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `terminal` | boolean | optional, default false, lenient | Whether the client supports `terminal` authentication methods. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `AuthMethod`

Describes an available authentication method.

Union. Discriminator: `type`.

| Tag | Payload type | Meaning |
|---|---|---|
| `"terminal"` | `AuthMethodTerminal` | Client runs the configured agent program as a separate interactive process, without passing this method to `authenticate`. |
| (no tag: agent) | `AuthMethodAgent` | Agent handles authentication itself through `authenticate`. |

#### `AuthMethodAgent`

Agent handles authentication itself through `authenticate`.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `id` | `AuthMethodId` | required | Unique identifier for this authentication method. |
| `name` | string | required | Human-readable name of the authentication method. |
| `description` | string | optional, nullable, lenient | Optional human-readable description of this authentication method. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `AuthMethodId`

Typed identifier used for auth method values on the wire.

Type: string.

#### `AuthMethodTerminal`

Terminal-based authentication method.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `id` | `AuthMethodId` | required | Unique identifier for this authentication method. |
| `name` | string | required | Human-readable name of the authentication method. |
| `description` | string | optional, nullable, lenient | Optional human-readable description of this authentication method. |
| `args` | array of string | optional, null-is-empty | Additional arguments to append to the configured agent invocation for terminal auth. |
| `env` | object map of string to string | optional, null-is-empty | Additional environment variables to set on the configured agent invocation for terminal auth. These values override same-named variables in the base launch configuration. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `AvailableCommand`

Information about a command.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `name` | string | required | Command name (e.g., `create_plan`, `research_codebase`). |
| `description` | string | required | Human-readable description of what the command does. |
| `input` | `AvailableCommandInput` | optional, nullable, lenient | Input for the command if required |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `AvailableCommandInput`

The input specification for a command.

Union without a discriminating field; select by shape.

| Tag | Payload type | Meaning |
|---|---|---|
| (no tag: unstructured) | `UnstructuredCommandInput` | All text that was typed after the command name is provided as input. |

#### `AvailableCommandsUpdate`

Available commands are ready or have changed

| Field | Type | Presence | Notes |
|---|---|---|---|
| `availableCommands` | array of `AvailableCommand` | required, lenient, skip-invalid-items | Commands the agent can execute |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `BlobResourceContents`

Binary resource contents.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `blob` | string | required | Base64-encoded bytes for a binary resource payload. |
| `mimeType` | string | optional, nullable, lenient | MIME type describing the encoded media payload. |
| `uri` | string | required | URI associated with this resource or media payload. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `BooleanConfigOptionCapabilities`

Capabilities for boolean session configuration options.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `BooleanPropertySchema`

Schema for boolean properties in an elicitation form.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `title` | string | optional, nullable, lenient | Optional title for the property. |
| `description` | string | optional, nullable, lenient | Human-readable description. |
| `default` | boolean | optional, nullable, lenient | Default value. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `ClientCapabilities`

Capabilities supported by the client.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `fs` | `FileSystemCapabilities` | optional, default {"readTextFile": false, "writeTextFile": false}, lenient | File system capabilities supported by the client. Determines which file operations the agent can request. |
| `terminal` | boolean | optional, default false, lenient | Whether the Client support all `terminal/*` methods. |
| `session` | `ClientSessionCapabilities` | optional, nullable, lenient | Session-related capabilities supported by the client. |
| `auth` | `AuthCapabilities` | optional, default {"terminal": false}, lenient | Authentication capabilities supported by the client. Determines which authentication method types the agent may include in its `InitializeResponse`. |
| `elicitation` | `ElicitationCapabilities` | optional, nullable, lenient | Elicitation capabilities supported by the client. Determines which elicitation modes the agent may use. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `ClientSessionCapabilities`

Session-related capabilities supported by the client.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `compaction` | `CompactionCapabilities` | optional, nullable, lenient | Support for ID-addressed context compaction updates. Omitted or `null` means unsupported. `{}` advertises the complete compaction contract. |
| `configOptions` | `SessionConfigOptionsCapabilities` | optional, nullable, lenient | Config option capabilities supported by the client. |
| `notices` | `NoticeCapabilities` | optional, nullable, lenient | Support for live user-facing `notice` session updates. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `CompactionCapabilities`

Client support for ID-addressed context compaction updates.

#### `CompactionId`

Unique identifier for a context compaction within a session.

Type: string.

#### `CompactionStatus`

Lifecycle state of a context compaction.

Union without a discriminating field; select by shape.

| Tag | Payload type | Meaning |
|---|---|---|
| `"in_progress"` | `"in_progress"` | Compaction has started and has not finished. |
| `"completed"` | `"completed"` | Compaction finished successfully. |
| `"failed"` | `"failed"` | Compaction finished unsuccessfully. |
| `"cancelled"` | `"cancelled"` | Compaction was cancelled before it finished. |
| (no tag: other) | string | Custom or future compaction status. |

#### `CompactionSummaryChunk`

A content block appended to a compaction's summary. A first-seen ID creates an in-progress compaction. Chunks append in receive order. Agents MUST only send this update when the Client advertised the `session.compaction` Client capability.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `compactionId` | `CompactionId` | required | ID of the compaction whose summary receives this content. |
| `content` | `ContentBlock` | required | One content block to append. |
| `_meta` | object | optional, nullable, lenient | Metadata scoped to this chunk. Omission and `null` both mean absent. |

#### `CompactionUpdate`

A context compaction upsert. The first notification fixes the compaction's timeline position. Later updates with the same ID patch that entity in place. Agents MUST only send this update when the Client advertised the `session.compaction` Client capability.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `compactionId` | `CompactionId` | required | The Agent-owned ID of this compaction, unique within the session. |
| `status` | `CompactionStatus` | required | Current lifecycle status. |
| `summary` | array of `ContentBlock` | optional, nullable, lenient, skip-invalid-items | Complete replacement user-displayable summary content for the compaction. |
| `error` | string | optional, nullable, lenient | Human-readable error details for the compaction. |
| `_meta` | object | optional, nullable, lenient | Extensible metadata patch for this compaction. |

#### `ConfigOptionUpdate`

Session configuration options have been updated.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `configOptions` | array of `SessionConfigOption` | required, lenient, skip-invalid-items | The full set of configuration options and their current values. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `Content`

Standard content block (text, images, resources).

| Field | Type | Presence | Notes |
|---|---|---|---|
| `content` | `ContentBlock` | required | The actual content block. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `ContentBlock`

Content blocks represent displayable information in the Agent Client Protocol.

Union. Discriminator: `type`.

| Tag | Payload type | Meaning |
|---|---|---|
| `"text"` | `TextContent` | Text content. May be plain text or formatted with Markdown. |
| `"image"` | `ImageContent` | Images for visual context or analysis. |
| `"audio"` | `AudioContent` | Audio data for transcription or analysis. |
| `"resource_link"` | `ResourceLink` | References to resources that the agent can access. |
| `"resource"` | `EmbeddedResource` | Complete resource contents embedded directly in the message. |

#### `ContentChunk`

A streamed item of content

| Field | Type | Presence | Notes |
|---|---|---|---|
| `content` | `ContentBlock` | required | A single item of content |
| `messageId` | `MessageId` | optional, nullable, lenient | A unique identifier for the message this chunk belongs to. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `Cost`

Cost information for a session.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `amount` | number | required | Total cumulative cost for session. |
| `currency` | string | required | Unit of `amount`: an ISO 4217 currency code (e.g., "USD", "EUR") for money, or another unit such as "credits". |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `CurrentModeUpdate`

The current mode of the session has changed

| Field | Type | Presence | Notes |
|---|---|---|---|
| `currentModeId` | `SessionModeId` | required | The ID of the current mode |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `Diff`

A diff representing file modifications.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `path` | string | required | The absolute file path being modified. |
| `oldText` | string | optional, nullable, lenient | The original content (omitted or `null` for new files). |
| `newText` | string | required | The new content after modification. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `ElicitationCapabilities`

Elicitation capabilities supported by the client.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `form` | `ElicitationFormCapabilities` | optional, nullable, lenient | Whether the client supports form-based elicitation. |
| `url` | `ElicitationUrlCapabilities` | optional, nullable, lenient | Whether the client supports URL-based elicitation. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `ElicitationContentValue`

Allowed wire representations for `ElicitationContentValue`.

Union without a discriminating field; select by shape.

| Tag | Payload type | Meaning |
|---|---|---|
| (no tag: String) | string | String value accepted in elicitation response content. |
| (no tag: Integer) | integer (int64) | Integer value accepted in elicitation response content. |
| (no tag: Number) | number | Number value accepted in elicitation response content. |
| (no tag: Boolean) | boolean | Boolean value accepted in elicitation response content. |
| (no tag: StringArray) | array of string | String array value accepted in elicitation response content. |

#### `ElicitationFormCapabilities`

Form-based elicitation capabilities.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `ElicitationId`

Unique identifier for an elicitation.

Type: string.

#### `ElicitationPropertySchema`

Property schema for elicitation form fields.

Union. Discriminator: `type`.

| Tag | Payload type | Meaning |
|---|---|---|
| `"string"` | `StringPropertySchema` | String property (or single-select enum when `enum`/`oneOf` is set). |
| `"number"` | `NumberPropertySchema` | Number (floating-point) property. |
| `"integer"` | `IntegerPropertySchema` | Integer property. |
| `"boolean"` | `BooleanPropertySchema` | Boolean property. |
| `"array"` | `MultiSelectPropertySchema` | Multi-select array property. |
| (no tag: other) | fields: `type` string (required) | Custom or future elicitation property schema. |

#### `ElicitationSchema`

Type-safe elicitation schema for requesting structured user input.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `type` | `ElicitationSchemaType` | optional, default "object", lenient | Type discriminator. Always `"object"`. |
| `title` | string | optional, nullable, lenient | Optional title for the schema. |
| `properties` | object map of string to `ElicitationPropertySchema` | optional, default {} | Property definitions (must be primitive types). |
| `required` | array of string | optional, nullable | List of required property names. |
| `description` | string | optional, nullable, lenient | Optional description of what this schema represents. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `ElicitationSchemaType`

Type discriminator for elicitation schemas.

| Value | Meaning |
|---|---|
| `"object"` | Object schema type. |

#### `ElicitationUrlCapabilities`

URL-based elicitation capabilities.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `EmbeddedResource`

The contents of a resource, embedded into a prompt or tool call result.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `annotations` | `Annotations` | optional, nullable, lenient | Optional annotations that help clients decide how to display or route this content. |
| `resource` | `EmbeddedResourceResource` | required | Embedded resource payload, either text or binary data. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `EmbeddedResourceResource`

Resource content that can be embedded in a message.

Union without a discriminating field; select by shape.

| Tag | Payload type | Meaning |
|---|---|---|
| (no tag: TextResourceContents) | `TextResourceContents` | Text resource contents embedded directly in the message. |
| (no tag: BlobResourceContents) | `BlobResourceContents` | Binary resource contents embedded directly in the message. |

#### `EnumOption`

A titled enum option with a const value, human-readable title, and optional description.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `const` | string | required | The constant value for this option. |
| `title` | string | required | Human-readable title for this option. |
| `description` | string | optional, nullable, lenient | Human-readable description. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `Error`

JSON-RPC error object.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `code` | `ErrorCode` | required | A number indicating the error type that occurred. This must be an integer as defined in the JSON-RPC specification. |
| `message` | string | required | A string providing a short description of the error. The message should be limited to a concise single sentence. |
| `data` | any JSON | optional, lenient | Optional primitive or structured value that contains additional information about the error. This may include debugging information or context-specific details. |

#### `ErrorCode`

Predefined error codes for common JSON-RPC and ACP-specific errors.

Union without a discriminating field; select by shape.

| Tag | Payload type | Meaning |
|---|---|---|
| `-32700` | `-32700` | **Parse error**: Invalid JSON was received by the server. An error occurred on the server while parsing the JSON text. |
| `-32600` | `-32600` | **Invalid request**: The JSON sent is not a valid Request object. |
| `-32601` | `-32601` | **Method not found**: The method does not exist or is not available. |
| `-32602` | `-32602` | **Invalid params**: Invalid method parameter(s). |
| `-32603` | `-32603` | **Internal error**: Internal JSON-RPC error. |
| `-32800` | `-32800` | **Request cancelled**: Execution of the method was aborted either due to a cancellation request from the caller or because of resource constraints or shutdown. |
| `-32000` | `-32000` | **Authentication required**: Authentication is required before this operation can be performed. |
| `-32002` | `-32002` | **Resource not found**: A given resource, such as a session or file, was not found. |
| (no tag: Other) | integer (int32) | Other undefined error code. |

#### `FileSystemCapabilities`

File system capabilities that a client may support.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `readTextFile` | boolean | optional, default false, lenient | Whether the Client supports `fs/read_text_file` requests. |
| `writeTextFile` | boolean | optional, default false, lenient | Whether the Client supports `fs/write_text_file` requests. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `HttpHeader`

An HTTP header to set when making requests to the MCP server.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `name` | string | required | The name of the HTTP header. |
| `value` | string | required | The value to set for the HTTP header. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `ImageContent`

An image provided to or from an LLM.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `annotations` | `Annotations` | optional, nullable, lenient | Optional annotations that help clients decide how to display or route this content. |
| `data` | string | required | Base64-encoded media payload. |
| `mimeType` | string | required | MIME type describing the encoded media payload. |
| `uri` | string | optional, nullable, lenient | URI associated with this resource or media payload. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `Implementation`

Metadata about the implementation of the client or agent. Describes the name and version of an ACP implementation, with an optional title for UI representation.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `name` | string | required | Intended for programmatic or logical use, but can be used as a display name fallback if title isn't present. |
| `title` | string | optional, nullable, lenient | Intended for UI and end-user contexts and optimized to be human-readable and easily understood. |
| `version` | string | required | Version of the implementation. Can be displayed to the user or used for debugging or metrics purposes. (e.g. "1.0.0"). |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `IntegerPropertySchema`

Schema for integer properties in an elicitation form.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `title` | string | optional, nullable, lenient | Optional title for the property. |
| `description` | string | optional, nullable, lenient | Human-readable description. |
| `minimum` | integer (int64) | optional, nullable | Minimum value (inclusive). |
| `maximum` | integer (int64) | optional, nullable | Maximum value (inclusive). |
| `default` | integer (int64) | optional, nullable, lenient | Default value. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `LogoutCapabilities`

Logout capabilities supported by the agent.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `McpCapabilities`

MCP capabilities supported by the agent

| Field | Type | Presence | Notes |
|---|---|---|---|
| `http` | boolean | optional, default false, lenient | Agent supports `http` MCP servers. |
| `sse` | boolean | optional, default false, lenient | Agent supports `sse` MCP servers. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `McpServer`

Configuration for connecting to an MCP (Model Context Protocol) server.

Union. Discriminator: `type`.

| Tag | Payload type | Meaning |
|---|---|---|
| `"http"` | `McpServerHttp` | HTTP transport configuration |
| `"sse"` | `McpServerSse` | SSE transport configuration |
| (no tag: stdio) | `McpServerStdio` | Stdio transport configuration |

#### `McpServerHttp`

HTTP transport configuration for MCP.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `name` | string | required | Human-readable name identifying this MCP server. |
| `url` | string | required | URL to the MCP server. |
| `headers` | array of `HttpHeader` | required, null-is-empty | HTTP headers to set when making requests to the MCP server. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `McpServerSse`

SSE transport configuration for MCP.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `name` | string | required | Human-readable name identifying this MCP server. |
| `url` | string | required | URL to the MCP server. |
| `headers` | array of `HttpHeader` | required, null-is-empty | HTTP headers to set when making requests to the MCP server. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `McpServerStdio`

Stdio transport configuration for MCP.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `name` | string | required | Human-readable name identifying this MCP server. |
| `command` | string | required | Absolute path to the MCP server executable. |
| `args` | array of string | required, null-is-empty | Command-line arguments to pass to the MCP server. |
| `env` | array of `EnvVariable` | required, null-is-empty | Environment variables to set when launching the MCP server. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `MessageId`

Unique identifier for a message within a session.

Type: string.

#### `MultiSelectItems`

Items for a multi-select (array) property schema.

Union. Discriminator: `type`.

| Tag | Payload type | Meaning |
|---|---|---|
| `"string"` | `StringMultiSelectItems` | Multi-select string items with plain string values. |
| (no tag: other) | fields: `type` string (required) | Custom or future typed multi-select items. |
| (no tag: titled) | `TitledMultiSelectItems` | Titled multi-select items with human-readable labels. |

#### `MultiSelectPropertySchema`

Schema for multi-select (array) properties in an elicitation form.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `title` | string | optional, nullable, lenient | Optional title for the property. |
| `description` | string | optional, nullable, lenient | Human-readable description. |
| `minItems` | integer (uint64, min 0) | optional, nullable | Minimum number of items to select. |
| `maxItems` | integer (uint64, min 0) | optional, nullable | Maximum number of items to select. |
| `items` | `MultiSelectItems` | required | The items definition describing allowed values. |
| `default` | array of string | optional, nullable, lenient, skip-invalid-items | Default selected values. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `Notice`

Fire-and-forget information for the user.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `severity` | `NoticeSeverity` | required | Presentation severity hint. |
| `title` | string | required | Required non-empty plain-text title that can stand alone. |
| `description` | string | optional, nullable, lenient | Optional plain-text detail or guidance. |
| `_meta` | object | optional, nullable, lenient | Metadata scoped to this notice. |

#### `NoticeCapabilities`

Client support for presenting live notices to the user.

#### `NoticeSeverity`

Severity hint for a session notice.

Union without a discriminating field; select by shape.

| Tag | Payload type | Meaning |
|---|---|---|
| `"info"` | `"info"` | Informational notice. |
| `"warning"` | `"warning"` | Warning notice. |
| `"error"` | `"error"` | Error notice. |
| (no tag: other) | string | Custom or future notice severity. |

#### `NumberPropertySchema`

Schema for number (floating-point) properties in an elicitation form.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `title` | string | optional, nullable, lenient | Optional title for the property. |
| `description` | string | optional, nullable, lenient | Human-readable description. |
| `minimum` | number | optional, nullable | Minimum value (inclusive). |
| `maximum` | number | optional, nullable | Maximum value (inclusive). |
| `default` | number | optional, nullable, lenient | Default value. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `PermissionOptionId`

Unique identifier for a permission option.

Type: string.

#### `Plan`

An execution plan for accomplishing complex tasks.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `entries` | array of `PlanEntry` | required, lenient, skip-invalid-items | The list of tasks to be accomplished. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `PlanEntry`

A single entry in the execution plan.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `content` | string | required | Human-readable description of what this task aims to accomplish. |
| `priority` | `PlanEntryPriority` | required | The relative importance of this task. Used to indicate which tasks are most critical to the overall goal. |
| `status` | `PlanEntryStatus` | required | Current execution status of this task. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `PlanEntryPriority`

Priority levels for plan entries.

| Value | Meaning |
|---|---|
| `"high"` | High priority task - critical to the overall goal. |
| `"medium"` | Medium priority task - important but not critical. |
| `"low"` | Low priority task - nice to have but not essential. |

#### `PlanEntryStatus`

Status of a plan entry in the execution flow.

| Value | Meaning |
|---|---|
| `"pending"` | The task has not started yet. |
| `"in_progress"` | The task is currently being worked on. |
| `"completed"` | The task has been successfully completed. |

#### `PromptCapabilities`

Prompt capabilities supported by the agent in `session/prompt` requests.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `image` | boolean | optional, default false, lenient | Agent supports `image` content blocks. |
| `audio` | boolean | optional, default false, lenient | Agent supports `audio` content blocks. |
| `embeddedContext` | boolean | optional, default false, lenient | Agent supports embedded context in `session/prompt` requests. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `ProtocolVersion`

Protocol version identifier.

Type: integer (uint16, min 0).

#### `RequestId`

JSON RPC Request Id

Union without a discriminating field; select by shape.

| Tag | Payload type | Meaning |
|---|---|---|
| `null` | | null value |
| (no tag: Number) | integer (int64) | A numeric JSON-RPC request id. |
| (no tag: Str) | string | A string JSON-RPC request id. |

#### `ResourceLink`

A resource that the server is capable of reading, included in a prompt or tool call result.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `annotations` | `Annotations` | optional, nullable, lenient | Optional annotations that help clients decide how to display or route this content. |
| `description` | string | optional, nullable, lenient | Optional human-readable details shown with this protocol object. |
| `mimeType` | string | optional, nullable, lenient | MIME type describing the encoded media payload. |
| `name` | string | required | Human-readable name shown for this protocol object. |
| `size` | integer (int64) | optional, nullable, lenient | Optional size of the linked resource in bytes, if known. |
| `title` | string | optional, nullable, lenient | Optional display title for end-user UI. |
| `uri` | string | required | URI associated with this resource or media payload. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `Role`

The sender or recipient of messages and data in a conversation.

| Value | Meaning |
|---|---|
| `"assistant"` | The assistant side of a conversation. |
| `"user"` | The user side of a conversation. |

#### `SessionAdditionalDirectoriesCapabilities`

Capabilities for additional session directories support.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `SessionCapabilities`

Session capabilities supported by the agent.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `list` | `SessionListCapabilities` | optional, nullable, lenient | Whether the agent supports `session/list`. |
| `delete` | `SessionDeleteCapabilities` | optional, nullable, lenient | Whether the agent supports `session/delete`. |
| `additionalDirectories` | `SessionAdditionalDirectoriesCapabilities` | optional, nullable, lenient | Whether the agent supports `additionalDirectories` on supported session lifecycle requests. |
| `systemPrompt` | `SessionSystemPromptCapabilities` | optional, nullable, lenient | Whether the agent supports `systemPrompt` on session lifecycle requests. |
| `resume` | `SessionResumeCapabilities` | optional, nullable, lenient | Whether the agent supports `session/resume`. |
| `close` | `SessionCloseCapabilities` | optional, nullable, lenient | Whether the agent supports `session/close`. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `SessionCloseCapabilities`

Capabilities for the `session/close` method.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `SessionConfigBoolean`

A boolean on/off toggle session configuration option payload.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `currentValue` | boolean | required | The current value of the boolean option. |

#### `SessionConfigGroupId`

Unique identifier for a session configuration option value group.

Type: string.

#### `SessionConfigId`

Unique identifier for a session configuration option.

Type: string.

#### `SessionConfigOption`

A session configuration option selector and its current state.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `id` | `SessionConfigId` | required | Unique identifier for the configuration option. |
| `name` | string | required | Human-readable label for the option. |
| `description` | string | optional, nullable, lenient | Optional description for the Client to display to the user. |
| `category` | `SessionConfigOptionCategory` | optional, nullable, lenient | Optional semantic category for this option (UX only). |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

Union. Discriminator: `type`.

| Tag | Payload type | Meaning |
|---|---|---|
| `"select"` | `SessionConfigSelect` | Single-value selector (dropdown). |
| `"boolean"` | `SessionConfigBoolean` | Boolean on/off toggle. |

#### `SessionConfigOptionCategory`

Semantic category for a session configuration option.

Union without a discriminating field; select by shape.

| Tag | Payload type | Meaning |
|---|---|---|
| `"mode"` | `"mode"` | Session mode selector. |
| `"model"` | `"model"` | Model selector. |
| `"model_config"` | `"model_config"` | Model-related configuration parameter. |
| `"thought_level"` | `"thought_level"` | Thought/reasoning level selector. |
| (no tag: other) | string | Unknown / uncategorized selector. |

#### `SessionConfigOptionsCapabilities`

Session configuration option capabilities supported by the client.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `boolean` | `BooleanConfigOptionCapabilities` | optional, nullable, lenient | Whether the client supports boolean session configuration options. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `SessionConfigSelect`

A single-value selector (dropdown) session configuration option payload.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `currentValue` | `SessionConfigValueId` | required | The currently selected value. |
| `options` | `SessionConfigSelectOptions` | required | The set of selectable options. |

#### `SessionConfigSelectGroup`

A group of possible values for a session configuration option.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `group` | `SessionConfigGroupId` | required | Unique identifier for this group. |
| `name` | string | required | Human-readable label for this group. |
| `options` | array of `SessionConfigSelectOption` | required, lenient, skip-invalid-items | The set of option values in this group. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `SessionConfigSelectOption`

A possible value for a session configuration option.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `value` | `SessionConfigValueId` | required | Unique identifier for this option value. |
| `name` | string | required | Human-readable label for this option value. |
| `description` | string | optional, nullable, lenient | Optional description for this option value. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `SessionConfigSelectOptions`

Possible values for a session configuration option.

Union without a discriminating field; select by shape.

| Tag | Payload type | Meaning |
|---|---|---|
| (no tag: Ungrouped) | array of `SessionConfigSelectOption` | A flat list of options with no grouping. |
| (no tag: Grouped) | array of `SessionConfigSelectGroup` | A list of options grouped under headers. |

#### `SessionConfigValueId`

Unique identifier for a session configuration option value.

Type: string.

#### `SessionDeleteCapabilities`

Capabilities for the `session/delete` method.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `SessionId`

A unique identifier for a conversation session between a client and agent.

Type: string.

#### `SessionInfo`

Information about a session returned by session/list

| Field | Type | Presence | Notes |
|---|---|---|---|
| `sessionId` | `SessionId` | required | Unique identifier for the session |
| `cwd` | string | required | The working directory for this session. Must be an absolute path. |
| `additionalDirectories` | array of string | optional, lenient, skip-invalid-items | Additional workspace roots reported for this session. Each path must be absolute. |
| `title` | string | optional, nullable, lenient | Human-readable title for the session |
| `updatedAt` | string | optional, nullable, lenient | ISO 8601 timestamp of last activity |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `SessionInfoUpdate`

Update to session metadata. All fields are optional to support partial updates.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `title` | string | optional, nullable, lenient | Human-readable title for the session. Set to null to clear. |
| `updatedAt` | string | optional, nullable, lenient | ISO 8601 timestamp of last activity. Set to null to clear. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `SessionListCapabilities`

Capabilities for the `session/list` method.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `SessionMode`

A mode the agent can operate in.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `id` | `SessionModeId` | required | Stable identifier used to refer to this protocol object in later messages. |
| `name` | string | required | Human-readable name shown for this protocol object. |
| `description` | string | optional, nullable, lenient | Optional human-readable details shown with this protocol object. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `SessionModeId`

Unique identifier for a Session Mode.

Type: string.

#### `SessionModeState`

The set of modes and the one currently active.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `currentModeId` | `SessionModeId` | required | The current mode the Agent is in. |
| `availableModes` | array of `SessionMode` | required, lenient, skip-invalid-items | The set of modes that the Agent can operate in |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `SessionResumeCapabilities`

Capabilities for the `session/resume` method.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `SessionSystemPromptCapabilities`

Capabilities for client-provided system prompts.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `mode` | `SessionSystemPromptModeCapabilities` | optional, nullable, lenient | Delivery modes the agent supports in addition to `append`. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `SessionSystemPromptModeCapabilities`

System prompt delivery modes the agent supports in addition to `append`.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `override` | `SessionSystemPromptOverrideCapabilities` | optional, nullable, lenient | Whether the agent supports `override` mode. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `SessionSystemPromptOverrideCapabilities`

Capabilities for the `override` system prompt mode.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `StopReason`

Reasons why an agent stops processing a prompt turn.

| Value | Meaning |
|---|---|
| `"end_turn"` | The turn ended successfully. |
| `"max_tokens"` | The turn ended because the agent reached the maximum number of tokens. |
| `"max_turn_requests"` | The turn ended because the agent reached the maximum number of allowed agent requests between user turns. |
| `"refusal"` | The turn ended because the agent refused to continue. The user prompt and everything that comes after it won't be included in the next prompt, so this should be reflected in the UI. |
| `"cancelled"` | The turn was cancelled by the client via `session/cancel`. |

#### `StringFormat`

String format types for string properties in elicitation schemas.

| Value | Meaning |
|---|---|
| `"email"` | Email address format. |
| `"uri"` | URI format. |
| `"date"` | Date format (YYYY-MM-DD). |
| `"date-time"` | Date-time format (ISO 8601). |

#### `StringMultiSelectItems`

String item schema for multi-select enum properties.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `enum` | array of string | required | Allowed enum values. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `StringPropertySchema`

Schema for string properties in an elicitation form.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `title` | string | optional, nullable, lenient | Optional title for the property. |
| `description` | string | optional, nullable, lenient | Human-readable description. |
| `minLength` | integer (uint32, min 0) | optional, nullable | Minimum string length. |
| `maxLength` | integer (uint32, min 0) | optional, nullable | Maximum string length. |
| `pattern` | string | optional, nullable | Pattern the string must match. |
| `format` | `StringFormat` | optional, nullable | String format. |
| `default` | string | optional, nullable, lenient | Default value. |
| `enum` | array of string | optional, nullable | Enum values for untitled single-select enums. Optional. Omitted and `null` are equivalent and mean no untitled single-select choices are declared by `enum`. |
| `oneOf` | array of `EnumOption` | optional, nullable | Titled enum options for titled single-select enums. Optional. Omitted and `null` are equivalent and mean no titled single-select choices are declared by `oneOf`. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `SystemPrompt`

Client-provided system-level instructions for a session.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `mode` | `SystemPromptMode` | required | How the Agent combines `content` with its own instructions. |
| `content` | array of `ContentBlock` | required | The system prompt content. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `SystemPromptMode`

How the Agent combines a client-provided system prompt with its own instructions.

Union without a discriminating field; select by shape.

| Tag | Payload type | Meaning |
|---|---|---|
| `"append"` | `"append"` | Add the content to the Agent's own instructions rather than replacing them. |
| `"override"` | `"override"` | Replace the Agent's built-in default instructions with the content. |
| (no tag: other) | string | Custom or future system prompt mode. |

#### `Terminal`

Embed a terminal created with `terminal/create` by its id.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `terminalId` | `TerminalId` | required | Identifier of the terminal instance to embed in the content stream. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `TerminalId`

Typed identifier used for terminal values on the wire.

Type: string.

#### `TextContent`

Text provided to or from an LLM.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `annotations` | `Annotations` | optional, nullable, lenient | Optional annotations that help clients decide how to display or route this content. |
| `text` | string | required | Text payload carried by this content block. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `TextResourceContents`

Text-based resource contents.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `mimeType` | string | optional, nullable, lenient | MIME type describing the encoded media payload. |
| `text` | string | required | Text payload carried by this content block. |
| `uri` | string | required | URI associated with this resource or media payload. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `TitledMultiSelectItems`

Items definition for titled multi-select enum properties.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `anyOf` | array of `EnumOption` | required | Titled enum options. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `ToolCall`

Represents a tool call that the language model has requested.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `toolCallId` | `ToolCallId` | required | Unique identifier for this tool call within the session. |
| `title` | string | required | Human-readable title describing what the tool is doing. |
| `name` | string | optional, nullable, lenient | Programmatic name of the tool being invoked. |
| `kind` | `ToolKind` | optional, lenient | The category of tool being invoked. Helps clients choose appropriate icons and UI treatment. |
| `status` | `ToolCallStatus` | optional, lenient | Current execution status of the tool call. |
| `content` | array of `ToolCallContent` | optional, lenient, skip-invalid-items | Content produced by the tool call. |
| `locations` | array of `ToolCallLocation` | optional, lenient, skip-invalid-items | File locations affected by this tool call. Enables "follow-along" features in clients. |
| `rawInput` | any JSON | optional, lenient | Raw input parameters sent to the tool. |
| `rawOutput` | any JSON | optional, lenient | Raw output returned by the tool. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `ToolCallContent`

Content produced by a tool call.

Union. Discriminator: `type`.

| Tag | Payload type | Meaning |
|---|---|---|
| `"content"` | `Content` | Standard content block (text, images, resources). |
| `"diff"` | `Diff` | File modification shown as a diff. |
| `"terminal"` | `Terminal` | Embed a terminal created with `terminal/create` by its id. |

#### `ToolCallId`

Unique identifier for a tool call within a session.

Type: string.

#### `ToolCallLocation`

A file location being accessed or modified by a tool.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `path` | string | required | The absolute file path being accessed or modified. |
| `line` | integer (uint32, min 0) | optional, nullable, lenient | Optional 1-based line number within the file. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `ToolCallStatus`

Execution status of a tool call.

| Value | Meaning |
|---|---|
| `"pending"` | The tool call hasn't started running yet because the input is either streaming or we're awaiting approval. |
| `"in_progress"` | The tool call is currently running. |
| `"completed"` | The tool call completed successfully. |
| `"failed"` | The tool call failed with an error. |

#### `ToolCallUpdate`

An update to an existing tool call.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `toolCallId` | `ToolCallId` | required | The ID of the tool call being updated. |
| `kind` | `ToolKind` | optional, nullable, lenient | Update the tool kind. |
| `status` | `ToolCallStatus` | optional, nullable, lenient | Update the execution status. |
| `title` | string | optional, nullable, lenient | Update the human-readable title. |
| `name` | string | optional, nullable, lenient | Update the programmatic name of the tool being invoked. |
| `content` | array of `ToolCallContent` | optional, nullable, lenient, skip-invalid-items | Replace the content collection. |
| `locations` | array of `ToolCallLocation` | optional, nullable, lenient, skip-invalid-items | Replace the locations collection. |
| `rawInput` | any JSON | optional, lenient | Update the raw input. |
| `rawOutput` | any JSON | optional, lenient | Update the raw output. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `ToolKind`

Categories of tools that can be invoked.

| Value | Meaning |
|---|---|
| `"read"` | Reading files or data. |
| `"edit"` | Modifying files or content. |
| `"delete"` | Removing files or data. |
| `"move"` | Moving or renaming files. |
| `"search"` | Searching for information. |
| `"execute"` | Running commands or code. |
| `"think"` | Internal reasoning or planning. |
| `"fetch"` | Retrieving external data. |
| `"switch_mode"` | Switching the current session mode. |
| `"other"` | Other tool types (default). |

#### `UnstructuredCommandInput`

All text that was typed after the command name is provided as input.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `hint` | string | required | A hint to display when the input hasn't been provided yet |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `UsageUpdate`

Context window and cost update for a session.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `used` | integer (uint64, min 0) | required | Tokens currently in context. |
| `size` | integer (uint64, min 0) | required | Total context window size in tokens. |
| `cost` | `Cost` | optional, nullable, lenient | Cumulative session cost (optional). |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |


### 4.3 Unstable-only types

From `USCHEMA`, for the methods in section 3.5. Not needed for wire compatibility with schema 1.31.

#### `ArchiveSessionRequest`

Unstable. Request parameters for archiving a session.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `sessionId` | `SessionId` | required | The ID of the session to archive. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `ArchiveSessionResponse`

Unstable. Response from archiving a session.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `AuthAccount`

Unstable. An account or credential the agent has configured, such as a signed-in user account or an API key.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `label` | string | required | Human-readable name for the account, suitable for display on its own, for example `Claude Max`, `OpenAI API key`, or `Vertex AI`. |
| `description` | string | optional, nullable, lenient | Short text shown with the label, such as the credential source, for example `API key helper`. MUST NOT contain credentials. |
| `active` | boolean | optional, nullable, lenient | Whether the agent currently uses this account by default. |
| `name` | string | optional, nullable, lenient | Display name of the user, such as a username or full name. |
| `email` | string | optional, nullable, lenient | Email address of the user. |
| `organization` | string | optional, nullable, lenient | Display name of the organization, team, or workspace the account is using. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `AuthState`

Unstable. The agent's overall authentication state.

Union without a discriminating field; select by shape.

| Tag | Payload type | Meaning |
|---|---|---|
| `"authenticated"` | `"authenticated"` | Credentials are configured. This does not guarantee that they are valid. |
| `"unauthenticated"` | `"unauthenticated"` | The user needs to sign in. This includes credentials that are missing, expired, or known to be invalid. |
| `"not_required"` | `"not_required"` | No authentication is needed, for example because the agent uses a local model. |
| `"unknown"` | `"unknown"` | The agent cannot currently determine the state. |
| (no tag: other) | string | Custom or future authentication state. |

#### `AuthStatusCapabilities`

Unstable. Auth status capabilities supported by the agent.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `AuthStatusRequest`

Unstable. Request parameters for the `auth/status` method.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `AuthStatusResponse`

Unstable. Response to the `auth/status` method.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `state` | `AuthState` | required | Whether the agent can start sessions without the user signing in first. |
| `accounts` | array of `AuthAccount` | optional, lenient, skip-invalid-items | The accounts the agent has configured, for display. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `AuthStatusUpdateNotification`

Unstable. Notification sent by the agent when its authentication status changes.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `state` | `AuthState` | required | Whether the agent can start sessions without the user signing in first. |
| `accounts` | array of `AuthAccount` | optional, lenient, skip-invalid-items | The accounts the agent has configured, for display. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `DisableProviderRequest`

Unstable. Request parameters for `providers/disable`.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `providerId` | `ProviderId` | required | Provider ID to disable. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `DisableProviderResponse`

Unstable. Response to `providers/disable`.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `ErrorStopReason`

Unstable. Details of a failure that ended a child's foreground work.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `error` | `Error` | optional, nullable, lenient | The failure, as a JSON-RPC error object. |

#### `ForkSessionRequest`

Unstable. Request parameters for forking an existing session.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `sessionId` | `SessionId` | required | The ID of the session to fork. |
| `cwd` | string | required | The working directory for this session. Must be an absolute path. |
| `additionalDirectories` | array of string | optional, null-is-empty | Additional workspace roots to activate for this session. Each path must be absolute. |
| `mcpServers` | array of `McpServer` | optional, null-is-empty | List of MCP servers to connect to for this session. |
| `systemPrompt` | `SystemPrompt` | optional, nullable | System-level instructions for the forked session. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `ForkSessionResponse`

Unstable. Response from forking an existing session.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `sessionId` | `SessionId` | required | Unique identifier for the newly created forked session. |
| `modes` | `SessionModeState` | optional, nullable, lenient | Initial mode state if supported by the Agent |
| `configOptions` | array of `SessionConfigOption` | optional, nullable, lenient, skip-invalid-items | Initial session configuration options if supported by the Agent. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `IdleStateUpdate`

The child is ready to process another prompt.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `usage` | `Usage` | optional, nullable, lenient | Unstable. Optional. Omitted or `null` means not reported. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |
| `stopReason` | string | optional, nullable, lenient | Why foreground work stopped. The value selects one of this type's variants, which may add fields of their own. |

Union. Discriminator: `stopReason`.

| Tag | Payload type | Meaning |
|---|---|---|
| `"end_turn"` | inline | The work ended successfully. |
| `"max_tokens"` | inline | The work ended because the agent reached the maximum number of tokens. |
| `"max_turn_requests"` | inline | The work ended because the agent reached the maximum number of allowed agent requests. |
| `"refusal"` | inline | The work ended because the agent refused to continue. |
| `"cancelled"` | inline | The work was cancelled. |
| `"error"` | `ErrorStopReason` | The work ended because something failed. |
| (no tag: other) | fields: `stopReason` string (required) | Custom or future stop reason. |
| (no tag: none) | fields: `stopReason` null (optional) | No stop reason: `stopReason` is omitted or `null`. |

#### `InitialSessionConfigOption`

Unstable. An initial value for a config option, sent on session setup requests.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `configId` | `SessionConfigId` | required | The ID of the configuration option to set. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

Union. Discriminator: `type`.

| Tag | Payload type | Meaning |
|---|---|---|
| `"boolean"` | fields: `value` boolean (required) | A boolean value (`type: "boolean"`). |
| (no tag: value_id) | fields: `value` `SessionConfigValueId` (required) | A `SessionConfigValueId` string value. |

#### `InitializeProxyRequest`

Unstable. Request parameters for `proxy/initialize`.

Also includes every field of `InitializeRequest`.

#### `InitializeProxyResponse`

Unstable. Response to `proxy/initialize`.

Also includes every field of `InitializeResponse`.

#### `ListProvidersRequest`

Unstable. Request parameters for `providers/list`.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `ListProvidersResponse`

Unstable. Response to `providers/list`.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `providers` | array of `ProviderInfo` | required | Configurable providers with current routing info suitable for UI display. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `LlmProtocol`

Unstable. Well-known API protocol identifiers for LLM providers.

Union without a discriminating field; select by shape.

| Tag | Payload type | Meaning |
|---|---|---|
| `"anthropic"` | `"anthropic"` | Anthropic API protocol. |
| `"openai"` | `"openai"` | OpenAI API protocol. |
| `"azure"` | `"azure"` | Azure OpenAI API protocol. |
| `"vertex"` | `"vertex"` | Google Vertex AI API protocol. |
| `"bedrock"` | `"bedrock"` | AWS Bedrock API protocol. |
| (no tag: other) | string | Unknown or custom protocol. |

#### `McpError`

Unstable. An inner MCP error, distinct from an outer ACP binding or runtime error.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `code` | integer (int32) | required | Inner MCP error code. Never an ACP error code. |
| `message` | string | required | Inner MCP error message. |
| `data` | any JSON | optional | Optional error data. Explicit null is retained. |

#### `McpRequestId`

Unstable. Identifies an inner MCP request active against a server on this ACP connection.

Type: string.

#### `McpServerAcp`

Unstable. ACP transport configuration for MCP.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `name` | string | required | Human-readable name identifying this MCP server. |
| `serverId` | `McpServerAcpId` | required | Unique identifier for this MCP server, generated by the component providing it. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `McpServerAcpId`

Unstable. Unique identifier for an MCP server using the ACP transport.

Type: string.

#### `MessageMcpNotification`

Unstable. Notification parameters for `mcp/message`.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `serverId` | `McpServerAcpId` | required | The declared ACP MCP server handling the associated request. |
| `requestId` | `McpRequestId` | required | The identifier of the active inner MCP request. |
| `method` | string | required | The inner MCP method name. |
| `params` | object | optional, nullable | Optional inner MCP params. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `MessageMcpRequest`

Unstable. Request parameters for `mcp/message`.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `serverId` | `McpServerAcpId` | required | The declared ACP MCP server receiving this request. |
| `requestId` | `McpRequestId` | required | The caller-generated identifier for the inner MCP request. |
| `method` | string | required | The inner MCP method name. |
| `params` | object | optional, nullable | Optional inner MCP params. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `MessageMcpResponse`

Unstable. The successful outer ACP `mcp/message` response carries exactly one inner MCP outcome: an opaque result (including JSON null), or an MCP error. Outer ACP errors are reserved for binding and runtime failures.

Union without a discriminating field; select by shape.

| Tag | Payload type | Meaning |
|---|---|---|
| (no tag: Result) | fields: `result` any JSON (required); `_meta` object (optional, nullable) | An opaque inner MCP result. |
| (no tag: Error) | fields: `error` `McpError` (required); `_meta` object (optional, nullable) | A structured inner MCP error. |

#### `PlanCapabilities`

Unstable. Capabilities for receiving `plan_update` and `plan_removed` session updates.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `PlanFile`

Unstable. A plan represented by a file URI.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `planId` | `PlanId` | required | The plan ID to update. |
| `uri` | string | required | The URI of the file containing the plan. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `PlanId`

Unstable. Unique identifier for a plan within a session.

Type: string.

#### `PlanItems`

Unstable. A plan represented as structured entries.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `planId` | `PlanId` | required | The plan ID to update. |
| `entries` | array of `PlanEntry` | required, lenient, skip-invalid-items | The list of tasks to be accomplished. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `PlanMarkdown`

Unstable. A plan represented as raw markdown content.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `planId` | `PlanId` | required | The plan ID to update. |
| `content` | string | required | Markdown content for the plan. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `PlanRemoved`

Unstable. Removal notice for a plan identified by ID.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `planId` | `PlanId` | required | The plan ID to remove. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `PlanUpdate`

Unstable. A content update for a plan identified by ID.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `plan` | `PlanUpdateContent` | required | The updated plan content. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `PlanUpdateContent`

Unstable. Updated content for a plan.

Union. Discriminator: `type`.

| Tag | Payload type | Meaning |
|---|---|---|
| `"items"` | `PlanItems` | Structured plan entries. |
| `"file"` | `PlanFile` | A URI pointing to a file containing the plan. |
| `"markdown"` | `PlanMarkdown` | Raw markdown content for the plan. |

#### `ProviderCurrentConfig`

Unstable. Current effective non-secret routing configuration for a provider.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `apiType` | `LlmProtocol` | required | Protocol currently used by this provider. |
| `baseUrl` | string | required | Base URL currently used by this provider. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `ProviderId`

Unstable. Unique identifier for a configurable LLM provider.

Type: string.

#### `ProviderInfo`

Unstable. Information about a configurable LLM provider.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `providerId` | `ProviderId` | required | Provider identifier, for example "main" or "openai". |
| `supported` | array of `LlmProtocol` | required, lenient, skip-invalid-items | Supported protocol types for this provider. |
| `required` | boolean | required | Whether this provider is mandatory and cannot be disabled via `providers/disable`. If true, clients must not call `providers/disable` for this provider ID. |
| `current` | `ProviderCurrentConfig` | optional, nullable | Current effective non-secret routing config. Null or omitted means provider is disabled. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `ProvidersCapabilities`

Unstable. Provider configuration capabilities supported by the agent.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `ProxyNotification`

A JSON-RPC notification object.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `method` | string | required | The notification method name. |
| `params` | `ProxySuccessorNotification` | optional, nullable | Method-specific notification parameters. |

#### `ProxyRequest`

A JSON-RPC request object.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `id` | `RequestId` | required | The request id used to correlate the matching response. |
| `method` | string | required | The method name to invoke. |
| `params` | `InitializeProxyRequest` \| `ProxySuccessorRequest` | optional, nullable | Method-specific request parameters. |

#### `ProxyResponse`

A JSON-RPC response object.

Union without a discriminating field; select by shape.

| Tag | Payload type | Meaning |
|---|---|---|
| (no tag: Result) | fields: `id` `RequestId` (required); `result` `InitializeProxyResponse` \| `ProxySuccessorResponse` (required) | A successful JSON-RPC response. |
| (no tag: Error) | fields: `id` `RequestId` (required); `error` `Error` (required) | A failed JSON-RPC response. |

#### `ProxySuccessorNotification`

Unstable. Parameters of a `proxy/successor` notification.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `method` | string | required | Method name of the wrapped notification. |
| `params` | any JSON | optional | Params of the wrapped notification, forwarded unchanged. |
| `_meta` | object | optional, nullable, lenient | Metadata for the `proxy/successor` envelope itself, separate from the wrapped message's `_meta`. It is hop-local: the conductor does not copy it into the message it unwraps. |

#### `ProxySuccessorRequest`

Unstable. Parameters of a `proxy/successor` request.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `method` | string | required | Method name of the wrapped request. |
| `params` | any JSON | optional | Params of the wrapped request, forwarded unchanged. |
| `_meta` | object | optional, nullable, lenient | Metadata for the `proxy/successor` envelope itself, separate from the wrapped message's `_meta`. It is hop-local: the conductor does not copy it into the message it unwraps. |

#### `ProxySuccessorResponse`

Unstable. Result of a `proxy/successor` request: the wrapped request's result, forwarded unchanged.

#### `RequiresActionStateUpdate`

Foreground work is blocked on user action.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `RunningStateUpdate`

Foreground work is in progress.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `SessionArchiveCapabilities`

Unstable. Capabilities for `session/archive` and `session/unarchive`.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `SessionArchiveFilter`

Unstable. Which sessions `session/list` returns based on their archive state.

Union without a discriminating field; select by shape.

| Tag | Payload type | Meaning |
|---|---|---|
| `"exclude"` | `"exclude"` | Only sessions that are not archived. This is the default. |
| `"include"` | `"include"` | Both archived sessions and sessions that are not archived. |
| `"only"` | `"only"` | Only archived sessions. |
| (no tag: other) | string | Custom or future archive filter. |

#### `SessionCancelCapabilities`

Unstable. Capability to cancel work in a subagent session without ending that session.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `SessionForkCapabilities`

Unstable. Capabilities for the `session/fork` method.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `SessionMessage`

Unstable. An upsert for an inter-session message.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `messageId` | `MessageId` | required | Identifier of this message within the enclosing session's transcript. |
| `senderSessionId` | `SessionId` | optional, nullable, lenient | The sending session. |
| `recipientSessionId` | `SessionId` | optional, nullable, lenient | The receiving session. |
| `senderMessageId` | `MessageId` | optional, nullable, lenient | On an incoming view, the `messageId` of the same message's outgoing view in the sender's transcript. |
| `recipientMessageId` | `MessageId` | optional, nullable, lenient | On an outgoing view, the `messageId` of the same message's incoming view in the recipient's transcript. |
| `content` | array of `ContentBlock` | optional, nullable, lenient, skip-invalid-items | Omitted leaves content unchanged. `null` or `[]` clears it. A non-empty array replaces all content. |
| `_meta` | object | optional, nullable, lenient | Omitted leaves metadata unchanged. `null` removes it. |

#### `SessionMessageChunk`

Unstable. A streamed content block of an inter-session message.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `messageId` | `MessageId` | required | Identifier of this message within the enclosing session's transcript. |
| `content` | `ContentBlock` | required | A single content block appended to the message. |
| `_meta` | object | optional, nullable, lenient | Optional and nullable chunk-scoped metadata. Omitted or `null` means none. |

#### `SessionOptionsCapabilities`

Unstable. Capabilities for the `session/options` method.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `SessionOptionsRequest`

Unstable. Request parameters for `session/options`, which returns the config options a session would start with, without creating or resuming a session.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `cwd` | string | required | The working directory to resolve options for. Must be an absolute path. |
| `additionalDirectories` | array of string | optional, null-is-empty | Additional workspace roots to resolve options for. Each path must be absolute. |
| `sessionId` | `SessionId` | optional, nullable | The session to resolve options for. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `SessionOptionsResponse`

Unstable. Response from `session/options`.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `modes` | `SessionModeState` | optional, nullable, lenient | The mode state the session would start with, if the Agent supports modes. |
| `configOptions` | array of `SessionConfigOption` | optional, nullable, lenient, skip-invalid-items | The config options the session would start with, with the same rules as on `NewSessionResponse`. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `SessionReference`

Unstable. A display-only reference to another session that this tool call operates on, such as a subagent it created, delegated to, or is waiting on.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `sessionId` | `SessionId` | required | The referenced session. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `SessionStatus`

Unstable. Whether the Agent has a session in memory, as reported by `session/status`.

Union without a discriminating field; select by shape.

| Tag | Payload type | Meaning |
|---|---|---|
| `"open"` | `"open"` | The Agent has the session in memory, for any connection. |
| `"saved"` | `"saved"` | The Agent knows the session and can resume it, but does not have it in memory. |
| (no tag: other) | string | Custom or future session status. |

#### `SessionStatusCapabilities`

Unstable. Capabilities for the `session/status` method.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `SessionStatusRequest`

Unstable. Request parameters for checking the status of a session.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `sessionId` | `SessionId` | required | The ID of the session to check. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `SessionStatusResponse`

Unstable. Response from checking the status of a session.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `status` | `SessionStatus` | required | Whether the Agent has the session in memory. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `SessionTitleCapabilities`

Unstable. Capabilities for Client-set session titles.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `SetProviderRequest`

Unstable. Request parameters for `providers/set`.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `providerId` | `ProviderId` | required | Provider ID to configure. |
| `apiType` | `LlmProtocol` | required | Protocol type for this provider. |
| `baseUrl` | string | required | Base URL for requests sent through this provider. |
| `headers` | object map of string to string | optional | Full headers map for this provider. May include authorization, routing, or other integration-specific headers. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `SetProviderResponse`

Unstable. Response to `providers/set`.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `SetSessionTitleRequest`

Unstable. Request parameters for setting the title of a session.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `sessionId` | `SessionId` | required | The ID of the session to retitle. |
| `title` | string | required | The new title for the session. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `SetSessionTitleResponse`

Unstable. Response from setting the title of a session.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `title` | string | required | The title the Agent stored. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `StateUpdate`

Unstable. Current foreground-work state of a reusable child session.

Union. Discriminator: `state`.

| Tag | Payload type | Meaning |
|---|---|---|
| `"running"` | `RunningStateUpdate` | Foreground work is in progress. |
| `"idle"` | `IdleStateUpdate` | The child is ready to process another prompt. |
| `"requires_action"` | `RequiresActionStateUpdate` | Foreground work is blocked on user action. |
| `"unknown"` | `UnknownStateUpdate` | The Agent cannot currently determine foreground activity. |
| (no tag: other) | fields: `state` string (required) | Custom or future state. |

#### `SubagentCapabilities`

Unstable. Capability marker for exposing reusable child sessions as restricted ACP sessions.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `SubagentSessionCapabilities`

Unstable. Client-initiated session mutations permitted for a specific subagent session.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `cancel` | `SessionCancelCapabilities` | optional, nullable, lenient | Permits the client to cancel this child's current work without ending the session. Omitted or `null` means unsupported. An object (including `{}`) means supported. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `SubagentUpdate`

Unstable. Notification that the enclosing parent session created and owns a child session.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `sessionId` | `SessionId` | required | The opaque session ID identifying the child in all ACP messages. |
| `title` | string | optional, nullable, lenient | The parent's human-readable display title for this child. It need not be unique. |
| `description` | string | optional, nullable, lenient | The parent's human-readable description of the child's role or purpose. |
| `capabilities` | `SubagentSessionCapabilities` | optional, nullable, lenient | Client-initiated session mutations permitted for this subagent session. |
| `state` | `StateUpdate` | optional, nullable, lenient | Current state snapshot for the child session. |
| `cwd` | string | optional, nullable | The child's working directory. Must be an absolute path. |
| `additionalDirectories` | array of string | optional, nullable | Additional workspace roots for the child. Each path must be absolute. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `UnarchiveSessionRequest`

Unstable. Request parameters for unarchiving a session.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `sessionId` | `SessionId` | required | The ID of the session to unarchive. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `UnarchiveSessionResponse`

Unstable. Response from unarchiving a session.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `UnknownStateUpdate`

Unstable. The Agent cannot currently determine foreground activity.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |

#### `Usage`

Unstable. Token usage information for a prompt turn.

| Field | Type | Presence | Notes |
|---|---|---|---|
| `totalTokens` | integer (uint64, min 0) | required | Sum of all token types across session. |
| `inputTokens` | integer (uint64, min 0) | required | Total input tokens across all turns. |
| `outputTokens` | integer (uint64, min 0) | required | Total output tokens across all turns. |
| `thoughtTokens` | integer (uint64, min 0) | optional, nullable, lenient | Total thought/reasoning tokens |
| `cachedReadTokens` | integer (uint64, min 0) | optional, nullable, lenient | Total cache read tokens. |
| `cachedWriteTokens` | integer (uint64, min 0) | optional, nullable, lenient | Total cache write tokens. |
| `_meta` | object | optional, nullable, lenient | Extension metadata. See the `_meta` convention. |


---

## 5. Lifecycle and ordering rules

### 5.1 Required order

1. Start the agent process; connect its stdin and stdout. Treat stderr as logs.
2. Send `initialize` with `protocolVersion: 1`, the client's capabilities and `clientInfo`. Nothing else may be sent first; agents **SHOULD** reject other requests before it with `-32600` (`error.mdx:63-65`).
3. Check the returned `protocolVersion` (5.3). Read `agentCapabilities` and `authMethods`.
4. If `session/new` later fails with `-32000`, call `authenticate` with one of the `agent`-type methods, then retry.
5. Open a session: `session/new`, or `session/load` if `loadSession` is true, or `session/resume` if `sessionCapabilities.resume` is present. Many sessions may be open on one connection; each request names its `sessionId`.
6. Loop: `session/prompt`; handle `session/update` notifications and agent requests until the prompt response arrives with a `stopReason`. Then prompt again.
7. Optionally `session/set_mode`, `session/set_config_option` between or during turns.
8. End: `session/close` if offered, then close stdin and terminate the process (`transports.mdx:37`).

### 5.2 Capability negotiation

"All capabilities included in the `initialize` request are **OPTIONAL** ... Clients and Agents **MUST** treat all capabilities omitted in the `initialize` request as **UNSUPPORTED**." (`initialization.mdx:105-110`). Object-valued capabilities follow one rule: omitted or `null` means unsupported, `{}` means supported. Boolean capabilities default to `false`.

Client capabilities and what each allows the agent to do:

| Client capability | Agent may |
|---|---|
| `fs.readTextFile` | call `fs/read_text_file` |
| `fs.writeTextFile` | call `fs/write_text_file` |
| `terminal` | call all `terminal/*` methods |
| `auth.terminal` | advertise `type: "terminal"` auth methods |
| `elicitation.form`, `elicitation.url` | call `elicitation/create` in that mode; send `elicitation/complete` for url mode |
| `session.configOptions.boolean` | include `type: "boolean"` config options |
| `session.compaction` | send `compaction_update` and `compaction_summary_chunk`, live and in replay |
| `session.notices` | send `notice` updates |

Agent capabilities and what each allows the client to do:

| Agent capability | Client may |
|---|---|
| `loadSession: true` | call `session/load` |
| `promptCapabilities.image`, `.audio`, `.embeddedContext` | include `image`, `audio`, `resource` blocks in a prompt; `text` and `resource_link` are always allowed |
| `mcpCapabilities.http`, `.sse` | pass `http`, `sse` MCP servers; stdio is always allowed |
| `sessionCapabilities.list`, `.delete`, `.resume`, `.close` | call `session/list`, `session/delete`, `session/resume`, `session/close` |
| `sessionCapabilities.additionalDirectories` | send `additionalDirectories` on session lifecycle requests |
| `sessionCapabilities.systemPrompt` | send `systemPrompt` with mode `append`; `override` needs `.mode.override` |
| `auth.logout` | call `logout` |
| non-empty `authMethods` | call `authenticate` |
| a `modes` object in a session response | call `session/set_mode` |
| a `configOptions` array in a session response | call `session/set_config_option` |

The project sends `clientCapabilities: {}` (`ORCH/src/acp/session.ts:115`), so an agent must not call fs, terminal or elicitation methods on it, and must not send `notice` or compaction updates.

### 5.3 Protocol version mismatch

"If the Agent supports the requested version, it **MUST** respond with the same version. Otherwise, the Agent **MUST** respond with the latest version it supports. If the Client does not support the version specified by the Agent in the `initialize` response, the Client **SHOULD** close the connection and inform the user about it." (`initialization.mdx:95-101`). The SDK does not check this; the project throws `ACP protocol version N does not match client version 1` and closes (`ORCH/src/acp/session.ts:210-212`). The SDK also defines `-32022` "Unsupported protocol version" with `data: {requested, supported}` for agents that refuse outright (`SDK/dist/core/jsonrpc.js:962-967`); it is not in the schema's `ErrorCode` list, so a client must also handle it as a generic failure.

### 5.4 Cancelling a turn

From `REPO/docs/protocol/v1/prompt-turn.mdx:632-668`:

1. The client sends `session/cancel` with the session id.
2. The client **SHOULD** at once mark every unfinished tool call of the turn as cancelled in its own view.
3. The client **MUST** answer every pending `session/request_permission` request of that session with `{"outcome":{"outcome":"cancelled"}}`. It does this itself; it does not wait for the agent (`cancellation.mdx:42`).
4. The agent stops model requests and tool calls, may still send `session/update` notifications, and then **MUST** answer the original `session/prompt` with `stopReason: "cancelled"`. Agents **MUST** turn abort exceptions into that stop reason instead of an error.
5. The client **SHOULD** still accept tool call updates that arrive after it sent `session/cancel`.

The project does steps 1 and 3: `cancel()` resolves every open permission ask to `cancelled` and then notifies (`ORCH/src/acp/session.ts:277-280`, `166-169`).

### 5.5 `session/load` replay

The agent streams the whole history as `session/update` notifications for the loaded session id (user chunks, agent chunks, thoughts, tool calls, plans, compactions), then answers `session/load`. The response is `{}` or carries `modes` and `configOptions`. Notices are not replayed. A client that renders a transcript must reset it before sending `session/load`, which the project does with `onLoad` (`ORCH/src/acp/session.ts:225`). Replay notifications use the requested `sessionId`, which the client already knows, so they can be routed as they arrive.

### 5.6 Errors and process exit

- An error response rejects only its own request. The connection stays open.
- Malformed lines from the agent do not close the connection; the SDK answers them with `-32700` or `-32600` and `id: null` (section 2.2).
- Agent process exit closes the agent's stdout; the reader sees EOF; every pending request fails with "connection closed"; every in-flight handler for an agent request is cancelled. An agent that crashes mid-turn therefore surfaces as a failed `session/prompt` call, not as a stop reason.
- Write failure on stdin, for example `EPIPE` after the process died, closes the connection with that error.
- The exit status and stderr are outside the protocol; the process owner reports them.

---

## 6. The SDK's client-side API surface

All from `SDK/dist/v1/stable/acp.d.ts` unless noted. Exports a client uses:

| Export | Signature | What it does |
|---|---|---|
| `client` | `function client(options?: AppOptions): ClientApp` (`acp.d.ts:679`) | "Creates a client-side app. Register request and notification handlers by ACP method name, then use `connectWith(...)` to run the workflow that calls agent-side methods." |
| `ClientApp.connect` | `connect(stream: Stream): ClientConnection`; `connect(agent: AgentApp): ClientConnection` (`acp.d.ts:695-704`) | Starts reading; returns a handle with `agent`, `signal`, `closed`, `close()`. |
| `ClientApp.connectWith` | `connectWith<T>(target: Stream \| AgentApp, op: (context: ClientContext) => MaybePromise<T>): Promise<T>` | Runs `op`, then closes; rejects if the stream closes first (`jsonrpc.js:386-403`). |
| `ClientApp.onRequest` | `onRequest<Method extends ClientRequestMethod>(method: Method, handler: ClientRequestHandlersByMethod[Method]): this`; `onRequest(method: "*", handler)`; `onRequest(method: string, params: ParamsParser, handler)` | Registers a typed handler for an agent-to-client request. Params are validated with zod first. `"*"` is a raw fallback for any method, used for extensions. |
| `ClientApp.onNotification` | same three overloads with notification handlers | Registers a handler for `session/update` or `elicitation/complete`, or a custom one. |
| `ClientApp.onConnect` | `onConnect(handler: ClientConnectHandler): this` | Runs per connection before the first inbound message. |
| `ClientConnection` | `interface { readonly agent: ClientContext; readonly signal: AbortSignal; readonly closed: Promise<void>; close(error?: unknown): void }` (`acp.d.ts:96-133`) | "Closes the connection and rejects pending requests." |
| `ClientContext.request` | `request<Method extends AgentRequestMethod>(method: Method, params: AgentRequestParamsByMethod[Method], options?: SendRequestOptions): Promise<AgentRequestResponsesByMethod[Method]>` and an untyped overload (`acp.d.ts:211-212`) | Sends a request; "a `-32002` (Resource not found) response to `session/close` or `session/delete` resolves with an empty result instead of rejecting." |
| `ClientContext.notify` | `notify<Method extends AgentNotificationMethod>(method: Method, params: AgentNotificationParamsByMethod[Method]): Promise<void>` | Sends a notification, for example `session/cancel`. |
| `ClientContext.buildSession` | `buildSession(cwd: string): SessionBuilder`; `buildSession(request: NewSessionRequest): SessionBuilder` | Helper: `SessionBuilder.start()` sends `session/new` and returns an `ActiveSession` that queues that session's updates (`acp.d.ts:264-365`). `ActiveSession.prompt()`, `nextUpdate()`, `readText()`, `dispose()`. |
| `ClientRequestContext<P>` | `{ method: string; params: P; signal: AbortSignal; agent: ClientContext; requestId: JsonRpcId }` | What a request handler receives; `signal` aborts on `$/cancel_request` or close. |
| `ClientNotificationContext<P>` | `{ method; params; signal; agent }` | What a notification handler receives. |
| `methods` | `const methods: { agent: {...}; client: {...}; protocol: { cancelRequest: "$/cancel_request" } }` (`acp.d.ts:46-88`) | Method-name constants: `methods.agent.initialize`, `methods.agent.session.new` / `.load` / `.list` / `.delete` / `.resume` / `.close` / `.setMode` / `.setConfigOption` / `.prompt` / `.cancel`, `methods.agent.authenticate`, `.logout`; `methods.client.session.requestPermission` / `.update`, `methods.client.fs.readTextFile` / `.writeTextFile`, `methods.client.terminal.create` / `.output` / `.release` / `.waitForExit` / `.kill`, `methods.client.elicitation.create` / `.complete`. |
| `AGENT_METHODS`, `CLIENT_METHODS`, `PROTOCOL_METHODS` | flat string maps (`SDK/dist/v1/schema/index.js:2-32`) | Same names, keyed `session_new` and so on. |
| `PROTOCOL_VERSION` | `1` | Sent in `initialize`. |
| `ndJsonStream` | `function ndJsonStream(output: WritableStream<Uint8Array>, input: ReadableStream<Uint8Array>, options?: NdJsonStreamOptions): Stream` | Section 2.2. `NdJsonStreamOptions = { readonly maxMessageBytes?: number }`. |
| `Stream` | `{ writable: WritableStream<AnyMessage>; readable: ReadableStream<AnyMessage> }` | Message-level transport; any transport that yields parsed JSON-RPC objects works. |
| `RequestError` | `class RequestError extends Error { code: number; data?: unknown; static parseError, invalidRequest, methodNotFound, invalidParams, internalError, requestCancelled, authRequired, resourceNotFound, sessionNotFound, unsupportedProtocolVersion; toResult(); toErrorResponse() }` (`SDK/dist/core/jsonrpc.js:874-990`) | Every error response the client receives rejects with one of these; throw one from a handler to choose the code. |
| `DEFAULT_MAX_MESSAGE_BYTES`, `MessageTooLargeError` | `32 * 1024 * 1024`; `class MessageTooLargeError extends Error { readonly maxMessageBytes: number }` | Line size limit. |
| `SendRequestOptions` | `{ cancellationSignal?: AbortSignal; stopWaitingOnCancel?: boolean }` (`SDK/dist/core/jsonrpc.d.ts:64-92`) | Per-call cancellation through `$/cancel_request`. |
| `AnyMessage`, `AnyRequest`, `AnyResponse`, `AnyNotification`, `ErrorResponse`, `JsonRpcId`, `Result`, `MaybePromise` | types | JSON-RPC envelope types, section 2.3. |
| `TerminalHandle` | class | Agent-side helper; not used by clients. |
| every schema type | `export type * from "../schema/types.gen.js"` | `InitializeRequest`, `SessionUpdate`, `StopReason`, and the rest, generated from `SCHEMA`. |
| guards | `CreateElicitationRequest`, `CreateElicitationResponse`, `ElicitationPropertySchema`, `MultiSelectItems` as values (`acp.d.ts:4`) | Runtime narrowing helpers for extensible unions, for example `CreateElicitationResponse.isAccept(r)`. |

What the SDK does not do for a client: it does not validate response payloads (only incoming request and notification params are parsed; `acp.js:595-640`), does not check the negotiated protocol version, does not enforce capabilities on either side, does not answer pending permission requests on cancel, and does not order notification handling against responses.

The legacy v1 classes (`ClientSideConnection`, `Client` interface) were removed in this release line (`SDK/MIGRATION_STABLE_UNSTABLE.md:9-12`).

---

## 7. What the project uses

### 7.1 SDK exports and protocol methods used

| Used | Where | What the project does with it |
|---|---|---|
| `client` | `ORCH/src/acp/session.ts:132`, `:170` | Builds one `ClientApp` per connection, named after the client. |
| `ndJsonStream` | `session.ts:133`, `:206` | Frames the agent process's stdin and stdout. |
| `ClientApp.connect` | `session.ts:133`, `:206` | Opens the connection; `connection.closed` becomes the session's `ended` promise. |
| `connection.close()`, `connection.closed` | `session.ts:145-146`, `:207`, `:320-321`, `:326-327` | Ends the connection after a probe, on `close()`, and on open failure; drops open permission asks when closed. |
| `PROTOCOL_VERSION` | `session.ts:113`, `:210-211` | Sent in `initialize`; a different answer throws. |
| `methods` | `session.ts:116-117`, `:171`, `:175`, `:218-312` | Method-name constants for every call below. |
| `AgentRequestParamsByMethod`, `InitializeResponse`, `NewSessionResponse`, `LoadSessionResponse`, `SessionConfigOption`, `SessionNotification`, `SessionUpdate`, `StopReason`, `PermissionOptionKind` | `session.ts:6-14` | Types only. |
| `SessionUpdate`, `StopReason`, `ToolCallUpdate` | `ORCH/src/acp/entries.ts:1` | Types only. |
| `initialize` request | `session.ts:111-118` | Sends `{protocolVersion: 1, clientInfo: {name, version}, clientCapabilities: {}}`; reads `agentInfo`, `protocolVersion`, `agentCapabilities.loadSession`, `sessionCapabilities.resume`, `sessionCapabilities.close` (`:121-128`). |
| `session/new` request | `session.ts:221`, `:303` | Opens a session with `{cwd, mcpServers: []}`; also used by `renew()` to start a fresh conversation on the same connection. Stores `sessionId` and `configOptions`. |
| `session/load` request | `session.ts:225-229` | Reopens a known session when `loadSession` is true; calls `onLoad` first so the transcript resets before replay. |
| `session/resume` request | `session.ts:226-229` | Reopens a known session when load is not offered but resume is. |
| `session/prompt` request | `session.ts:265-268` | Sends one text block; returns `stopReason`. Refuses a second prompt while one runs (`:262`). |
| `session/cancel` notification | `session.ts:279` | Cancels the running turn after answering open permission asks with `cancelled` (`:278`). |
| `session/set_mode` request | `session.ts:282` | Exposed as `setMode`; no caller outside `src/acp/` uses it. |
| `session/set_config_option` request | `session.ts:249` | Selects a model (`category: "model"`) or thinking level (`category: "thought_level"`); checks the value is offered and not already current (`:245-251`); adopts the returned `configOptions`. `renew()` carries every selected select-option over to the new session, model first (`:297-311`). |
| `session/close` request | `session.ts:312`, `:318` | Closes the old session on `renew()` and the current one on `close()`, only when `sessionCapabilities.close` was offered. |
| `session/update` handler | `session.ts:171-174` | Buffers updates until the session id is known, drops updates for other sessions, tracks `config_option_update`, forwards the rest to `onUpdate`. |
| `session/request_permission` handler | `session.ts:175-205` | Answers `cancelled` for another session; otherwise maps `toolCall.toolCallId`, `toolCall.title`, `options[].optionId/name/kind` to an ask, waits for the user's answer or a cancel, answers `selected` or `cancelled`. |
| `agent_message_chunk`, `user_message_chunk` | `entries.ts:24-33`; `ORCH/src/acp/link.ts:56-62` | Joins text chunks by role and `messageId` into transcript entries; keeps the last agent message as the turn's result text. Non-text content is ignored. |
| `tool_call` | `entries.ts:36-41` | Records the tool by `toolCallId`, name from `name` or `title`, input from `rawInput`. |
| `tool_call_update` | `entries.ts:42-58` | Patches name, `content`, `rawOutput`; on `completed` or `failed` emits a tool result from text `content` blocks, else from `rawOutput`. |
| `plan` | `entries.ts:59-61` | Emits the entries as text lines `status content`. |
| `agent_thought_chunk`, `available_commands_update`, `current_mode_update`, `config_option_update`, `session_info_update`, `usage_update`, `notice`, `compaction_update`, `compaction_summary_chunk` | `entries.ts:62-71` | Ignored for the transcript; `config_option_update` replaces the option list in `session.ts:163`. |
| `StopReason` values | `entries.ts:83-95` | `end_turn` is done, `cancelled` is aborted, `refusal`, `max_tokens`, `max_turn_requests` are errors. |
| callers | `ORCH/src/daemon/server/acp-driver.ts:29` (`openAcpLink`), `ORCH/src/daemon/server/acp-probe.ts:15` (`probeAcpAgent`) | The daemon spawns the agent and passes its pipes in. |

### 7.2 Protocol features the project does not use

- `authenticate`, `logout`, and `authMethods`: an agent that needs login fails `session/new` with `-32000` and the project surfaces the error.
- `session/list`, `session/delete`.
- `session/set_mode` from any caller outside `src/acp/`; `modes` and `current_mode_update` are ignored.
- Client capabilities: it advertises none, so no `fs/*`, `terminal/*`, `elicitation/*` handlers, no `session.notices`, `session.compaction`, `session.configOptions.boolean`, `auth.terminal`.
- Boolean config options and `type: "boolean"` values in `session/set_config_option`.
- Prompt content other than one `text` block: images, audio, resource links, embedded resources.
- `mcpServers` other than `[]`, `additionalDirectories`, `systemPrompt`.
- `$/cancel_request` in either direction; `SendRequestOptions`.
- `_meta` anywhere; extension methods.
- `ActiveSession`, `SessionBuilder`, `connectWith`, `onConnect`, `RequestError` inspection, `maxMessageBytes`.
- Session update details: `ToolCall.kind`, `status` on create, `locations`, `diff` and `terminal` tool content, `usage_update`, `session_info_update`, `available_commands_update`.
- Every unstable method and the v2 draft.

---

## 8. Proposed Go package API

Module path is free; the package is named `acp`. Standard library only: `encoding/json`, `bufio`, `bytes`, `context`, `errors`, `fmt`, `io`, `os/exec`, `strconv`, `sync`, `sync/atomic`. Requires Go 1.24 or later for the `omitzero` struct tag. The package knows nothing about who uses it.

### 8.1 File layout

```
acp/
  doc.go             package docs: scope, protocol version, ordering guarantees
  version.go         ProtocolVersion, SchemaVersion
  methods.go         method-name constants
  jsonrpc.go         ID, Error, error codes, wire envelope
  framing.go         lineReader and lineWriter: ndjson over io.Reader and io.Writer
  conn.go            Conn: one read goroutine, pending calls, dispatcher, cancellation
  client.go          ClientConn: typed client-to-agent calls; Client handler interfaces
  process.go         StartAgent: exec.Cmd plumbing, exit reporting
  meta.go            Meta, Extra passthrough helpers
  optional.go        Nullable[T] tri-state for patch fields
  unions.go          hand-written union interfaces, decoders, encoders
  types_gen.go       generated from schema/schema.json: every object type, enums
  zz_codec_gen.go    generated MarshalJSON and UnmarshalJSON with Extra and leniency
  schema/schema.json vendored SCHEMA, tag schema-v1.31.0
  schema/meta.json   vendored REPO/schema/v1/meta.json at the same tag
  internal/gen/      generator, stdlib only, run with go generate
  testdata/          golden JSON lines extracted from the docs examples
  *_test.go          section 8.9
```

Generating the 180-odd object types from `schema.json` keeps them exact and makes a schema bump a regeneration plus review. The generator reads `properties`, `required`, the `x-deserialize-*` annotations and `x-method`; unions are hand-written because each has its own selection rule (section 4.1).

### 8.2 JSON-RPC core

```go
package acp

const ProtocolVersion = 1
const SchemaVersion = "1.31.0"

// ID is a JSON-RPC request id kept as raw JSON so "7" and 7 stay distinct.
type ID struct{ raw json.RawMessage }

func IntID(n int64) ID
func StringID(s string) ID
func (id ID) String() string
func (id ID) MarshalJSON() ([]byte, error)
func (id *ID) UnmarshalJSON(b []byte) error

// Error is a JSON-RPC error object received from, or sent to, the peer.
type Error struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data,omitempty"`
}

func (e *Error) Error() string

const (
	CodeParseError          = -32700
	CodeInvalidRequest      = -32600
	CodeMethodNotFound      = -32601
	CodeInvalidParams       = -32602
	CodeInternalError       = -32603
	CodeRequestCancelled    = -32800
	CodeAuthRequired        = -32000
	CodeResourceNotFound    = -32002
	CodeUnsupportedProtocol = -32022 // SDK-defined, not in the schema
)

func NewError(code int, message string, data any) *Error
func ErrMethodNotFound(method string) *Error
func ErrInvalidParams(detail string) *Error
func ErrSessionNotFound(sessionID SessionID) *Error // -32002, data {"sessionId": ...}

// ErrClosed is returned by every call after the connection closed.
// errors.Is(err, ErrClosed) holds for pending calls failed by close; the cause is wrapped.
var ErrClosed = errors.New("acp: connection closed")

// MessageTooLargeError closes the connection when a line exceeds the limit.
type MessageTooLargeError struct{ Limit int }

func (e *MessageTooLargeError) Error() string

// wire envelope, internal
type message struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      *ID             `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *Error          `json:"error,omitempty"`
}
```

Decoding the envelope must tell "no `id` key" from `"id": null` and "no `result` key" from `"result": null`. Decode into `map[string]json.RawMessage` first, then classify exactly as `SDK/dist/core/jsonrpc.js:25-49` does.

### 8.3 Framing

```go
// DefaultMaxMessageBytes matches the TS SDK.
const DefaultMaxMessageBytes = 32 << 20
```

- Read with `bufio.Reader.ReadSlice('\n')`, accumulating across `bufio.ErrBufferFull` into a buffer capped at the limit; over the limit, close with `*MessageTooLargeError`.
- Strip one trailing `\r`, then `bytes.TrimSpace`; skip empty lines.
- At EOF, parse a final unterminated line, then close with `ErrClosed` wrapping `io.EOF`.
- Invalid JSON: write `{"jsonrpc":"2.0","id":null,"error":{"code":-32700,"message":"Parse error"}}` and continue. Array: write `-32600` `"Invalid request: JSON-RPC batches are not supported"`. Scalar: write `-32600`. Object that is not a request, notification or response shape: write `-32600` with `id: null`. These mirror section 2.2.
- Write: one `sync.Mutex`; `json.Marshal`, append `'\n'`, one `Write` call. Never use `json.Encoder.Encode` concurrently. `json.Marshal` escapes `<`, `>`, `&` as `<` and so on; that is valid JSON and needs no change.

### 8.4 `Conn`: the bidirectional peer

```go
// Handler receives the peer's requests and notifications.
// HandleRequest returns the result to encode, or an error; an *Error is sent as is,
// any other error becomes -32603 with data {"details": err.Error()}.
// Returning ErrMethodNotFound(method) is how an unimplemented method is reported.
type Handler interface {
	HandleRequest(ctx context.Context, method string, params json.RawMessage) (any, error)
	HandleNotification(ctx context.Context, method string, params json.RawMessage)
}

type Option func(*options)

func WithMaxMessageBytes(n int) Option
func WithLogger(f func(format string, args ...any)) Option // malformed input, unknown response ids
func WithCancelRequestOnContextDone(enabled bool) Option   // default true: send $/cancel_request

type Conn struct{ /* unexported */ }

// NewConn starts the read goroutine and the dispatcher at once.
// If r or w implement io.Closer, Close closes them.
func NewConn(r io.Reader, w io.Writer, h Handler, opts ...Option) *Conn

// Call sends a request and decodes the result into result, which may be nil.
// When ctx is done first: sends $/cancel_request (if enabled), returns ctx.Err(),
// and drops the late response when it arrives.
// A JSON-RPC error answer returns *Error.
func (c *Conn) Call(ctx context.Context, method string, params, result any) error

// Notify sends a notification. It returns once the line was written.
func (c *Conn) Notify(ctx context.Context, method string, params any) error

// Close stops the connection: pending calls fail with ErrClosed, in-flight handler
// contexts are cancelled, r and w are closed if they are io.Closers. Idempotent.
func (c *Conn) Close() error

// CloseWithError is Close with a cause; Err returns it.
func (c *Conn) CloseWithError(err error) error

// Done is closed when the connection is closed for any reason.
func (c *Conn) Done() <-chan struct{}

// Err returns why the connection closed: nil while open, ErrClosed wrapping
// io.EOF after the peer's stream ended, the read, write or size error otherwise.
func (c *Conn) Err() error
```

Internals:

- Outgoing ids: `atomic.Int64` starting at 0, sent as JSON integers. `pending map[string]*call` keyed by the id's raw JSON, guarded by a mutex. Each `call` has a buffered result channel of 1.
- One read goroutine: reads lines, decodes envelopes, and puts every request, notification and response in order onto one unbounded FIFO consumed by one dispatcher goroutine. Never blocks on handlers.
- Dispatcher, in arrival order:
  - notification: calls `HandleNotification` synchronously, so session updates are applied strictly in order. `$/cancel_request` is handled here: cancel the matching inbound request's context, then also pass it to the handler.
  - request: starts a goroutine for `HandleRequest` with a context that is cancelled by a matching `$/cancel_request` or by close. The goroutine writes the response. Requests start only after every earlier notification was handled, so a permission request sees the `tool_call` update before it.
  - response: delivers to the waiting `call`. Because it passes through the same FIFO, a `Call` returns only after every notification that arrived before its response was handled. This gives the client the guarantee the TS SDK leaves to the caller: when `session/prompt` returns, all of the turn's updates were handled.
- A notification handler that itself calls `Conn.Call` and waits would deadlock the dispatcher. The context passed to `HandleNotification` carries a marker; `Call` with that context returns an error `acp: Call from a notification handler would deadlock; use a goroutine`. Document it.
- A panic in a handler is recovered: requests answer `-32603`, notifications are logged.
- Close: under the mutex, mark closed, fail every pending call with `ErrClosed` wrapping the cause, cancel every inbound handler context, close the FIFO, close `r`/`w` if they are `io.Closer`, close `Done()`. A read goroutine blocked in `Read` on a pipe returns when the pipe is closed.
- Context on `Call`: if ctx is already done, return `ctx.Err()` without sending. Otherwise send, then wait on the result channel, `ctx.Done()` and `c.Done()`.

### 8.5 Types, optional fields, `_meta`, unknown fields

```go
type SessionID string
type ToolCallID string
type TerminalID string
type SessionModeID string
type SessionConfigID string
type SessionConfigValueID string
type PermissionOptionID string
type AuthMethodID string
type MessageID string
type CompactionID string
type ElicitationID string

// Meta is the _meta object: arbitrary keys, values kept raw.
type Meta map[string]json.RawMessage

// Extra holds object keys the schema does not define, so a message decoded and
// re-encoded loses nothing. Every generated object type has one.
type Extra map[string]json.RawMessage

// Nullable is a tri-state for patch fields where absent, null and a value differ
// (ToolCallUpdate, SessionInfoUpdate).
type Nullable[T any] struct {
	Set   bool // key present
	Null  bool // key present with JSON null
	Value T
}

func Some[T any](v T) Nullable[T]
func Null[T any]() Nullable[T]
func (n Nullable[T]) IsZero() bool // true when !Set, for omitzero
func (n Nullable[T]) MarshalJSON() ([]byte, error)
func (n *Nullable[T]) UnmarshalJSON(b []byte) error
```

Field mapping rules for the generator:

| Schema | Go |
|---|---|
| required, not nullable | value type, no `omitempty` |
| optional, not nullable | pointer for scalars and structs, slice or map with `omitempty` |
| optional, nullable, in a patch type (`ToolCallUpdate`, `SessionInfoUpdate`, `CompactionUpdate`) | `Nullable[T]` with `omitzero` |
| optional, nullable elsewhere | pointer with `omitempty`; `null` decodes to nil |
| `_meta` | `Meta Meta \`json:"_meta,omitempty"\`` |
| any JSON (`rawInput`, `rawOutput`, error `data`) | `json.RawMessage`; for `rawOutput` in `ToolCallUpdate`, `Nullable[json.RawMessage]` since the project checks key presence (`ORCH/src/acp/entries.ts:46`) |
| `uint64`, `uint32`, `uint16` integers | `uint64`, `uint32`, `uint16` |
| `number` (`Cost.amount`) | `float64` |
| boolean capability with default false | `bool` with `omitempty` |
| object capability where `{}` means supported | pointer to struct with `omitempty`; nil means unsupported |

Generated `UnmarshalJSON` per object type: decode into `map[string]json.RawMessage`; for each known key decode with the field's rule; on failure of a lenient field leave the zero value; for skip-invalid-items arrays decode item by item and drop failures; for null-is-empty fields turn `null` into an empty slice; collect unknown keys into `Extra`; a missing required key is an error. Generated `MarshalJSON` writes known fields in schema order, then `Extra`.

Leniency applies to every decode, request params and responses alike; the TS SDK applies it only to incoming params and does not validate responses at all, so the Go client is at least as tolerant.

Example types, abbreviated:

```go
type InitializeRequest struct {
	ProtocolVersion    uint16              `json:"protocolVersion"`
	ClientCapabilities *ClientCapabilities `json:"clientCapabilities,omitempty"`
	ClientInfo         *Implementation     `json:"clientInfo,omitempty"`
	Meta               Meta                `json:"_meta,omitempty"`
	Extra              Extra               `json:"-"`
}

type InitializeResponse struct {
	ProtocolVersion   uint16            `json:"protocolVersion"`
	AgentCapabilities AgentCapabilities `json:"agentCapabilities"` // default applied when absent
	AuthMethods       []AuthMethod      `json:"authMethods"`
	AgentInfo         *Implementation   `json:"agentInfo,omitempty"`
	Meta              Meta              `json:"_meta,omitempty"`
	Extra             Extra             `json:"-"`
}

type PromptRequest struct {
	SessionID SessionID      `json:"sessionId"`
	Prompt    []ContentBlock `json:"prompt"`
	Meta      Meta           `json:"_meta,omitempty"`
	Extra     Extra          `json:"-"`
}

type PromptResponse struct {
	StopReason StopReason `json:"stopReason"`
	Meta       Meta       `json:"_meta,omitempty"`
	Extra      Extra      `json:"-"`
}

type StopReason string

const (
	StopEndTurn         StopReason = "end_turn"
	StopMaxTokens       StopReason = "max_tokens"
	StopMaxTurnRequests StopReason = "max_turn_requests"
	StopRefusal         StopReason = "refusal"
	StopCancelled       StopReason = "cancelled"
)

type ToolCallUpdate struct {
	ToolCallID ToolCallID                  `json:"toolCallId"`
	Kind       Nullable[ToolKind]          `json:"kind,omitzero"`
	Status     Nullable[ToolCallStatus]    `json:"status,omitzero"`
	Title      Nullable[string]            `json:"title,omitzero"`
	Name       Nullable[string]            `json:"name,omitzero"`
	Content    Nullable[[]ToolCallContent] `json:"content,omitzero"`
	Locations  Nullable[[]ToolCallLocation] `json:"locations,omitzero"`
	RawInput   Nullable[json.RawMessage]   `json:"rawInput,omitzero"`
	RawOutput  Nullable[json.RawMessage]   `json:"rawOutput,omitzero"`
	Meta       Meta                        `json:"_meta,omitempty"`
	Extra      Extra                       `json:"-"`
}
```

Closed string enums are `type X string` with constants and an `IsKnown() bool` method; decoding accepts any string so a newer agent's value does not fail the message, and the caller checks `IsKnown`. Open enums (`CompactionStatus`, `NoticeSeverity`, `SessionConfigOptionCategory`) are the same shape.

### 8.6 Tagged unions

Each union is an interface with a kind method and an unexported marker, one struct per variant, an `Unknown...` variant that keeps the raw JSON, and a decoder function. Encoding injects the tag.

```go
type SessionUpdate interface {
	SessionUpdateKind() string // the "sessionUpdate" tag
	isSessionUpdate()
}

type UserMessageChunk struct{ ContentChunk }
type AgentMessageChunk struct{ ContentChunk }
type AgentThoughtChunk struct{ ContentChunk }
type ToolCallStarted struct{ ToolCall }     // "tool_call"
type ToolCallUpdated struct{ ToolCallUpdate } // "tool_call_update"
type PlanUpdate struct{ Plan }              // "plan"
type AvailableCommandsUpdated struct{ AvailableCommandsUpdate }
type CurrentModeUpdated struct{ CurrentModeUpdate }
type ConfigOptionUpdated struct{ ConfigOptionUpdate }
type SessionInfoUpdated struct{ SessionInfoUpdate }
type UsageUpdated struct{ UsageUpdate }
type NoticeUpdate struct{ Notice }
type CompactionUpdated struct{ CompactionUpdate }
type CompactionSummaryChunkUpdate struct{ CompactionSummaryChunk }

// UnknownSessionUpdate is a variant this schema version does not define.
type UnknownSessionUpdate struct {
	Kind string
	Raw  json.RawMessage // the whole update object
}

func (UserMessageChunk) SessionUpdateKind() string { return "user_message_chunk" }
// ... one per variant

func DecodeSessionUpdate(b []byte) (SessionUpdate, error)
func EncodeSessionUpdate(u SessionUpdate) ([]byte, error)

type SessionNotification struct {
	SessionID SessionID     `json:"sessionId"`
	Update    SessionUpdate `json:"-"` // custom codec on SessionNotification
	Meta      Meta          `json:"_meta,omitempty"`
	Extra     Extra         `json:"-"`
}

func (n *SessionNotification) UnmarshalJSON(b []byte) error
func (n SessionNotification) MarshalJSON() ([]byte, error)
```

The same pattern for the rest:

```go
type ContentBlock interface{ ContentType() string; isContentBlock() }
// TextContent "text", ImageContent "image", AudioContent "audio",
// ResourceLink "resource_link", EmbeddedResource "resource", UnknownContent

type ToolCallContent interface{ ToolCallContentType() string; isToolCallContent() }
// ContentToolCallContent "content" {Content ContentBlock}, DiffContent "diff",
// TerminalContent "terminal", UnknownToolCallContent

type RequestPermissionOutcome interface{ Outcome() string; isOutcome() }
// OutcomeCancelled "cancelled", OutcomeSelected "selected" {OptionID}

type McpServer interface{ McpServerType() string; isMcpServer() }
// McpServerStdio (no tag on the wire), McpServerHTTP "http", McpServerSSE "sse"

type AuthMethod interface{ AuthMethodType() string; isAuthMethod() }
// AuthMethodAgent (no tag, or any non-"terminal" tag), AuthMethodTerminal "terminal"

type EmbeddedResourceResource interface{ isEmbeddedResourceResource() }
// TextResourceContents (has "text"), BlobResourceContents (has "blob")

type SessionConfigOption struct {
	ID          SessionConfigID              `json:"id"`
	Name        string                       `json:"name"`
	Description *string                      `json:"description,omitempty"`
	Category    *SessionConfigOptionCategory `json:"category,omitempty"`
	Kind        SessionConfigKind            `json:"-"` // Select, Boolean or Unknown
	Meta        Meta                         `json:"_meta,omitempty"`
	Extra       Extra                        `json:"-"`
}

type SessionConfigKind interface{ ConfigType() string; isConfigKind() }
type SessionConfigSelect struct {
	CurrentValue SessionConfigValueID
	Options      []SessionConfigSelectOption // flattened view
	Groups       []SessionConfigSelectGroup  // set when the wire form was grouped
}
type SessionConfigBoolean struct{ CurrentValue bool }
type UnknownSessionConfigKind struct{ Type string; Raw json.RawMessage }

// Values returns every value a select option offers across groups.
func (s SessionConfigSelect) Values() []SessionConfigValueID

type SetSessionConfigOptionRequest struct {
	SessionID SessionID
	ConfigID  SessionConfigID
	Value     ConfigValue // ValueID(string) or BoolValue(bool); BoolValue encodes "type":"boolean"
	Meta      Meta
	Extra     Extra
}
type ConfigValue interface{ isConfigValue() }
type ValueID SessionConfigValueID
type BoolValue bool

type CreateElicitationRequest struct {
	Message string
	Mode    ElicitationMode  // ElicitationForm, ElicitationURL, UnknownElicitationMode
	Scope   ElicitationScope // SessionScope{SessionID, ToolCallID} or RequestScope{RequestID ID}
	Meta    Meta
	Extra   Extra
}
type CreateElicitationResponse interface{ Action() string; isElicitationResponse() }
// ElicitationAccept{Content map[string]json.RawMessage}, ElicitationDecline, ElicitationCancel, UnknownElicitationAction
```

Unknown variants differ from the TS SDK on purpose: the SDK rejects a `session/update` with an unknown `sessionUpdate` and logs it (`SDK/dist/core/jsonrpc.js:665-676`), while the Go package hands `UnknownSessionUpdate` to the handler, which may ignore it. Both drop it from a client that does not care; the Go form also lets a caller log it.

### 8.7 Client side: `ClientConn` and handler interfaces

```go
// Client is what the agent can call on the client. SessionUpdate and
// RequestPermission are baseline; the rest are optional interfaces checked
// with a type assertion. A method whose interface is not implemented answers -32601.
type Client interface {
	SessionUpdate(ctx context.Context, n *SessionNotification) error // error is logged; notifications have no answer
	RequestPermission(ctx context.Context, r *RequestPermissionRequest) (*RequestPermissionResponse, error)
}

type FileSystemClient interface {
	ReadTextFile(ctx context.Context, r *ReadTextFileRequest) (*ReadTextFileResponse, error)
	WriteTextFile(ctx context.Context, r *WriteTextFileRequest) (*WriteTextFileResponse, error)
}

type TerminalClient interface {
	CreateTerminal(ctx context.Context, r *CreateTerminalRequest) (*CreateTerminalResponse, error)
	TerminalOutput(ctx context.Context, r *TerminalOutputRequest) (*TerminalOutputResponse, error)
	WaitForTerminalExit(ctx context.Context, r *WaitForTerminalExitRequest) (*WaitForTerminalExitResponse, error)
	KillTerminal(ctx context.Context, r *KillTerminalRequest) (*KillTerminalResponse, error)
	ReleaseTerminal(ctx context.Context, r *ReleaseTerminalRequest) (*ReleaseTerminalResponse, error)
}

type ElicitationClient interface {
	CreateElicitation(ctx context.Context, r *CreateElicitationRequest) (CreateElicitationResponse, error)
	CompleteElicitation(ctx context.Context, n *CompleteElicitationNotification) error
}

// ExtensionClient receives methods whose names start with "_" and any other
// method this package does not know.
type ExtensionClient interface {
	HandleExtRequest(ctx context.Context, method string, params json.RawMessage) (json.RawMessage, error)
	HandleExtNotification(ctx context.Context, method string, params json.RawMessage) error
}

type ClientConn struct{ /* *Conn, client handler, per-session permission tracking */ }

func NewClientConn(r io.Reader, w io.Writer, c Client, opts ...Option) *ClientConn

func (c *ClientConn) Initialize(ctx context.Context, r *InitializeRequest) (*InitializeResponse, error)
func (c *ClientConn) Authenticate(ctx context.Context, r *AuthenticateRequest) (*AuthenticateResponse, error)
func (c *ClientConn) Logout(ctx context.Context, r *LogoutRequest) (*LogoutResponse, error)
func (c *ClientConn) NewSession(ctx context.Context, r *NewSessionRequest) (*NewSessionResponse, error)
func (c *ClientConn) LoadSession(ctx context.Context, r *LoadSessionRequest) (*LoadSessionResponse, error)
func (c *ClientConn) ResumeSession(ctx context.Context, r *ResumeSessionRequest) (*ResumeSessionResponse, error)
func (c *ClientConn) ListSessions(ctx context.Context, r *ListSessionsRequest) (*ListSessionsResponse, error)
func (c *ClientConn) DeleteSession(ctx context.Context, r *DeleteSessionRequest) (*DeleteSessionResponse, error) // -32002 is success
func (c *ClientConn) CloseSession(ctx context.Context, r *CloseSessionRequest) (*CloseSessionResponse, error)    // -32002 is success
func (c *ClientConn) SetSessionMode(ctx context.Context, r *SetSessionModeRequest) (*SetSessionModeResponse, error)
func (c *ClientConn) SetSessionConfigOption(ctx context.Context, r *SetSessionConfigOptionRequest) (*SetSessionConfigOptionResponse, error)
func (c *ClientConn) Prompt(ctx context.Context, r *PromptRequest) (*PromptResponse, error)

// Cancel sends session/cancel. Before sending, it cancels the context of every
// in-flight RequestPermission handler for that session; ClientConn then answers
// those requests {"outcome":{"outcome":"cancelled"}} itself, whatever the handler returns.
func (c *ClientConn) Cancel(ctx context.Context, n *CancelNotification) error

// Ext calls and notifications; method must start with "_".
func (c *ClientConn) CallExt(ctx context.Context, method string, params, result any) error
func (c *ClientConn) NotifyExt(ctx context.Context, method string, params any) error

func (c *ClientConn) Close() error
func (c *ClientConn) Done() <-chan struct{}
func (c *ClientConn) Err() error

// CheckVersion returns *VersionMismatchError when the agent answered another version.
func CheckVersion(r *InitializeResponse) error
type VersionMismatchError struct{ Client, Agent uint16 }
```

Capability helpers, so callers do not repeat nil checks:

```go
func (a AgentCapabilities) CanLoad() bool    // loadSession
func (a AgentCapabilities) CanResume() bool  // sessionCapabilities.resume != nil
func (a AgentCapabilities) CanClose() bool
func (a AgentCapabilities) CanList() bool
func (a AgentCapabilities) CanDelete() bool
func (a AgentCapabilities) CanLogout() bool
```

`ClientConn` does not enforce capabilities on outgoing calls; the agent answers `-32601` and the caller decides. It never answers fs, terminal or elicitation requests unless the `Client` value implements that interface.

### 8.8 Process helper

```go
// StartAgent starts cmd with pipes on stdin and stdout and returns a ClientConn.
// stderr goes to cmd.Stderr as the caller set it. When the process exits, the
// connection closes with *AgentExitError wrapping the exec error; when the
// connection is closed first, stdin is closed and the process is waited for.
func StartAgent(ctx context.Context, cmd *exec.Cmd, c Client, opts ...Option) (*ClientConn, *exec.Cmd, error)

type AgentExitError struct{ Err error } // from cmd.Wait
```

Killing the process stays with the caller; the helper only closes stdin, which is how the spec ends a session (`transports.mdx:37`).

### 8.9 Test plan

All tests in-process with `io.Pipe` pairs and the race detector. A scripted fake agent drives the other end.

```go
// fakeAgent reads the client's lines and plays a script.
type fakeAgent struct {
	t   *testing.T
	in  *bufio.Reader // client -> agent
	out io.Writer     // agent -> client
}
func (a *fakeAgent) expect(method string) (id json.RawMessage, params json.RawMessage) // reads next request or notification, fails on mismatch
func (a *fakeAgent) send(line string)                                                   // raw line, for framing tests
func (a *fakeAgent) respond(id json.RawMessage, result any)
func (a *fakeAgent) respondError(id json.RawMessage, code int, msg string)
func (a *fakeAgent) notify(method string, params any)
func (a *fakeAgent) request(id int, method string, params any) json.RawMessage // returns the client's answer
```

Cases:

1. Framing: a message split across many small writes; two messages in one write; CRLF endings; blank and whitespace lines; a final line without `\n` before EOF; invalid JSON gets a `-32700` line with `id: null` and reading continues; an array gets one `-32600`; a scalar gets `-32600`; a line over the limit closes with `*MessageTooLargeError`.
2. Writer: concurrent `Call`s from 50 goroutines produce 50 well-formed lines; every line ends with exactly one `\n`; strings containing newlines are escaped.
3. Correlation: three pipelined calls answered in reverse order each get their own result; a response with an unknown id is logged and ignored; a string id from the peer is echoed as a string.
4. Ordering: the agent sends 100 `agent_message_chunk` then the prompt response; when `Prompt` returns, the handler has seen all 100 in order. A permission request after a `tool_call` update starts after the update was handled.
5. Deadlock guard: `Call` from inside `SessionUpdate` returns the documented error instead of hanging.
6. Cancellation: ctx cancelled during `Call` sends `$/cancel_request` with the id, returns `context.Canceled`, and the late response is dropped. An inbound `$/cancel_request` cancels the handler's ctx.
7. Prompt cancel: during a prompt the agent sends `session/request_permission`; the client calls `Cancel`; the permission request is answered `cancelled` before or with `session/cancel` on the wire; the agent then answers `stopReason: "cancelled"`.
8. Agent requests: no `FileSystemClient` means `fs/read_text_file` gets `-32601`; a handler returning `*Error` sends it as is; a plain error sends `-32603`; a panic sends `-32603`; malformed params send `-32602`.
9. Close: EOF from the agent fails a pending `Prompt` with `errors.Is(err, ErrClosed)`; `Done` closes; `Close` twice is fine; calls after close fail at once; `StartAgent` reports `*AgentExitError` when the process exits mid-call, using a test binary built from the test file itself (`os.Args[0]` with an env switch), not a real agent.
10. Idempotent close and delete: `-32002` from `session/close` and `session/delete` returns success.
11. Unions: every variant of every union in section 4.1 round-trips from the docs' JSON examples to Go and back to equal JSON, compared as decoded `any`; unknown tags decode to the `Unknown` variants and re-encode unchanged; grouped and flat select options both decode; McpServer without `type` is stdio; AuthMethod without `type` is agent.
12. Leniency: a malformed lenient field (`"kind": 5` in `ToolCall`) leaves the zero value and keeps the message; one bad item in `configOptions` is dropped and the rest kept; `"mcpServers": null` decodes as empty; a missing required field fails.
13. `Extra` and `_meta`: unknown keys and `_meta` survive decode and encode.
14. Golden: every JSON code block in `REPO/docs/protocol/v1/*.mdx` that is a full JSON-RPC message, copied into `testdata/` at schema tag 1.31.0, decodes with the right typed params for its method.
15. Version: `CheckVersion` with `protocolVersion: 2` returns `*VersionMismatchError`.

### 8.10 What an agent-side implementation would add

- `AgentConn` with the mirror-image calls: `SessionUpdate` (notify), `RequestPermission`, `ReadTextFile`, `WriteTextFile`, `CreateTerminal` returning a `Terminal` handle with `Output`, `WaitForExit`, `Kill`, `Release`, `CreateElicitation`, `CompleteElicitation`.
- An `Agent` handler interface: `Initialize`, `NewSession`, `Prompt`, `Cancel` (notification), plus optional `Authenticator`, `Logouter`, `SessionLoader`, `SessionResumer`, `SessionLister`, `SessionDeleter`, `SessionCloser`, `ModeSetter`, `ConfigOptionSetter`.
- The initialization gate: reject every request but `initialize` with `-32600` until `initialize` succeeded (`SDK/dist/v1/stable/acp.js:31-60`).
- Version negotiation: answer the client's version if supported, else the latest supported; optionally `-32022`.
- Capability enforcement toward the client: never call fs, terminal or elicitation methods, or send gated update variants, the client did not advertise.
- Prompt-turn bookkeeping: one active turn per session, `session/cancel` cancels its context, and an abort is answered with `stopReason: "cancelled"`, never an error.
- `session/load` replay helper that streams history before responding; `session/close` and `session/delete` answering `{}` for unknown sessions; `-32002` with `data.sessionId` for unknown sessions elsewhere.
- A `Serve(ctx, os.Stdin, os.Stdout, agent)` entry point.
- Both sides share `Conn`, framing, types and unions unchanged; only the handler interface and the typed call wrappers differ.

---

## 9. Open questions

1. **Unknown `sessionUpdate` variants.** The TS SDK rejects the whole notification (no catch-all in `SessionUpdate`, `SDK/dist/v1/schema/zod.gen.js:1426`; the failure is logged and dropped, `SDK/dist/core/jsonrpc.js:665-676`). The spec says agents send newer variants only after a client capability (`REPO/docs/protocol/v1/prompt-turn.mdx:10-36`), so a conforming agent never sends one to this client. Section 8.6 proposes delivering `UnknownSessionUpdate` instead. Decide whether the Go client should match the SDK exactly and drop it.
2. **Ordering of notifications against responses.** The spec requires the agent to send a turn's updates before the `session/prompt` response (`prompt-turn.mdx:663`) but says nothing about how a client must process them. The SDK dispatches in order but lets async handlers overlap (`SDK/dist/v1/stable/acp.d.ts:736-743`). The Go design serializes notifications and holds responses behind them (section 8.4). Confirm this is wanted; it means a slow `SessionUpdate` handler delays every response.
3. **Concurrent prompts on one session.** Neither the schema nor `prompt-turn.mdx` says whether a second `session/prompt` for the same session while one runs is an error, queued, or undefined. The project forbids it locally (`ORCH/src/acp/session.ts:262`). The Go package should not enforce anything here.
4. **`null` request ids.** `RequestId` allows `null` (`SCHEMA` `RequestId`), JSON-RPC discourages it, the SDK accepts it for v1 (`SDK/dist/core/jsonrpc.js:56-60`), and v2 forbids it (`jsonrpc.js:248-250`). A request with `"id": null` is indistinguishable from the error responses that use `id: null` for unknown ids. Proposed: accept and echo it, never send it.
5. **Message size limit.** 32 MiB is the TS SDK's default (`SDK/dist/core/stream-limits.js:1`); the spec sets no limit. Embedded resources or base64 images in replayed history could exceed it.
6. **Lone CR.** The spec says messages are delimited by `\n` (`transports.mdx:21`). The SDK accepts CRLF and strips a trailing CR (`SDK/dist/core/line-buffer.js:102-106`) but does not split on a lone CR in ndjson mode. The Go reader follows the SDK.
7. **Answering the agent's garbage.** The SDK writes `-32700` / `-32600` error lines with `id: null` back to the agent when the agent writes a bad line (`SDK/dist/core/stream.js:46-61`). The spec forbids the client writing anything that is not a valid ACP message (`transports.mdx:24`); an error response with `id: null` is a valid JSON-RPC message, but an agent may not expect one. Proposed: match the SDK.
8. **Leniency scope.** The schema's `x-deserialize-*` annotations are applied by the SDK only to inbound requests and notifications; responses are not validated at all (`SDK/dist/v1/stable/acp.js:261-264`, `595-640`). The Go generator applies the same leniency to responses. Unclear whether a response with a malformed required field (for example `stopReason` missing) should fail the call or be tolerated; proposed: fail, since the SDK's typed result would be wrong too.
9. **`-32022` Unsupported protocol version.** Defined by the SDK (`SDK/dist/core/jsonrpc.js:956-967`) but absent from `ErrorCode` in `SCHEMA` and from `REPO/docs/protocol/v1/error.mdx`. Treat as a generic failure with a typed check.
10. **`rawOutput: null` versus absent.** The schema gives `rawOutput` no type at all, so `null` is a value; the project checks key presence (`ORCH/src/acp/entries.ts:46`). Section 8.5 keeps the tri-state; confirm.
11. **Schema drift.** The installed SDK is 9 minor versions behind npm (2.6.0 against 2.15.0) and its schema 7 minor versions behind the repo (1.31.0 against 1.38.0). Section 1.1 shows the newer stable additions are all capability-gated, so 1.31 stays wire-compatible. Decide whether the Go package pins 1.31.0 to match the installed SDK or tracks 1.38.0; the generator makes either a regeneration.
12. **`tool_call_update` before `tool_call`.** `ToolCallUpdate` requires only `toolCallId`, and `session/request_permission` carries a `ToolCallUpdate` (`SCHEMA` `RequestPermissionRequest`), but neither the schema nor `REPO/docs/protocol/v1/tool-calls.mdx` says whether an update may name a tool call that was never announced with `tool_call`, or how a client should treat it. The project treats it as a new tool call named by its `title` or id (`ORCH/src/acp/entries.ts:43`).
13. **`$/cancel_request` on context cancel.** The SDK sends it only when the caller passes a signal. The Go design sends it by default when a `Call` context ends. Agents may ignore it (`SCHEMA` `ProtocolLevel` description); for `session/prompt` the right cancel is `session/cancel`. Decide whether `Prompt` should send `session/cancel` when its context ends, or leave that to the caller.
