# S2 — orchd presence files

## Format

- `orchd.registration` is a machine-wide discovery file, not under `$ORCH_DIR`: its root is `ORCH_DAEMON_DISCOVERY_DIR`, then `XDG_RUNTIME_DIR`, then Windows `LOCALAPPDATA`, else the temp directory plus a sanitized home name (`packages/orch/src/daemon/client/runtime-files.ts:13-19`; `packages/orch-go/internal/daemon/client/runtime-files.go:17-41`). The JSON object is atomically created as one line with a trailing LF (`packages/orch/src/daemon/server/ownership.ts:52-72`; `packages/orch-go/internal/daemon/server/ownership.go:118-149`). Required fields: `orchDir: string`, `pid: positive integer`, `startToken: string`, `osSide: host OS enum`, `socket: string`, `token: string`, `port: string`. The endpoint paths and token identify how to dial the registered daemon.
- Under `$ORCH_DIR`, `orchd.lock` is atomically created as one JSON object plus LF (`packages/orch/src/daemon/server/ownership.ts:108-121`; `packages/orch-go/internal/daemon/server/ownership.go:217-246`). Fields: `pid: positive integer`, `codeHash: string`, `startedAt: string` (ISO timestamp), optional `startToken: string` (omitted when unavailable). The lock record identifies the daemon claiming this orch directory.
- `orchd.token` contains 32 random bytes encoded as 64 lowercase hexadecimal characters, then LF; mode is made private (`packages/orch/src/daemon/server/rpc.ts:478-485`; `packages/orch-go/internal/daemon/server/rpc.go:1482-1497`).
- `orchd.port` contains the bound loopback TCP port as a decimal integer and LF (`packages/orch/src/daemon/server/rpc.ts:644-648`; `packages/orch-go/internal/daemon/server/rpc.go:1527-1529`). Valid range is 1–65535 (`packages/orch/src/protocol/discovery.ts:46-47`).
- `orchd.sock` is the bound Unix socket path on Unix. On Windows, where a named pipe does not create a stat-able path, the daemon writes an empty marker file after binding; clients use the port file as fallback (`packages/orch/src/daemon/server/rpc.ts:451-460`; `packages/orch-go/internal/daemon/server/rpc.go:1415-1423`). If Unix binding succeeds, the old port file is removed; shutdown removes socket, port, and token (`packages/orch/src/daemon/server/rpc.ts:580-593, 687-699`; `packages/orch-go/internal/daemon/server/rpc.go:1260-1266, 1400-1423`).
- Names and locations: `orchd.registration`, `orchd.lock`, `orchd.sock`, `orchd.port`, `orchd.token` (`packages/orch/src/protocol/discovery.ts:13-20`; Go constants: `packages/orch-go/internal/orchd/constants.gen.go:8-13`).

## Example

Built from the registration writer's record shape (`packages/orch/src/daemon/server/ownership.ts:53-62`):

```json
{"orchDir":"/home/alice/.orch","pid":1234,"startToken":"start-token","osSide":"linux","socket":"/home/alice/.orch/orchd.sock","token":"0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef","port":"43123"}
```

The file ends with LF. Values are illustrative; paths, pid, process token, port, and random credential come from the running daemon.

## Writers and readers

