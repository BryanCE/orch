# L8 — orchd boot and migrations

## Boot: process start to first request

1. The module calls `startDaemon()` only when its entrypoint resolves to the running file (`orchd.ts:295-300`); startup constructs orchd services, settings/model services, `PtyHold`, and the initial `DaemonState` (`orchd.ts:110-155`). The held-PTY provider is bound before startup proceeds (`orchd.ts:122-123`).
2. It installs fatal/error and store/history reporting hooks and registers the finished-run and tool-execution observers (`orchd.ts:156-164`). It rejects a malformed launch credential (`orchd.ts:105-108,165`).
3. It resolves machine-wide registration and the per-store lock (`orchd.ts:86-103,166`). If either claim fails, startup returns without starting the RPC listener (`orchd.ts:166`). Details of the lock follow.
4. It reads current settings and sets logger level, then starts the RPC server with the handlers, TCP-port setting, subscriber/monitor settings, and bridge-attach callback (`orchd.ts:168-190`). The RPC server writes the token and binds its endpoint before returning (`rpc.ts:499-562`).
5. After the listener is bound, it closes orphaned host links, installs linked-process probing, starts following hosts, and warms adapter catalogues (`orchd.ts:192-201`).
6. It starts the settings watcher; reloads update capacity, host reconciliation, log level and, when model choices change, adapter catalogues (`orchd.ts:203-228`).
7. It creates the pane painter and presence-event publisher, then starts the liveness tick and loop watchdog (`orchd.ts:229-263`).
8. It starts the continuous work loop (`orchd.ts:264-278`) and a periodic outbox drain (`orchd.ts:279-286`). It registers SIGTERM/SIGINT handlers, logs `daemon.started`, and returns (`orchd.ts:288-292`). The RPC listener is already accepting connections at step 4; this later initialization runs before `startDaemon` returns.

## `orchd.lock`

`LOCK_RECORD` fields are `pid` (positive integer), `codeHash` (string), `startedAt` (string), and optional `startToken` (string) (`packages/orch/src/protocol/discovery.ts:34-40`). Acquisition ensures the orch dir exists and atomically creates the lock with JSON plus newline; record values are current PID, entrypoint code hash, ISO timestamp, and process start token (`packages/orch/src/daemon/server/ownership.ts:108-120`). Exclusive create/reclaim is retried at most twice (`ownership.ts:18-42`).

Stale detection refuses reclamation if `lockHolderIsLive` proves the recorded process identity live; otherwise it probes the socket and reclaims only when no live socket answers. Probe errors do not prove absence (`packages/orch/src/daemon/server/ownership.ts:88-98`; `packages/orch/src/daemon/client/process.ts:125-130`). The identity-aware lock reader treats malformed/unreadable records as no holder, and a PID that is alive but whose start identity does not match as invalid (`process.ts:117-123`). A second orchd whose registration or lock claim fails logs `daemon.refused` and returns before listener startup (`orchd.ts:86-103,165-166`). Lock acquisition source:

```ts
export function acquireDaemonLock(orchDir: OrchDir, socketProbe: SocketProbe = () => false): boolean {
  ensurePrivateDir(orchDir);
  const file = daemonRuntimeFiles(orchDir).lock;
  const record: LockRecord = {
    pid: process.pid,
    codeHash: currentCodeHash(),
    startedAt: new Date().toISOString(),
    startToken: processStartToken(process.pid),
  };

  // Same atomicity requirement as registration: use acquireExclusiveFile.
  return acquireExclusiveFile("acquire daemon lock", file, `${JSON.stringify(record)}\n`, () => canReclaim(socketProbe, orchDir)).acquired;
}
```
`packages/orch/src/daemon/server/ownership.ts:109-120`

## Runtime endpoint files

- `orchd.sock`: `startRpcServer` first tries to bind the Unix socket. On Windows, after binding it writes an empty marker with `PRIVATE_FILE_MODE`; on POSIX the bind creates the socket filesystem entry. A stale socket may be unlinked only if reclaimable; otherwise startup falls back to loopback TCP (`packages/orch/src/daemon/server/rpc.ts:452-460,574-590`). The socket is removed on server close (`rpc.ts:668-671`).
- `orchd.port`: written only for a bound TCP listener, as decimal port plus newline using `PRIVATE_FILE_MODE`; this includes a TCP-only fallback and the companion TCP listener (`rpc.ts:559-562,620-625,645-648`). It is unlinked after Unix bind and on server close (`rpc.ts:583-589,668-671`).
- `orchd.token`: `startRpcServer` mints 32 random bytes as lowercase hex, writes token plus newline with `PRIVATE_FILE_MODE`, then reapplies that mode with `chmodSync`; it happens before binding (`rpc.ts:476-485,539`). Removed on server close (`rpc.ts:668-671`).
- Paths are derived from `DAEMON_FILES` (`packages/orch/src/protocol/discovery.ts:14-20`) and resolved by `endpointPaths` (`packages/orch/src/daemon/client/wire.ts:46-50`).

