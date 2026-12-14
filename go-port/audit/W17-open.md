# Wave 17: a parity case for every pair that has none

Read `go-port/audit/AGENT-RULES.md`, then the section "What a parity test is" and "For each module in
your section" of `go-port/audit/W2-parity-tests.md`: that rule binds here, with these changes.

## T rule
- Your section lists modules, not functions. You choose the functions: every exported function and
  exported constant of the TypeScript module that can be called with plain data, or with a fixture
  the parity kit already has under `packages/orch/scripts/parity/` (grep it for `Fixture`, `seeded`,
  `fake`). Prefer the functions with branches: parsers, renderers, deciders, builders of argv or text.
- A function that needs a live plexer, a terminal, a child process, a socket or the clock is left out.
  A module where every export is like that gets no files: report `none: <module>: <what every export
  needs>`.
- The script takes no argument and reads nothing of this machine: no home directory, no PATH, no
  current time, no temp directory, no process id. Fixed strings only, so the same bytes print on any
  machine. A path in a case is a made-up one such as `/work/project`.
- The Go test reads the calls with `parity.Calls(t, "scripts/parity/<path>.ts")`. It runs nothing.
- The Go function is unexported in many files. The test file is in the same package, so it calls it
  by its real name. Change no Go source and no TypeScript source: only the new script and the new
  test. If a Go function you need takes a type the test cannot build, leave that function out and
  say so.
- No `as` and no `any` in the script. No `interface{}` or `any` in the test beyond what
  `parity.Same` takes.
- A difference you can see by reading both sides stays in the script and is reported as
  `bug: <function>: <args> -> ts <x>, go <y>`.

Report: one line per module: `done: <script>, <go test>`, `none: <module>: <why>`, then any `bug:` line.


## C1

- `packages/orch/src/acp/link.ts` with Go `packages/orch-go/internal/acp/link.go`
- `packages/orch/src/acp/session.ts` with Go `packages/orch-go/internal/acp/session.go`
- `packages/orch/src/adapters/model-catalogue.ts` with Go `packages/orch-go/internal/adapters/model-catalogue.go`
- `packages/orch/src/adapters/opencode-driver.ts` with Go `packages/orch-go/internal/adapters/opencode-driver.go`
- `packages/orch/src/adapters/opencode-session.ts` with Go `packages/orch-go/internal/adapters/opencode-session.go`

## C2

- `packages/orch/src/agent/compaction.ts` with Go `packages/orch-go/internal/agent/compaction.go`
- `packages/orch/src/agent/daemon-client.ts` with Go `packages/orch-go/internal/agent/daemon-client.go`
- `packages/orch/src/agent/harness-bridge.ts` with Go `packages/orch-go/internal/agent/harness-bridge.go`, `packages/orch-go/internal/shared/code-hash.go`
- `packages/orch/src/agent/read.ts` with Go `packages/orch-go/internal/agent/read.go`
- `packages/orch/src/agent/tools.ts` with Go `packages/orch-go/internal/agent/tools.go`

## C3

- `packages/orch/src/backends/herdr/hud.ts` with Go `packages/orch-go/internal/backends/herdr/hud.go`
- `packages/orch/src/backends/herdr/index.ts` with Go `packages/orch-go/internal/backends/herdr/index.go`
- `packages/orch/src/backends/hud.ts` with Go `packages/orch-go/internal/backends/registry/hud.go`
- `packages/orch/src/backends/orca/hud.ts` with Go `packages/orch-go/internal/backends/orca/hud.go`
- `packages/orch/src/backends/orca/index.ts` with Go `packages/orch-go/internal/backends/orca/index.go`

## C4

- `packages/orch/src/backends/pane-environment.ts` with Go `packages/orch-go/internal/backends/pane-environment.go`
- `packages/orch/src/backends/tmux/index.ts` with Go `packages/orch-go/internal/backends/tmux/index.go`
- `packages/orch/src/commands/index.ts` with Go `packages/orch-go/internal/commands/index/index.go`
- `packages/orch/src/commands/lifecycle/reload.ts` with Go `packages/orch-go/internal/commands/lifecycle/reload.go`
- `packages/orch/src/commands/lock.ts` with Go `packages/orch-go/internal/commands/lock.go`

