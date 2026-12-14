# W5: findings from agent reports, one fix each

You follow `go-port/audit/AGENT-RULES.md`: no build, test or lint command. TypeScript is under
`packages/orch/`, Go under `packages/orch-go/`. The TypeScript is the specification: where the two
differ and the section does not say otherwise, the Go changes to do what the TypeScript does.
Edit only the files a section names, and their tests. Report one line:
`done: <files>`, or `blocked: <exact error>`, then one line per thing you were unsure of.

## LO1: whole-number checks use `js.IsInteger`
Read `go-port/audit/JS-RULES.md`. `js.IsInteger` is `Number.isInteger`.
- `internal/util/util.go:389`: a hand check with `math.IsNaN`, `math.IsInf` and `math.Trunc`. Open
  the TypeScript it ports in `src/util.ts`. Where the TypeScript calls `Number.isInteger`, the Go
  calls `js.IsInteger` and keeps its other conditions, such as `number <= 0`.
- `internal/daemon/client/runtime-files.go:66`: the same, against `src/daemon/client/runtime-files.ts`.
Remove the `math` import from a file where nothing else uses it.

## LO2: `ParseRpcLine` accepts what the TypeScript line schemas accept
`internal/protocol/wire/codec.go:28`, `ParseRpcLine`. Its specification is the zod schemas of a reply
line and an error line in `src/protocol/lines.ts`, and `decodeLine` beside them.
- A reply line's `id` and an error line's `id` are each a safe integer or null: check them with
  `js.IsSafeInteger`, as the request id is checked today.
- An error line with no `id` key: do what the TypeScript schema does with a missing `id`. Today the Go
  accepts it.
- Add a case for each to the Go test of `ParseRpcLine`, and the same input to the parity script that
  feeds it: grep `packages/orch/scripts/parity` for `parseRpcLine`.

## LO3: `StringOf` prints a number as `String(n)` does
`internal/schema/value.go:202`, `StringOf`. For a number it calls the private `javascriptNumber`,
which prints an infinite number as `null`. `String(Infinity)` is `Infinity`, and `js.Number` already
prints it so. Read every caller of `javascriptNumber` in `internal/schema`. A caller that ports
`String(n)` or a template string calls `js.Number`. A caller that ports `JSON.stringify(n)` keeps
`null` for a number that is not finite. If only one kind of caller is left, delete
`javascriptNumber` and write the rule where it is used. Add a test for `StringOf` of an infinite number.

## LO4: garm's signer kind is one of the three orch knows
`internal/grants/garm/index.go:205`, `signingOf`. It passes `signing.Signer` through as the kind
unchecked. Open `src/grants/garm/index.ts` and the type of a signer kind it uses: find how the
TypeScript refuses a signer that is none of its known kinds, and the exact error text. The Go refuses
the same inputs with the same text. Add the test case beside the existing tests of `signingOf`.

## LO5: a replay that needs a snapshot says so
`internal/daemon/server/rpc.go` near line 641: the error written when a subscriber asks to replay
from a sequence orchd no longer holds. Open `src/daemon/server/rpc.ts`, find the same refusal, and
what it writes: the error code and fields. The Go writes the same line. Add the test case beside the
existing replay tests.

## LO6: one empty-text helper in tmux
`internal/backends/tmux/index.go` has a private `nonEmpty(text string) *string`. `internal/text` has
`NonEmpty(value *string) *string`. Open `src/backends/tmux/index.ts` at each spot the Go calls its
private function. Where the TypeScript calls `nonEmpty` from `src/text.ts`, the Go calls
`text.NonEmpty(&value)` and the private function is deleted. Where the TypeScript does something
else, such as `value || null`, say what under your report and leave that call.

# Shallow Go packages join the package that owns their concept

For DP1 to DP3: move every declaration of the small package into the named package, as one new file
there with the name given. Change the `package` line, fix names that collide, and move the tests the
same way. Change every importer in `packages/orch-go` to the new package: grep for the old import
path. Delete the old directory's files. If the move makes an import cycle, which you find by reading
the imports of both packages, stop and report the cycle; edit nothing. Report
`done: <files>` and then `ROW: <ts path><TAB><old go path> -> <new go path>` for each row of
`packages/orch-go/parity.tsv` that names a moved file. Do not edit `parity.tsv`.

## DP1
`internal/sessionview` joins `internal/agent`, as `internal/agent/session-view.go`.

## DP2
`internal/table` joins `internal/text`, as `internal/text/table.go`.

## DP3
`internal/bridge-bundles` joins `internal/adapters`, as `internal/adapters/bridge-bundles.go`.

