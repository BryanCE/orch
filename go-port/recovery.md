# Go port: recovery checklist

Goal: `bun run check:go` passes on the tree as it is, every baseline states the code, and `todo.md` states the tree. Then stop.

Your section is the first one below with an open box. Work only in that section. Tick a box when its command prints what the box says.

## Rules for every section

Read these at every reminder, before the next edit.

- **One writer.** You make every edit yourself, one error at a time. Agents, subagents, waves and bulk scripts start again after this file is deleted.
- **The work is the error list of your section.** A guard count, a line in `W1` to `W6`, and an item in `todo.md` are not work here.
- **Caller follows callee.** The signature a function has now is the truth. Change the code that calls it.
- **A test follows the code, except on behaviour.** A test that fails on a renamed name or a changed constructor changes to fit the code. A test that fails on an assertion keeps its assertion, and the code changes. A parity test and its case file are always the truth.
- **A line with no decided pattern takes the shape it had at `1f6ebd3a`.** `git show 1f6ebd3a:<path>` prints that shape. `todo.md` decides a pattern for twins and for `any` only.
- **A fix touches the lines the error names and what those lines force.**
- **Two possible fixes means Open.** When a fix has two shapes, or needs a new type, a new exported name or a removed test, write one line under Open at the end of this file and take the next error.
- **A test that needs an unexported name** calls the exported entry that reaches the same code. When no entry reaches it, the package gets an `export_test.go` that hands the name to the test. When a guard flags that file, write the finding under Open.
- **Frozen files:** `*.gen.go`, `.golangci.yml`, `packages/orch/`, parity case files. `*-baseline.json` changes only through the prune commands in S5. `tools/` changes only in S6.
- **A check passes because the code is right.** The code carries no `//nolint`, no new `any`, no new type assertion, no `t.Skip`, no new pointer field.
- **One commit per section**, when every box of the section is ticked. The message states what holds now, such as "Production code compiles".

## S1. One writer

- [ ] `git status --short` lists the same files before and after your first run of the S2 command, with no edit of yours between.

A file that changes by itself means a second writer. Stop and tell Bryan the file name.

## S2. Production code compiles

Command: `go -C packages/orch-go build ./...` (it writes no binary).

Go prints ten errors for each package and skips every package that imports a broken one, so the list grows after a fix. Start with a failed package whose imports all compile.

- [ ] The command prints nothing.

## S3. Tests compile

Command: `go -C packages/orch-go vet ./...`

- [ ] The command prints nothing.

## S4. Tests pass

Command: `go -C packages/orch-go test ./...`

`TestOrchdRunsAHeadlessAgent` fails at random. Run it again alone one time. A second failure goes under Open.

- [ ] Every line starts with `ok` or says `no test files`.

## S5. Guards pass and baselines state the code

Command: `bun run step:go`

A finding that a baseline does not hold is new. Fix it with the pattern in `todo.md`, or with the shape at `1f6ebd3a` when `todo.md` decides none.

- [ ] `bun run step:go` passes.
- [ ] Each of these ran: `go -C packages/orch-go run ./tools/typed -prune`, `go -C packages/orch-go run ./tools/habits -prune`, `go -C packages/orch-go run ./tools/lint -prune`, `go -C packages/orch-go run ./tools/twins -prune`.
- [ ] `bun run check:go` passes.

## S6. A baseline moves only inside an open chunk

`packages/orch-go/open-guards.json` names the guards whose pattern `todo.md` decides. A guard that the file does not name fails when its findings differ from its baseline in either direction.

- The decision lives in `tools/baseline`, in one function that every guard calls. A baseline line that is gone from the code fails a closed guard the same way a new finding does.
- The file holds guard names as the guards print them, a counter as `guard:counter`. First content: `["twins", "habits:any"]`.
- Bryan edits `open-guards.json`. An agent reads it.

- [ ] A test in `tools/baseline` shows: closed guard with a line gone fails, open guard with a line gone passes, each guard with a new finding fails.
- [ ] Every guard under `tools/` reads its verdict from that one function.
- [ ] `bun run step:go` passes.

## S7. `todo.md` states the tree

- [ ] The "Left now" column holds the numbers the S5 run printed.
- [ ] Chunk 1 lists the twins in `twins-baseline.json` and nothing else. The lists "Stays hand-written" and "Waits for another chunk" name only types that exist in `internal/types`.
- [ ] "How a chunk runs" says: a guard is work only when `open-guards.json` names it; the task text of a piece names its sites and the target shape; a piece is done when each site holds the target shape.
- [ ] "Not discussed yet" holds these open items, each with its count: functions that hold a table (a `switch` lookup, a visitor, a zero-argument return); `DaemonState` and its field count; test names that `export_test.go` hands out.
- [ ] Every line under Open below is an item in `todo.md`.
- [ ] `go-port/W1-lint.md` to `go-port/W6-oneimpl.md`, `go-port/getters.txt` and this file are deleted with `rm`.

Stop here. The next chunk starts when Bryan names it.

## Open