## C5

- `packages/orch/src/commands/review.ts` with Go `packages/orch-go/internal/commands/index/review.go`
- `packages/orch/src/commands/spawn/report.ts` with Go `packages/orch-go/internal/commands/spawn/index/report.go`
- `packages/orch/src/commands/status/index.ts` with Go `packages/orch-go/internal/commands/status/index.go`, `packages/orch-go/internal/commands/status/ordered.go`
- `packages/orch/src/commands/status/verb.ts` with Go `packages/orch-go/internal/commands/status/verb.go`
- `packages/orch/src/control/dispatch.ts` with Go `packages/orch-go/internal/control/dispatch/dispatch.go`

## C6

- `packages/orch/src/daemon/client/rpc.ts` with Go `packages/orch-go/internal/daemon/client/rpc.go`
- `packages/orch/src/daemon/client/serve.ts` with Go `packages/orch-go/internal/daemon/client/serve.go`
- `packages/orch/src/daemon/server/acp-driver.ts` with Go `packages/orch-go/internal/daemon/server/acp-driver.go`
- `packages/orch/src/daemon/server/acp-probe.ts` with Go `packages/orch-go/internal/daemon/server/acp-probe.go`
- `packages/orch/src/daemon/server/handlers/adopt.ts` with Go `packages/orch-go/internal/daemon/server/handlers/adopt.go`

## C7

- `packages/orch/src/daemon/server/handlers/machine.ts` with Go `packages/orch-go/internal/daemon/server/handlers/machine.go`
- `packages/orch/src/daemon/server/handlers/pane.ts` with Go `packages/orch-go/internal/daemon/server/handlers/pane.go`
- `packages/orch/src/daemon/server/handlers/relaunch.ts` with Go `packages/orch-go/internal/daemon/server/handlers/relaunch.go`
- `packages/orch/src/daemon/server/handlers/restart-form.ts` with Go `packages/orch-go/internal/daemon/server/handlers/restart-form.go`
- `packages/orch/src/daemon/server/handlers/screen.ts` with Go `packages/orch-go/internal/daemon/server/handlers/screen.go`

## C8

- `packages/orch/src/daemon/server/held-ending.ts` with Go `packages/orch-go/internal/daemon/server/held-ending.go`
- `packages/orch/src/daemon/server/notifier-probe.ts` with Go `packages/orch-go/internal/daemon/server/notifier-probe.go`
- `packages/orch/src/daemon/server/orchd.ts` with Go `packages/orch-go/internal/daemon/server/orchd/orchd.go`, `packages/orch-go/cmd/orchd/main.go`
- `packages/orch/src/daemon/server/ownership.ts` with Go `packages/orch-go/internal/daemon/server/ownership.go`
- `packages/orch/src/daemon/server/pane-painter.ts` with Go `packages/orch-go/internal/daemon/server/pane-painter.go`

## C9

- `packages/orch/src/daemon/server/result-delivery.ts` with Go `packages/orch-go/internal/daemon/server/result-delivery.go`
- `packages/orch/src/daemon/server/session-registry.ts` with Go `packages/orch-go/internal/daemon/server/session-registry.go`
- `packages/orch/src/daemon/server/store-recovery.ts` with Go `packages/orch-go/internal/daemon/server/store-recovery.go`
- `packages/orch/src/daemon/server/tabs.ts` with Go `packages/orch-go/internal/daemon/server/tabs/tabs.go`
- `packages/orch/src/daemon/server/terminal-relaunch.ts` with Go `packages/orch-go/internal/daemon/server/terminal-relaunch.go`

## C10

