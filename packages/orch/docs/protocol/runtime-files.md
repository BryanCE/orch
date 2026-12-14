# orchd runtime files

orchd writes five small files so that other processes can find it and tell whether it is alive. Clients read them to dial the daemon. A starting daemon reads them to decide whether another daemon holds the machine or the orch directory. These files are the daemon's runtime files, not state: state lives in the store and travels over the daemon socket.

## Where they live

- `orchd.registration` lives in the discovery directory. The directory is the first of these that is set: `ORCH_DAEMON_DISCOVERY_DIR`, then `XDG_RUNTIME_DIR`, then `LOCALAPPDATA` on Windows. When none is set, it is `orchd-<home>` under the system temp directory. `<home>` is the home folder path with every character outside `a-z`, `A-Z`, `0-9`, `_`, `.` and `-` replaced by `_`.
- The other four files live in the orch directory. The orch directory is the value of `ORCH_DIR` when that variable is set, even when it is empty. Otherwise it is `.orch` under the home folder. The home folder is `HOME`, or the account home when `HOME` is not set.
- The orch directory has mode 0700. orchd makes it private before it takes the lock.

## orchd.registration

Created when orchd starts, before it takes the lock. Removed when orchd shuts down cleanly and when it re-executes itself. The file is claimed by an exclusive create. A registration whose recorded instance is not live is replaced.

Encoding: one JSON object, then a line feed.

| Field | JSON type | Required | Meaning |
|---|---|---|---|
| `orchDir` | string | required | Absolute path of the orch directory this daemon serves. |
| `pid` | integer | required | Process id of the daemon. Positive. |
| `startToken` | string | required | Token that identifies this process start. Its format is platform specific. |
| `osSide` | string | required | Operating system of the daemon: `linux`, `windows` or `darwin`. |
| `socket` | string | required | Path of the Unix socket. |
| `token` | string | required | The daemon's credential. Same value as `orchd.token`. |
| `port` | string | required | Loopback TCP port in decimal. |

Schema: `components.schemas.DaemonRegistration`.

Permissions: mode 0600.

Example:

```json
{"orchDir":"/home/alice/.orch","pid":1234,"startToken":"8123456","osSide":"linux","socket":"/home/alice/.orch/orchd.sock","token":"0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef","port":"43123"}
```

## orchd.lock

Created in the orch directory after the registration is claimed. Removed when orchd shuts down cleanly and when it re-executes itself. A lock whose holder is not live is replaced.

Encoding: one JSON object, then a line feed.

| Field | JSON type | Required | Meaning |
|---|---|---|---|
| `pid` | integer | required | Process id of the daemon that holds the orch directory. Positive. |
| `codeHash` | string | required | First 12 hexadecimal characters of the SHA-256 digest of the orchd entry file. The value `unknown` when no entry file is found. |
| `startedAt` | string | required | ISO 8601 time when the daemon took the lock. |
| `startToken` | string | optional | Token that identifies this process start. Omitted when the OS cannot report one. |

Schema: `components.schemas.LockRecord`.

Permissions: mode 0600.

Example:

```json
{"pid":1234,"codeHash":"a1b2c3d4e5f6","startedAt":"2026-12-13T09:00:00.000Z","startToken":"8123456"}
```

## orchd.token

Written when the daemon starts its RPC server. Removed when the server closes.

Encoding: 32 random bytes as 64 lowercase hexadecimal characters, then a line feed. The file is not JSON and has no fields.

Schema: none.

Permissions: mode 0600. The daemon sets the mode again after writing.

Example:

```text
0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef
```

## orchd.port

Written after the TCP listener binds on loopback. Removed when the Unix socket binds, and when the server closes.

Encoding: the bound port as a decimal integer, then a line feed. The value is from 1 to 65535.

Schema: `components.schemas.DaemonPort` describes the number only. The line feed is not in the schema.

Permissions: mode 0600.

Example:

```text
43123
```

## orchd.sock

Created when the daemon binds its Unix socket. Removed when the server closes.

On Windows, a named pipe leaves no path. The daemon writes an empty marker file at this path after it binds, and clients then use `orchd.port`.

Encoding: the Unix socket has no content. The Windows marker is an empty file.

Schema: none.

Permissions: the Windows marker has mode 0600. The Unix socket mode is not confirmed. See section 6.

## The lock

A starting daemon decides whether another daemon is alive with these steps.

1. Read `orchd.registration`. If it is missing or does not parse, no daemon holds the machine.
2. Create `orchd.registration` exclusively. The create writes a staging file and links it to the final name, so a reader never sees a partial file.
3. If the create fails, read the existing registration. Its recorded instance is live only when all of these hold:
   1. The pid is a running process. On Linux, a zombie process is not running.
   2. The OS reports a start token for that pid.
   3. The reported token equals the `startToken` in the record.
   If the instance is live, the new daemon refuses to start and logs the refusal.
