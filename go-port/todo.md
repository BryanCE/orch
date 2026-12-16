# Go port: the factory work doc

Goal: the Go code in `packages/orch-go` is clean by the `quality` and `injection` skills, `bun check` passes on WSL, and the Go orch runs. Go does the same things as TypeScript, and it does them in idiomatic Go.

This is the one work doc. `python3 go-port/factory/f.py` reads the causes from the section "Causes" below. No other file holds work, rules or shapes. `go-port/plan.md` is the spec of the Go rules; it is not a work doc.

## The system

Read `go-port/SYSTEM.md` before any work: the two loops, the rules, how we track, and what is banned. This file is only the list.

subject: optionals

## Causes

The order is the order of work. Chunk names are the chunks of the first list.

### Green before better

### cause: compile
title: The Go module compiles and each Go test passes
covers: -
point: internal/daemon/server/handlers: 9 callers give a struct to link.Call and link.Deliver (internal/hosts/link/link.go), which take json.RawMessage: grant-linked.go:43,111 host.go:118,203 lifecycle.go:326,825 machine.go:229 review.go:140 status.go:76. The params are encoded one time, at one point.
proof: cd packages/orch-go && go vet ./... && go test ./...

### cause: guards
title: bun check passes: each guard finding is fixed by its pattern
covers: -
point: The edits of the last days left findings above the guard baselines, and many stale baseline lines. Each finding takes the shape of its FIX line in packages/orch-go/tools/gate/pattern.go. A baseline is pruned, never raised.
proof: bun check
measure: findings
from: 32
to: 0

### Chunk 1. One type set: done

37 hand structs had a generated twin. 8 stay in `twins-baseline.json`, each with its reason.

Stays hand-written, with the reason:
- `AttemptRow`, `TaskRow`: decoded database rows. They move to `internal/store`.
- Ids and brands with no schema (`AgentId`, `Lane`, `OrchDir`, `PlacedHandle`, `ExtensionName`), the roles and ports, `Null[T]`, `NotifyCommand`, 12 `*Kind` enums.

Left in `twins-baseline.json`, with the reason:
- `SpawnRegistration` ~ `AdoptAgentBody`: `SPAWN_REGISTRATION` is another shape in TypeScript (it adds project, placed, process and worktree; two fields are pointers there and required in the body).
- `SessionAgentIdentity` ~ `QuestionOption`: the key names match by chance; a session agent is not a question choice.
- `WorktreeConfig` ~ `SettingsFileWorktrees`: the value shape against the file shape of the settings generator.
- `garm.challengeReply` ~ `GrantChallengeResult`: garm's own wire shape (`expires`, `signer{signer,key_name}`).
- `wire.Request` ~ `RequestLine`: `ID *int64` and `Params json.RawMessage` against `Patch[int64]` and `any`.
- `shared.Delivery` ~ `DispatchOutput`: its action is a union of five; the generated action holds one.
- `CheckResult`, `ControlOutcome`: wait for the pointer chunk and the sum type chunk, as below.

The twin guard compares the JSON kind of each key: two structs with the same key names and different value kinds are not twins (`tools/twins/main.go`).

Waits for another chunk:
- `FixDescriptor`, `CheckResult`, `HarnessSection`: the generated twin has `*[]T`. They alias after the pointer chunk.
- `ControlOutcome`: its twin is a union. It aliases after the sum type chunk.
- `OrchSettings`, `GlobalSettings`, `SettingsFile`: three settings types from a second generator. One owner, as its own piece.

### Chunk 2. No `any`

`any` holds a value where a type exists. The backend CLI result (a type parameter) is done.

### cause: handler-reply
title: A handler reply has a type
covers: -
point: internal/apigen/method-types.go: WireFiles (:25) writes Handlers.Table() through writeHandler (:131), so types.RpcHandler returns any. The generator writes the reply type, and the reply is encoded one time.
proof: cd packages/orch-go && ! grep -nE '^type RpcHandler .*\(any, error\)' internal/types/daemon.go

