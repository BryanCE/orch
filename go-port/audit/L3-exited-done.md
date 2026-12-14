# L3: exited agent reporting done

## Status-row writers and callers

| Side | `file:line` | Trigger | Checks current state before writing? |
|---|---|---|---|
| TS | `packages/orch/src/daemon/server/status-report.ts:93-95` `writeAgentStatus` → `recordAgentStatus` | Common writer for an agent's own reports and launch-run initialization | No; it merges the patch into the existing row. |
| TS | `packages/orch/src/daemon/server/status-report.ts:115` | An accepted harness status report, through `acceptStatusReport` | No; checks that the agent exists and that the report is for the local host, but not whether the row is exited. |
| TS | `packages/orch/src/daemon/server/status-report.ts:169` | orchd opens the launch run before the agent takes its prompt | No state patch is supplied; no current-state check. |
| TS | `packages/orch/src/daemon/server/held-ending.ts:23` | orchd stop/reload ends each PTY it holds | No state check; checks whether the agent record is already ended, then writes `exited`. |
| TS | `packages/orch/src/daemon/server/status-report.ts:100-102` `writeAgentState` → `recordAgentState` | Common place-free writer | No; it merges the patch into the existing row. |
| TS | `packages/orch/src/daemon/server/handlers/command-lock.ts:50` | Lock verdict moves an agent to `waiting` or back to `working` | Reads state in `stateOf` and guards some transitions in `blockedVerdict` / `ruleLock`, but does not require that the row is not exited before the write. |
| TS | `packages/orch/src/daemon/server/host-events.ts:46` | A linked host relays a transition/asking event for an agent placed on that host | No current-row state check. |
| TS | `packages/orch/src/daemon/server/status-report.ts:262` | Liveness pass finds a dead agent whose row is not already `exited` | Yes, it skips a missing row, `exited` state, and unrecognized state before writing `exited`. |
| Go | `packages/orch-go/internal/daemon/server/status-report.go:212-219` `WriteAgentStatus` → `presence.RecordAgentStatus` | Common writer for an agent's own reports and launch-run initialization | No; it merges the patch into the existing row. |
| Go | `packages/orch-go/internal/daemon/server/status-report.go:253` | An accepted harness status report, through `AcceptStatusReport` | No; checks existence and placement, but not whether the row is exited. |
| Go | `packages/orch-go/internal/daemon/server/status-report.go:369` | orchd opens the launch run before the agent takes its prompt | No state patch is supplied; no current-state check. |
| Go | `packages/orch-go/internal/daemon/server/held-ending.go:40-43` | orchd stop/reload ends each PTY it holds | No state check; checks whether the agent record is already ended, then writes `exited`. |
| Go | `packages/orch-go/internal/daemon/server/status-report.go:223-230` `WriteAgentState` → `presence.RecordAgentState` | Common place-free writer | No; it merges the patch into the existing row. |
| Go | `packages/orch-go/internal/daemon/server/handlers/command-lock.go:80` | Lock verdict moves an agent to `waiting` or back to `working` | Reads the state to decide some transitions, but does not require that the row is not exited before the write. |
| Go | `packages/orch-go/internal/daemon/server/host-events.go:109` | A linked host relays a transition/asking event for an agent placed on that host | No current-row state check. |
| Go | `packages/orch-go/internal/daemon/server/status-report.go:600` | Liveness pass finds a dead agent whose row is not already `exited` | Yes, it skips a missing row, `exited` state, and unrecognized state before writing `exited`. |

The underlying TS merge/write is `packages/orch/src/presence/store.ts:349-370`; Go's is `packages/orch-go/internal/presence/store.go:712-744`. Neither checks allowed state transitions. The Go held-ending writer is triggered by `EndHeldAgents` at `packages/orch-go/internal/daemon/server/held-ending.go:19-20`, matching TS `endHeldAgents` at `packages/orch/src/daemon/server/held-ending.ts:17-18`.

## exited → done

The late harness status report can move `exited` to `done`: `acceptStatusReport` calls `writeAgentStatus` at `packages/orch/src/daemon/server/status-report.ts:115` and Go `AcceptStatusReport` calls `WriteAgentStatus` at `packages/orch-go/internal/daemon/server/status-report.go:253`. The missing check is in the shared merge/write path (`packages/orch/src/presence/store.ts:366-370`, Go `packages/orch-go/internal/presence/store.go:732-744`): it applies a report's state without checking the row's current state or an allowed transition.

Held-process ending only writes `exited` (`packages/orch/src/daemon/server/held-ending.ts:23`; Go `packages/orch-go/internal/daemon/server/held-ending.go:40-43`), so it cannot itself change an exited row to done. The liveness pass also only writes `exited`; it skips rows already marked exited (`packages/orch/src/daemon/server/status-report.ts:258-262`; Go `packages/orch-go/internal/daemon/server/status-report.go:590-600`).

`packages/orch/src/agent-state.ts:10-32` lists the states and derives run-end/turn-state predicates; it has no table of allowed transitions for the writer to consult.
