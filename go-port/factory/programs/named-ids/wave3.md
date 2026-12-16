# Named ids: the last sites

Same rules as the top of go-port/factory/programs/named-ids/wave.md (read it first). The named id types live in
packages/orch-go/internal/types/ids.go. Check with `bash go-port/factory/programs/named-ids/errs.sh <your dirs or files>`
until it prints `errors in these dirs: 0`, then run
`"/mnt/c/Program Files/PowerShell/7/pwsh.exe" -NoProfile -Command "cd C:\dev\personal\orch\packages\orch-go; go test ./<dir>/"` for each dir: it must pass.

Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <dirs>, errors 0, tests pass", or "blocked: <exact error>".

## T10 sink picker
Your dirs: internal/settings/shell
The sink picker (internal/settings/shell/sinks.go) picks notify sinks. Each sink id is `types.NotifySinkId`.
Edit internal/settings/shell/sinks.go:
- `sinkPick.Checked` -> `[]types.NotifySinkId`; `sinkPick.Values` -> `map[types.NotifySinkId]string`; `sinkPick.States` -> `map[types.NotifySinkId][]string`. L35 literal follows.
- `pickOutcome.ID` -> `types.NotifySinkId`.
- Each function parameter in the file that holds a sink id (`editSinkValue` and `editSinkStates` `id`, `uncheckSink` and others) -> `types.NotifySinkId`.
- Where an id comes from text (`kind.Choices[...]`, a draft entry, a settings field name): convert once there, `types.NotifySinkId(...)`.
  Where a sink id indexes a text-keyed map of `kind` (`kind.Fields[id]`): `kind.Fields[string(id)]`.
Then fix each type error in the dir.

## T11 HomeSubject is a sum type
Your files: every Go file that names `HomeSubject`, `HomeSubjectSpace` or `HomeSubjectPack`
(`grep -rln "HomeSubject" --include=*.go packages/orch-go/internal`).
A home subject is a space or a pack. Today it is `{Kind, ID string}`, so a pack can carry a space id. It becomes a sealed sum type.
Edit packages/orch-go/internal/types/backend.go: replace `HomeSubject`, `homeSubjectKind` and its two constants with:
```go
// HomeSubject is the space or the pack a home is opened for: a SpaceHome or a PackHome.
type HomeSubject interface {
	// Key is the subject's kind ("space" or "pack") and its id, as a home label and a home row write them.
	Key() (kind, id string)
	homeSubject()
}

// SpaceHome is the home of a space.
type SpaceHome struct{ Space SpaceId }

// PackHome is the home of a pack, which its root agent names.
type PackHome struct{ Root AgentId }

// Key is "space" and the space id.
func (h SpaceHome) Key() (kind, id string) { return "space", string(h.Space) }

// Key is "pack" and the root agent id.
func (h PackHome) Key() (kind, id string) { return "pack", string(h.Root) }

func (SpaceHome) homeSubject() {}
func (PackHome) homeSubject()  {}

// ParseHomeSubject reads the wire shape {"kind": "space"|"pack", "id": "..."}.
func ParseHomeSubject(raw []byte) (HomeSubject, error) {
	var wire struct {
		Kind string `json:"kind"`
		ID   string `json:"id"`
	}
	if err := json.Unmarshal(raw, &wire); err != nil {
		return nil, err
	}
	switch wire.Kind {
	case "space":
		return SpaceHome{Space: SpaceId(wire.ID)}, nil
	case "pack":
		return PackHome{Root: AgentId(wire.ID)}, nil
	default:
		return nil, fmt.Errorf("home subject kind %q is not space or pack", wire.Kind)
	}
}
```
(use the json package that internal/types already imports; add "fmt" if missing).
Callers:
- `types.HomeSubject{Kind: types.HomeSubjectSpace, ID: x}` -> `types.SpaceHome{Space: x}` (x is a `types.SpaceId`; convert `types.SpaceId(x)` where x is text, as `space.Id` of a generated struct).
- `types.HomeSubject{Kind: types.HomeSubjectPack, ID: x}` -> `types.PackHome{Root: x}` (x is a `types.AgentId`).
- internal/store/home-rows.go `homeTable`: a type switch, `case types.SpaceHome:` space table, `case types.PackHome:` pack table; the SQL argument `subject.ID` -> `id` from `_, id := subject.Key()`.
- internal/backends/backend.go `HomeLabel`: `kind, id := subject.Key()` at the top; use them in place of `subject.Kind` / `subject.ID`.
- internal/daemon/server/spawn/placement.go `homeName`: `_, id := subject.Key()`; return id.
- Tests that decode a subject with `parity.Arg[types.HomeSubject](t, call, n)`: `subject, err := types.ParseHomeSubject(call.Args[n])`, `t.Fatal(err)` on error.
Check: errs.sh with each dir you touched, then go test on each of those dirs.

## T12 opencode and acp ids
Your dirs: internal/adapters internal/acp
Ids of the opencode server and of the ACP protocol get unexported named types in their own package, each with a one-line doc comment.
Edit internal/adapters/opencode-session.go and internal/adapters/opencode.go:
- Add `type providerID string`, `type modelID string`, `type messageID string`, `type permissionID string`, `type inboxID string` after the imports of opencode-session.go.
- `modelRef.ProviderID`, `serverModel.ProviderID` -> `providerID`; `modelRef.ID` and the model `ID` fields of `serverModel` -> `modelID`
  (read the struct: an `ID` that names a provider is `providerID`).