| file:line | language | operation |
|---|---|---|
| `packages/orch/src/daemon/server/ownership.ts:52-72` | TypeScript | writes `orchd.registration` |
| `packages/orch/src/daemon/server/ownership.ts:78-88` | TypeScript | removes registration on release |
| `packages/orch/src/daemon/client/process.ts:47-58` | TypeScript | reads/parses registration |
| `packages/orch/src/daemon/client/runtime-files.ts:13-34` | TypeScript | resolves registration/runtime paths |
| `packages/orch-go/internal/daemon/server/ownership.go:118-149` | Go | writes `orchd.registration` |
| `packages/orch-go/internal/daemon/server/ownership.go:154-169` | Go | reads registration to release it; removes it |
| `packages/orch-go/internal/daemon/client/process.go:47-62` | Go | reads/parses registration |
| `packages/orch-go/internal/daemon/client/runtime-files.go:17-56` | Go | resolves paths; lists ownership files |
| `packages/orch/src/daemon/server/ownership.ts:108-121` | TypeScript | writes `orchd.lock` |
| `packages/orch/src/daemon/server/ownership.ts:125-132` | TypeScript | removes lock on release |
| `packages/orch/src/daemon/client/process.ts:103-123` | TypeScript | reads/parses lock |
| `packages/orch/src/daemon/server/rpc.ts:606-610` | TypeScript | reads lock when deciding whether a socket can be reclaimed |
| `packages/orch/src/daemon/server/doctor/daemon.ts:72-77, 82-151` | TypeScript | reads lock for doctor checks |
| `packages/orch-go/internal/daemon/server/ownership.go:217-246` | Go | writes `orchd.lock` |
| `packages/orch-go/internal/daemon/server/ownership.go:258-262` | Go | removes lock on release |
| `packages/orch-go/internal/daemon/client/process.go:99-161` | Go | reads/parses lock and tests its holder |
| `packages/orch-go/internal/daemon/server/rpc.go:1387-1391` | Go | reads lock when deciding whether a socket can be reclaimed |
| `packages/orch-go/internal/daemon/server/doctor/daemon.go:48-102` | Go | reads lock for doctor checks |
| `packages/orch/src/daemon/server/rpc.ts:478-485` | TypeScript | writes `orchd.token` |
| `packages/orch/src/daemon/client/registration.ts:36-39` | TypeScript | reads token for session claim |
| `packages/orch/src/daemon/client/serve.ts:33-35` | TypeScript | reads token for peer hello |
| `packages/orch/src/daemon/client/wire.ts:18-25` | TypeScript | resolves token path through registration or runtime paths |
| `packages/orch-go/internal/daemon/server/rpc.go:1211-1214, 1482-1497` | Go | writes `orchd.token` |
| `packages/orch-go/internal/daemon/client/registration.go:35-43` | Go | reads token for session claim |
| `packages/orch-go/internal/daemon/client/serve.go:45-52` | Go | reads token for peer hello |
| `packages/orch-go/internal/daemon/client/wire.go:91-104` | Go | resolves endpoint/token path through registration or runtime paths |
| `packages/orch/src/daemon/server/rpc.ts:580-593, 631-648` | TypeScript | removes stale port file and writes `orchd.port` after TCP bind |
| `packages/orch/src/daemon/client/runtime-files.ts:38-49` | TypeScript | reads/parses port |
| `packages/orch/src/daemon/client/socket.ts:18-29` | TypeScript | reads port and probes socket path |
| `packages/orch-go/internal/daemon/server/rpc.go:1400-1403, 1452-1467, 1527-1529` | Go | removes stale port file and writes `orchd.port` after TCP bind |
| `packages/orch-go/internal/daemon/client/runtime-files.go:59-73` | Go | reads/parses port |
| `packages/orch-go/internal/daemon/client/socket.go:53-68` | Go | reads port and probes socket path |
| `packages/orch/src/daemon/server/rpc.ts:451-460, 580-593, 687-699` | TypeScript | marks Windows socket path; binds/unlinks endpoint |
| `packages/orch/src/daemon/client/socket.ts:23-29` | TypeScript | checks socket marker/path before dialing |
| `packages/orch-go/internal/daemon/server/rpc.go:1415-1423, 1260-1266` | Go | marks Windows socket path; binds/unlinks endpoint |
| `packages/orch-go/internal/daemon/client/socket.go:60-68` | Go | checks socket marker/path before dialing |

## Existing schemas

- `DAEMON_REGISTRATION` (`packages/orch/src/protocol/discovery.ts:25-35`), OpenAPI component `DaemonRegistration` (`packages/orch/protocol/openapi.json:21158-21205`).
- `LOCK_RECORD` (`packages/orch/src/protocol/discovery.ts:38-44`), OpenAPI component `LockRecord` (`packages/orch/protocol/openapi.json:21207-21234`).
- `DAEMON_PORT` (`packages/orch/src/protocol/discovery.ts:46-47`), OpenAPI component `DaemonPort` (`packages/orch/protocol/openapi.json:21236-21240`). These describe the port value, not its newline-framed file encoding.
- No schema describes the token file or the socket marker/endpoint.

## TypeScript/Go differences

- Lock parsing differs: TypeScript requires `pid`, `codeHash`, and `startedAt` to satisfy `LOCK_RECORD` (`packages/orch/src/daemon/client/process.ts:103-111`; schema `packages/orch/src/protocol/discovery.ts:38-44`); Go's `readLock` unmarshals and only rejects JSON errors or nonpositive pid (`packages/orch-go/internal/daemon/client/process.go:110-124`). Go therefore accepts lock objects with missing or wrong-typed non-pid fields that TypeScript rejects.
- Registration parsing is also not fully equivalent: TypeScript validates a positive JS integer and nonempty strings via Zod (`packages/orch/src/daemon/client/process.ts:47-51`; `packages/orch/src/protocol/discovery.ts:25-35`); Go checks nonempty required strings and positive pid after unmarshal (`packages/orch-go/internal/daemon/client/process.go:48-61`), but its `int64` pid can exceed JavaScript's safe-integer range.
- Port readers both trim, require an integral value in 1–65535, and accept numeric exponent notation (`packages/orch/src/daemon/client/runtime-files.ts:38-49`; `packages/orch-go/internal/daemon/client/runtime-files.go:59-73`). No other wire-format difference found.

Not checked: no test fixtures for these presence records; example is constructed from the writer's record shape. No runtime probing or commands run.
