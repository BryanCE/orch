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

This file overrides `AGENT-RULES.md` on one point: you run the Go test you are fixing, as step 4
says. A report that says a test could not be verified because running it is forbidden is wrong.

## R1
Package `internal/daemon/server/handlers`. It does not compile:
`write_parity_test.go:19: settings.SettingsDefaults().Runtime undefined`. `Runtime` is not a tuned
setting: read how the other parity tests in the package get runtime settings, and how the script
`packages/orch/scripts/parity/daemon/server/handlers/write.ts` gets them, and make the test agree.
Then run the whole package once, `go -C packages/orch-go test ./internal/daemon/server/handlers`,
and fix every failing test by the rules above, running each fixed test once.
Known causes to expect:
- `TestLifecycleParity`: a script case writes a row (`recordAgentQuestion` inserts
  `question-worker-a`), and Go then replays the same call on the same store and hits
  `UNIQUE constraint failed`. The fix is in the shared helper, once: add to
  `packages/orch/scripts/parity/daemon/server/parity-state.ts` a second function `scratchState()`
  beside `seededState()`. It seeds the store in the directory Go will read, argv[2], exactly as
  `seededState()` does, then copies that directory to a new temp directory and returns the state
  over the copy, so a call that writes leaves Go's store as it was seeded. A script whose calls
  write uses `scratchState()`; a script that only reads keeps `seededState()`. Write the rule in
  one sentence in `go-port/audit/W6-handler-parity.md` under its harness rules.
- `TestStatusAnywhereParity`: the script passes `caller` as an object and the generated
  `wire.StatusParams.Caller` is a string. Read the `status` params shape in
  `packages/orch/src/protocol/shapes/`: the shape is the truth. Fix whichever of the script and
  the Go handler disagrees with it. If the shape itself says string and the TypeScript handler
  takes an object, report `TS BUG:` with both lines.
- `TestCommandLockParity`: leave it. Another agent is fixing `command-lock.go:42`.

## R2
Package `internal/daemon/server`, log `go-port/audit/gotest/internal__daemon__server.log`. The log
is long: grep it for `--- FAIL` and read from each match.
Tests: `TestHeldCapacityParity`, `TestBuildFleetStatusParity`, `TestProjectSettingsParity`,
`TestSweepExpiredRowsParity`, `TestStateParity`, `TestWorkerTextParity`.
Leave `TestStatusReportParity`: it waits on a generated type the lead is changing.
For `TestSweepExpiredRowsParity` run the test and print what Go deletes: the earlier guess from
reading was not enough.

## R3
Packages `internal/commands/spawn`, `internal/commands/spawn/index`, `internal/daemon/client`,
`internal/daemon/server/spawn`, `internal/protocol/wire`. Logs under `go-port/audit/gotest/` with
`/` written as `__`.
Tests: `TestSpawnFlagsParity`, `TestPinModelsWaitsForTheAgentThenSetsItOnce`,
`TestPinModelsWithoutStartupSignalSetsAtOnce`, `TestSocketParity`, `TestViewersDirectParity`,
`TestAttachCommand`, `TestCodecParity`.

## R4
Packages `tools/layers`, `internal/json`, `internal/apigen`. Logs under `go-port/audit/gotest/`.
- `tools/layers`, five tests: `TestCheckReportsDirectLoads` wants four findings and gets three:
  `internal/commands/who.go -> internal/identity` is missing. Read the tool's rule for which
  packages are server code and the test's tree, and fix the one that is wrong. Then the other four.
- `internal/json` `TestStringifyKeepsLineSeparatorsAsJSONStringifyDoes`: a backslash followed by
  the text `u2028` in the input must stay as written: only an escape that `encoding/json` itself
  produced for the characters U+2028 and U+2029 is turned back into the character. Compare with
  `JSON.stringify` in `packages/orch/src/json.ts`.
- `internal/apigen` `TestUnionsAliasNameThatIsASchemaIsAnError`: the generator's rule changed. A
  variant whose plain name is taken gets the `Variant` suffix, as `AgentReadResultVariant`; only
  when that name is taken too is it an error. Change the test to state the rule: one case for the
  suffix, one for the error.