- `sessionMessage.ID`, `textEnded.AssistantMessageID`, `opencodeRunRecord.MessageID` -> `messageID`.
- `permissionRequest.ID` -> `permissionID`. `sessionPending.inboxID`, `inboxDelivered.InboxID` -> `inboxID` (rename the field `inboxID` to `inbox` so it does not shadow the type).
- `toolFinished.ID`, `toolInputStarted.ID`, `toolCalled.ID` -> `types.ToolCallId`.
- `idRecord.ID`: read what decodes into it; give it the type of that id from the list above.
Edit internal/acp/session.go: add `type modeID string`; `setMode` parameter `modeID` -> type `modeID`, renamed `mode`.
Edit internal/acp/export_test.go: `SetMode` parameter follows. Edit internal/acp/session_test.go: `setConfigParams.ConfigID` -> add `type configID string` in that test file and use it.
Then fix each type error in both dirs.

## T13 agent, policy, commands, setup ids
Your files: internal/agent/daemon-client.go internal/policy/vocabulary.go internal/policy/vocabulary_test.go internal/commands/whoami.go internal/commands/doctor.go internal/setup/notifiers.go internal/setup/doctor-wizard.go internal/setup/wizard_test.go
- internal/agent/daemon-client.go: the anonymous `registered` (L132) and `expected` (L366) structs: `ID` -> `types.AgentId`. `PostAck` (L533): parameter `id` -> `types.DeliveryId`, and its anonymous struct `ID` -> `types.DeliveryId`.
- internal/policy/vocabulary.go `RoleOf`: the anonymous struct field `ID` -> `types.AgentId`. The same struct in internal/commands/whoami.go `roleOfView` and internal/policy/vocabulary_test.go follows (convert `types.AgentId(view.Id)` where `view` is a generated struct).
- internal/setup/notifiers.go: `NotifierSelection.ID`, `notifierMissing.ID` -> `types.NotifySinkId`.
- internal/setup/doctor-wizard.go: `FixableFinding.ID` -> `types.CheckId` (new in internal/types/ids.go). internal/commands/doctor.go L81: `ID: types.CheckId(r.Id)`.
Then fix each type error: `errs.sh internal/agent internal/policy internal/commands internal/setup`.

## T14 group ids and server parts
Your files: internal/daemon/server/doctor/declared-vs-reality.go internal/daemon/server/spawn/index/index.go internal/daemon/server/spawn/project/tab-label_test.go internal/commands/verbs/panes.go, and any file in internal/backends that a type error leads to.
- `types.GroupId` (new in internal/types/ids.go) is a plexer group id: a tab or a workspace.
- internal/daemon/server/spawn/index/index.go: `groupPlace.groupID` (L567) and `launchContext.groupID` (L633) -> `types.GroupId`. Where it meets a generated struct field (`orchd.BackendGroup.Id`, `CreatedHome.RootGroup`): `types.GroupId(x)` coming in, `string(g)` going out. A function in internal/backends that takes a group id as `group string` (such as `NextTilePlacement`) takes `types.GroupId`.
- internal/commands/verbs/panes.go `tabView.Tab.Id` (L42) -> `types.GroupId`.
- internal/daemon/server/doctor/declared-vs-reality.go L22: the func literal parameter `plexerID string` -> `plexerID types.BackendId`, and drop `types.BackendId(plexerID)`; the field type it fills follows.
- internal/daemon/server/spawn/project/tab-label_test.go L85: `ID` -> `types.AgentId`.
Then fix each type error: `errs.sh internal/daemon/server/doctor internal/daemon/server/spawn/index internal/daemon/server/spawn/project internal/commands/verbs internal/backends`.

## T15 store tests
Your files: every internal/store/*_test.go file (not the other store files: another agent edits them).
Fix each type error in them. A parity argument that is an id: `parity.Arg[types.TaskId](t, call, 0)` in place of `parity.Arg[string](t, call, 0)` (no conversion). Check: `errs.sh internal/store/agent-rows_test.go internal/store/agent-view_test.go internal/store/catalogue-rows_test.go internal/store/command-lock-rows_test.go internal/store/connection_test.go internal/store/control-outcome-rows_test.go internal/store/council-rows_test.go internal/store/doctor-rows_test.go internal/store/event-rows_test.go internal/store/export_test.go internal/store/extension-rows_test.go internal/store/grant-rows_test.go internal/store/handle_test.go internal/store/helpers_test.go internal/store/home-rows_test.go internal/store/host-rows_test.go internal/store/interval-rows_test.go internal/store/lane-rows_test.go internal/store/lease-rows_test.go internal/store/open_test.go internal/store/orch-pair-rows_test.go internal/store/outbox-rows_test.go internal/store/question-rows_test.go internal/store/read-only-rows_test.go internal/store/row-values_test.go internal/store/run-rows_test.go internal/store/seed-parity-agents_test.go internal/store/space-rows_test.go internal/store/status-rows_test.go internal/store/store-identity_test.go internal/store/task-rows_test.go internal/store/unit_test.go internal/store/worker-rows_test.go `. Errors in non-test store files are not yours.