4. If the instance is not live, delete the registration and try the exclusive create once more.
5. Ask the running daemon whether it answers. The daemon sends a `daemon-status` request to the socket, then to the port, with a 200 ms budget. Any reply means a daemon answers.
6. Create `orchd.lock` exclusively. If the create fails, read the existing lock. Its holder is live only when the pid is a running process and, when the lock has a `startToken`, the OS reports the same token for that pid. When the lock has no `startToken`, the pid alone decides. A pid whose token the OS cannot report is covered in section 6.
7. The lock is reclaimed only when its holder is not live and the probe from step 5 gets no answer. A reclaimed lock is deleted, and the exclusive create runs once more. If the lock is still held, the new daemon releases its registration and refuses to start.

Pid reuse is caught by the start token. A restarted process, or a pid the OS gives to another process, reports a different token. Its record then names a dead instance.

The start token comes from the OS. On Linux it is field 22 of `/proc/<pid>/stat`, the start time in clock ticks. On Windows it is the process start time in ticks. On other platforms it is the `lstart` value that `ps` prints for the pid.

## How a client finds the daemon

1. Read the orch directory from `ORCH_DIR`, or use the default.
2. Read `orchd.registration` from the discovery directory. Use it only when its `orchDir` equals the orch directory, after both are resolved to absolute paths, and its recorded instance is live by step 3 of the lock. Then take `socket`, `port` and `token` from it.
3. Otherwise take the paths of `orchd.sock`, `orchd.port` and `orchd.token` from the orch directory.
4. Read the token from its file, and trim the line feed. A client sends the token in its hello or session claim request.
5. Dial the Unix socket path when that path exists. If that fails, read `orchd.port`, accept a value from 1 to 65535, and dial `127.0.0.1` on that port.
6. When no endpoint exists, the daemon is absent. When an endpoint exists but does not answer in time, the daemon is unreachable.
7. After a connection opens, the client writes newline-framed JSON requests. orchd checks the token on TCP connections. It does not check the token on Unix socket connections.

## Not yet specified

1. The token check differs by transport, as step 7 of the client section states. Source: `packages/orch/src/daemon/server/rpc.ts:442`. No schema covers it.
2. `orchd.token` has no schema. Source: `packages/orch/src/daemon/server/rpc.ts:478-485`.
3. The Unix socket mode. The code paths read set no mode. Unconfirmed. Source: `packages/orch/src/daemon/server/rpc.ts:580-593`.
4. The Windows marker mode and its empty content have no schema. Source: `packages/orch/src/daemon/server/rpc.ts:451-460`.
5. The start token format is platform specific, and no schema states it. Source: `packages/orch/src/process-identity.ts:136-141`.
6. The `unknown` value of `codeHash` has no schema statement. Source: `packages/orch/src/daemon/server/ownership.ts:90-94`.
7. The 200 ms probe budget. Source: `packages/orch/src/daemon/server/state.ts:67-74`. The Go budget is `socketAnswerTimeoutMs`, read at `packages/orch-go/internal/daemon/server/state-functions.go:44`. Its value is unconfirmed.
8. Staging files named `<path>.<pid>.<random>` exist briefly beside each exclusive target. Source: `packages/orch/src/util.ts:302-321`, `packages/orch-go/internal/util/util.go:409-431`.
9. Discovery directory mode. The TypeScript code creates it with the default mode. The Go code uses 0700. Defect: the TypeScript code must create it with mode 0700. Source: `packages/orch/src/daemon/server/ownership.ts:65`, `packages/orch-go/internal/daemon/server/ownership.go:131`.
10. A lock holder whose start token the OS cannot report. The TypeScript code treats it as live. The Go code treats it as not live. Defect: both must apply one rule. Source: `packages/orch/src/daemon/client/process.ts:90`, `packages/orch-go/internal/daemon/client/process.go:147-155`.
11. Lock field validation. The TypeScript code checks every field against `LOCK_RECORD`. The Go code checks only JSON syntax and a positive pid. Defect: the Go code must check every field. Source: `packages/orch/src/daemon/client/process.ts:103-111`, `packages/orch-go/internal/daemon/client/process.go:110-124`.
12. Lock `startToken` when unknown. The TypeScript code omits the key. The Go code writes `null`, which `LockRecord` rejects. Defect: the Go code must omit the key. Source: `packages/orch/src/daemon/server/ownership.ts:116`, `packages/orch-go/internal/daemon/server/ownership.go:241`, `packages/orch-go/internal/orchd/orchd.gen.go:5709-5710`.
13. Registration field validation. The TypeScript code uses Zod. The Go code checks non-empty strings and a positive pid, and its `int64` pid can exceed the JavaScript safe integer range. Defect: both must apply the same checks. Source: `packages/orch/src/daemon/client/process.ts:47-51`, `packages/orch-go/internal/daemon/client/process.go:48-61`.
14. Discovery root from the environment. The TypeScript code treats an empty `ORCH_DAEMON_DISCOVERY_DIR` or `XDG_RUNTIME_DIR` as set. The Go code treats an empty value as unset. Defect: both must treat an empty value as unset. Source: `packages/orch/src/daemon/client/runtime-files.ts:14-15`, `packages/orch-go/internal/daemon/client/runtime-files.go:18-20`.
