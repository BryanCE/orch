# Wave 16: Go commands write the generated output types

Read `go-port/audit/AGENT-RULES.md` first. Go only: `packages/orch-go/`. Run no check and no test.

## P rule: how a verb's `--json` value is built

The protocol document now holds one schema per verb that writes its own `--json` shape. TypeScript
declares them in `packages/orch/src/protocol/output/<file>.ts` as `<VERB>_OUTPUT` with id `<Verb>Output`.
Go has the same type, generated: `orchd.<Verb>Output` in
`packages/orch-go/internal/orchd/orchd.gen.go`. A generated struct's fields are in the schema's key
order, so marshalling it writes the keys in the order TypeScript writes them.

For each id in your section:
1. Find the TypeScript command that uses the constant: grep `<VERB>_OUTPUT` under
   `packages/orch/src/commands/`. Find its Go file in `packages/orch-go/parity.tsv`.
2. In the Go command, find where the `--json` value is built: a `map[string]any{...}`, a local struct,
   an `orchjson.OrderedObject`, or a hand-written JSON string.
3. Build `orchd.<Verb>Output` there and write it with the call the command already uses
   (`commands.PrintJSON` or what the file has). Delete the map, the local struct or the ordered object
   and every helper only it used.
4. Read the generated type before you write: grep `^type <Verb>Output` in `orchd.gen.go`. An optional
   field is a pointer or `*[]T`; a field that may be null and absent is `orchd.Patch[T]`
   (`orchd.PatchSet(v)`, `orchd.PatchSetOrReset(ptr)`); a literal `true` field has its own bool type;
   a tagged union has `orchd.New<Union><Tag>(...)` in `unions.gen.go`.
5. A value the command already holds as a generated type goes in as it is. Never marshal to a map and
   back, never `orchjson.Reshape`.
6. Where the Go command already writes a generated type for that verb, write `already: <id>`.
7. Where the generated type cannot say what the command writes today (a key it lacks, a key it has
   that the command never writes, a different type), change nothing there and report
   `mismatch: <id> <key>: <what the command writes> vs <what the type has>`.
Tests in the same package that build the old struct or map follow the new type.

Report: one line per id: `done: <id> <file>`, `already: <id>`, or `mismatch: ...`.

## P1: daemon and lifecycle
Ids: WhoamiOutput RunsOutput DaemonStartOutput DaemonStopOutput DaemonDownOutput DaemonReloadOutput
AbortOutput CloseOutput ResetOutput RenameOutput StatusCapacityOutput StatusOutput.
For `StatusOutput`: its rows are `orchd.StatusOutputRow`, every column optional. The command's
`orchjson.OrderedObject` builders in `internal/commands/status/ordered.go` and `FilterRowKeys` in
`internal/commands/status/options.go` are replaced by filling that row type's fields for the chosen
columns, when the row type can say everything they write. Report anything it cannot.

## P2: results and settings
Ids: ResultFoundOutput ResultMissingOutput ResultOutput QuestionsRowOutput QuestionsOutput TailOutput
SessionOutput ReviewListOutput ReviewApproveOutput ReviewRejectOutput SettingsOutput
SettingsNotifyOutput CouncilCloseOutput ModelsRowOutput ModelsHarnessOutput ModelsOutput.

## P3: control
Ids: MessageSentOutput MessageRefusedOutput DispatchOutput PipeOutput ModelOutput CleanOutput
LeaseReleaseOutput OrphanOutput AdoptListOutput AdoptOutput ReapDeadAgentOutput ReapDeadOutput
ReapOutput.

## P4: spawn, panes, tabs
Ids: SpawnDispatchOutput SpawnPaneOutput SpawnOutput PaneListOutput PaneAnswerOutput KeysOutput
PeekOutput TabListOutput TabNewOutput TabRenameOutput TabCloseOutput TabFocusOutput FocusOutput
ZoomOutput MoveOutput.

## P5: queue, spaces, hosts
Ids: QueueReapOutput QueueLoadOutput QueueListOutput QueueHistoryOutput SpaceListOutput
SpaceCreateOutput SpaceRenameOutput SpaceDeleteOutput SpaceFocusOutput HostListOutput.
