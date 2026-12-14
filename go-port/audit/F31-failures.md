# Failures of Go test run 31

Each section is the output of one failing package. Fix the test or the script it runs so the two sides agree.
Change no source file under `src/` or `internal/` other than the `_parity_test.go` and the parity script the section names, unless the output shows a real difference between the TypeScript and Go module: then report `bug: <file:line> <what differs>` and stop.
After a change to a script, its case file under `packages/orch/parity-cases/` is rewritten by the lead. Run nothing.

## F1 internal/agent

```
# github.com/BryanCE/orch/packages/orch-go/internal/agent
package github.com/BryanCE/orch/packages/orch-go/internal/agent
	imports github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest from read_parity_test.go
	imports github.com/BryanCE/orch/packages/orch-go/internal/daemon/server from servertest.go
	imports github.com/BryanCE/orch/packages/orch-go/internal/agent from fleet-status.go: import cycle not allowed in test
```

## F2 internal/acp

```
?   	github.com/BryanCE/orch/packages/orch-go/cmd/apigen	[no test files]
?   	github.com/BryanCE/orch/packages/orch-go/cmd/orch	[no test files]
?   	github.com/BryanCE/orch/packages/orch-go/cmd/orch-claude-hook	[no test files]
?   	github.com/BryanCE/orch/packages/orch-go/cmd/orch-codex-notify	[no test files]
?   	github.com/BryanCE/orch/packages/orch-go/cmd/orch-ding	[no test files]
?   	github.com/BryanCE/orch/packages/orch-go/cmd/orchd	[no test files]
--- FAIL: TestSessionParity (0.00s)
    --- FAIL: TestSessionParity/sessionTurn (0.00s)
        session_parity_test.go:29: sessionTurn([])
             got: {
              "methods": [
                "initialize",
                "session/new",
                "session/prompt",
                "session/close"
              ],
              "sessionId": "s1",
              "stop": "end_turn"
            }
            want: {
              "methods": [
                "initialize",
                "session/new",
                "session/prompt",
                "session/close"
              ],
              "sessionId": "test-session",
              "stop": "end_turn"
            }
FAIL
```

## F3 internal/daemon/client

```
--- FAIL: TestServeHostLinkParity (0.00s)
    serve_parity_test.go:71: io: read/write on closed pipe
FAIL
```

## F4 internal/entities

```
--- FAIL: TestCensusParity (0.00s)
    --- FAIL: TestCensusParity/enabledBackends (0.00s)
        census_parity_test.go:20: enabledBackends([])
             got: null
            want: []
FAIL
```

## F5 internal/hosts/link

```
--- FAIL: TestHostLinkGreetingRefusalParity (5.14s)
    link_parity_test.go:73: HostLinks.link.connect([])
         got: {
          "error": "box did not send the state of its agents: box did not answer subscribe-events within 5000ms",
          "written": []
        }
        want: {
          "error": "box answered with a greeting this orch cannot read, so it runs orch built from another commit. Build this machine's commit there",
          "written": []
        }
FAIL
```

## F6 internal/settings/shell

```
--- FAIL: TestAskParity (0.00s)
    --- FAIL: TestAskParity/SubmittedText#01 (0.00s)
        ask_parity_test.go:29: SubmittedText(["prefilled",""])
             got: "prefilled"
            want: null
    --- FAIL: TestAskParity/SubmittedText#02 (0.00s)
        ask_parity_test.go:19: SubmittedText(["prefilled",null])
             got: "prefilled"
            want: null
    --- FAIL: TestAskParity/SubmittedText#03 (0.00s)
        ask_parity_test.go:22: SubmittedText(["prefilled",3])
             got: "prefilled"
            want: null
FAIL
```

## F7 internal/daemon/client serve pair
`packages/orch/scripts/parity/daemon/client/serve.ts` gives the link ONE `PassThrough` named `orchd` as both
directions of its orchd connection, so the script's own reply ("orchd-to-link") is read back by its own
`data` handler: the recorded case holds the request twice and an empty `received`. That is the script's
fault, not the module's.
Edit the script: make the orchd connection a real two-way stream. Two `PassThrough`s, `toOrchd` and
`fromOrchd`, joined with `Duplex.from({ writable: toOrchd, readable: fromOrchd })` from `node:stream`;
read the request from `toOrchd`, write the reply to `fromOrchd` and end it. The case must record
`received: "orchd-to-link"` and the `peer-hello` request once, which is what the Go test already produces.

