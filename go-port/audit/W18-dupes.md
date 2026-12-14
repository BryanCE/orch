# Wave 18: the duplication check's findings

Read `go-port/audit/AGENT-RULES.md`. Go only. Run nothing. `go run ./tools/dupes` reports two
functions with the same body shape. For your section: read both functions, write one unexported
function that holds what they share and takes what differs as parameters (a value, a constructor
function, or a type parameter), and make each named function a short call of it. Behaviour, exported
names, signatures and error texts stay exactly as they are. No `any`, no `interface{}`, no reflection,
no JSON round trip. If the two bodies differ in more than their types and two or three values, report
what differs in one line and change nothing.
Report: `done: <file>: <the shared function's name>` or `left: <why>`.

## D1
`packages/orch-go/internal/agent/read.go`: `resultReading`, `sessionReading`, `tailReading` are the
same code three times. One generic function, three callers.

## D2
`packages/orch-go/internal/apigen/settings-types.go` `SettingsTypes` and
`packages/orch-go/internal/apigen/settings-values.go` `SettingsValues` are the same code twice.

## D3
`packages/orch-go/internal/daemon/server/council/council.go`: `ConveneCouncil` and `CouncilRound` are
the same code twice.

## D4
`packages/orch-go/internal/daemon/server/status-events.go`: `AskingEventFromRow` and
`TransitionEventFromRow` are the same code twice.

## X2: an exited agent whose process is gone takes no more reports (both sides, with tests)

Seen: after `orch close` of a done agent the monitor printed `done→exited`, then `exited→done`, then
`exited` again. The process sent one last status report as it ended; orchd wrote it after the liveness
pass had already written `exited`. `acceptStatusReport` checks that the agent exists and nothing else.

TypeScript, `packages/orch/src/daemon/server/status-report.ts`:
- Add, above `acceptStatusReport`:
  ```ts
  /** Whether a report for this agent was sent by a process that has since ended: its row says exited
   *  and its process is dead. A relaunched agent has a live process, so its reports are taken. */
  function reportIsLate(orchDir: OrchDir, key: string): boolean {
    const entry = loadPresence(orchDir).get(key);
    return entry?.status?.state === "exited" && entry.liveness === "dead";
  }
  ```
  `loadPresence` is already imported there (the liveness pass uses it); the map is keyed by agent id.
- In `acceptStatusReport`, right after the `does not exist` check:
  ```ts
  // Writing a late report would bring an ended agent back as done; the monitor would then see it exit twice.
  if (reportIsLate(orchDir, key)) return { ok: true };
  ```
Go, `packages/orch-go/internal/daemon/server/status-report.go`: the same function `reportIsLate(ctx, db,
key) (bool, error)` reading the same held presence the liveness pass reads (see how the pass near L575
gets `held` and reads `entry.Status` and `entry.Liveness`), and the same early return in
`AcceptStatusReport` right after `existingAgentView`, returning the zero `ReportAccepted` the function
returns for an accepted report with no change (read what its other returns build).

Tests:
- `packages/orch/scripts/parity/daemon/server/status-report.ts` already records `acceptStatusReport`
  calls (L41). Add one case: the fixture agent `worker-b` (it has no live process: read
  `scripts/parity/store/fixture.ts`; if `worker-b` is not dead there, use the fixture agent that is),
  first `writeAgentState(orchDir, <id>, { state: "exited", finishedAt: 50 }, 50)`, then
  `acceptStatusReport` with `{ state: "done" }` at 60, and record the agent's status row state after it
  (the same way the neighbouring cases read the row). It stays `exited`.
- The Go test that reads this script (grep `daemon/server/status-report.ts` under
  `packages/orch-go/internal/daemon/server/*_test.go`) handles the new case the same way it handles the
  existing `acceptStatusReport` cases; if it switches on `call.Fn` only, nothing changes there.
Report: `done: <files>` or `blocked: <exact reason>`.
