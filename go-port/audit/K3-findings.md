# K3 findings

## Protocol shapes

- `SigningView` is a union, not one object. OpenAPI `components.schemas.SigningView` (around line 12968) has `anyOf`: inline object `{ kind: "orch" }` and `$ref` to `SignerView`. The tag is `kind`; the schema is `z.union([z.object({ kind: z.literal("orch")... }), SIGNER_VIEW])` (`packages/orch/src/protocol/shapes/grants.ts:23-26`). `SignerView` has `kind: SIGNER_KIND` and `keyName` (`grants.ts:17-20`), so the variants are distinguished by `kind` values.
- `WorktreesCleaned` is a union, not one object. OpenAPI `components.schemas.WorktreesCleaned` (around line 13111) has `anyOf` with `{ refused: string }` and `{ found: integer, cleaned: array }`. Its schema is `z.union([z.object({ refused: z.string()... }), z.object({ found: z.number().int().nonnegative(), cleaned: z.array(WORKTREE_CLEANED) })])` (`packages/orch/src/protocol/shapes/worktree.ts:45-55`). There is no shared discriminator: each variant has a different required property, `refused` versus `found` and `cleaned`.

## Behaviors

### a. Wrapper names the CLI

**HOLDS.** TypeScript obtains the executable through `orchEntrypoint()` and interpolates it into the wrapper (`packages/orch/src/policy/command-gate.ts:321-326`); `orchEntrypoint` returns this package's `dist/bin/orch.js` (`packages/orch/src/util.ts:60-62`). It also recognizes an already-wrapped `orch` or `orch-go` invocation (`command-gate.ts:315-318`). Go obtains its executable from `util.OrchEntrypoint()` and builds the wrapper from it (`packages/orch-go/internal/policy/command-gate.go:110-124`). Thus the caller's CLI spelling does not determine the wrapper; both implementations use the configured orch entrypoint.

### b. Text match versus command match

**FIXED.** The behavior as stated does not hold: the gate parses simple command words and tests whether those words start with a pattern, rather than searching arbitrary command text. TypeScript's `matchedPatterns` runs `commandWordLists` and `startsWithPattern` (`packages/orch/src/policy/command-gate.ts:307-309`); Go does the same (`packages/orch-go/internal/policy/command-gate.go:85-100`). Text in a script argument is not, by itself, a match; a shell runner's command arguments are separately scanned.

### c. Verify commands cover edited files independent of language

**HOLDS.** The worker prompt says to verify “over only the files you edited” and supplies configured commands (`packages/orch/src/worker-prompt.ts:37-41`). The Go prompt does likewise (`packages/orch-go/internal/workerprompt/worker-prompt.go:46-52`, `:139-143`). The fleet guidance says agents run these commands over edited files and the task names only files (`packages/orch/skills/orch/reference/fleet.md:15-17`). No language filter is stated; command choice is configuration.

### d. Lock waiting is reported as blocked without failure

**HOLDS.** The lock command emits a waiting message, then awaits the held request; it only calls `die` for a final gave-up or unexpected-wait verdict (`packages/orch/src/commands/lock.ts:10-27,31-36`). The protocol describes `wait` as a non-error blocked command (`packages/orch/src/protocol/route-table.ts:77`). Go's server represents waiting as a wait verdict and holds until changed or timed out (`packages/orch-go/internal/daemon/server/handlers/command-lock.go:194-198,270-272`).

### e. Claude hook when orchd is unavailable

**HOLDS.** The Claude hook makes the tool-gate request and passes its answer to `preToolUseOutput` (`packages/orch/extensions/claude/hooks.ts:98-106`). An absent ruling becomes `NO_RULING`, and that produces a deny decision (`packages/orch/extensions/claude/tool-gate.ts:47-50`). The request path treats an unreached daemon as no ruling (`packages/orch/extensions/claude/daemon.ts:145-155`); Go's Claude tool handling similarly blocks on daemon error/missing response (`packages/orch-go/internal/agent/tools.go:665-668`). This covers write tools as well as shell tools: the hook's gate request includes the tool call, while command is populated only for shell tools (`tool-gate.ts:29-31`).

### f. Monitor event sequence after closing a done agent

**UNKNOWN.** The monitor renders accepted events in stream order (`packages/orch/src/notify/monitor.ts:33-40,56-66`), and `onMonitor` includes configured state transitions (`monitor.ts:33-40`). Go has corresponding monitor filtering (`packages/orch-go/internal/notify/monitor.go:53-56`). The close endpoint emits a `closed` event (`packages/orch-go/internal/daemon/server/handlers/lifecycle.go:448-466`), while held-process exit handling can emit `exited` (`packages/orch-go/internal/daemon/server/held-ending.go:46-53`). These static paths do not establish the requested three-line ordering for a done agent; reproducing the close/monitor event stream is needed.

### g. Go edit compile step

**UNKNOWN.** The worker prompt names configured `workers.verify_commands` and applies them to edited files, or asks the worker to run the repository's existing tests/typechecks when none are configured (`packages/orch/src/worker-prompt.ts:37-41`; Go `internal/workerprompt/worker-prompt.go:46-52`). The fleet guidance recommends cheap lint and reserves typechecks/tests/repo-wide scans for the orchestrator (`packages/orch/skills/orch/reference/fleet.md:15-17`). Neither proves that no configured command could compile Go; the applicable settings and task prompt would need to be checked for a Go edit.
