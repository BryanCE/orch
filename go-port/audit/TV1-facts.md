# TV1 — orchd coming up

## TIMER
- `packages/orch/src/commands/daemon.ts:46-61` (`waitForDaemon`): retries `daemon-status` RPCs, with a 5-second deadline, up to 100 attempts, 50ms fixed delay, and at most 300ms per RPC. It returns once orchd answers with a new `startedAt` (if one was supplied), otherwise reports `timed out waiting for orchd`. This is used by `startDaemon` after detached start (`daemon.ts:150-153`); `startDaemon` also calls `awaitDaemonProbe` before judging a live lock (`daemon.ts:130-132`).
- `packages/orch/src/daemon/client/reach.ts:78-84` (`awaitDaemonProbe`): checks `daemon-status`, sleeps 50ms between unanswered probes, and repeats to a deadline. It handles the lock-taken/socket-not-yet-bound window and the start grace period. `ensureDaemon` first probes (`reach.ts:189-195`), grace-probes a live lock (`reach.ts:198-203`), starts orchd, then probes through the 5-second start grace (`reach.ts:207-212`).

## WRITES
- `packages/orch/src/commands/daemon.ts:123-154` (`startDaemon`) is the explicit `orch daemon start` path. It refuses a second machine-wide daemon, probes an existing one, and if needed terminates a wedged lock-holder or clears stale runtime files before starting. `--fg` uses `runForeground` at `daemon.ts:145-148`; otherwise it calls `daemonize` at `daemon.ts:150` and awaits status at `daemon.ts:153-154`.
- `packages/orch/src/daemon/client/reach.ts:189-212` (`ensureDaemon`) is the lazy-start path used by daemon-dependent commands. When no live lock holder answers, it clears stale runtime endpoints if necessary, calls `daemonize` at `reach.ts:207`, then waits for an RPC answer.
- The detached spawn is `packages/orch/src/daemon/client/process.ts:224-244` (`daemonize`): it uses `spawn(command, commandArgs, { detached: true, stdio: ["ignore", "ignore", "ignore"], env: daemonEnv(process.env) })`, then `unref()`s the child. TypeScript entrypoints use `process.execPath` plus runtime-specific `entrypointArgs` (`process.ts:211-220`).
- The foreground spawn is `packages/orch/src/daemon/client/process.ts:251-260` (`runForeground`): `detached: false`, `stdio: "inherit"`, same filtered environment and entrypoint resolution; caller awaits the child's exit.
- `packages/orch/src/daemon/server/orchd.ts:107-286` (`startDaemon`) initializes services, claims daemon ownership (`:161`), then starts the RPC server (`:167`). Only after the server is started does it configure the subsystems, start loops, and log `daemon.started` (`:285`).

## EVENT
- `packages/orch/src/daemon/server/rpc.ts:479-493` (`listen`) resolves when Node emits the server's `listening` event. `bindUnix` awaits that at `rpc.ts:590-615`; after binding it marks a Windows socket path and removes an old port file (`rpc.ts:594-608`). For a Unix endpoint, `startRpcServer` then starts a companion loopback TCP listener when configured and returns the RPC server (`rpc.ts:567-572`). The Unix socket is therefore accepting connections before `startRpcServer` resolves.
- If Unix binding is unavailable, `startRpcServer` binds loopback TCP (`rpc.ts:573-580`), writes the chosen port file only after the listener is listening (`rpc.ts:575-578`), then returns. A configured/Windows companion TCP listener likewise writes its port after listening (`rpc.ts:631-643`).
- Thus the readiness event exists inside orchd (the listener's `listening` event), but no cross-process notification is wired to the starter; the callers learn readiness when a status RPC connects and answers.

## OUTSIDE
- No other program starts orchd in the inspected paths. The CLI/client starts the daemon process; orchd itself binds its socket/pipe or loopback TCP endpoint. OS process creation and listener readiness are external events, but orch's current cross-process readiness observation is an RPC probe.

## DESIGN
- Replace repeated readiness probes with a one-shot readiness notification from the spawned daemon, emitted only after `startRpcServer` has completed binding and handled by the starter through an IPC channel; retain a deadline for a daemon that exits or never binds. The `listening` event at `packages/orch/src/daemon/server/rpc.ts:479-493` is the precise wake point. The pre-existing-daemon case still needs a connection/readiness event rather than a spawn notification.

Not checked: none.
