# HTTP clients of orchd

`packages/orch/extensions/claude/daemon.ts:65-74` | paths `/rpc` and `/next` (`HTTP_PATHS.rpc`/`.next`) | POST | newline-delimited JSON RPC request lines; no `Content-Type` header is set | sends `self`, `tool-gate`, `await-answer`, `report-status`, `report-result`, `report-prompt`, `report-harness-event`, `control-outcome`, `ack`, `watch`, `attach`, `drop-question`, and `question` (`mod.ts:103-239, 312-378`; `hooks.ts:91-189`) | checks HTTP `ok`, then reads the whole response as text and decodes each newline-delimited RPC line (`daemon.ts:78-85`).

Dial (Claude): first HTTP over the Unix socket configured by plugin option `socket` (`http://orchd{path}`, `daemon.ts:68`); if that fails, reads advertised port from `portFile`, dials `127.0.0.1:<port>`, and sends `Authorization: Bearer <tokenFile>` (`daemon.ts:70-74`).

`packages/orch-go/internal/client/client.go:78-85` | path `/rpc` (`HTTPPathsRPC`) | POST | `application/x-ndjson` (`ContentTypesLines`) | typed `protocol.Call` methods, any method represented by the generated protocol client | reads the HTTP response as newline-delimited JSON server lines, returning the matching reply result or matching error (`client.go:87-118`).

Dial (Go): `New` (`client.go:29-76`) uses the orch dir's Unix socket if it exists; otherwise reads the advertised port and dials `127.0.0.1:<port>`. Reads `orchd.token`; sends its bearer token when nonempty (`client.go:47-59, 90-92`).

No other HTTP clients of orchd were found in the requested areas. The TS daemon RPC client used by `src/commands/`, `src/agent/`, `src/hosts/`, Pi/Codex extensions, and `web/src/server/` uses newline-framed JSON directly over `node:net` sockets, not HTTP (`packages/orch/src/daemon/client/rpc.ts:139-155`; `packages/orch/src/daemon/client/socket.ts:20-25, 62-80`; `packages/web/src/server/daemon.ts:13-14`). The web browser calls TanStack server functions; those server functions use the same raw-socket daemon RPC client, not orchd HTTP.
