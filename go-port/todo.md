# Go port: task list

Goal: the Go code in `packages/orch-go` matches the spec in `go-port/plan.md`, is idiomatic Go, and is fast to change. The work is a list of chunks. Each chunk removes one problem from the whole tree.

## How a chunk runs

1. The lead defines the pattern first: the idiomatic Go shape that replaces the problem, with one real example from the tree.
2. The lead splits the chunk into pieces that do not share a file.
3. The pieces are edited fast, by any method: a script, `sed`, orch agents, haiku or sonnet subagents. Speed is the point.
4. Each piece is a commit. The tree may be red between the pieces of one chunk.
5. After the last piece: run the tests and the checks, fix what they show, and make the final commit. That commit marks the chunk off in this file.
6. A chunk ends with a check in code that fails when the problem returns.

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
| A function above complexity 12 | `cyclop` in `tools/lint` | lands in `recovery.md` S4 |
| A library outside the allowed list | `depguard` in `tools/lint` | lands in `recovery.md` S4 |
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
- [ ] 1b. Alias the twins with the same fields. Known: `CreatedAgent`, `CreatedGroup`, `FleetNames`, `GuardSigner`, `ModelRow`, `NotifierConfigField`, `HarnessResolvedModel`, `IgnoredPresenceRecord`, `DoctorBackendReport`.
- [ ] 1c. Alias the twins that drifted, and change their callers: `Peer` (callers move to `PeerStatus`), `AgentWorktree` (delete `WorktreeProviderId`), `HarnessContextUsage`, `GuardChallenge`, `SpawnRegistration`.
- [ ] Final: tests, checks, fix, commit.

Stays hand-written, with the reason:
- `AttemptRow`, `TaskRow`: decoded database rows. They move to `internal/store`.
- Ids and brands with no schema (`AgentId`, `Lane`, `OrchDir`, `PlacedHandle`, `ExtensionName`), the roles and ports, `Null[T]`, `NotifyCommand`, 12 `*Kind` enums.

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

- [ ] 2a. Classify each of the 355 uses into one row of the table, by script. The classes are the sub-sets.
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

## Not discussed yet

Type system:
- 29 of 38 tagged unions are one wide struct, not a sum type. The generator pass is written and switched off.
- Switches on a kind that have no case for each variant. `tools/sumswitch` is written; it has no baseline.
- Ids are plain `string`. The named id pass is written and switched off.
- 3 `Reshape` calls change a type through JSON.
- 25 `panic` and 6 `recover` do the work of an error return.
- 32 calls pass `nil` for a function parameter. `tools/nilfunc` is written; it has no baseline.
- Five setting kinds keep an open JSON tree.

Package design:
- 2,207 of 7,904 exported names have no user outside their package; 126 are exported for tests only. `tools/exported` holds the count per package.
- 14 `Deps` structs with one implementation.
- Forwarder functions kept for a TypeScript name, such as `RetryingAsync`.
- 262 functions that no binary reaches, 127 of them in `internal/agent`.
- 113 packages, 34 with less than 150 lines.
- About 100 server files name `*store.Store`. The store reaches the backends in three places.
- Go is 108,119 lines against 57,910 for TypeScript.

Proof of the spec:
- `TestOrchdRunsAHeadlessAgent` fails sometimes, and reads the herdr variables of the session that runs it.
- The TypeScript CLI tests do not run against the Go orchd yet.
- No test stops one orchd and starts the other on the same orch dir.
- `parity-baseline.json` holds two modules.
- Not every verb is compared through both binaries.
