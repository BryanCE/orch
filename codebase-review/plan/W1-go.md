Read first: codebase-review/BUGS.md (B3, B17). Goal: orch-go prints what orch prints. Run Go commands from packages/orch-go. Go is written as Go: errors returned, no new globals.

## T1 Print every number through js.Number (B3)
`js.Number` (packages/orch-go/internal/js/js.go:63) is the one owner of number printing. Move every other number print to it.
Edit packages/orch-go/internal/settings/display.go:
- L40 `fmt.Sprint(tree.Num)` becomes `js.Number(tree.Num)`.
- L57 `fmt.Sprint(float64(held))` becomes `js.Number(float64(held))`.
Edit packages/orch-go/internal/commands/runs.go:
- L67 `strconv.FormatFloat(value.Value, 'f', -1, 64)` becomes `js.Number(value.Value)`.
Edit packages/orch-go/internal/commands/verbs/panes.go:
- L397 the same change.
Edit packages/orch-go/internal/daemon/server/events.go:
- L73 `strconv.FormatFloat(head.AskCount.Value, 'f', -1, 64)` becomes `js.Number(head.AskCount.Value)`.
Edit packages/orch-go/internal/adapters/claude.go L842 and packages/orch-go/internal/adapters/codex.go L165:
- `strconv.FormatFloat(tokens, 'f', -1, 64)` becomes `js.Number(tokens)`.
Add the `internal/js` import where it is missing; delete a `strconv` or `fmt` import that is no longer used.
Add a test case to the existing test of DisplaySetting in packages/orch-go/internal/settings (find it with `grep -rn DisplaySetting internal/settings/*_test.go`; if there is none, create internal/settings/display_test.go, package settings_test): `settings.DisplaySetting(types.NumberValue(3600000), <any number kind the tests already use>)` is `"3600000"`.
Verify: go build ./... && go vet ./internal/settings/ ./internal/commands/... ./internal/daemon/server/ ./internal/adapters/ && go test ./internal/settings/ ./internal/js/
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T2 floatverb also catches a float passed to fmt.Sprint and its kin (B3 guard)
Edit packages/orch-go/tools/floatverb/main.go:
- Add `func printedFloats(info *types.Info, call *ast.CallExpr) []ast.Expr`: when the callee is the `fmt` function `Sprint`, `Sprintln`, `Print`, `Println`, `Fprint` or `Fprintln`, it returns each argument whose type `isFloat` accepts (for `Fprint`/`Fprintln` skip the first argument, the writer); else nil. Find the callee the way `formatCall` does (L92-111).
- In `looseFloats` (L70), append `printedFloats(pkg.TypesInfo, call)...` to `loose` for every call, before the `formatCall` check.
- Update the doc comments of `looseFloats` and the file's finding message so they name both forms: "%v of a float" and "a float passed to fmt.Sprint".
Edit the fixture under packages/orch-go/tools/floatverb/testdata/fixture: add one function that calls `fmt.Sprint(1.5)` beside the existing `%v` case, and extend the test in tools/floatverb/main_test.go so it expects that line as a finding too.
Verify: go test ./tools/floatverb/ && go run ./tools/floatverb
The `go run` is red only on internal/settings/display.go L40 and L57 until a parallel task lands; any other finding goes in your report as file:line.
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T3 status --json prints an absent cwd as null (B17)
Edit packages/orch-go/internal/daemon/server/fleet-rows.go:
- L225 in `viewProvenance`: `cwd: orchd.Some(cwd)` becomes `cwd: orchd.NonEmpty(view.Environment.Cwd)`; delete the local `cwd` (L224).
Add a test where the fleet-row tests of packages/orch-go/internal/daemon/server already build a row from an `orchd.AgentView` (find them with `grep -rln viewProvenance\|fleetRows internal/daemon/server/*_test.go`): a view with `Environment.Cwd == ""` gives a row whose JSON has `"cwd":null`. Use only names the package's tests already reach.
Verify: go build ./... && go test ./internal/daemon/server/ -run 'Fleet|Status'
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
