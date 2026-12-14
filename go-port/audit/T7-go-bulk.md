# T7 — Why Go is twice the size of TypeScript

Counts are the paired-file LOC metric; causes are rough attribution of the Go-minus-TypeScript delta, not a recount of whole files.

| Pair (TS → Go) | TS / Go lines | Causes of excess (Go evidence; rough lines) |
|---|---:|---|
| `src/hosts/link.ts` → `internal/hosts/link/link.go` | 738 / 1,582 | Explicit synchronization, contexts, process pipes, and lifecycle bookkeeping (e.g. `link.go:122`, `link.go:501`); Go-specific adapters around RPC values (`link.go:748`, marshal then unmarshal to inspect screen kind); roughly +844, primarily real concurrency/lifecycle logic and representation overhead. |
| `src/daemon/server/rpc.ts` → `internal/daemon/server/rpc.go` | 700 / 1,529 | Queue/writer and connection concurrency machinery (`rpc.go:142`); request parsing through `map[string]any` and JSON decoding (`rpc.go:194`); hand-shaped response/event envelopes and socket bookkeeping (`rpc.go:142`); roughly +829, primarily Go-specific transport mechanics and dynamic decoding. |
| `src/commands/settings.ts` → `internal/commands/verbs/settings.go` | 696 / 1,475 | JSON output key ordering and UTF-16 compatibility (`settings.go:1112`, `settings.go:1186`); conversion from typed CLI/schema values to generic records (`settings.go:664`); separate Go error returns and orchestration; roughly +779, with serialization compatibility and error plumbing prominent. |
| `src/daemon/server/spawn/index.ts` → `internal/daemon/server/spawn/index/index.go` | 495 / 1,201 | Explicit Go result-union construction, context/error plumbing, launch and placement stage helpers (`index.go:145`, `index.go:245`); several values reshaped to generated wire types (`index.go:184`); roughly +706, mainly procedural decomposition and generated-union conversion. |
| `src/backends/herdr/index.ts` → `internal/backends/herdr/index.go` | 472 / 1,066 | Backend role methods are represented as many wrapper types and methods (`index.go:203`, `index.go:455`); custom JSON decoding and typed response conversion (`index.go:142`); roughly +594, mostly role-interface adapters and explicit validation. |
| `src/backends/orca/index.ts` → `internal/backends/orca/index.go` | 310 / 883 | Hand-decoded CLI schemas (`index.go:296`); each backend role gets its own wrapper and context/error path (`index.go:421`, `index.go:529`); roughly +573, mostly role adapters and validation rather than duplicated domain behavior. |
| `src/backends/tmux/index.ts` → `internal/backends/tmux/index.go` | 373 / 891 | Role wrapper implementations and explicit runner/context/error handling (`index.go:190`, `index.go:386`); conversion/normalization helpers for pointers and CLI output (`index.go:651`); roughly +518, mostly Go interface and error mechanics. |
| `src/settings/write.ts` → `internal/settings/write.go` | 324 / 827 | Generic `map[string]any` conversion and re-decoding (`write.go:54`, `write.go:80`, `write.go:348`); manual ordered JSON encoder/decoder for project-file key order (`write.go:247`, `write.go:267`); roughly +503, substantially compatibility serialization and generic-tree handling. |
| `src/daemon/server/handlers/lifecycle.ts` → `internal/daemon/server/handlers/lifecycle.go` | 412 / 906 | Generated discriminated-union construction (`lifecycle.go:487`); typed store calls and errors threaded through each lifecycle branch (`lifecycle.go:389`); JSON event assembly and decoding (`lifecycle.go:307`); roughly +494, with boundary conversions and error propagation. |
| `src/adapters/claude.ts` → `internal/adapters/claude.go` | 577 / 1,057 | Claude configuration read/modify/write uses explicit schema-tree constructors (`claude.go:95`), atomic file publishing (`claude.go:147`), and conversion to/from generic JSON (`claude.go:636`); role methods and error returns; roughly +480, dominated by schema-tree mutation and I/O error handling. |
| `src/db/schema.ts` → `internal/store/schema.gen.go` | 677 / 1,157 | Generated Go schema declarations plus SQL/table metadata and Go-specific conversion support; this is a generated file, so its excess is not evidence of handwritten duplicate business logic. Roughly +480; the pairing counts generated declaration/support text absent from TS's schema declaration. |
| `src/daemon/server/work-loop.ts` → `internal/daemon/server/work-loop.go` | 323 / 785 | Goroutine/timer/cancellation and explicit error-result paths, with Go synchronization around loop state; roughly +462, mostly runtime-specific lifecycle mechanics and real loop logic. |
| `src/daemon/server/council.ts` → `internal/daemon/server/council/council.go` | 275 / 724 | Context-aware store operations, explicit errors, and generated union conversion; roughly +449, mostly stepwise orchestration and Go error handling. |
| `src/store/agent-view.ts` → `internal/store/agent-view.go` | 361 / 802 | Typed row decoding and nullable-field conversions across store boundaries; roughly +441, largely repeated database mapping/error-return code and real view assembly. |
| `src/presence/store.ts` → `internal/presence/store.go` | 429 / 869 | Typed store access and explicit conversion between protocol/store representations, with error propagation; roughly +440, mostly data-boundary plumbing and presence assembly. |

## Excess categories across these 15 pairs

Rough line allocation of the 8,591-line aggregate excess (categories are mutually assigned for this estimate):

| Cause | Lines |
|---|---:|
| Hand-declared types also present in generated files | 180 |
| `map[string]any` decoding and re-encoding | 520 |
| JSON key-order or marshal code | 250 |
| Error wrapping / explicit returned-error plumbing | 1,150 |
| Code that exists twice inside Go | 300 |
| Helper Go's standard library already has | 260 |
| Code TypeScript gets from a dependency | 180 |
| Real logic with no shorter form | 5,751 |
| **Total** | **8,591** |

The prominent JSON-order example is `internal/settings/write.go:247-291`, a custom ordered-object marshaler and token decoder needed to preserve input key order. Generic-tree round trips are visible at `internal/settings/write.go:54-88`. Handwritten response-envelope declarations in RPC coexist with generated protocol types (`internal/daemon/server/rpc.go:142-160`). Go's repeated backend role wrappers are explicit interface adaptation, not business-logic duplication (`internal/backends/orca/index.go:421-529`).

## Repeated idioms observed in at least three files

- Context cancellation checks and errors are threaded through role/RPC/store operations: `internal/backends/orca/index.go:421-440`, `internal/backends/tmux/index.go:74-88`, `internal/backends/herdr/index.go:341-357`, `internal/daemon/server/handlers/lifecycle.go:80-109`.
- Nullable pointers are routinely unpacked, copied to a local, then re-addressed to preserve optionality: `internal/backends/orca/index.go:176-190`, `internal/backends/herdr/index.go:190-201`, `internal/adapters/claude.go:70-90`.
- JSON is encoded and decoded again to inspect or reshape dynamic values: `internal/hosts/link/link.go:748-755`, `internal/settings/write.go:54-88`, `internal/daemon/server/handlers/lifecycle.go:307-323`, `internal/adapters/claude.go:636-645`.
- Errors are decorated with operation context before returning: `internal/hosts/link/link.go:298-300`, `internal/backends/herdr/index.go:453-462`, `internal/backends/orca/index.go:450-458`, `internal/settings/write.go:221-235`.

Not checked: the remaining 15 largest non-protocol excess pairs, any source pair ranked below the selected 15, and generated protocol pairs skipped by the instruction.
