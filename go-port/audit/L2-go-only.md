# L2: Go-only parity rows

Line counts omitted as directed by the orch.

| Go file | Kind and basis |
|---|---|
| `cmd/apigen/main.go` | TOOL — apigen generator entry point. |
| `internal/apigen/apigen.go` | TOOL — generates Go protocol code from the TypeScript protocol export. |
| `internal/apigen/assets.go` | TOOL — apigen generation support. |
| `internal/util/ioctl_unix.go` | GO ONLY — Unix ioctl and terminal detection support used by Go pty/tui code. |
| `internal/js/js.go` | GO ONLY — supplies JavaScript primitive behavior the Go port needs, including number formatting and safe-integer handling. |
| `internal/util/binaries.go` | GO ONLY — locates a sibling Go binary in an install. |
| `internal/util/terminal_windows.go` | GO ONLY — Windows terminal detection for Go pty/tui code. |
| `internal/apigen/method-types.go` | TOOL — apigen generation support. |
| `internal/apigen/migrations.go` | TOOL — apigen generation support. |
| `internal/apigen/names.go` | TOOL — apigen generation support. |
| `internal/apigen/routes.go` | TOOL — apigen generation support. |
| `internal/apigen/schemas.go` | TOOL — apigen generation support. |
| `internal/apigen/settings-types.go` | TOOL — apigen generation support. |
| `internal/apigen/settings.go` | TOOL — apigen generation support. |
| `internal/apigen/shapes.go` | TOOL — apigen generation support. |
| `internal/apigen/store.go` | TOOL — apigen generation support. |
| `internal/apigen/unions.go` | TOOL — apigen generation support. |
| `internal/backends/registry/erased.go` | GO ONLY — erases backend-specific handle types so the backend registry can hold generic backend implementations. |
| `internal/daemon/server/chained.go` | GO ONLY — daemon server helpers for chained operations. |
| `internal/daemon/server/command-names.go` | GO ONLY — ordered command-name table used by Go subcommands; TypeScript dispatches verbs by name. |
| `internal/daemon/server/doctor-context.go` | GO ONLY — empty package file that keeps the Go package present. |
| `internal/daemon/server/doctor/context.go` | GO ONLY — constructs the daemon's doctor context from its services and transport. |
| `internal/daemon/server/notifier-options.go` | GO ONLY — reads local machine inputs used by daemon notification delivery. |
| `internal/daemon/server/orchd/adapters.go` | GO ONLY — Go adapters reshape protocol values through JSON. |
| `internal/parity/parity.go` | TOOL — shared Go half of parity tests. |
| `internal/protocol/wire/schemas.go` | PORTS `src/protocol/methods.ts` — method parameter and result schema validation is represented by the method schemas on both sides. |
| `internal/pty/held-screen.go` | GO ONLY — configures Go snapshot capture to omit scrollback. |
| `internal/run/run.go` | PORTS `src/local-process.ts` — both provide process execution and captured output; Go function `Run` is the corresponding process runner. |
| `internal/run/detach_unix.go` | PLATFORM `src/local-process.ts` — Unix-specific detached-process setup paired with the cross-platform process runner. |
| `internal/run/detach_windows.go` | PLATFORM `src/local-process.ts` — Windows-specific detached-process setup paired with the cross-platform process runner. |
| `internal/schema/issue.go` | GO ONLY — represents zod-compatible validation issues and their ordered keys. |
| `internal/schema/validate.go` | GO ONLY — reproduces TypeScript zod validation and error text for Go schemas. |
| `internal/schema/value.go` | GO ONLY — classifies JSON values for Go schema validation. |
| `internal/settings/fileschema/fileschema.go` | GO ONLY — validates settings-file shapes and error text in the Go implementation. |
| `internal/settings/read_options.go` | PORTS `src/settings/read.ts` — both resolve the declared runtime from settings; Go function `DeclaredRuntime` is the corresponding operation. |
| `internal/store/doctor-rows.go` | GO ONLY — declares store row access for doctor checks. |
| `internal/store/presence-rows.go` | GO ONLY — deletes an agent's hub presence row. |
| `internal/tui/prompt.go` | GO ONLY — implements prompt interaction for the Go TUI. |
| `internal/commands/subcommands.go` | GO ONLY — dispatches council and review through a Go subcommand table; TypeScript switches on the verb name. |
| `internal/apigen/document.go` | TOOL — apigen generation support. |
| `internal/shared/sleep.go` | PORTS `src/daemon/client/reach.ts` — both await a bounded delay; Go function `SleepWithin` is the corresponding operation. |
| `internal/shared/code-hash.go` | PORTS `src/agent/harness-bridge.ts` — both compute a hash of harness bridge code; Go function `CodeHash` is the corresponding operation. |
| `internal/daemon/server/doctor/verdict.go` | GO ONLY — provides the Go doctor-check verdict values; TypeScript checks construct their results in place. |
| `internal/util/copy.go` | PORTS `src/daemon/server/setup.ts` — daemon setup copies a tree, as does Go function `CopyTree`. |
| `internal/orchd/cli.go` | GENERATED — decodes the generated command catalogue. |
| `internal/daemon/server/servertest/servertest.go` | TOOL — shared daemon state for handler parity tests. |
| `internal/apigen/enums.go` | TOOL — generates protocol enum values in declaration order. |
| `internal/daemon/client/clienttest/fake-orchd.go` | TOOL — shared fake orchd for Go client tests. |
| `internal/orchd/patch.go` | GO ONLY — represents the three states of an optional nullable Go field. |
| `internal/apigen/patch-fields.go` | TOOL — marks optional nullable properties before generation. |
| `internal/protocol/wire/line.go` | PORTS `src/protocol/lines.ts` — both define the socket-line variants; TypeScript exports `SERVER_LINE`. |
| `internal/apigen/tuples.go` | TOOL — transforms protocol tuples before generation. |
| `internal/protocol/wire/call.go` | PORTS `src/protocol/codec.ts` — both build typed RPC calls; TypeScript function `makeRequest` builds the corresponding call value. |
| `internal/apigen/schema-walk.go` | TOOL — shared schema traversal for apigen passes. |
| `internal/daemon/client/clienttest/settings.go` | TOOL — default settings fixture for Go tests. |

PORTS rows:
- `internal/protocol/wire/schemas.go` — `src/protocol/methods.ts`
- `internal/run/run.go` — `src/local-process.ts`
- `internal/settings/read_options.go` — `src/settings/read.ts`
- `internal/shared/sleep.go` — `src/daemon/client/reach.ts`
- `internal/shared/code-hash.go` — `src/agent/harness-bridge.ts`
- `internal/util/copy.go` — `src/daemon/server/setup.ts`
- `internal/protocol/wire/line.go` — `src/protocol/lines.ts`
- `internal/protocol/wire/call.go` — `src/protocol/codec.ts`

RESULT: done
FILES: `go-port/audit/L2-go-only.md`
PARITY ROWS: none
NEEDS: none
OPEN: none
