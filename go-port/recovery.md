# Go port: recovery checklist

Goal: `bun check` passes on the tree as it is, every baseline states the code, and `todo.md` states the tree. Then stop.

`bun check` is the one check: TypeScript, Go, garm and the laws. Run no other check.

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
- **Frozen files:** `*.gen.go`, `.golangci.yml`, parity case files. `*-baseline.json` changes only through a command that `bun check` prints, and the two land commands in S1. `tools/` stays as it is.
- **A check passes because the code is right.** The code carries no `//nolint`, no new `any`, no new type assertion, no `t.Skip`, no new pointer field.
- **One commit per section**, when every box of the section is ticked. The message states what holds now, such as "Production code compiles".

## S1. `bun check` passes

Command: `bun check`

It is the one check. Its Go part ends with one line that starts `check NEXT:`. That line names the one piece of work: first the module compiles, then the tests pass, then each guard in turn. Do that line, run `bun check` again, and repeat.

- A guard line that says `run <command>` gives the exact command to run. Run it.
- Two linters hold no baseline line yet: `cyclop` and `depguard`. When the lint guard names them, run `go -C packages/orch-go run ./tools/lint -land cyclop` and `go -C packages/orch-go run ./tools/lint -land depguard`, one time each.
- `TestOrchdRunsAHeadlessAgent` fails at random. Run `bun check` one more time. A second failure goes under Open.

- [ ] `bun check` passes.

## S2. `todo.md` states the tree

- [ ] The "Left now" column holds the numbers the last `bun check` printed.
- [ ] Chunk 1 lists the twins in `twins-baseline.json` and nothing else. The lists "Stays hand-written" and "Waits for another chunk" name only types that exist in `internal/types`.
- [ ] "How a chunk runs" says: the task text of a piece names its sites and the pattern of its guard in `tools/gate/pattern.go`; a piece is done when each site holds that shape.
- [ ] "Not discussed yet" holds these open items, each with its count: functions that hold a table (a `switch` lookup, a visitor, a zero-argument return); `DaemonState` and its field count; test names that `export_test.go` hands out.
- [ ] Every line under Open below is an item in `todo.md`.
- [ ] `go-port/W1-lint.md` to `go-port/W6-oneimpl.md`, `go-port/getters.txt` and this file are deleted with `rm`.

Stop here. The next chunk starts when Bryan names it.

## Open