## Line protocol versus HTTP; request dispatch and response

Each socket's data handler is `envelopeReader`; TCP requires the bearer token, while Unix transport passes `null` (`packages/orch/src/daemon/server/rpc.ts:422-445`). An HTTP request begins with the exact HTTP start-line regex; if it does not match, the phase becomes line mode and the raw line is passed to `onLine`. A recognized start line enters HTTP-header/body phases. Source:

```ts
function readLine(socket: ExchangeSocket, phase: Phase, raw: string, options: EnvelopeOptions): Phase {
  const line = raw.replace(/\r$/, "");
  if (phase.at === "head") return line === "" ? openExchange(socket, phase.head, options) : { at: "head", head: withHeader(phase.head, line) };
  const next = phase.at === "start" ? readStartLine(socket, line) : phase;
  if (next.at === "lines") options.onLine(raw);
  return next;
}
```
`packages/orch/src/daemon/server/http-envelope.ts:149-155`; start-line recognition: `http-envelope.ts:56,81-103`.

HTTP parsing validates method/path, content length and (on TCP) bearer token; invalid method/path, missing length, unauthorized token, invalid JSON/body/caller return 405/404/411/401/400 respectively (`http-envelope.ts:81-115,117-144`). It extracts caller header text and parses it as JSON; malformed caller JSON gets 400 (`http-envelope.ts:70-79,117-140`). It builds route params, then emits one JSON-RPC line with request id 1 through `options.onLine` (`http-envelope.ts:134-145`). `attachConnection` routes this to `handleLine`; ordinary methods go through `dispatchRequest`, which invokes the selected handler and sends either reply or error (`rpc.ts:441-446,366-418` [handleLine], `rpc.ts:184-208`).

For a one-reply HTTP call, the response is HTTP 200 for a reply or the status mapped from the RPC error code; JSON body is the result or error object, with JSON content type, content length, and connection-close headers (`http-envelope.ts:62-70`). Streaming methods get an initial HTTP 200 with line-protocol content type and connection-close header (`http-envelope.ts:57,143`). Refusals use an HTTP status line, zero content length and connection-close; RPC errors are encoded via `errorResponse` and `callAnswer` (`http-envelope.ts:72-77,106-115`; `rpc.ts:84-96,176-182`). For line-protocol clients, replies/errors are encoded as RPC lines (`rpc.ts:84-96,184-208`).

## Migrations

`packages/orch/drizzle/` contains four timestamped migration directories: `20261206222251_fantastic_domino/`, `20261206234301_dazzling_mach_iv/`, `20261208004208_workable_trish_tilby/`, and `20261211231207_classy_sersi/`. Each directory has `migration.sql` and `snapshot.json` (example listings: `packages/orch/drizzle/20261206222251_fantastic_domino/`; `packages/orch/drizzle/20261211231207_classy_sersi/`). The first SQL migration begins by creating `agent_endings` (`migration.sql:1-7`); the last creates `orch_pairs` and its index (`packages/orch/drizzle/20261211231207_classy_sersi/migration.sql:1-10`). The migration folder is resolved at package root and passed to Drizzle's SQLite migrator (`packages/orch/src/store/connection.ts:140-147,251-254`).

Before migration, `predatesMigrations` detects an existing non-SQLite table without `__drizzle_migrations` and refuses it (`connection.ts:211-224,251-256`). Otherwise `migrate(opened.orm, { migrationsFolder })` applies the shipped migrations. Exact apply code:

```ts
function applyMigrations(opened: OpenDatabase, path: string, orchDir: OrchDir): void {
  try {
    if (predatesMigrations(opened.orm)) throw new Error("it has orch's tables but no record of the migrations that create them");
    migrate(opened.orm, { migrationsFolder: migrationsFolder() });
  } catch (error) {
    opened.client.close();
    const reason = errorMessage(error);
    const live = livePresenceHolders(orchDir).workers.length > 0 ? " Live workers hold this store; close them first." : "";
    throw new Error(`orch: ${path} does not match orch's migrations (${reason}).${live} ${openRemedy(orchDir, reason)}`);
  }
}
```
`packages/orch/src/store/connection.ts:251-261`

The TS source delegates applied-migration table schema, migration hash/tag computation/comparison, and the transaction boundary to Drizzle's `migrate`; those details are **not found** in the requested project source. It identifies `__drizzle_migrations` by name only (`connection.ts:215-224`); its columns and hash/tag rules are **not found** in the inspected source. No separate project-level transaction wraps `migrate` (`connection.ts:251-261`).

## Pragmas on open

In order, after opening the database: `foreign_keys = ON`, `busy_timeout = 5000`, migrations, `journal_mode = WAL`, `synchronous = NORMAL` (`packages/orch/src/store/connection.ts:355-375`). The first two are explicitly described as connection-state/non-writing; journal mode is applied only after the migration/refusal guard (`connection.ts:364-374`).
