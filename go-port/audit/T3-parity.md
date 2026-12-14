# T3 — Parity

## 1. Scenario end to end

A parity script imports real TypeScript functions, calls them over explicit cases, and prints `{calls:[{fn,args,result}]}` as JSON; thrown errors become `{error:...}` (`packages/orch/scripts/parity/calls.ts:1-29`). A Go test calls `parity.Calls`, which starts `bun <script>` from `packages/orch`, decodes that JSON, and fails on process/decode/empty-output errors (`packages/orch-go/internal/parity/parity.go:22-46`). The Go test dispatches each named call to its Go implementation; `parity.Same` JSON-marshals the Go result and compares normalized decoded values against the recorded TypeScript result (`packages/orch-go/internal/parity/parity.go:82-119`). Normalization drops null-valued object keys recursively and converts JSON numbers to `float64` (`packages/orch-go/internal/parity/parity.go:121-155`).

Examples across subsystems:

| Scenario | Cases / compared behavior |
|---|---|
| Host helpers | Host ids, OS/platform, shell, WSL/Nix detection and host detection (`packages/orch/scripts/parity/host.ts:1-14`). |
| Grant origin | Constants and request/action transformations, including linked-request cases (`packages/orch/scripts/parity/grants/origin.ts:1-17`). |
| Agent presence | Assistant-message validation, text extraction, and `LAST_TEXT_MAX` (`packages/orch/scripts/parity/agent/presence.ts:1-20`). |
| Command target | Empty/valid text, malformed values, null and error behavior (`packages/orch/scripts/parity/commands/target.ts:1-11`). |
| Backend helpers | Home labels and launch-program selection across adapter/worker/custom/empty cases (`packages/orch/scripts/parity/backends/backend.ts:1-33`). |
| Store agent view | TypeScript writers seed a fixed store; recorded readers are compared with Go reads. A separate read-only run checks a fresh store written by Go against TypeScript readers (`packages/orch/scripts/parity/store/agent-view.ts:1-6`, `packages/orch-go/internal/store/agent-view_test.go:16-20`). |

## 2. What the map and hashes enforce

`parity.tsv` maps one TypeScript module to one or more Go source files, or records an explicitly explained `-` side; generated Go files are exempt from row ownership (`packages/orch/scripts/check-parity.ts:5-16`, `packages/orch/scripts/check-parity.ts:117-148`). Its 12-character SHA-256 hashes cover normalized TypeScript text and Go file paths plus contents; stale pairs fail until both sides are stamped as matched (`packages/orch/scripts/check-parity.ts:62-89`, `packages/orch/scripts/check-parity.ts:151-163`). The map check also rejects missing/unmapped files, duplicate rows, missing hashes, and unexplained one-sided rows (`packages/orch/scripts/check-parity.ts:117-148`).

The check additionally requires each exported TypeScript function declaration to have a same-named PascalCase Go function/method in the row's Go package, and requires a Go test in that package to run a parity script that imports the exact TS module (`packages/orch/scripts/check-parity.ts:165-198`, `packages/orch/scripts/check-parity.ts:220-263`). A TypeScript split leaves the old row pointing at a missing file and the new module unmapped; its Go files/tests must be repartitioned and the changed pairs re-stamped. A rename likewise invalidates the map and any exact module import in parity scripts. The hashes detect edits, not equivalence: stamping records that the pair was declared matched, while JSON-case tests supply the behavior comparison (`packages/orch/scripts/check-parity.ts:151-163`, `packages/orch/scripts/check-parity.ts:265-277`).

`parity-baseline.json` stores current failures of function-name and parity-test coverage; new failures fail, and entries whose failures disappear must be removed (`packages/orch/scripts/check-parity.ts:17-21`, `packages/orch/scripts/check-parity.ts:265-277`). Its entries include missing parity tests for both CLI entry modules and many TS modules, so those coverage gaps are currently accepted by the ratchet (`packages/orch-go/parity-baseline.json:1-6`, `packages/orch-go/parity-baseline.json:20-25`).

