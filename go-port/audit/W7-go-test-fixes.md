# W7: make the failing Go tests pass

`go test ./...` ran over the Go port. Each section below is one lane: the packages, the failed
tests, and the log file with the exact output. Read `go-port/audit/AGENT-RULES.md` first.

## How to fix a failure

1. Read the log file for your package. Each failed test prints what Go returned and what
   TypeScript returned, or a panic with its stack.
2. A parity test runs a TypeScript script under `packages/orch/scripts/parity/` and compares the
   Go function's answer with the script's. TypeScript under `packages/orch/src/` is the truth.
   Read the TypeScript function and its Go twin side by side and find the line that differs.
3. Fix the cause where it is:
   - Go code differs from TypeScript: fix the Go code.
   - The Go test builds its input wrongly, or reads the script's output wrongly: fix the test.
   - The script calls the TypeScript wrongly, or records something that differs per machine or
     per run, such as a time, a pid, a temp path or a host name: fix the script so it records a
     fixed value, and fix the Go test to match. Never delete a case to make a test pass.
   - A panic: fix the nil value or the missing set-up at its source.
4. After your edits to one test are complete, run that one test once:
   `go -C packages/orch-go test ./<package> -run '^<TestName>$'`
   If it fails with the same cause, fix and run once more. If the package does not compile
   because of a file outside your lane, do not edit that file: report `pending: <file:line> <error>`.
5. Run no other check, build or git command.

## Rules

- Never weaken a comparison, skip a test, or add a special case that makes Go and TypeScript
  differ. If TypeScript itself is wrong, report `TS BUG: <file:line> <what>` and leave both alone.
- If the fix needs a file another lane owns, report it and stop on that test.
- Files other agents are editing now. Do not touch them; report instead:
  `internal/commands/spawn/models.go`, `internal/commands/spawn/index/report.go`,
  `internal/daemon/server/orchd/orchd.go`, `internal/daemon/server/outbox.go`,
  `internal/daemon/server/waiters.go`, `internal/hosts/link/link.go`,
  `internal/extensions/claude/` files that sleep or retry, and their TypeScript twins.

## Report

One line per test: `fixed: <TestName>: <the cause in one sentence>`, `pending: ...`,
`TS BUG: ...` or `blocked: <exact error>`. Then `FILES:` with every file you changed.

## Sections

## GT1
Package `tools/layers`. Log `go-port/audit/gotest/tools__layers.log`. Nine tests, one cause: the
tool now also scans `cmd/`, and each test's temp tree has no `cmd` directory, so the tool fails
with `lstat .../cmd: no such file or directory`. A tree with no `cmd` directory has no files
there: the tool skips a root that does not exist. Fix the tool, not nine tests.

## GT2
Packages `internal/json`, `internal/hosts`, `internal/pty`.
Logs `go-port/audit/gotest/internal__json.log`, `internal__hosts.log`, `internal__pty.log`.
- `TestJSONParity`, `TestStringifyKeepsLineSeparatorsAsJSONStringifyDoes`: Go `Stringify` writes
  U+2028 and U+2029 as ` ` and ` ` escapes; `JSON.stringify` writes the characters as
  they are.
- `TestHostGreetingParity`: Go answers "the binary was built without -ldflags -X for
  buildstamp.PackageName". A test binary has no build stamp. Find how other tests give the
  build stamp a value, or give the greeting its version through a value the test can set, the
  way TypeScript reads it from `package.json`.
- `TestNodePipesProcess`: read the log.

## GT3
Packages `internal/settings`, `internal/extensions/claude`, `internal/commands` (only
`TestSettingsSessionParity`).
Logs `internal__settings.log`, `internal__extensions__claude.log`, `internal__commands.log`.
Tests: `TestUnknownKeysParity`, `TestEventSummaryParity`, `TestToolGateParity`,
`TestTranscriptUsageParity`, `TestSettingsSessionParity`.

## GT4
Packages `internal/commands/index`, `internal/commands/spawn`, `internal/commands/status`,
`internal/commands/verbs`.
Logs `internal__commands__index.log`, `internal__commands__spawn.log`,
`internal__commands__status.log`, `internal__commands__verbs.log`.
Tests: `TestSetupRequiredMessageParity`, `TestSpawnFlagsParity`, `TestOptionsParity`,
`TestEventsParity`.

## GT5
Packages `internal/daemon/client`, `internal/daemon/server/doctor`,
`internal/daemon/server/spawn`, `internal/daemon/server/spawn/admission`.
Logs `internal__daemon__client.log`, `internal__daemon__server__doctor.log`,
`internal__daemon__server__spawn.log`, `internal__daemon__server__spawn__admission.log`.
Tests: `TestSocketParity`, `TestCheckExtensionStalenessParity`, `TestViewersDirectParity`,
`TestTabCapacityParity`.

## GT6
Package `internal/daemon/server`, log `internal__daemon__server.log`.
Tests: `TestHeldCapacityParity`, `TestBuildFleetStatusParity`, `TestMailParity`.

## GT7
Package `internal/daemon/server`, log `internal__daemon__server.log`.
Tests: `TestSweepExpiredRowsParity`, `TestStatusReportParity`, `TestWorkerTextParity`.

## GT8
Package `internal/daemon/server/handlers`, log `internal__daemon__server__handlers.log`.
Tests: `TestCommandLockParity`, `TestGrantSignerParity`, `TestNotTheHumanParity`,
`TestHostParity`, `TestLifecycleParity`, `TestPeerParity`.

## GT9
Package `internal/daemon/server/handlers`, log `internal__daemon__server__handlers.log`.
Tests: `TestStatusAnywhereParity`, `TestGateToolCallParity`,
`TestLockedRulingWithNoLockedCommands`, `TestWaitHereBridgeUpResolvesOnceALinkAttaches`,
`TestGovernWriteParity`.