## DP4: hand copies of generated enums go
Nine enum types in `internal/types/` restate ones generated in `internal/orchd/orchd.gen.go`:
`MailDelivery`, `UpdateChannel`, `NotificationPosition` in `types/settings.go:100-121`, `FormId` in
`types/form.go:21-36`, and the others you find by comparing each `type X string` with a `const` block
in `internal/types/` against `orchd.gen.go`. For each: when the generated type has the same values,
make the hand type an alias, `type X = orchd.X`, delete its hand constants, and change every use of
a hand constant to the generated constant's name. When `internal/types` cannot import
`internal/orchd` without a cycle, stop and report the cycle. List each type as
`ALIASED: <type>` or `LEFT: <type> <why>`.

## DP5: hand lists that restate generated constants go
`internal/settings/schema.go` declares package-level lists and maps by hand, such as
`MONITOR_DEFAULT_ON`, `NOTIFY_IDS`, `NOTIFY_SINK_FIELD`, `NOTIFY_SIMPLE_IDS` and `GLOBAL_ONLY_KEYS`.
For each one in that file: grep `internal/orchd/*.gen.go` and `internal/types/*.gen.go` for a
generated constant, list or enum with the same values. When one exists, every use of the hand list
reads the generated one and the hand list is deleted. A list that is derived from another, such as
the simple sink ids being the sink ids without those that have a field, is computed from it. When no
generated value exists, leave the list and report `EXPORT: <name> <the TypeScript constant it copies,
as file:line under packages/orch/src>`.

# Go differs from TypeScript: one fix each

## GD1: setup prompts
`packages/orch-go/internal/setup/io.go` against `packages/orch/src/setup/io.ts`.
- `PromptConfirm` is a Yes or No select in Go, and `io.ts` exports no `promptConfirm`. Find every Go
  caller of `PromptConfirm`, and at each one what the TypeScript does at the same spot. The Go does
  that, and `PromptConfirm` is deleted when nothing calls it.
- `PromptMultiselect` checks an option unless `Checked` is false. The TypeScript checks an option only
  when `checked` is true. The Go does the same. Update its test.

## GD2: `orch-go settings` with no terminal
`orch-go settings` with no terminal exits 1 with `inappropriate ioctl for device`. `orch settings`
prints the table of every setting and exits 0. Read `packages/orch/src/commands/settings.ts` for how
it decides there is no terminal and what it prints then. Make
`packages/orch-go/internal/commands/verbs/settings.go` decide the same way and print the same. Add a
test with the seam the file's tests already use for the terminal.

## GD3: `orch-go help spawn` lists every plexer
`orch-go help spawn` lists `--plexer` as `herdr, tmux, orca`. `orch help spawn` lists
`herdr, tmux, orca, headless, held`. Find where the TypeScript builds that list, in
`packages/orch/src/cli/` or `packages/orch/src/commands/registry.ts`, and where the Go builds its own.
The Go reads the same source: the generated backend ids in `internal/orchd/orchd.gen.go`, in the
TypeScript's order. No hand list of backend ids stays in the Go file.

# Specs: one document each, written from the code

For SP5 to SP7: write the document from the TypeScript under `packages/orch/src/`, then check the Go
twin does the same and list every difference at the end under `## Differences in the Go port`, as
`<go file:line>: <what differs>`. State facts only: no history, no proposals. Model for form and
tone: `packages/orch/docs/protocol/socket.md`. You write one new file and edit nothing else. Report
`done: <file>, <n> differences`.

## SP5: exit codes
`packages/orch/docs/protocol/exit-codes.md`. One table: every verb in
`packages/orch/src/commands/registry.ts`, every exit code it can end with, and when. Include the
codes set outside the verbs: the usage error, an unreachable orchd, a refused grant, an interrupt.
Find them by grepping `src/` for `process.exit`, `process.exitCode`, `die(` and `usageError(`.

## SP6: presence files
`packages/orch/docs/protocol/presence-files.md`. Every file orch writes under the orch directory for
an agent's presence and history: its path, who writes it, its record shape field by field, the schema
stamp in `src/presence/schema.ts`, and what reads it back, if anything. Start at `src/presence/`.

## SP7: monitor and event lines
`packages/orch/docs/protocol/event-lines.md`. The text line `orch monitor` and `orch events` print
for each event kind: its grammar, each field, how it is cut to `monitor.summary_chars`, and the line
for a message. Start at `src/notify/format.ts` and `renderEventLine` in `src/daemon/server/rpc.ts`.
