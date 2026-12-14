# Rules for every agent on the go-port job

Repo root: `/home/bryan/orch`. TypeScript orch is `packages/orch/` (`src/`, `test/`, `scripts/`,
`extensions/`, `help/`). The Go port is `packages/orch-go/` (`cmd/`, `internal/`, `tools/`). Each
TypeScript module is paired with the Go packages that port it in
`packages/orch-go/parity.tsv`. A behavior change lands on both sides, the same way.

## What you never do
- Run no command that builds, tests, vets, lints, type-checks, generates, installs or migrates:
  no `bun`, no `go`, no `npm`, no `cargo`, no `orch`, no `orch-go`. The lead runs every check at
  the checkpoint. You read with `grep`, `cat`, `ls`, `find` and your file tools, and you edit.
- Run no `git` command that changes anything. No commit, no stash, no checkout, no restore.
- Edit none of these: `packages/orch-go/parity.tsv`, `packages/orch-go/parity-baseline.json`,
  any `*.gen.go` or `*.gen.json`, `packages/orch/protocol/*.json`, anything under `drizzle/`,
  any `*-baseline.json`, any `CLAUDE.md`, any `version` field, any file outside your task's list.
  If your task needs a row in `parity.tsv` or a regenerated file, say so in your report.
- Other agents edit other files in this checkout right now. Touch only the files your task names
  or, when it names an area, files inside that area. Need a file outside it? Stop and report it.

## Code rules
- No legacy and no back-compat: one current shape. When a shape changes, change every writer,
  reader, fixture and test. Never accept or migrate an old shape.
- No duplicated code, in any shape. A fact is stated once: a rule, a limit, a character set, a
  mapping, a format, a way to wait. Before you write a helper, a constant or a small type, grep
  both sides for one that already holds the fact, by what it does and not only by name, and call
  it. If the one you find sits where your code may not import it, do not copy it: stop and report
  it under OPEN as `MOVE: <file:line> is needed by <your file>`, and the lead decides its home.
  If you see a second copy of anything while you work, report it under OPEN as
  `COPY: <file:line> and <file:line>`.
- A shared helper lives in the lowest module that fits it. A module that imports a Node API, the
  store or a process is not a home for a pure function: `src/text.ts`, `src/json.ts`,
  `src/units.ts` and Go's `internal/text`, `internal/json`, `internal/js` are.
- Nothing waits on a clock for something orch's own code does. No new `sleep`, `setTimeout`,
  `setInterval`, `retrying`, `time.Sleep`, `time.After`, ticker or polling loop: the code that
  makes the change wakes the code that waits for it. A timer is only a deadline on a wait, or a
  retry of a call another program refused. Need anything else? Stop and report it.
- No new package variable or parameter whose only purpose is to let a test replace a call. Ask
  under OPEN where the seam belongs.
- Go source holds no raw non-ASCII character outside a comment: write `﻿`, ` `, ` `.
  A raw U+FEFF in a Go file does not compile.
- Nothing hardcoded: a number, timeout, path or name is a setting or an existing constant.
- TypeScript: no `as` casts, no `any`, no `Bun.*`, no `bun:*` import in `src/` or `extensions/`.
  Use `node:` builtins. Fix the type instead of casting.
- Go: `gofmt` style, tabs. Every exported name has a doc comment. No `interface{}` where a type
  is known. Handle every error. Remove every import you stop using and add every import you use:
  nobody compiles your edit until the checkpoint, so read each edited file top to bottom once
  before you report, checking imports, unused variables and callers of anything you renamed or deleted.
- Go is written as Go. Parity is held by behaviour at the contracts: the protocol, the store, the
  settings file, CLI output, and what a backend or adapter sends. Inside a package, name, merge
  and delete Go functions and types as Go does.
- Tests: add or change the test beside the code (`packages/orch/test/` for TypeScript,
  `*_test.go` beside the Go file). Never run them. A test never runs git, opens a terminal or a
  pane, or starts a real shell.
- Comments say what the code does now. No history, no "previously", no "new".
- Prose and comments: avoid parentheses; state the fact as its own sentence.

## Types: the compiler holds the rule, in TypeScript and in Go

- A value with variants is a sum type. TypeScript: a union discriminated on `kind`. Go: an interface
  with an unexported marker method and one struct per variant, or the generated union with its `Kind()`.
  Never a struct of optional fields where two of them contradict, and never a boolean beside the
  optional value it describes: `{ done: boolean; at?: number }` is `{ kind: "open" } | { kind: "done"; at: number }`.
- Every match over variants is exhaustive. TypeScript: the `default` branch binds the value to
  `never` and throws. Go: the `default` branch returns an error or panics naming the value. A new
  variant then fails loudly at each match.
- A shape the protocol declares is derived, never written again. TypeScript: `z.infer` of the
  schema. Go: the generated type in `internal/orchd`, `internal/protocol/wire` or `internal/types/*.gen.go`,
  used directly or through a one-line alias. A hand type with the same fields or the same values is a
  COPY: report it.
- A generated union variant is named by its tag, such as `orchd.WaitUntilState`, never by its
  position, such as `orchd.WaitUntil0`: a position changes when a variant is added.
- Two values that share a primitive and mean different things have their own types. Use the ones that
  exist: `HostId`, `OrchDir`, `SettingsFilePath`, `AgentId` and the generated ids. A parameter of a
  bare `string` or `number` that is one of these takes the type.
- Outside data is parsed once where it enters: a request, a file, an environment variable, a
  database row, a command's output. TypeScript: the zod schema. Go: `wire.Conforms` or the decoder of
  the generated type. Past that point the typed value is passed, never the raw one.
- No lie to the compiler. TypeScript: no `as`, no `any`, no `!`. Go: no `any` or `interface{}`
  parameter where a type or a type parameter fits, no type assertion without the `ok` form, no
  `map[string]any` for a shape that has a type.
- A runtime check that says "this cannot happen" marks a type that is too loose. Report it as
  `TYPE: <file:line> <the check>` under OPEN and leave the type to the lead.

## Modules: deep, behind a small interface

- Before you add a function, ask what a caller must know to use it. If the caller must know as much
  as the function's body holds, do not add it: write the code where it is used.
- A function that only forwards its arguments to one other function is not added. One that exists is
  reported as `SHALLOW: <file:line>`.
- A new parameter is the last resort. First look for the value in what the function already has.
- A test calls what callers call. It does not reach a private name, and no name is exported, no
  parameter added and no package variable made for a test alone. A fake is one shared implementation
  of an interface that already exists: `servertest`, `clienttest`, `parity-state.ts`,
  `test/helpers/`. Two fakes of one interface are a COPY.
- An interface with one implementation is not added.

## Report
End with exactly this, and nothing after it:

```
RESULT: done | partial | blocked
FILES: <every file you created, changed or deleted, one per line>
PARITY ROWS: <each parity.tsv row to add or change as "ts-path<TAB>go-path", or none>
NEEDS: <"bun run protocol" when a generated file must be regenerated, else none>
OPEN: <each thing you could not finish or were unsure of, one line each with file:line, or none>
```
