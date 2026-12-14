# Go port: recovery checklist

Goal: `bun check` passes on the tree as it is, every baseline states the code, and `todo.md` states the tree. Then stop.

`bun check` is the one check for the workspace: TypeScript, Go, garm and the laws. `bun run check:go:changed` is its fast Go part for the edit loop: the type check, each guard, and the tests of the packages you changed.

Your section is the first one below with an open box. Work only in that section. Tick a box when its command prints what the box says.

## Rules for every section

Read these at every reminder, before the next edit.

- **The work is the error list of your section.** A guard count, a line in `W1` to `W6`, and an item in `todo.md` are not work here.
- **A guard finding is fixed with the pattern the guard prints.** Each failed guard prints a `FIX` line with the shape the code takes, and a `NOT A FIX` line. `packages/orch-go/tools/gate/pattern.go` holds every pattern. A lower count reached by any other shape is a failure.
- **A pattern that says a line stays means the line stays.** When such a line is a new finding, give it the shape it had at `1f6ebd3a` (`git show 1f6ebd3a:<path>`).
- **Caller follows callee.** The signature a function has now is the truth. Change the code that calls it.
- **A test follows the code, except on behaviour.** A test that fails on a renamed name or a changed constructor changes to fit the code. A test that fails on an assertion keeps its assertion, and the code changes. A parity test and its case file are always the truth.
- **A fix touches the lines the error names and what those lines force.** Other sessions edit this tree: read a file again before each edit.
- **Two possible fixes means Open.** When a fix has two shapes, or needs a new type or a removed test, write one line under Open at the end of this file and take the next error.
- **Frozen files:** `*.gen.go`, `.golangci.yml`, parity case files. `*-baseline.json` changes only through the land and prune commands in S4. `tools/` stays as it is.
- **A check passes because the code is right.** The code carries no `//nolint`, no new `any`, no new type assertion, no `t.Skip`, no new pointer field.
- **One commit per section**, when every box of the section is ticked. The message states what holds now, such as "Production code compiles".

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

Command: `bun run check:go:changed`

Two linters are enabled and hold no baseline line yet: `cyclop` (a function above complexity 12) and `depguard` (a library outside the allowed list). Land each one time, before the first fix of this section.

- [ ] Each of these ran one time: `go -C packages/orch-go run ./tools/lint -land cyclop`, `go -C packages/orch-go run ./tools/lint -land depguard`.
- [ ] `bun run check:go:changed` passes, and each new finding it showed has the shape of its `FIX` line.
- [ ] Each of these ran: `go -C packages/orch-go run ./tools/typed -prune`, `go -C packages/orch-go run ./tools/habits -prune`, `go -C packages/orch-go run ./tools/lint -prune`, `go -C packages/orch-go run ./tools/twins -prune`.
- [ ] `bun check` passes.

## S5. `todo.md` states the tree

- [ ] The "Left now" column holds the numbers the S4 run printed.
- [ ] Chunk 1 lists the twins in `twins-baseline.json` and nothing else. The lists "Stays hand-written" and "Waits for another chunk" name only types that exist in `internal/types`.
- [ ] "How a chunk runs" says: the task text of a piece names its sites and the pattern of its guard in `tools/gate/pattern.go`; a piece is done when each site holds that shape.
- [ ] "Not discussed yet" holds these open items, each with its count: functions that hold a table (a `switch` lookup, a visitor, a zero-argument return); `DaemonState` and its field count; test names that `export_test.go` hands out.
- [ ] Every line under Open below is an item in `todo.md`.
- [ ] `go-port/W1-lint.md` to `go-port/W6-oneimpl.md`, `go-port/getters.txt` and this file are deleted with `rm`.

Stop here. The next chunk starts when Bryan names it.

## Open