## 3. Reuse by a third-language port

| Mechanism | Third language |
|---|---|
| Scenario inputs and JSON call/result envelope (`packages/orch/scripts/parity/calls.ts:8-29`) | Reuse with an adapter: implement a runner that consumes the JSON cases and invokes the third-language functions. |
| Shared `plain` conversion for Map/Set/undefined (`packages/orch/scripts/parity/calls.ts:31-58`) | Reuse as is for TypeScript fixture production; other runtimes need an adapter for equivalent value conversion. |
| Bun-launching Go runner and Go `Call` / generic `Arg` / `Same` helpers (`packages/orch-go/internal/parity/parity.go:15-89`) | Must rewrite for another language's test framework and executable. |
| JSON normalization / comparison semantics (`packages/orch-go/internal/parity/parity.go:91-155`) | Reuse with an adapter that preserves null omission, numeric comparison, and error representation. |
| `parity.tsv`, Go/TS file discovery, hashes, PascalCase checks, and baseline ratchet (`packages/orch/scripts/check-parity.ts:5-21`, `packages/orch/scripts/check-parity.ts:117-198`, `packages/orch/scripts/check-parity.ts:265-277`) | Must rewrite: the map and enforcement explicitly encode two source trees and Go naming/test conventions. |
| Store seeded/read-only dual-direction scenario (`packages/orch/scripts/parity/store/agent-view.ts:1-6`, `packages/orch-go/internal/store/agent-view_test.go:16-20`) | Reuse with an adapter for the new store implementation and test runner; the existing test is Go-specific. |

## Findings

- **The parity model hard-codes exactly two implementations.** The check describes TypeScript and its Go port as “one to one,” fixes TS roots to `src/bin/extensions` and Go roots to `internal/cmd`, and pairs each row's TS and Go hashes (`packages/orch/scripts/check-parity.ts:3-16`, `packages/orch/scripts/check-parity.ts:28-36`, `packages/orch/scripts/check-parity.ts:151-163`). A third implementation has no side or independent hash in the model.
- **Coverage enforcement assumes Go files and Go tests.** It searches only `*.go` and `*_test.go`, derives Go package directories from the row, checks PascalCase function names, and looks for script paths in Go test source (`packages/orch/scripts/check-parity.ts:47-49`, `packages/orch/scripts/check-parity.ts:165-198`, `packages/orch/scripts/check-parity.ts:204-263`). A third port cannot use this coverage check unchanged.
- **Parity runners are explicitly Go-to-TypeScript and require Bun.** The helper starts `bun` and reads the TypeScript script's JSON output (`packages/orch-go/internal/parity/parity.go:22-46`); Go tests call that helper with `scripts/parity/...` paths (`packages/orch-go/internal/host/host_test.go:39-41`, `packages/orch-go/internal/grants/origin_test.go:11-13`). This cannot run offline from the TypeScript/Bun tree or serve another port unchanged.
- **The map needs a Go file for every paired TS module.** `isPair` requires a TS path and at least one Go file and excludes generated Go; function/test requirements only run for those pairs (`packages/orch/scripts/check-parity.ts:85-89`, `packages/orch/scripts/check-parity.ts:165-198`, `packages/orch/scripts/check-parity.ts:220-233`). It cannot represent a language-neutral case linked to multiple independent implementations.
- **Hashes are manual pair acknowledgements, not a third-party-neutral oracle.** Hashes are calculated from each implementation's source, and `--stamp` simply replaces them for named TS rows (`packages/orch/scripts/check-parity.ts:62-89`, `packages/orch/scripts/check-parity.ts:238-253`). A change can be stamped without a behavior comparison; the language-neutral reusable asset is the JSON scenario data/output, not the pairing metadata.

Not checked: other parity scripts and Go parity tests beyond the six representative scripts and the `Parity` grep; detailed behavior of their individual cases.
