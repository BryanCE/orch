# Go port: recovery checklist

Goal: `bun run check:go` passes on the tree as it is, every baseline states the code, every guard prints its pattern, and `todo.md` states the tree. Then stop.

Your section is the first one below with an open box. Work only in that section. Tick a box when its command prints what the box says.

## Rules for every section

Read these at every reminder, before the next edit.

- **The work is the error list of your section.** A guard count, a line in `W1` to `W6`, and an item in `todo.md` are not work here.
- **A guard finding is fixed with its row in Patterns.** The row names the shape the code takes. A lower count reached by any other shape is a failure.
- **A row that says "not decided" means the line stays.** When such a line is a new finding, give it the shape it had at `1f6ebd3a` (`git show 1f6ebd3a:<path>`).
- **Caller follows callee.** The signature a function has now is the truth. Change the code that calls it.
- **A test follows the code, except on behaviour.** A test that fails on a renamed name or a changed constructor changes to fit the code. A test that fails on an assertion keeps its assertion, and the code changes. A parity test and its case file are always the truth.
- **A fix touches the lines the error names and what those lines force.** Other sessions edit this tree: read a file again before each edit.
- **Two possible fixes means Open.** When a fix has two shapes, or needs a new type or a removed test, write one line under Open at the end of this file and take the next error.
- **Frozen files:** `*.gen.go`, `.golangci.yml`, parity case files. `*-baseline.json` changes only through the prune commands in S4. `tools/` changes only in S5.
- **A check passes because the code is right.** The code carries no `//nolint`, no new `any`, no new type assertion, no `t.Skip`, no new pointer field.
- **One commit per section**, when every box of the section is ticked. The message states what holds now, such as "Production code compiles".

## Patterns

One row for each guard finding. `plan.md` "Go rules" and `todo.md` decide these shapes.

| Finding | Pattern | The code takes this shape | Not a fix |
|---|---|---|---|
| `twins` | One declaration | `type X = orchd.Y` in `internal/types`. The hand struct and its converter are deleted. | A converter, a wrapper, a copy in another package |
| `habits any` | Parse at the boundary | The row of the table in `todo.md` chunk 2 that names what the `any` holds | `interface{}`, a raw value passed inward |
| `habits assert`, `forcetypeassert` | Sum type | A type switch over a sealed interface. At a boundary, the two-value form with an error return. | An assertion on a value the code built |
| `sumswitch`, `exhaustive`, `gochecksumtype` | Sum type, exhaustive match | A sealed interface, one struct for each variant, one `case` for each variant | A `default:` that stands for a variant |
| `habits panic`, `habits recover`, `errcheck`, `forbidigo` | Errors are values | The function returns `error`, wrapped with `%w`. The caller acts on it. | `_ =`, `recover` |
| `nilfunc` | Required dependency, Null Object | The parameter is required. A real "nothing" case is one named no-op in the callee's package. | `if f == nil` |
| `habits deps`, `oneimpl`, `ireturn`, `interfacebloat` | Accept interfaces, return structs | The package that uses a dependency declares a small interface for it. A constructor returns the concrete type. An interface exists when a second implementation exists. | A `Deps` struct, an interface with one implementation |
| `gochecknoglobals`, mutable state | Composition root, constructor injection | The state is a field of one owner. `orchd.go` builds the owner and passes it to the function that needs it. | A setter, a package default, a field of `DaemonState` that one package reads |
| `gochecknoglobals`, a table nothing writes | Not decided | The line stays. | A function that returns the table, a visitor, a `switch` that restates the table |
| `habits getter` | Not decided | The line stays. | |
| `habits forwarder` | Remove the middle man | Each caller calls the target. The forwarder is deleted. | A new name for the forwarder |
| `habits reshape` | Typed mapper | One function that builds the target type field by field | A trip through JSON |
| `habits pointer-field` | Not decided (`todo.md` chunk 3) | The line stays. | |
| `habits string-id` | Fix at the generator | The named id pass in `internal/apigen`. The line stays until Bryan switches the pass on. | A hand-written id type |
| `exported` | Information hiding | The name is unexported. A test reaches it through the exported entry, or through the package's `export_test.go`. | A name exported for one test |
| `testpackage` | Black-box test | `package x_test`, through the exported names | |
| `unused`, `unparam` | Dead code | The code or the parameter is deleted, and each caller with it. | `_` in place of the name |
| `floatverb` | One formatter | The one number formatter, or an integer type stated in the schema | `%v` |
| `unitctx` | Unit of work | The call takes the context that `Store.Atomically` hands to `run`. | |
| `layers` | Dependency rule | Server code moves behind an RPC. SQL lives in `internal/store`. | A new baseline line |
| `dupes` | One owner | One function holds the code. Each caller calls it. | |
| `seams` | One writer for stdout | The command writes through `commands.Print`. | |

