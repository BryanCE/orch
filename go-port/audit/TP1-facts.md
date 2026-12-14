# TP1 facts

## packages/orch/src/commands/lock.ts:32 (`awaitLock`)
- timer: `packages/orch/src/commands/lock.ts:32`; Go twin `packages/orch-go/internal/commands/lock.go:64`
- waits for: orchd to release the requested command lock and answer `run`.
- changed by: lock ownership is changed in orchd by command-lock handling and command-unlock handling; those implementations were not traced.
- event today: none; this client reissues `command-lock` RPC.
- callers: `packages/orch/src/commands/lock.ts:62` (`cmdLock`).

## packages/orch/src/commands/spawn/report.ts:67 (`awaitAgentsUp`)
- timer: `packages/orch/src/commands/spawn/report.ts:67`; Go twin `packages/orch-go/internal/commands/spawn/index/report.go:107`
- waits for: spawned agents to report their harness startup signal in status.
- changed by: agent startup presence is reported by harness/session code; exact writers were not traced.
- event today: status is queried over RPC, but no notification wakes this loop.
- callers: `packages/orch/src/commands/spawn/report.ts:91` (`confirmAgentsCameUp`), called by `confirmFleetCameUp` at `packages/orch/src/commands/spawn/report.ts` (caller line not checked).

## packages/orch/src/backends/tmux/index.ts:366 (`awaitStatus`)
- timer: `packages/orch/src/backends/tmux/index.ts:366`; Go twin `packages/orch-go/internal/backends/tmux/index.go:318`
- waits for: the requested agent status to be recorded in presence.
- changed by: `RecordAgentStatus`, `packages/orch-go/internal/presence/store.go:711`.
- event today: none; this backend re-reads status.
- callers: `packages/orch/src/backends/tmux/index.ts:179` (`agentStatus.wait`).

## packages/orch/src/setup/smoke.ts:98 (`runSetupSmoke`)
- timer: `packages/orch/src/setup/smoke.ts:98`; Go twin `packages/orch-go/internal/setup/smoke/smoke.go:127` and `:185`
- waits for: the smoke agent's result to become readable from presence.
- changed by: the agent reports its result through orchd; the writer was not traced.
- event today: none; `runSetupSmoke` samples through `readSmokeResult`.
- callers: `packages/orch/src/commands/setup.ts:190`.

## packages/orch-go/internal/setup/smoke/smoke.go:127, :185 (`RunSetupSmoke`)
- timer: `packages/orch-go/internal/setup/smoke/smoke.go:127`, `:185`; TypeScript twin `packages/orch/src/setup/smoke.ts:98`
- waits for: the smoke agent's result to become readable from presence.
- changed by: the agent reports its result through orchd; the writer was not traced.
- event today: none; `RunSetupSmoke` samples the stored result.
- callers: not checked.

Not checked: all other `poll` and `pause` rows in TM1–TM7, including the twin's callers and exact state writers/events for the rows above where stated as not traced. This includes TM1 `mod-api.ts:33`, `opencode-server.ts:324`, `opencode-session.ts:109`, `backends/tmux/index.ts:366`; TM2 `commands/dispatch.ts:259`, `daemon/server/held-ending.ts:25`, `daemon/client/socket.ts:38`; TM3 `daemon/server/terminal-relaunch.ts:32`, `settings/storage.ts:76`; TM4 `backends/tmux/index.go:318`, `backends/tool-exec.go:94`; TM5 `commands/lock.go:64`, `commands/spawn/index/report.go:104`, `control/dispatch/dispatch.go:465`, `control/links/close-attempt.go:71`, `daemon/client/process.go:181`, `daemon/client/reach.go:155`, `daemon/client/socket.go:101`; TM6 `daemon/server/held-ending.go:80`, `daemon/server/terminal-relaunch.go:57`; TM7 `setup/io.go:500`, `util/util.go:274,276,280`.
