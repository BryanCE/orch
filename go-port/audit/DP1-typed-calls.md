# DP1 Every CLI request to orchd is a generated typed call

Read `go-port/audit/AGENT-RULES.md` first. Run no build, test, vet or lint: the lead compiles and sends errors back. Go module: `packages/orch-go`.

## What changed already

`internal/protocol/wire/methods.gen.go` now has, per protocol method, a constructor of a typed call:

```go
func AgentReadCall(params AgentReadParams) Call[AgentReadResult]   // a method with params
func DaemonStatusCall() Call[DaemonStatusResult]                   // a method with none
```

The method `agent-read` gives `AgentReadCall`, `AgentReadParams`, `AgentReadResult`. A method that answers nothing has result `wire.NoResult`.

The four entry points in `internal/commands/daemon.go` now take the call in place of a method string and params:

```go
func ReadRpc[R any](ctx, services, call wire.Call[R], timeoutMs *int64) (R, error)
func AskDaemon[R any](ctx, services, call wire.Call[R], timeoutMs *int64) (R, error)
func WriteRpc[R any](ctx, services, call wire.Call[R], gov types.WriteGovernance, timeoutMs *int64) (R, error)
func CallDaemon[R any](ctx, services, call wire.Call[R], gov types.WriteGovernance, timeoutMs *int64) (R, error)
```

## The edit, at every remaining call site in your files

Find them: `grep -nE '(ReadRpc|CallDaemon|WriteRpc|AskDaemon)\[' <file>`. A site still written the old way looks like:

```go
result, err := commands.ReadRpc[wire.QuestionsResult](ctx, services, "questions", map[string]any{"scope": scope, "all": all}, nil)
```

Rewrite it as:

```go
result, err := commands.ReadRpc(ctx, services, wire.QuestionsCall(wire.QuestionsParams{Scope: scope, All: all}), nil)
```

1. Drop the `[R]` type argument: the call carries the result type.
2. Replace the method string and the params value with `wire.<Method>Call(...)`.
3. Build `wire.<Method>Params{...}` from the map: read the struct with `grep -n 'type <Method>Params' -A30 internal/protocol/wire/methods.gen.go`; when it is an alias (`type XParams = orchd.Y`), read `orchd.Y` in `internal/orchd/orchd.gen.go`. Match each map key to the field whose JSON tag is that key. A pointer field takes a pointer; a field of type `orchd.Patch[T]` takes `orchd.PatchSet(v)` for a value and `orchd.PatchSetOrKeep(p)` for a pointer that may be nil. A key the map adds only under a condition stays conditional: build the struct, then set the field inside the same `if`.
4. Do not set a `Caller`, `Steal` or `CrossSpace` field: `daemon.go` lays those over the params itself.
5. A site that passed `nil` params: `wire.<Method>Call()` when the constructor takes nothing, else `wire.<Method>Call(wire.<Method>Params{})`.
6. A site whose result type was a hand-written type (`grantAnswer`, `conveneAnswer`, `FleetSnapshot`, `ResolvedTarget`, `grantTestAnswer`, or any other not named `wire.<Method>Result`): the result is now `wire.<Method>Result`. Compare the hand type with the generated one field by field. If they hold the same fields, delete the hand type and use the generated one at its uses. If the hand type has a field the generated type lacks, or a different type, leave the site as it is and report `pending: <file:line> <hand type> differs: <field>`.
7. A key with no field in the params struct, or a value whose type does not fit the field: do not guess and do not convert through JSON. Leave the site and report `pending: <file:line> <key>`.
8. A variable that held the params map and is passed on (a helper that takes `map[string]any`): type the helper's parameter as the params struct when all its callers send one method; else report it `pending:`.

No `any`, no `map[string]any` for params, no type assertion, no JSON round trip to convert. Add the `wire` or `orchd` import a file needs, as other files in the package import them.

Report: `typed: <file> <N sites>` per file, every `pending:` line, then the usual block.
