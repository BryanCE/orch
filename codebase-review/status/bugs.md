| bug | build (Go/TS/both) | status | evidence (path:line) | what is left (one line) |
|---|---|---|---|---|
| B1 | Go | done | `packages/orch-go/internal/adapters/codex_shim_test.go:60-61` | Expected TOML value uses JSON escaping, including Windows path separators. |
| B2 | Go | done | `packages/orch-go/internal/worktrees/worktrunk_test.go:16-20,29-49` | Fake `wt` is found but never run; fake executor handles command calls. |
| B3 | Go | open | `packages/orch-go/internal/settings/display.go:36-41,57-58` | `DisplayTree` still feeds `tree.Num` to `js.Number`; test/linter requirement remains. |
| B4 | Go | partial | `packages/orch-go/internal/settings/display.go:28-45,62-65` | Ordered schema tree is retained for display, but no test proving parity of map-key order was found. |
| B5 | TS (check Go) | open | `packages/orch/src/daemon/server/handlers/lifecycle.ts:260-276` | Reset wait still includes time before readiness; rename/task atomicity and parallel regression test remain. |
| B6 | TS (check Go) | open | `packages/orch/src/daemon/server/handlers/lifecycle.ts:271-276` | Generic timeout text remains; distinguish causes and test each refusal. |
| B7 | TS (check Go) | partial | `packages/orch/src/daemon/server/spawn/index.ts:345-350` | Failure line includes collected launch/place failures, but cap/tab/bridge causes need confirmation and tests. |
| B8 | TS (check Go) | open | `packages/orch/src/commands/control.ts:302-311` | Model admission/refusal exists, but no harness-change hint is present there; add the close/spawn advice and test it. |
| B9 | TS (check Go) | unknown | `packages/orch/src/types/settings.ts:66` | Setting exists, but verify execution path and changed-file filtering were not established. |
| B10 | TS (check Go) | open | `packages/orch/src/commands/spawn/flags.ts:176-185` | Unknown `name=path` still falls through as a shared path; refuse with agent names and test it. |
| B11 | TS (check Go) | open | `packages/orch/src/shared/delivery.ts:14-20` | `queued` still says the agent takes it from its outbox; distinguish bridge delivery or fix help. |
| B12 | both | open | `packages/orch-go/internal/store/connection.go:230-233`; `packages/orch/src/store/connection.ts:153` | Both paths need to propagate a failed presence read so clean refuses rebuild. |
| B13 | both | open | `packages/orch-go/internal/identity/self/self.go:77-79`; `packages/orch/src/identity/self.ts:42-48` | Both paths still conflate read failure with absence; return the error and test it. |
| B14 | both | open | `packages/orch-go/internal/daemon/server/doctor/unrunnable-tasks.go:80-86`; `packages/orch/src/daemon/server/doctor/unrunnable-tasks.ts:29` | Failed queue reads still report no queue; report a failed check with the error. |
| B15 | both | open | `packages/orch-go/internal/daemon/server/doctor/notify.go:24-27`; `packages/orch/src/daemon/server/doctor/notify.ts:44-46` | Both regexes still seek a literal backslash; fix regex and tests to expect `add url = "..."`. |
| B16 | Go | open | `packages/orch-go/internal/daemon/server/handlers/write.go:48-56,164-173` | `textWriteOf` validates only action; decode with `OutboxPayload` and reject missing text. |
| B17 | Go | open | `packages/orch-go/internal/daemon/server/fleet-rows.go:225` | Absent cwd is wrapped with `Some`; use `NonEmpty` and assert JSON null. |
| B18 | Go | open | `packages/orch-go/internal/commands/status/table.go:125-135` | Unknown row kinds still hit default `spawned agent`; seal/exhaust and reject unknown wire values. |
| B19 | Go | open | `packages/orch-go/internal/daemon/server/spawn/index/index.go:823-827` | Cleanup error still joins/replaces launch refusal; log cleanup failure and preserve refusal. |
| B20 | TS | open | `packages/orch/src/daemon/server/status-report.ts:281-287` | Timer re-arms only after `pass()` returns; re-arm in `finally`, log, and test a thrown pass. |
| B21 | Go | open | `packages/orch-go/internal/daemon/server/orchd/orchd.go:526-543` | Failures after server startup return without rollback; close resources and release ownership in reverse order. |
| B22 | Go | open | `packages/orch-go/internal/daemon/server/acp-driver.go:159-164`; `packages/orch-go/internal/daemon/server/acp-driver_test.go:149` | Probe errors still return `false, nil`; propagate error or model unknown and update test. |
| B23 | Go | open | `packages/orch-go/internal/daemon/server/handlers/write.go:502-508` | `placedKey` still falls back to raw target on every normalization error; retain fallback only for no-agent. |
| B24 | Go | open | `packages/orch-go/internal/daemon/server/host-events.go:420-425` | `eventKey` still converts malformed event to empty key; return error and drop before store access. |
| B25 | Go | open | `packages/orch-go/internal/daemon/server/handlers/screen.go:230-237` | Settings read error still becomes zero-byte queue; read before attach and return error. |
| B26 | Go | open | `packages/orch-go/internal/commands/verbs/events.go:608-613,625-626` | Event construction/decode errors still yield empty events; return errors and report at stream. |
| B27 | TS | open | `packages/orch/src/commands/events.ts:323-333,352-368` | `close()` only closes subscription while RPC promises can emit later; own/cancel and await them. |
| B28 | Go (check TS) | open | `packages/orch-go/internal/agent/presence.go:561-601` | Action remains free string and unknown action returns nil; parse closed variants and refuse unknown. |
| B29 | Go (check TS) | open | `packages/orch-go/internal/council/stop.go:38-43` | Every non-`rounds` value still means score; parse and reject unknown mode, with test. |
| B30 | Go | open | `packages/orch-go/internal/retry/retry.go:32-33,37-48` | Zero attempts still leaves `last` nil before `last.Error()`; enforce positive attempts or return safe error and test. |
| B31 | Go | unknown | `packages/orch-go/internal/daemon/server/rpc.go:529-537,605-610` | Unsynchronized bridge access is visible, but race is unproven; required race test result is unavailable. |