Then write the parity pair for `packages/orch/src/commands/spawn/up.ts` and its Go twin
`packages/orch-go/internal/commands/spawn/up.go`, the way
`packages/orch-go/internal/commands/spawn/index/report_test.go` drives a fake orchd with
`internal/daemon/client/clienttest`: read `go-port/audit/W6-handler-parity.md` for the script and
test shape, and an existing client-side pair under `packages/orch/scripts/parity/commands/`.

## FK2 The fake orchd answers per method, then three pairs

The shared fake orchd for parity scripts is `packages/orch/scripts/parity/daemon/client/fake-orchd.ts`. It answers every request `{ok:true}`. The Go twin `packages/orch-go/internal/daemon/client/clienttest/fake-orchd.go` already answers per method (`ServeAnswers`, `Reply`).

Edit `fake-orchd.ts`: add an export that serves a table of method name to result value, with the same meaning as Go's `ServeAnswers`: a request whose method is in the table gets `{ok:true, result:<value>}`, any other method gets the error the Go fake gives. Read the Go file for the exact reply shapes and copy them. Typed: no cast, no `any`, no `!`.

Then write three parity pairs that use it, each a script under `packages/orch/scripts/parity/` at the module's path and a Go test beside the Go twin, shaped like `scripts/parity/commands/spawn/flags.ts` and its Go test:
- `src/commands/spawn/up.ts` `agentCameUp`: one call where `agent-wait` answers the agent up, one where it answers the agent ended, one where the wait times out. Go twin `internal/commands/spawn/up.go` `AgentCameUp`.
- `src/commands/clean.ts`: its command function against the fake, recording what it prints for an answer with rows and an answer with none. Skip with one `SKIP:` line if the function is not exported.
- `src/commands/queue.ts` `scopeFromFlags`: one call per flag combination. Skip with one `SKIP:` line if it cannot run against the fake.

Do only this. Run nothing: no test, no build. Report: `pair: <script> <Go test> <N calls>` or `SKIP: <module>: <reason>` per module, then the usual block.

## TG1 Why the tool gate gets no ruling under load

A lookup. Change nothing. While four agents ran Go tests, Claude subagents' Bash calls were refused with the text `NO_RULING` in `packages/orch/src/policy/tool-gate-text.ts`: "orch could not rule on this tool call: orchd did not answer." orchd answered a plain status request in 0.03 s at the same time.

Answer, each with file:line:
1. The path of one tool-gate ruling for the claude harness: from `packages/orch/extensions/claude/tool-gate.ts` and `mod.ts` through to the orchd handler. Which function sends the request, with which timeout, read from which setting?
2. Every way that path returns `undefined` and so `NO_RULING`: timeout, connect error, parse error, a refused caller. For each: is it retried, how many times, with what gap?
3. What the orchd handler does before it answers: any store write, lock, plexer or process call, or wait that can take longer than the client's timeout under CPU load.
4. Does the path go through `untilReached` in `extensions/claude/mod.ts`? If not, why not?
5. The most likely cause, and the one change that would fix it, as file:line plus one sentence.

Write the answer to `go-port/audit/TG1-tool-gate.md`. Report: one line, `done: go-port/audit/TG1-tool-gate.md`.

## Round three: one failing package per agent

The failing output of each package from the lead's last run is in `go-port/audit/gotest/<package path with __ for />.log`. Read it first: it has the exact assertion, the got and want values, and for a panic the stack with file and line.

Rules: read `go-port/audit/AGENT-RULES.md`. Run no test, build or vet: the lead reruns. TypeScript under `packages/orch/src` is the truth for behavior: where Go code differs from it, fix the Go code; where the Go test or the parity script is wrong, fix that. Never weaken an assertion to pass, never skip a test. No `any`, no unchecked type assertion in Go; no `as`, no `any`, no `!` in TypeScript. A request to orchd is built with the generated call, `wire.<Method>Call(wire.<Method>Params{...})` (`go-port/audit/DP1-typed-calls.md`).

Report: per test `fixed: <test>: <cause in one sentence>` or `pending: <test>: <what you found>`, then the usual block.
