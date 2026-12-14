# Rules for every agent on the go-port job

Repo root: `/home/bryan/orch`. TypeScript orch is `packages/orch/` (`src/`, `test/`, `scripts/`,
`extensions/`, `help/`). The Go port is `packages/orch-go/` (`cmd/`, `internal/`, `tools/`). The
Go port mirrors the TypeScript: each TypeScript module has a Go file, paired in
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
- No duplicated code. Grep for an existing helper before you write one, and call it.
- Nothing hardcoded: a number, timeout, path or name is a setting or an existing constant.
- TypeScript: no `as` casts, no `any`, no `Bun.*`, no `bun:*` import in `src/` or `extensions/`.
  Use `node:` builtins. Fix the type instead of casting.
- Go: `gofmt` style, tabs. Every exported name has a doc comment. No `interface{}` where a type
  is known. Handle every error. Remove every import you stop using and add every import you use:
  nobody compiles your edit until the checkpoint, so read each edited file top to bottom once
  before you report, checking imports, unused variables and callers of anything you renamed or deleted.
- An exported TypeScript function has a Go function of the same name in PascalCase in the paired
  Go package. Keep that true when you add, rename or delete one.
- Tests: add or change the test beside the code (`packages/orch/test/` for TypeScript,
  `*_test.go` beside the Go file). Never run them. A test never runs git, opens a terminal or a
  pane, or starts a real shell.
- Comments say what the code does now. No history, no "previously", no "new".
- Prose and comments: avoid parentheses; state the fact as its own sentence.

## Report
End with exactly this, and nothing after it:

```
RESULT: done | partial | blocked
FILES: <every file you created, changed or deleted, one per line>
PARITY ROWS: <each parity.tsv row to add or change as "ts-path<TAB>go-path", or none>
NEEDS: <"bun run protocol" when a generated file must be regenerated, else none>
OPEN: <each thing you could not finish or were unsure of, one line each with file:line, or none>
```
