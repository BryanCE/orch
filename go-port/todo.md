# Go port: task list

Goal: the Go code in `packages/orch-go` matches the spec in `go-port/plan.md`, is idiomatic Go, and is fast to change. The work is a list of chunks. Each chunk removes one problem from the whole tree.

## How work runs

One loop runs every piece of work on the Go port: a failed test, a guard line, a chunk. The target host is WSL (Linux). Nothing in this loop waits for a person: the lead decides, the agents type, the checks judge.

1. **The list is what the checks print.** It is the output of the last `bun check` and of the last Go test run on Linux, grouped by cause. A cause is one line with its members and the one point of its fix.
2. **One cause, one cell, one gate.** `go-port/factory/causes.json` is the list of causes, and it is frozen. A writer edits a copy of the repo on the Linux disk: `python3 go-port/factory/f.py cell <cause>[.<piece>]`. `f.py land` runs `bun check` on that change on top of the checkout and copies it in only when no finding is new. No tool edits `packages/` in the checkout. Many cells run at the same time. `f.py status` and `go-port/factory/report.html` show the state; `go-port/factory/WORKER.md` is the rule of each agent. A sub agent is haiku or sonnet.
3. **Fix the cause at its one point.** The class of a cause is each place where it lives. One change covers all of them, however many files that is.
4. **The fix is good code.** A guard finding takes the shape of its `FIX` line in `packages/orch-go/tools/gate/pattern.go`. The `quality` and `injection` skills give the shape of the lines the fix touches. A dependency comes in through the signature. A nil panic is fixed where the value is built, never with a nil check where it is read.
5. **A reviewer reads each fix to production code.** One agent in its own context gets the changed lines and the TypeScript source, and its one job is to find why the fix is wrong, with a `file:line` for each claim. A wrong fix gets a correction task at once, or is undone.
6. **The checks decide.** The count of failures goes down and no check that passed fails. No test is skipped, deleted or weakened.
7. **The lead decides each shape.** When a cause has two possible shapes or needs a new type, the lead picks the shape from the TypeScript source and the `quality` and `injection` skills, writes it into the task, and the work goes on.
8. **A finding that is not in the list has one home.** A guard line is already a count in the table below. Anything else is one line under "Not discussed yet". No other file holds findings.
9. **A cause that can return gets a rule.** It is one line under "Go rules" in `go-port/plan.md`. The chunk that fixes the class lands its guard.
10. **Green before better.** A chunk starts only when `bun check` passes.
11. **A comment that defends a workaround marks wrong code.** Fix the code.
12. **Bryan commits.** `/cmt` is his word to commit.

A chunk adds two things. Its pattern, with one real example from the tree, is in this file before the first edit. Its list is the findings of its guard, and each item names its sites: an item is done when each site holds the shape of the pattern and `bun check` prints the lower count. The last item of a chunk deletes the baseline file of its guard.

Rules 1, 5, 6, 10 and 11 are how Bun moved from Zig to Rust: https://bun.com/blog/bun-in-rust.md

## Guards

A guard is a lint rule or a check. No hook runs a guard. A ready-made linter does the job where one exists; our own check does it where none exists.

- `bun check` is the one check for the workspace. Its Go part is `bun run check:go`, the Go gate: the type check, then, at the same time, each guard, the parity cases and each Go test.
- `bun run check:go:changed` is the same gate for one Go edit: it skips the parity cases and tests only the changed packages and their importers. With warm caches the guards take about 6 seconds, and the tests run beside them. A change to `.golangci.yml`, or to a package that many packages import, empties the caches: the next run takes about a minute.
- Each guard holds a baseline of what it found when it landed. A baseline only goes down. A new finding fails the gate.
- A guard has no baseline line left when the chunk that fixes its problem is done. The final commit of the chunk deletes the baseline file.
- Each failed guard prints the pattern that fixes its findings: a `FIX` line and a `NOT A FIX` line. `packages/orch-go/tools/gate/pattern.go` holds every pattern, and a guard with no pattern fails.
- A new guard lands one time, in the change that adds it: its pattern goes into `tools/gate/pattern.go`, then `go run ./tools/habits -land <habit>` or `go run ./tools/lint -land <linter>` writes its first baseline lines. A guard that holds a line never lands again.
- To lower a baseline after a fix: `go run ./tools/typed -prune`, `go run ./tools/habits -prune`, `go run ./tools/lint -prune`, `go run ./tools/twins -prune`.

