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

A guard is a lint rule or a check that `bun check` runs. No hook runs a guard. A ready-made linter does the job where one exists; our own analyzer does it where none exists.

- A guard goes on for the whole tree in the final commit of the chunk that fixes its problem. A guard that is on has no exclusion and no baseline.
- A problem with no chunk done yet is held by a count per package that only goes down.
- Ready-made linters run through `golangci-lint`, with one config file, `packages/orch-go/.golangci.yml`. `golangci-lint` is not installed. The module is `go 1.26.0`, so the linter binary must be built with Go 1.26 or later.

| Problem | Guard | Source |
|---|---|---|
| A test goes around the interface | `testpackage`: each test file is `package x_test` | ready-made |
| A switch on a closed kind lacks a case | `exhaustive`, with `default-signifies-exhaustive: false` | ready-made |
| A type switch on a sum type lacks a case | `gochecksumtype`, with `default-signifies-exhaustive: false` | ready-made |
| A type assertion with no check | `forcetypeassert` | ready-made |
| `panic` and `recover` outside `main` | `forbidigo` | ready-made |
| A mutable package variable | `gochecknoglobals` | ready-made |
| A large interface, or a function that returns one | `interfacebloat`, `ireturn` | ready-made |
| A parameter or a function that nothing uses | `unparam`, `unused` | ready-made |
| A dropped error | `errcheck` | ready-made |
| `any` where a type exists | `tools/habits` | ours, written |
| A struct field that is a pointer to a string, a bool or a number | `tools/habits` | ours, written |
| A `Deps` struct | `tools/habits` | ours, written |
| An interface with one implementation | an analyzer | ours, not written |
| A function that only forwards its parameters | an analyzer | ours, not written |
| An exported name with no user in another package | `tools/exported` | ours, written |
| `nil` for a function parameter | `tools/nilfunc` | ours, written |
| A hand struct with the keys of a generated type | a test in `internal/apigen` | ours, not written |
| An id that is a plain `string` | an analyzer | ours, not written |
| A store call outside its unit of work | `tools/unitctx` | ours, in `check` |
| A client import of server code, SQL outside the store | `tools/layers` | ours, in `check` |
| Two functions with the same body | `tools/dupes` | ours, in `check` |

## Chunk 1. One type set

Problem: `internal/types` states by hand a shape that `internal/orchd` generates. 61 hand structs have a generated twin, and conversion code joins the two sets.

Size: one chunk, 1 to 3 pieces, one fast pass, 1 or 2 commits before the final commit.

Pattern: `type X = orchd.Y` in `internal/types`. The hand struct and its conversion code are deleted. A caller that used a different field name or type is changed in the same piece.

Check: a test in `internal/apigen` fails when `internal/types` declares a struct with 80% or more of the JSON keys of a generated type. The test's output is also the work list.

- [ ] 1a. Write the check. Its first run prints each of the 61 twins.
- [ ] 1b. Alias the twins with the same fields. Known: `CreatedAgent`, `CreatedGroup`, `FleetNames`, `GuardSigner`, `ModelRow`, `NotifierConfigField`, `HarnessResolvedModel`, `IgnoredPresenceRecord`, `DoctorBackendReport`.
- [ ] 1c. Alias the twins that drifted, and change their callers: `Peer` (callers move to `PeerStatus`), `AgentWorktree` (delete `WorktreeProviderId`), `HarnessContextUsage`, `DaemonLock`, `GuardChallenge`, `SpawnRegistration`.
- [ ] Final: tests, checks, fix, commit.

Stays hand-written, with the reason:
- `AttemptRow`, `TaskRow`: decoded database rows. They move to `internal/store`.
- Ids and brands with no schema (`AgentId`, `Lane`, `OrchDir`, `PlacedHandle`, `ExtensionName`), the roles and ports, `Null[T]`, `NotifyCommand`, 12 `*Kind` enums.

Waits for another chunk:
- `FixDescriptor`, `CheckResult`, `HarnessSection`: the generated twin has `*[]T`. They alias after the pointer chunk.
- `ControlOutcome`: its twin is a union. It aliases after the sum type chunk.
- `OrchSettings`, `GlobalSettings`, `SettingsFile`: three settings types from a second generator. One owner, as its own piece.

## Chunk 2. No `any`

Problem: `any` holds a value where a type exists. 565 uses in hand-written code, 46 of them `map[string]any`.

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

Check: a count of `any` per package that only goes down.

- [ ] 2a. Classify each of the 565 uses into one row of the table, by script. The classes are the sub-sets.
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

Not committed: `tools/habits`, `tools/step`, and edits to `tools/gate`, `tools/loader`, `nilfunc`, `sumswitch`, `exported`, `dupes`. One `tools/habits` test is red. They wait for Bryan's word.