- `packages/orch/src/entities/census.ts` with Go `packages/orch-go/internal/entities/census.go`
- `packages/orch/src/entities/close-targets.ts` with Go `packages/orch-go/internal/entities/close-targets.go`
- `packages/orch/src/grants/garm/index.ts` with Go `packages/orch-go/internal/grants/garm/index.go`
- `packages/orch/src/grants/garm/terminal.ts` with Go `packages/orch-go/internal/grants/garm/terminal/terminal.go`
- `packages/orch/src/grants/registry.ts` with Go `packages/orch-go/internal/grants/registry/registry.go`, `packages/orch-go/internal/daemon/server/guard.go`

## C11

- `packages/orch/src/grants/store.ts` with Go `packages/orch-go/internal/grants/store.go`, `packages/orch-go/internal/grants/grants.go`
- `packages/orch/src/hosts/link.ts` with Go `packages/orch-go/internal/hosts/link/link.go`
- `packages/orch/src/services.ts` with Go `packages/orch-go/internal/services/services.go`
- `packages/orch/src/settings/shell/ask.ts` with Go `packages/orch-go/internal/settings/shell/ask.go`
- `packages/orch/src/settings/shell/compaction.ts` with Go `packages/orch-go/internal/settings/shell/compaction.go`

## C12

- `packages/orch/src/settings/shell/edit.ts` with Go `packages/orch-go/internal/settings/shell/edit.go`
- `packages/orch/src/settings/shell/index.ts` with Go `packages/orch-go/internal/settings/shell/index.go`
- `packages/orch/src/settings/shell/lineup.ts` with Go `packages/orch-go/internal/settings/shell/lineup.go`
- `packages/orch/src/settings/shell/models.ts` with Go `packages/orch-go/internal/settings/shell/models.go`
- `packages/orch/src/settings/shell/prompt.ts` with Go `packages/orch-go/internal/settings/shell/prompt.go`

## C13

- `packages/orch/src/settings/shell/repair-screen.ts` with Go `packages/orch-go/internal/settings/shell/repair-screen.go`
- `packages/orch/src/settings/shell/signer.ts` with Go `packages/orch-go/internal/settings/shell/signer.go`
- `packages/orch/src/settings/shell/sinks.ts` with Go `packages/orch-go/internal/settings/shell/sinks.go`
- `packages/orch/src/setup/smoke.ts` with Go `packages/orch-go/internal/setup/smoke/smoke.go`
- `packages/orch/src/types/adapter.ts` with Go `packages/orch-go/internal/types/adapter.go`

## C14

- `packages/orch/src/types/agent-read.ts` with Go `packages/orch-go/internal/types/agent-read.go`
- `packages/orch/src/types/backend.ts` with Go `packages/orch-go/internal/types/backend.go`
- `packages/orch/src/types/control.ts` with Go `packages/orch-go/internal/types/control.go`
- `packages/orch/src/types/core.ts` with Go `packages/orch-go/internal/types/core.go`
- `packages/orch/src/types/council.ts` with Go `packages/orch-go/internal/types/council.go`

## C15

- `packages/orch/src/types/doctor.ts` with Go `packages/orch-go/internal/types/doctor.go`
- `packages/orch/src/types/policy.ts` with Go `packages/orch-go/internal/types/policy.go`
- `packages/orch/src/types/question.ts` with Go `packages/orch-go/internal/types/question.go`
- `packages/orch/src/types/queue.ts` with Go `packages/orch-go/internal/types/queue.go`
- `packages/orch/src/types/settings.ts` with Go `packages/orch-go/internal/types/settings.go`

## C16

- `packages/orch/src/types/store.ts` with Go `packages/orch-go/internal/types/store.go`
- `packages/orch/src/worktrees/agent.ts` with Go `packages/orch-go/internal/worktrees/agent.go`

# Second pass: the modules whose exports take Services or DaemonState

The first pass answered `none` for these because the T rule asked for plain data. They are tested
through the two fakes the kit already has. Read `go-port/audit/AGENT-RULES.md`. New files only: one
parity script and one Go test per module. Change no source file. Run nothing.

