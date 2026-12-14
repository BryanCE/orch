# K8 garm adapters

Exported functions: `garmOf` TS `packages/orch/src/grants/garm/index.ts:75`, Go `packages/orch-go/internal/grants/garm/index.go:58` (`GarmOf`); `heldSigner` TS `packages/orch/src/grants/garm/index.ts:110`, Go `packages/orch-go/internal/grants/garm/index.go:370` (`HeldSigner`); `garmLayer` TS `packages/orch/src/grants/garm/index.ts:117`, Go `packages/orch-go/internal/grants/garm/index.go:390` (`GarmLayer`); `runGuard` TS `packages/orch/src/grants/garm/terminal.ts:22`, Go `packages/orch-go/internal/grants/garm/terminal/terminal.go:19` (`RunGuard`).

Process starts:
- TS `packages/orch/src/grants/garm/index.ts:47`: `spawnSync(binary, ["call"], ...)`; passes JSON body on stdin, garm environment, UTF-8 encoding, and call timeout; reads stdout as JSON response and stderr for nonzero exit errors.
- TS `packages/orch/src/grants/garm/terminal.ts:24`: `spawnSync(binary, [verb, "--signer", signer.kind, "--key-name", signer.keyName], ...)`; passes input on stdin, routes stdout to the result and stderr to the human's terminal; reads stdout, and checks process status/error.
- Go `packages/orch-go/internal/grants/garm/index.go:173`: invokes injected `g.runner` with `Name: g.binary`, `Args: []string{"call"}`, JSON input, environment, and timeout context; reads output bytes as JSON and uses exit-error stderr on failure.
- Go `packages/orch-go/internal/grants/garm/terminal/terminal.go:20`: invokes injected `runner` with binary, `[verb, "--signer", kind, "--key-name", keyName]`, input, garm environment and stderr writer; reads output bytes and exit status/error.

Go test seams: `GarmOf` accepts `run.Runner` as its final parameter at `packages/orch-go/internal/grants/garm/index.go:58`; test helper `guardFor` injects one at `packages/orch-go/internal/grants/garm/index_test.go:38`, used by `TestCallRunsGarmInItsEnvironment` at line 57 and other tests. `RunGuard` accepts `run.Runner` as its final parameter at `packages/orch-go/internal/grants/garm/terminal/terminal.go:19`; `TestRunGuardRecordsCommand` injects `recorder.Run` at `packages/orch-go/internal/grants/garm/terminal/terminal_test.go:82`, and `TestRunGuardErrors` injects a runner at line 103. Both seams are function parameters, not package variables or fields.

TypeScript callers of the process-starting functions:
- Private `call`, started at `packages/orch/src/grants/garm/index.ts:47`, is called by closure `ask` at line 76. Its callers are `garmOf`'s request/state/pending/admit/spend/approve/deny/challenge/approve-signed/set-signing operations at lines 78, 83, 86, 88-90, 92, 95, 98, and 100; the denied-admit path also calls request at line 88.
- `runGuard` callers: forget at `packages/orch/src/commands/signer.ts:25`, sign at line 35, and enroll at line 55.