## S1. Production code compiles

Command: `go -C packages/orch-go build ./...` (it writes no binary).

Go prints ten errors for each package and skips every package that imports a broken one, so the list grows after a fix. Start with a failed package whose imports all compile.

- [ ] The command prints nothing.

## S2. Tests compile

Command: `go -C packages/orch-go vet ./...`

- [ ] The command prints nothing.

## S3. Tests pass

Command: `go -C packages/orch-go test ./...`

`TestOrchdRunsAHeadlessAgent` fails at random. Run it again alone one time. A second failure goes under Open.

- [ ] Every line starts with `ok` or says `no test files`.

## S4. Guards pass and baselines state the code

Command: `bun run step:go`

- [ ] `bun run step:go` passes, and each new finding it showed has the shape of its row in Patterns.
- [ ] Each of these ran: `go -C packages/orch-go run ./tools/typed -prune`, `go -C packages/orch-go run ./tools/habits -prune`, `go -C packages/orch-go run ./tools/lint -prune`, `go -C packages/orch-go run ./tools/twins -prune`.
- [ ] `bun run check:go` passes.

## S5. Each guard prints its pattern

`tools/gate` holds the Patterns table as code, one entry for each finding: the pattern, the shape, what is not a fix, and whether the pattern is decided. Each guard failure prints its entry after its findings.

- The catalog is one exhaustive `switch` over a guard type in `tools/gate`. `gate.Run` and `gate.RunCounts` print the entry. `tools/dupes`, `tools/layers`, `tools/seams` and `tools/unitctx` print theirs through the same function.
- A count guard names the counter of each tally (`any`, `errcheck`), so `tools/habits` and `tools/lint` print the entry of the counter that moved. A linter name with no entry fails the guard.
- A not-decided entry fails when its count moves in either direction. A decided entry fails only when its count rises.
- The advice strings in the guards go: the `Rose` text in `tools/habits`, `tools/lint` and `tools/exported`, and the "Delete … with no alias" text in `tools/twins/main.go`. The catalog entry is the one advice.

- [ ] A test in `tools/gate` shows: each guard and each counter has an entry; a not-decided entry with a lower count fails; a decided entry with a lower count passes after prune.
- [ ] A failed run of each guard prints its entry.
- [ ] `bun run step:go` passes.
- [ ] The Patterns table above is deleted from this file. `tools/gate` is the one source.

## S6. `todo.md` states the tree

- [ ] The "Left now" column holds the numbers the S4 run printed.
- [ ] Chunk 1 lists the twins in `twins-baseline.json` and nothing else. The lists "Stays hand-written" and "Waits for another chunk" name only types that exist in `internal/types`.
- [ ] "How a chunk runs" says: the task text of a piece names its sites and the entry of its guard in `tools/gate`; a piece is done when each site holds that shape.
- [ ] "Not discussed yet" holds these open items, each with its count: functions that hold a table (a `switch` lookup, a visitor, a zero-argument return); `DaemonState` and its field count; test names that `export_test.go` hands out.
- [ ] Every line under Open below is an item in `todo.md`.
- [ ] `go-port/W1-lint.md` to `go-port/W6-oneimpl.md`, `go-port/getters.txt` and this file are deleted with `rm`.

Stop here. The next chunk starts when Bryan names it.

## Open