## F8 internal/agent compaction test does not compile
`packages/orch-go/internal/agent/compaction_parity_test.go:26`: `compactionContext{…}` is passed where
`types.HarnessContext` is wanted and does not satisfy it. Read `types.HarnessContext` in
`packages/orch-go/internal/types/agent.go` and every method it requires, and read how
`packages/orch-go/internal/agent/compaction.go` calls the handler. Make the test's fake context satisfy the
interface exactly (method names, parameter and result types), or pass it in the form the handler takes
(pointer or value). Edit only the test file.

## F9 three test-side fixtures in internal/agent
Edit only the parity scripts and Go tests named. Run nothing.

1. `packages/orch/scripts/parity/agent/tools.ts`: its settings text `{"fleet":{"worker_peer_tools":false}}`
   has no `schemaVersion`, so the recorded case is the settings error and not the tools. Give
   `inMemorySettingsManager` a complete settings text, as `packages/orch/scripts/parity/commands/settings-session.ts`
   line 10 does (`{"schemaVersion":1,"runtime":"bun","enabled":{"adapters":["pi"],"backends":[]},"defaults":{"adapter":"pi"}, ...}`),
   plus `"fleet":{"worker_peer_tools":false}`. Then make `packages/orch-go/internal/agent/tools_parity_test.go`
   build its settings from the same text.
2. `packages/orch-go/internal/agent/daemon-client_parity_test.go:30`: the Go test's `settings.json` in its
   temp directory lacks `schemaVersion` (`this settings file was written by an older orch (schemaVersion
   undefined; this orch reads 1)`). Write the same complete settings text there that the TypeScript script
   `packages/orch/scripts/parity/agent/daemon-client.ts` uses; if the script writes none, use
   `clienttest.DefaultSettings(dir)` as `packages/orch-go/internal/commands/lock_parity_test.go` does.
3. `packages/orch-go/internal/agent/read_parity_test.go:22` and `:25`: TypeScript records a lookup with its
   `kind` (`{"kind":"missing","reason":...}` or `{"kind":"found",...}`); the Go test compares the Go
   lookup value, which has no `kind` field. In the test, switch on the lookup's Go type
   (`types.MissingResultLookup`, `types.FoundResultLookup`, `types.MissingTailLookup`, `types.FoundTailLookup`)
   and compare a value that carries `kind` beside the type's own fields, built with a small local struct
   or map in the test.

## F12 lint and type errors in the new parity scripts
Paths are relative to `packages/orch/`. Fix each error in the script it names. No `as`, no `any`, no lint-disable comment.
A logger a script must pass is `testServices({ orchDir }).logger` from `test/helpers/services.ts`, never a literal of empty functions.
A function that must return a promise and awaits nothing returns `Promise.resolve(value)` without `async`.
A value read with `JSON.parse` is `unknown`: narrow it with a type guard before use.
Edit only the scripts named. If a fix changes what a script prints, say so in your report.

```
scripts/parity/commands/panes.ts:6:1: error typescript(consistent-type-definitions): Use `interface` instead of `type`. help: Replace `type Command = { fn: string; args: string[]; run: (services: Services, args: string[]) => Promise<void> };` with `interface Command { fn: string; args: string[]; run: (services: Services, args: string[]) => Promise<void> }`.
scripts/parity/hosts/link.ts:27:26: error eslint(no-empty-function): Unexpected empty function help: Consider removing this function or adding logic to it.
scripts/parity/hosts/link.ts:27:38: error eslint(no-empty-function): Unexpected empty function help: Consider removing this function or adding logic to it.
scripts/parity/hosts/link.ts:27:49: error eslint(no-empty-function): Unexpected empty function help: Consider removing this function or adding logic to it.
scripts/parity/hosts/link.ts:27:60: error eslint(no-empty-function): Unexpected empty function help: Consider removing this function or adding logic to it.
scripts/parity/hosts/link.ts:27:72: error eslint(no-empty-function): Unexpected empty function help: Consider removing this function or adding logic to it.
scripts/parity/hosts/link.ts:27:84: error eslint(no-empty-function): Unexpected empty function help: Consider removing this function or adding logic to it.
scripts/parity/services.ts:18:21: error eslint(no-empty-function): Unexpected empty function help: Consider removing this function or adding logic to it.
scripts/parity/services.ts:19:17: error eslint(no-empty-function): Unexpected empty function help: Consider removing this function or adding logic to it.
scripts/parity/acp/link.ts:19:9: error typescript(no-unsafe-assignment): Unsafe assignment of an any value. help: Assigned value has type `any`; the target has type `RpcRequest`. Use a safely typed value or `unknown`, and narrow it before use.
scripts/parity/acp/link.ts:53:51: error typescript(require-await): Function has no 'await' expression.
scripts/parity/acp/link.ts(58,5): error TS2554: Expected 2 arguments, but got 3.
scripts/parity/agent/compaction.ts(32,44): error TS2740: Type '{ effective: () => { workers: { compact_at_tokens: { pi: { "p/m": number; }; }; }; }; }' is missing the following properties from type 'SettingsManager': file, scope, current, currentOrNull, and 3 more.
scripts/parity/daemon/client/rpc.ts(29,8): error TS2554: Expected 2 arguments, but got 4.
scripts/parity/daemon/server/handlers/machine.ts(13,36): error TS2345: Argument of type '(params: ParamsOf<"notifier-probe">, context: RpcRequestContext) => Promise<{ choices: { id: string; label: string; available: boolean; remediation: string; requiredFields: readonly { name: string; label: string; description?: string | undefined; secret?: boolean | undefined; }[]; }[]; }> | { choices: { id: string; ...' is not assignable to parameter of type '(args_0: { host: string; }, args_1: RpcRequestContext) => Promise<{ choices: { id: string; label: string; available: boolean; remediation: string; requiredFields: readonly { name: string; label: string; description?: string | undefined; secret?: boolean | undefined; }[]; }[]; }>'.
```