## V rule: a command, against the fake orchd
Model pair, read both first and copy the form: `packages/orch/scripts/parity/commands/grant.ts` with
`packages/orch-go/internal/commands/grant_parity_test.go`, and the helper
`packages/orch/scripts/parity/commands/against-fake.ts`.
- The script calls the command with `againstFake(answers, (services) => cmd…(services, args))` for 4
  to 8 cases: each `--json` and text form, an empty answer, a refused method, a bad argument. It
  records `{ output, sent }` and `error` when the command threw.
- The Go test serves the same answers with `clienttest.ServeAnswers`, captures `Stdout`, calls the Go
  command and compares with `parity.Same`.
- Answers are written as protocol-shaped JSON with every required field. Type each answer in the
  script with `ResultOf<"method">` from `src/protocol/methods.ts`.
- If the script file for the module already exists under `scripts/parity/commands/`, add your cases
  to it and your Go test function to the existing `_parity_test.go`.

## S rule: an orchd module, over the seeded store
Model and rule: `go-port/audit/W6-handler-parity.md`, section "The shape of one test", with its model
pair `scripts/parity/daemon/server/handlers/owned.ts` and `handlers/owned_parity_test.go`.
- The seeded state has a store and no plexer, no held terminal and no child process. Record what the
  module answers there for each agent of the fixture and for an id that does not exist: a refusal with
  its message is a case. That is the part of the module both languages can run with no terminal.
- A function that would start a process or paint a pane is called only on the inputs it refuses.
- If every exported function needs something the seeded state lacks even to refuse, write no files
  and report `none: <module>: <the exact thing it needs first, with file:line>`.

Report: one line per module: `done: <script>, <go test>`, `none: ...`, then any `bug:` line.

## V1
- `packages/orch/src/commands/review.ts` with Go `packages/orch-go/internal/commands/index/review.go`
- `packages/orch/src/commands/spawn/report.ts` with Go `packages/orch-go/internal/commands/spawn/index/report.go`

## V2
- `packages/orch/src/commands/status/index.ts` with Go `packages/orch-go/internal/commands/status/index.go`
- `packages/orch/src/commands/status/verb.ts` with Go `packages/orch-go/internal/commands/status/verb.go`
- `packages/orch/src/commands/lifecycle/reload.ts` with Go `packages/orch-go/internal/commands/lifecycle/reload.go`

## S1
- `packages/orch/src/daemon/server/handlers/adopt.ts` with Go `packages/orch-go/internal/daemon/server/handlers/adopt.go`
- `packages/orch/src/daemon/server/handlers/machine.ts` with Go `packages/orch-go/internal/daemon/server/handlers/machine.go`
- `packages/orch/src/daemon/server/handlers/pane.ts` with Go `packages/orch-go/internal/daemon/server/handlers/pane.go`

## S2
- `packages/orch/src/daemon/server/handlers/relaunch.ts` with Go `packages/orch-go/internal/daemon/server/handlers/relaunch.go`
- `packages/orch/src/daemon/server/handlers/restart-form.ts` with Go `packages/orch-go/internal/daemon/server/handlers/restart-form.go`
- `packages/orch/src/daemon/server/handlers/screen.ts` with Go `packages/orch-go/internal/daemon/server/handlers/screen.go`

## S3
- `packages/orch/src/daemon/server/tabs.ts` with Go `packages/orch-go/internal/daemon/server/tabs/tabs.go`
- `packages/orch/src/daemon/server/result-delivery.ts` with Go `packages/orch-go/internal/daemon/server/result-delivery.go`
- `packages/orch/src/daemon/server/session-registry.ts` with Go `packages/orch-go/internal/daemon/server/session-registry.go`

## S4
- `packages/orch/src/daemon/server/held-ending.ts` with Go `packages/orch-go/internal/daemon/server/held-ending.go`
- `packages/orch/src/daemon/server/ownership.ts` with Go `packages/orch-go/internal/daemon/server/ownership.go`
- `packages/orch/src/control/dispatch.ts` with Go `packages/orch-go/internal/control/dispatch/dispatch.go`
- `packages/orch/src/entities/close-targets.ts` with Go `packages/orch-go/internal/entities/close-targets.go`