| Problem | Guard | Left now |
|---|---|---|
| A test goes around the interface | `testpackage` in `tools/lint` | 738 |
| A dropped error | `errcheck` in `tools/lint` | 304 |
| A mutable package variable | `gochecknoglobals` in `tools/lint` | 282 |
| A function that returns an interface | `ireturn` in `tools/lint` | 246 |
| A switch on a closed kind lacks a case | `exhaustive` in `tools/lint`, `tools/sumswitch` | 60, 40 |
| `panic` and `recover` | `forbidigo` in `tools/lint`, `tools/habits` | 41 |
| A type assertion with no check | `forcetypeassert` in `tools/lint` | 29 |
| A parameter or a function that nothing uses | `unparam`, `unused` in `tools/lint` | 14, 12 |
| A large interface | `interfacebloat` in `tools/lint` | 5 |
| `any` where a type exists | `tools/habits` | 355 |
| A type assertion | `tools/habits` | 117 |
| A struct field that is a pointer to a string, a bool or a number | `tools/habits` | 669 |
| An id that is a plain `string` | `tools/habits` | 563 |
| A function that only forwards its parameters | `tools/habits` | 42 |
| A `Deps` struct | `tools/habits` | 14 |
| A call result given to the blank name | `tools/habits` | 205 |
| A `//nolint` comment | `tools/habits` | 0 |
| A function above complexity 12 | `cyclop` in `tools/lint` | landed |
| A library outside the allowed list | `depguard` in `tools/lint` | landed |
| A type changed through JSON (`Reshape`) | `tools/habits` | 2 |
| A hand struct with the keys of a generated type | `tools/twins` | 37 |
| An interface with one implementation | `tools/oneimpl` | 61 |
| An exported name with no user in another package | `tools/exported` | 91 packages |
| `nil` for a function parameter | `tools/nilfunc` | 26 |
| A float printed with `%v` | `tools/floatverb` | 3 |
| A store call outside its unit of work | `tools/unitctx` | 0 |
| A client import of server code, SQL outside the store | `tools/layers` | 1 |
| Two functions with the same body | `tools/dupes` | 0 |

The ready-made linters run from `packages/orch-go/.golangci.yml`, through `golangci-lint` v2.16.0, which `tools/lint` builds with the Go version of the module.

## Chunk 1. One type set

Problem: hand-written code states a shape that `internal/orchd` generates. 37 hand structs have a generated twin, and conversion code joins the two sets.

Size: one chunk, 1 to 3 pieces, one fast pass, 1 or 2 commits before the final commit.

Pattern: `type X = orchd.Y` in `internal/types`. The hand struct and its conversion code are deleted. A caller that used a different field name or type is changed in the same piece.

Check: `tools/twins` fails when a hand-written struct has 80% or more of the JSON keys of a generated type. `twins-baseline.json` is the work list: 37 twins, in `internal/types` and in 8 other packages.

- [x] 1a. Write the check.
- [x] 1b. Alias the twins with the same fields. Done; `HeldPtySettings` is `types.OrchSettingsPty`.
- [x] 1c. Alias the twins that drifted, and change their callers. Done: `Peer`, `AgentWorktree`, `DoctorBackendReport`, `GuardChallenge` (the guard returns the wire result with the id, in TypeScript and in Go; `interface GuardChallenge` is gone). `SpawnRegistration` stays, see below.
- [ ] Final: tests, checks, fix, commit.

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

## Chunk 2. No `any`

Problem: `any` holds a value where a type exists. 355 uses in hand-written code; a type parameter does not count.