## F13 internal/acp link test reads an argument the case does not have
`packages/orch-go/internal/acp/link_parity_test.go:24` fails with `openAcpLink: no argument 0 (it has 0)`:
the test calls `parity.Arg` for an argument the script `packages/orch/scripts/parity/acp/link.ts` never
records (its call has no arguments). Edit only the Go test: remove the read of the missing argument and
drive the Go link with the same fixed values the script uses.

## F14 internal/agent daemon-client case records nothing sent
`packages/orch/scripts/parity/agent/daemon-client.ts` records `postAck` as `{ "sent": [], "value": false }`,
and the Go test gets `{ "sent": ["{\"id\":1,\"method\":\"ack\",\"params\":{\"id\":\"message-one\"}}"], "value": true }`.
Read `packages/orch/src/agent/daemon-client.ts`: find why `postAck` returns false with nothing sent when
the script calls it (most likely the link has not connected yet, or the script reads `fake.sent()` before
the request arrives). Edit only the script so the link is connected before `postAck` and `sent` is read
after the answer. If the TypeScript module itself cannot send here while the Go one can, report
`bug: <file:line> <what differs>` and change nothing.

# Fifth sheet: a new parity test fails

For each section: the file named holds the test's whole output, `got` (Go) and `want` (the TypeScript case).
Read it, then read the script, the Go test, and BOTH source modules, and decide which is wrong:
- the script or the Go test sets the two sides up differently (a different fake, a different order, a value read too early): fix that file so both sides do the same thing;
- the Go source behaves differently from the TypeScript source for the same input: fix the Go source to do what TypeScript does and report `bug: <go file:line> <what differed>`.
Never change the TypeScript source. Never weaken a case to make it pass. Run nothing.
Report: `done: <files>` then any `bug:` line.

## F15 TestOpenSessionOnParity
Output: `go-port/audit/fail/TestOpenSessionOnParity.txt`. Script `packages/orch/scripts/parity/adapters/opencode-session.ts`, test `packages/orch-go/internal/adapters/opencode-session_parity_test.go`, sources `packages/orch/src/adapters/opencode-session.ts` and `packages/orch-go/internal/adapters/opencode-session.go`.

## F16 TestServeHostLinkParity
Output: `go-port/audit/fail/TestServeHostLinkParity.txt`. Go sent `peer-hello` to the fake orchd; the TypeScript case recorded nothing sent. Script `packages/orch/scripts/parity/daemon/client/serve.ts`, test `packages/orch-go/internal/daemon/client/serve_parity_test.go`, sources `packages/orch/src/daemon/client/serve.ts` and `packages/orch-go/internal/daemon/client/serve.go`. The script ends the input before the link has dialed: make both sides wait until the fake has taken the hello (or until the link has returned) before `sent` is read, so the case records what the link really sends.

## F17 TestProbeNotifiersParity
Output: `go-port/audit/fail/TestProbeNotifiersParity.txt`. Script `packages/orch/scripts/parity/daemon/server/notifier-probe.ts`, test `packages/orch-go/internal/daemon/server/notifier-probe_parity_test.go`, sources `packages/orch/src/daemon/server/notifier-probe.ts`, `packages/orch/src/notify/sinks.ts`, `packages/orch/src/notify/remediation.ts` and their Go ports under `packages/orch-go/internal/notify/` and `packages/orch-go/internal/daemon/server/notifier-probe.go`.
