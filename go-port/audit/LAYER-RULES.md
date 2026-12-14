# Layer tasks: what every one shares

Read `go-port/audit/AGENT-RULES.md` first. It binds. This file adds the facts every layer task needs.

## The rule being enforced
The Go CLI is a client. It may not link server code. `packages/orch-go/tools/layers/main.go` holds the
list `serverEntries`: every Go package or file that is server code. A package that holds one server file
is server code as a whole, because Go links whole packages. Client code is `cmd/orch` and everything
under `internal/commands`, `internal/cli`, `internal/tui` and `internal/daemon/client`. A client file may
not import a server package, directly or through shared packages.

TypeScript enforces the same rule per file in `packages/orch/scripts/check-layers.ts`. The Go fix is to
give server files a package of their own, so the shared files beside them stop being server code.

## Moving a Go file
- Move with `mv`, never copy. Move the file's `_test.go` with it.
- Change the `package` line of each moved file to the new package's name.
- Fix every importer: grep `packages/orch-go` for the old import path and for each moved exported name,
  in test files too. A caller of a moved name imports the new package. A caller that uses only names
  that stayed is untouched.
- A moved file that used unexported names of its old package: export nothing new without need. If the
  name is used only by moved files, move its declaration with them. If both sides use it, leave it where
  it is, export it, and say so under OPEN.
- No import cycle: before you move, check that the new package's imports do not lead back to it.
- Tests that sat in the old package and use moved unexported names move with them.
- When you edit `serverEntries` in `packages/orch-go/tools/layers/main.go`, change only the entries your
  task names. Other agents edit other entries of the same list at the same time: re-read the file right
  before your edit and replace only your own lines.

## Report
The report block of AGENT-RULES.md. Under PARITY ROWS list every file you moved as `old path -> new path`,
paths relative to `packages/orch-go`. The lead updates `parity.tsv`.