Size: one chunk, split into sub-sets by cause. Each sub-set is small enough for one fast pass.

Patterns, one per cause:

| The `any` holds | Go shape |
|---|---|
| A value of one known shape | The struct |
| One of a closed set of shapes | A sealed interface and a type switch |
| JSON that is not decoded yet | `json.RawMessage`, decoded one time at the boundary |
| JSON that the contract leaves open | `orchd.JsonValue` |
| An element of a container that works for each type | A type parameter |
| Arguments for `database/sql` or a format call | `...any` stays, in the one function that calls the library |

Check: `tools/habits` holds the count of `any` per package in `habits-baseline.json`.

- [x] 2a. Classify each use into one row of the table, by script. 282 uses at the time of the count, by cause:

| Cause | Uses | Shape |
|---|---|---|
| Store: a SQL text and its values travel apart (`query string, args []any`) | 112 | One `statement` value, built by `stmt(text, values...)` |
| Store: each row reader spells `func(dest ...any) error` | 42 | Declared one time, with a name |
| JSON of any shape | 31 | `orchd.JsonValue`, read in `internal/json/json-value.go` |
| A value that only reaches the encoder | 21 | A type parameter, or `json.RawMessage` at the border |
| Backend CLI result with a type assertion (`ParsePlexerJSON`) | 15 | A type parameter |
| Handler reply (`types.RpcHandler` returns `any`) | 11 | `json.RawMessage`, encoded one time. The reply loses its type in generated code: `WireFiles` (`internal/apigen/method-types.go:25`) writes `Handlers.Table()` through `writeHandler` (`:131`), so the generator changes first |
| A record with fixed keys | 17 | The struct |
| One of a few known types | 16 | A sealed interface |
| Forced by a library signature (kin-openapi `Extensions`, acp `HandleRequest`) | 12 | Stays |

- [ ] 2b. One piece per sub-set. Where the uses are now:

| Package | `any` |
|---|---|
| `internal/store` | 176 |
| `internal/apigen` | 45 |
| `internal/settings` | 26 |
| `internal/commands/verbs` | 24 |
| `internal/types`, `daemon/server/handlers`, `daemon/client` | 19 each |
| `internal/daemon/server` | 18 |
| `internal/hosts/link` | 16 |
| `internal/backends`, `backends/herdr`, `backends/orca` | 15, 14, 10 |
| `internal/util`, `parity`, `handlers/table`, `json`, `agent` | 14, 12, 12, 11, 11 |
| The other packages | 10 or less each |

- [ ] Final: tests, checks, fix, commit.

## Chunk 3. An optional is not a pointer

In discussion. No pattern is decided.

Facts: about 1,975 exported struct fields are pointers. 1,202 are generated (string 519, bool 236, number 223, the rest structs and containers). 773 are hand-written (string 466, bool 39, number 86, the rest structs and containers). A generator pass for optional strings (194 fields) and one for containers (24 fields) are written and tested in `internal/apigen`, and switched off in `wired`.

The same problem outside struct fields: `lockStateOf` returns `*orchd.AgentState`, `SpaceOf` takes a `*string` key, and `processLookup` returns `*rowProcess`.

## Not discussed yet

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

Found in the run of 2026-12-15:
- **The instant comes in.** No formatter reads the clock: the hosts table, the status table, the questions list and `formatHostOffline` take `now`, in TypeScript and in Go, and each verb reads the clock one time. Go `format.FormatAgeAt` owns the age text; `format.FormatAge(value, now)` stays for the format parity test.
- **Linked challenge id.** The handler sets the id of a challenge on the linked path, because a linked host answers with the id that the human typed (`TestChallengeAndSignedFor`).
- **Open JSON in the test half.** `internal/parity` compares JSON of any shape and keeps its `any` tree.
- **`offered` in `internal/daemon/server/doctor/backends.go`.** A generic helper compares an interface value with nil through `any(*role)`; 18 hand-written checks in its place are worse code, so it stays.