Shape:
1. `types.RpcHandler` returns `(json.RawMessage, error)`: the encoded reply.
2. The generator encodes the typed result one time, in the Table entry: `writeHandler` in `internal/apigen/method-types.go` writes `return encodeReply(h.X(...))`, or `return noReply(h.X(...))` for a method that answers nothing. The generator writes the two helpers one time into `methods.gen.go`. `json.Marshal` stays the encoder, so the bytes on the wire stay the same.
3. Generate in the cell: `go run ./cmd/apigen`. Never edit a `*.gen.go` file by hand.
4. Hand code follows the type: `invoke`, `answerResult[R any]`, `identityReply`, the governance wrappers, `Receipts.Once`. No `any` stays in the reply path.

### cause: store-statement
title: The store has one statement value
covers: habits:any
point: internal/store: a SQL text and its values travel apart (query string, args []any). One statement value, built by stmt(text, values...), and one named row reader. agent-view.go readLocations still builds var args []any.
proof: cd packages/orch-go && test "$(jq '[.[]|select(startswith("internal/store any "))|split(" ")[2]|tonumber]|add // 0' habits-baseline.json)" -le 15
measure: jq '[.[]|select(test("^internal/store any "))|split(" ")[2]|tonumber]|add // 0' packages/orch-go/habits-baseline.json
from: 160
to: 15

The goal was 6, set before the sites were read. The floor is 15, and each site has its row in `go-port/factory/sites/any.tsv`: 13 in statement.go, the one place where the signature of database/sql is written, and 2 in `SetNonNullField`, which only its parity case calls.

Unit rows: the three `store:` units (SQL arguments 103, scan destinations 42, bound SQL values 9). Package `internal/store` only.
Cause: a SQL text and its values travel as two loose things (`query string, args []any`), so `[]any` is written at about 100 call sites, and each row reader spells `func(dest ...any) error`.
Shape:
1. New file `internal/store/statement.go`:
   - `type statement struct { text string; args []any }`: one SQL text with the values bound to its placeholders.
   - `func stmt(text string, args ...any) statement`: the one place where values enter.
   - `func (s statement) and(text string, args ...any) statement`: returns a statement with `text` appended and `args` appended, for code that builds a query in steps (today `var args []any` plus `append`).
   These three, the `ExecContext/QueryContext/QueryRowContext` method sets (`write-queue.go`, `lease-rows.go`) and the functions that call them are the only places that spell `any` for arguments.
2. Each function that takes `query string, args []any` or `args ...any` takes one `statement`: `queryRows`, `queryRow`, `queryColumn`, `queryMap`, `queryRecords`, `queryRecord`, `agentRecord`, `satelliteAxis` (`agent-view.go`), `execOne`, `changeUnrunnable` (`task-rows.go`), `selectCommandLockRows`, `liveAgentID`, `updateAgentRow`, `agentRowsWhere`, `grantRequests`, `selectOutbox`, and each other one the rows list. A call becomes `queryRow(ctx, s.db, stmt("SELECT ... WHERE id = ?", agentID), ScanAgents)`. The function that calls the library passes `s.text, s.args...`.
3. Bound values: a `var x any` that holds a value or nil for one placeholder goes away. Pass the pointer itself (`database/sql` binds a nil pointer as NULL and a non-nil pointer as its value), or `sql.NullString` / `sql.NullInt64` / `sql.NullFloat64` / `sql.NullBool` where the value is not a pointer.
4. Scan destinations: declare one time, in `statement.go`: `type scanRow = func(dest ...any) error` (an alias, so the generated `ScanXxx` functions of `schema.gen.go` still fit; this declaration states the contract of `database/sql` one time), `type rowReader[T any] func(scanRow) (T, error)`, and `type cells = []any` for the destination list of `scanInto`. Each hand-written signature and scanner uses these names in place of the spelled-out function type.
Tests: the tests of `internal/store` pass unchanged in what they assert.

### cause: any
title: No any where a type exists
covers: habits:any
point: The causes are the rows of the table in go-port/todo.md, Chunk 2, step 2a: JSON of any shape, a value that only reaches the encoder, a record with fixed keys, one of a few known types. One piece per row, each at its one point.
proof: cd packages/orch-go && test "$(jq '[.[]|select(test(" any "))|split(" ")[2]|tonumber]|add // 0' habits-baseline.json)" -le 23
measure: jq '[.[]|select(test(" any "))|split(" ")[2]|tonumber]|add // 0' packages/orch-go/habits-baseline.json
from: 355
to: 23

