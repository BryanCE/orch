| file:line | function | job (connect / frame lines / both) | endpoint discovery it uses |
|---|---|---|---|
| `packages/orch/src/daemon/client/rpc.ts:34` | `connect` | connect | Receives a unix socket path or port; TCP uses `127.0.0.1`. |
| `packages/orch/src/daemon/client/rpc.ts:86` | `dialEndpoint` | connect | Dials the supplied endpoint; skips an absent unix-socket path. |
| `packages/orch/src/daemon/client/rpc.ts:105` | `connectDaemon` | connect | `endpointPaths(orchDir)`: unix socket first, then port read from `orchd.port`. |
| `packages/orch/src/daemon/client/rpc.ts:140` | `rpcCall` | connect | Calls `connectDaemon`; discovers unix socket then advertised loopback port. |
| `packages/orch/src/daemon/client/rpc.ts:169` | `subscribeEvents` (`connect` closure) | connect | Calls `connectDaemon` initially and on reconnect; re-reads `orchd.port`. |
| `packages/orch/src/daemon/client/socket.ts:16` | `daemonEndpoints` | connect | Uses `daemonRuntimeFiles(orchDir)`, includes existing unix socket then valid port from `orchd.port`. |
| `packages/orch/src/daemon/client/socket.ts:64` | `daemonReply` | connect | Iterates `daemonEndpoints`; requests each discovered endpoint until it replies. |
| `packages/orch/src/daemon/client/socket.ts:92` | `openJsonLineLink` | both | Receives a unix socket path or port; TCP uses `127.0.0.1`. Buffers socket data and emits complete lines. |
| `packages/orch/src/daemon/client/socket.ts:174` | `requestJsonLine` | both | Receives a unix socket path or port; TCP uses `127.0.0.1`. Buffers until first complete response line. |
| `packages/orch/src/daemon/client/wire.ts:350` | `framedLineReader` | frame lines | No discovery; frames a supplied readable stream at newline boundaries. Used for RPC sockets and host-link child stdout/stderr. |
| `packages/orch/src/daemon/client/wire.ts:365` | `readJsonMessages` | frame lines | No discovery; uses `framedLineReader` on an RPC socket, then parses RPC lines. |
| `packages/orch/src/daemon/client/serve.ts:25` | `dialOrchd` | connect | Ensures orchd is running, then calls `connectDaemon` (unix socket, then port file). |
| `packages/orch/src/daemon/client/serve.ts:31` | `serveHostLink` | connect | Uses injected `dial`, or `dialOrchd`; pipes the host link to this host's orchd. |
| `packages/orch/src/hosts/link.ts:471` | `HostLink.attempt` | both | Starts `orch host serve` through the configured SSH host destination; frames child stdout and stderr with `framedLineReader`. Stdout carries RPC JSON lines; stderr is diagnostic text. |
| `packages/orch/src/daemon/server/http-envelope.ts:81` | `readBody` | frame lines | No discovery; splits the complete HTTP request body into non-empty newline-delimited request lines. |
| `packages/orch/src/daemon/server/http-envelope.ts:104` | `envelopeReader` | frame lines | No discovery; incrementally frames HTTP bytes/headers and dispatches body lines for `/rpc` or `/next`. |
| `packages/orch/extensions/claude/daemon.ts:60` | `post` | connect | Uses configured daemon socket first; on failure reads the configured port and token files, then uses `127.0.0.1:<port>` with Bearer auth. |
| `packages/orch/extensions/claude/daemon.ts:73` | `exchange` | both | Calls `post`; sends newline-delimited requests and splits the HTTP response body into JSON lines. |
| `packages/orch/src/adapters/opencode-server.ts:82` | `awaitUrl` | frame lines | No orchd discovery; reads newline-delimited JSON announcements from the OpenCode server process stdout to obtain its URL. |
| `packages/web/src/server/daemon.ts:65` | `connectEndpoint` | connect | Receives unix socket path or configured host/port; TCP endpoint comes from `ORCH_DAEMON_HOST` and `ORCH_DAEMON_PORT` (defaults to loopback and port 3716). |
| `packages/web/src/server/daemon.ts:103` | `connectDaemon` | connect | Uses orchd's runtime socket path first; on absent/refused socket connects to configured host/port. |
| `packages/web/src/server/daemon.ts:119` | `readLines` | frame lines | No discovery; buffers daemon socket data and parses complete newline-delimited JSON messages. |
| `packages/web/src/server/daemon.ts:144` | `daemonRpc` | connect | Calls `connectDaemon`; sends one RPC request and reads its response through `readLines`. |
| `packages/web/src/server/daemon.ts:172` | `daemonEventStream` (`connect` closure) | connect | Calls `connectDaemon` and reconnects after disconnect; bridges `readLines` output to SSE. |