The goal was 18, set before the sites were read. The floor is 23, and each site has its row in `go-port/factory/sites/any.tsv`: 13 in internal/store/statement.go (the one place where the signature of database/sql is written), 1 in acp (the library's interface), 2 in `Backend.Unwrap` (its callers are type assertions: the cause `assert` owns it), and 7 in internal/parity and internal/apigen (the walk of a decoded JSON tree of an unknown shape, and the one map type of the OpenAPI library).

Pieces, one cell each: `any.u2`, `any.u3`, `any.u6`, `any.u7`.

**any.u2: open JSON value.** Unit rows: `JSON value tree`, except the rows of `internal/parity` (the test half; leave it) and `internal/log` (done).
Cause: a decoded JSON value of any shape travels as `any`.
Shape: the value is `orchd.JsonValue` (generated in `internal/orchd`; read its declaration and its methods first). `internal/json/json-value.go` is the one file that knows how to read the tree (kind, text, number, list, record, value at a path); each other package calls functions of that file and holds no `any`: `util.ValueAtPath`, `util.OptionalString`, `text.TextValue`, `text.TruncateOptional`, the settings value readers and writers (`internal/settings/read_options.go`, `write.go`), the host validators, `ControlOutcomeRecord.Requested`. Where a function only passes the value on to an encoder, it takes `json.RawMessage`. Parity tests of the packages you edit must pass.

**any.u3: values that only reach the encoder.** Unit rows: `marshal sinks`, except the rows of `internal/parity`.
Cause: a parameter is `any` and its only use is `json.Marshal` (or `Unmarshal` into a typed target).
Shape: where the caller always knows the type, the function takes a type parameter (`json.Stringify[T]`, `json.Text[T]`, `commands.PrintJSON[T]`). Where the value crosses an interface method or a connection (`internal/daemon/client` request, `internal/hosts/link` `Call`/`Deliver`/`request`, `internal/protocol/wire`, the herdr HUD request), the method takes `json.RawMessage` and the caller encodes one time with the generic encoder of `internal/json`. `json.Reshape` is not yours.
Done part with a better shape: `internal/hosts/link` `Call`, `Deliver` and `ask` take a generated `wire.Call[R]`, and `wire.CallParams` encodes the params one time, for the link and for `internal/daemon/client`.

**any.u6: records with fixed keys.** Unit rows: `json record read by fixed key` and `literal record built with fixed keys` (class A; `internal/backends/tool-exec.go`, `internal/backends/headless/index.go`, `cmd/orch-ding/main.go`, `internal/acp/session.go`, `internal/agent/recipient.go`, and the rows of the second unit).
Cause: code decodes JSON into `map[string]any` and reads fixed keys, or builds `map[string]any{...}` with fixed keys.
Shape: one struct with those fields and json tags, decoded or encoded one time. Use a generated type of `internal/orchd` when one has those fields.

**any.u7: closed sets.** Unit rows: each row of class B that is not in U1 to U6.
Cause: a value is one of a few known types and travels as `any` with a type switch or assertions.
Shape: a sealed interface (an unexported marker method) with one type for each variant, and a type switch with a case for each variant and no default that hides a new one. Where only two or three call sites exist and each knows its type, a type parameter is the shape.

### Chunk 3. An optional is not a pointer

### cause: optionals
title: An optional is not a pointer
covers: habits:pointer-field
method: program bash go-port/factory/programs/optionals/run.sh <module dir> -hand
point: Go owns its types: the copier copies values and data, never a type. internal/apigen loses each pass that writes a Go type; the six type files keep their names and are hand code that the guards skip. Then each pointer field of those files becomes an Optional by the program, and each conversion between an Optional and a pointer goes.
opens: packages/orch-go/internal/apigen/*_test.go, packages/orch-go/internal/js/js_test.go, packages/orch-go/internal/acp/entries_test.go, packages/orch-go/internal/adapters/model-catalogue_test.go, packages/orch/test/store-schema-export.test.ts, packages/orch-go/tools/gate/pattern.go, packages/orch/scripts/check-parity.ts
proof: cd packages/orch-go && test "$(jq '[.[]|select(test(" pointer-field "))|split(" ")[2]|tonumber]|add // 0' habits-baseline.json)" -eq 0 && ! grep -rqE 'OfPointer\(|\.Pointer\(\)' internal cmd
measure: jq '[.[]|select(test(" pointer-field "))|split(" ")[2]|tonumber]|add // 0' packages/orch-go/habits-baseline.json
from: 669
to: 0

Pattern (decided 2026-12-15 by the lead; the first list left it open): an optional holds a value, never a pointer to a string, a number or a bool.
1. **Zero means absent**: a string where the empty string has no other meaning, a list, a map. The field has the plain type and `omitempty`. The passes `optionalStrings` and `optionalContainers` write this for the API types.
2. **Zero is a value of its own**: a number, a bool, a string where the empty string is legal. The field is `orchd.Optional[T]`, a value type with `Value T` and `Set bool`, and the tag `omitzero`. One hand file holds it: `internal/orchd/optional.go`, with `Some(value)`, `Else(fallback)` and the JSON methods. A generator pass writes it for each such optional of the API types, and the generator of the settings file types (`internal/apigen/settings-types.go`) writes it for `settings-file.gen.go` (174 fields).
3. **Hand structs follow the same two rules.** A hand struct that copies a generated type is a twin: delete it (chunk 1).
4. **Outside struct fields**, a function that can have no answer returns `(value, ok)`: `lockStateOf`, `processLookup`. A parameter that can be absent is two functions or a plain value.

Pieces: `optionals` (the two passes that exist, and the hand code that reads those fields). Then `optionals.values` (the type `Optional[T]` and its two generators). Then one piece per package for the hand structs, largest first: `internal/types`, `internal/agent`, `internal/backends/herdr`, `internal/daemon/server`, `internal/commands/verbs`, `internal/store`, `internal/notify`.

### The other generator passes

### cause: sum-types
title: A tagged union is a sum type
covers: sumswitch
method: program the generator pass `sealedUnions` of internal/apigen, one set of unions per round; then each switch gets its cases
point: internal/apigen/apigen.go: the pass sealedUnions is written and off in wired. 29 of 38 unions are one wide struct. Switch the pass on, generate, then each switch on a kind has a case for each variant.
proof: cd packages/orch-go && grep -qE 'sealedUnions: +true' internal/apigen/apigen.go && test "$(jq length sumswitch-baseline.json)" -eq 0

### cause: named-ids
title: An id has its own type
covers: habits:string-id
method: program bash go-port/factory/programs/named-ids/run.sh retype <rules>
point: internal/apigen/apigen.go: the pass namedIds is written and off in wired. Switch it on and generate; hand code takes the named type from the generated field. 563 sites.
proof: cd packages/orch-go && grep -qE 'namedIds: +true' internal/apigen/apigen.go && test "$(jq '[.[]|select(test(" string-id "))|split(" ")[2]|tonumber]|add // 0' habits-baseline.json)" -eq 0
measure: jq '[.[]|select(test(" string-id "))|split(" ")[2]|tonumber]|add // 0' packages/orch-go/habits-baseline.json
from: 563
to: 0

Gap: the pass needs the mark `x-orch-id` on each id of the API description; the TypeScript protocol shapes write no mark, and only `HostId` has a schema. The mark is built first, in the TypeScript shapes.

Shape:
1. Each id of the protocol is one zod schema in `packages/orch/src/protocol/shapes/` with `.meta({ id: "<Name>", type: "string", "x-orch-id": true })`, as `HOST_ID` has in `host.ts`. Each wire field of that id uses the schema in place of `z.string()`.
2. In the cell, `bun run protocol` in `packages/orch` writes `protocol/openapi.json`. Then `go run ./cmd/apigen` in `packages/orch-go`, with `namedIds: true` in `wired`, writes `type <Name> string`.
3. Hand code takes the type from the generated field. One type per id: a hand type of the same id (`types.HostId`, `types.AgentId`, `types.TaskId`) becomes the generated type, and the hand copy is deleted.
4. Pieces: `named-ids` marks `HostId` and proves the path. Then one piece per id, by count of fields: agent, dispatch, session, question, harness, space, pack, request.

### From the handoff of 2026-12-15

### cause: settings-registry
title: The settings registry is a value that the root builds
covers: habits:panic
point: internal/settings: package-level tables with panic (schema-tree.go, unknown-keys.go, SettingsDefaults, SettingSpec.Read, SettingsManager.Text). One registry value, built at the composition root with an error return, and passed in.
proof: cd packages/orch-go && test "$(jq '[.[]|select(test("^internal/settings.* panic "))]|length' habits-baseline.json)" -eq 0
measure: jq '[.[]|select(test("^internal/settings.* panic "))|split(" ")[2]|tonumber]|add // 0' packages/orch-go/habits-baseline.json
from: 15
to: 0

Shape:
1. One type `Registry` in `internal/settings` holds what the package state holds now: the rows (`SETTINGS_REGISTRY`, `settingRows`), the defaults (`settingsDefaults`), the schema tree and the file schema (`settings_json_schema`).
2. One constructor `LoadRegistry() (*Registry, error)` decodes the embedded schema one time. Each `panic` of the package becomes an error that this constructor or a method returns: `schema-tree.go:35,39`, `unknown-keys.go:41,45,49`, `registry.go:158,416`, `schema.go:70`, `manager.go:263`.
3. The package-level variables and each `init` and `sync.Once` that fills them are deleted. A function that read them becomes a method of `*Registry`, or takes the part it reads as a parameter.
4. Each root builds the registry one time and passes it down: `services.CreateServices` (`internal/services/services.go`) and the command root (`internal/commands/index/index.go`). The users are `internal/commands/verbs` and `internal/settings/shell`. A consumer takes the narrow part it uses.
5. A test builds the registry with `LoadRegistry` in the test. No test patches a package variable.

### cause: clock
title: One clock comes from the root
covers: -
point: Logic reads the clock itself as a float of milliseconds, two ways, in many files. One now function, built at the composition root (cmd/orch, cmd/orchd) and passed in.
proof: cd packages/orch-go && test "$(grep -rnE 'float64\(time\.Now\(\)' internal --include=*.go | grep -v _test.go | wc -l)" -le 1
measure: grep -rnE 'float64\(time\.Now\(\)' packages/orch-go/internal --include=*.go | grep -v _test.go | wc -l
from: 24
to: 1

Shape:
1. One clock type: `func() time.Time`. The two other seam types (`func() float64`, `func() int64`) become this type at each field and parameter: `types/daemon.go` `Now`, `types/command.go` `Now`, `types/core.go` `Now`, `Receipts`, `phaseClock`.
2. One owner turns a time into the milliseconds that the wire and the store hold: one small function in `internal/types` (for example `Millis(at time.Time) float64`). Each `float64(time.Now().UnixMilli())` and each copy of that arithmetic calls it with a time that came in through a parameter.
3. The roots build the clock one time and pass it down. The daemon root `orchd.StartDaemon` (`internal/daemon/server/orchd/orchd.go`) puts `time.Now` in the daemon state; a handler reads the clock of the state. The command root (`internal/commands/index/index.go`) puts it in the value that each command already receives; a command reads it there. Logic below the roots never calls `time.Now()` to stamp a record or to compare with a stored time.
4. Stays: a `time.Now()` that only measures a wait or sets an I/O deadline (`time.Since`, `SetDeadline`, `context.WithTimeout`). That is not domain time.
5. A test passes a fixed clock through the same parameter. No test patches a package variable.

### cause: clock-stamps
title: A record stamp takes the clock from the root
covers: -
point: The same fault as `clock`, in the form the first measure did not count: logic stamps a record with time.Now().UnixMilli(). The daemon state and the services hold the one clock; each stamp reads it or takes the time as a parameter. A deadline or a measured wait stays.
proof: cd packages/orch-go && test "$(grep -rnE 'time\.Now\(\)\.UnixMilli\(\)' internal cmd --include=*.go | grep -v _test.go | wc -l)" -le 7
measure: grep -rnE 'time\.Now\(\)\.UnixMilli\(\)' packages/orch-go/internal packages/orch-go/cmd --include=*.go | grep -v _test.go | wc -l
from: 52
to: 7

The decision per site group: `go-port/factory/sites/clock-stamps.tsv`.

### cause: errors
title: An error is returned or reported, never dropped
covers: habits:discard habits:panic habits:recover lint:errcheck lint:forbidigo
method: hand each dropped error needs its own decision: return it, join it on a cleanup path, or report it through a logger that the function receives; done by package group
point: 96 blank discards (`_ = f()`, `_, _ = f()`) and 5 panics outside internal/settings. The guard states the pattern: an error is a value that the caller gets. The decision per site group: `go-port/factory/sites/errors.tsv`.
proof: cd packages/orch-go && test "$(jq -s '[.[][]|select(test(" (discard|panic|recover|errcheck|forbidigo) "))|split(" ")[2]|tonumber]|add // 0' habits-baseline.json lint-baseline.json)" -eq 0
measure: jq -s '[.[][]|select(test(" (discard|panic|recover|errcheck|forbidigo) "))|split(" ")[2]|tonumber]|add // 0' packages/orch-go/habits-baseline.json packages/orch-go/lint-baseline.json
from: 159
to: 0

### cause: middle-men
title: A caller calls the target, and a consumer takes the narrow thing it uses
covers: habits:forwarder habits:deps habits:reshape
method: hand the 32 forwarders are deleted by script already; the 8 deps structs need one design each
point: 32 forwarder functions, 8 deps structs and 1 reshape through JSON. The guard states each pattern: delete the forwarder and call the target; a consumer interface in place of a deps struct; one typed mapper in place of a marshal and unmarshal trip. The decision per site group: `go-port/factory/sites/middle-men.tsv`.
proof: cd packages/orch-go && test "$(jq '[.[]|select(test(" (forwarder|deps|reshape) "))|split(" ")[2]|tonumber]|add // 0' habits-baseline.json)" -eq 0
measure: jq '[.[]|select(test(" (forwarder|deps|reshape) "))|split(" ")[2]|tonumber]|add // 0' packages/orch-go/habits-baseline.json
from: 41
to: 0

### cause: globals
title: Package state is built at the root and passed in
covers: lint:gochecknoglobals
method: hand each package variable moves to the composition root that builds it; one root per round
point: 96 package variables (linter gochecknoglobals). By class: 30 hold state, 9 only name a function of another package, 49 are tables of constants, 8 are other. State is built at the composition root and passed through signatures; a re-export is deleted and its callers call the target; a table of constants stays, with its row. Sites: `go-port/factory/sites/lint-sites.txt`. Decisions: `go-port/factory/sites/globals.tsv`.
proof: cd packages/orch-go && test "$(jq '[.[]|select(test(" (gochecknoglobals) "))|split(" ")[2]|tonumber]|add // 0' lint-baseline.json)" -le 49
measure: jq '[.[]|select(test(" (gochecknoglobals) "))|split(" ")[2]|tonumber]|add // 0' packages/orch-go/lint-baseline.json
from: 96
to: 49

### cause: lint-small
title: Each small lint finding is fixed by its pattern
covers: lint:exhaustive lint:depguard lint:unparam lint:forcetypeassert lint:unused lint:interfacebloat floatverb layers parity
point: exhaustive 16, depguard 13, unparam 6, forcetypeassert 7, unused 4, interfacebloat 4, and the last entries of three small baselines: floatverb 2 (a `%v` of a float pointer in internal/settings/editor.go), layers 1 (internal/daemon/client/process.go imports internal/processidentity), parity 2 (two TypeScript modules with no parity test). Sites: `go-port/factory/sites/lint-sites.txt`. Decisions: `go-port/factory/sites/lint-small.tsv`.
proof: cd packages/orch-go && test "$(( $(jq '[.[]|select(test(" (exhaustive|depguard|unparam|forcetypeassert|unused|interfacebloat) "))|split(" ")[2]|tonumber]|add // 0' lint-baseline.json) + $(jq -s '[.[]|length]|add' floatverb-baseline.json layers-baseline.json parity-baseline.json) ))" -eq 0
measure: echo $(( $(jq '[.[]|select(test(" (exhaustive|depguard|unparam|forcetypeassert|unused|interfacebloat) "))|split(" ")[2]|tonumber]|add // 0' packages/orch-go/lint-baseline.json) + $(jq -s '[.[]|length]|add' packages/orch-go/floatverb-baseline.json packages/orch-go/layers-baseline.json packages/orch-go/parity-baseline.json) ))
from: 55
to: 0

### cause: assert
title: A type switch over a sealed type, not a type assertion
covers: habits:assert
method: hand each assertion becomes a type switch over a sealed type; it follows the sealed unions of sum-types
point: 45 type assertions (`x.(T)`). The guard states the pattern: a checked variant. Most follow the `sum-types` cause: an owner starts after that cause lands.
proof: cd packages/orch-go && test "$(jq '[.[]|select(test(" assert "))|split(" ")[2]|tonumber]|add // 0' habits-baseline.json)" -eq 0
measure: jq '[.[]|select(test(" assert "))|split(" ")[2]|tonumber]|add // 0' packages/orch-go/habits-baseline.json
from: 45
to: 0

### cause: cyclop
title: One function does one job: complexity 12 or less
covers: lint:cyclop
method: hand each function is split by the jobs it does; one package per helper, the owner reviews each split
point: 354 functions above cyclomatic 12. Split by job; a branch on a kind becomes a table or a type.
proof: cd packages/orch-go && test "$(jq '[.[]|select(test(" cyclop "))|split(" ")[2]|tonumber]|add // 0' lint-baseline.json)" -eq 0
measure: jq '[.[]|select(test(" cyclop "))|split(" ")[2]|tonumber]|add // 0' packages/orch-go/lint-baseline.json
from: 354
to: 0

### cause: ireturn
title: A constructor returns its concrete type
covers: lint:ireturn
method: program bash go-port/factory/programs/ireturn/run.sh <module dir> (to write first: the result type becomes the one concrete type that each return gives)
point: 218 functions that return an interface. Accept interfaces, return structs; a seam with one adapter goes away.
proof: cd packages/orch-go && test "$(jq '[.[]|select(test(" ireturn "))|split(" ")[2]|tonumber]|add // 0' lint-baseline.json)" -eq 0
measure: jq '[.[]|select(test(" ireturn "))|split(" ")[2]|tonumber]|add // 0' packages/orch-go/lint-baseline.json
from: 218
to: 0

### cause: testpackage
title: A test crosses the seam that callers cross
covers: lint:testpackage
method: program bash go-port/factory/programs/testpackage/run.sh <module dir> (to write first: a test file that uses only exported names moves to the _test package)
point: 734 test files in the package under test. A test uses the package's interface from the `_test` package; a need to test past the interface shows the wrong shape.
proof: cd packages/orch-go && test "$(jq '[.[]|select(test(" testpackage "))|split(" ")[2]|tonumber]|add // 0' lint-baseline.json)" -eq 0
measure: jq '[.[]|select(test(" testpackage "))|split(" ")[2]|tonumber]|add // 0' packages/orch-go/lint-baseline.json
from: 734
to: 0

### cause: exported
title: A package exports only what another package uses
covers: exported
method: program bash go-port/factory/programs/exported/run.sh <module dir> (to write first: a name that no other package uses is renamed to its unexported form, with each reference)
point: 1475 exported names with no user outside their package, in 77 packages.
proof: cd packages/orch-go && test "$(jq '[.[]|split(" ")[1]|tonumber]|add // 0' exported-baseline.json)" -eq 0
measure: jq '[.[]|split(" ")[1]|tonumber]|add // 0' packages/orch-go/exported-baseline.json
from: 1475
to: 0

### cause: oneimpl
title: An interface has two adapters, or it goes away
covers: oneimpl
point: 18 interfaces with one implementation.
proof: cd packages/orch-go && test "$(jq 'length' oneimpl-baseline.json)" -eq 0
measure: jq 'length' packages/orch-go/oneimpl-baseline.json
from: 18
to: 0

### cause: twins
title: One shape has one type
covers: twins
point: 8 pairs of types with the same fields.
proof: cd packages/orch-go && test "$(jq 'length' twins-baseline.json)" -eq 0
measure: jq 'length' packages/orch-go/twins-baseline.json
from: 8
to: 0

### cause: json-test
title: The JSON value test asserts the real answer
covers: -
point: internal/json/json-value_test.go: an agent replaced IsJsonValue(value) with the constant false. Read json-value.go and the TypeScript source, then put the real assertion back.
proof: cd packages/orch-go && ! grep -n 'parity.Same(t, call, false)' internal/json/json-value_test.go

## Guards

A guard is a lint rule or a check. `bun check` is the one check; its Go part is `go run ./tools/check` in `packages/orch-go`. Each guard holds a baseline of what it found when it landed, and a new finding fails. Each failed guard prints the pattern that fixes its findings; `packages/orch-go/tools/gate/pattern.go` holds every pattern. To lower a baseline after a fix: `go run ./tools/typed -prune`, `go run ./tools/habits -prune`, `go run ./tools/lint -prune`, `go run ./tools/twins -prune`. A count guard prunes only when no count is above its baseline.

## Not in the list

Type system:
- 29 of 38 tagged unions are one wide struct, not a sum type. The generator pass is written and switched off.
- Switches on a kind that have no case for each variant. `tools/sumswitch` is written; it has no baseline.
- Ids are plain `string`. The named id pass is written and switched off.
- 3 `Reshape` calls change a type through JSON.
- 25 `panic` and 6 `recover` do the work of an error return. In `internal/settings` they sit behind package-level tables and no-error functions (the embedded schema in `schema-tree.go` and `unknown-keys.go`, `SettingsDefaults`, `SettingSpec.Read`, `SettingsManager.Text`): the shape is a settings registry that the composition root builds with an error return and passes in, as its own piece.
- 32 calls pass `nil` for a function parameter. `tools/nilfunc` is written; it has no baseline.
- Five setting kinds keep an open JSON tree.
- Logic reads the clock itself, two ways: `float64(time.Now().UnixMilli())` and `float64(time.Now().UnixNano()) / float64(time.Millisecond)`, in 22 places. The shape is one `now func() float64` built at the root and passed in.
- `DeliverTaskResult` and `SweepExpiredRows` take a logger that tests pass as `nil`, and the code checks `logger != nil`. The logger is a required parameter, and a test passes `logtest.NewRecorder()`.

Package design:
- 2,207 of 7,904 exported names have no user outside their package; 126 are exported for tests only. `tools/exported` holds the count per package.
- 14 `Deps` structs with one implementation.
- Forwarder functions kept for a TypeScript name, such as `RetryingAsync`.
- 262 functions that no binary reaches, 127 of them in `internal/agent`.
- The link request `alive` has no caller in either language: `alive` in `packages/orch/src/hosts/link.ts`, `Link.Alive` in `internal/hosts/link/link.go`, its request shape in the protocol schema, and its handler on the far host. All four go, then Bryan regenerates the protocol.
- 113 packages, 34 with less than 150 lines.
- About 100 server files name `*store.Store`. The store reaches the backends in three places.
- Go is 108,119 lines against 57,910 for TypeScript.
- `cmd/apigen` copies each file under `packages/orch/skills` into `internal/assets/skills`, and `go:embed` puts it in the binary. That takes `skills/orch/evals/results/`, which git ignores: 12 files of eval reports from 2026-10-13 on this disk. The generated assets then differ from one machine to the next. Point: `collectSkills` in `internal/apigen/assets.go:82`.

Proof of the spec:
- `TestOrchdRunsAHeadlessAgent` fails sometimes, and reads the herdr variables of the session that runs it.
- The TypeScript CLI tests do not run against the Go orchd yet.
- No test stops one orchd and starts the other on the same orch dir.
- `parity-baseline.json` holds two modules.
- Not every verb is compared through both binaries.
- `bun check` runs `scripts/parity-cases.ts` two times at one time: from `check:orch`, and from the Go check (`packages/orch-go/tools/check/main.go:51`). On 2026-12-15 the Go run failed on `scripts/parity/daemon/client/socket.ts` ("differs from what the script prints") while the TypeScript run of the same script passed; the Go check alone passes. One run of the script is the shape.

Found in the run of 2026-12-15:
- **The instant comes in.** No formatter reads the clock: the hosts table, the status table, the questions list and `formatHostOffline` take `now`, in TypeScript and in Go, and each verb reads the clock one time. Go `format.FormatAgeAt` owns the age text; `format.FormatAge(value, now)` stays for the format parity test.
- **Linked challenge id.** The handler sets the id of a challenge on the linked path, because a linked host answers with the id that the human typed (`TestChallengeAndSignedFor`).
- **Open JSON in the test half.** `internal/parity` compares JSON of any shape and keeps its `any` tree.
- **`offered` in `internal/daemon/server/doctor/backends.go`.** A generic helper compares an interface value with nil through `any(*role)`; 18 hand-written checks in its place are worse code, so it stays.
