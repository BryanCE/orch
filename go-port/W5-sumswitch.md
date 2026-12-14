# W5 sumswitch: every switch over a closed set names every value

Module: packages/orch-go.

## S1 Exhaustive switches
For each line below: the switch in that function matches a closed set (a named enum, or a sealed set of line types) but skips the values listed.
- Name every skipped value in its own `case`, with the behavior the code has for it today (what the `default` or the fall-through did). Behavior and TypeScript parity stay the same; do not edit TypeScript or a parity fixture.
- Delete a `default:` that only hid values of the set. A switch over the set names every value and has no `default`.
- When two or more skipped values do the same thing, list them in one `case A, B:`.
- Check: `go run ./tools/typed 2>&1 | grep sumswitch` lists none of these lines.
- Verify: `go vet` on the packages you touched (a compile check; it writes no file). A compile error only in a package you did not touch is another agent's work in progress: report pending.

Lines:
- `internal/acp/session.go start: AcpOpenKind lacks AcpOpenKindExisting, AcpOpenKindResume`
- `internal/adapters/session.go addUsage: Kind lacks Array, Bool, Null, String`
- `internal/agent/daemon-client.go handleLine: Line lacks EventLine, MonitorLine, ScreenLine, SnapshotRequiredLine`
- `internal/agentstate/agent-state.go IsRunEndState: AgentState lacks AgentStateAsking, AgentStateBlocked, AgentStateIdle, AgentStateUnknown, AgentStateWaiting, AgentStateWorking`
- `internal/agentstate/agent-state.go IsTurnState: AgentState lacks AgentStateAborted, AgentStateAsking, AgentStateDone, AgentStateError, AgentStateExited, AgentStateIdle, AgentStateUnknown`
- `internal/apigen/shapes.go scalarOf: Kind lacks Array, Null, Object`
- `internal/commands/attach.go ViewScreen: Line lacks DeliveryLine, EventLine, MonitorLine, SnapshotRequiredLine`
- `internal/commands/control/control.go reportDelivery: DeliveryAction lacks DeliveryActionTask`
- `internal/commands/grant.go testSignature: GrantTestResultKind lacks GrantTestResultKindAsked`
- `internal/commands/grant.go testSignature: GrantTestResultKind lacks GrantTestResultKindUsed`
- `internal/daemon/client/clienttest/fake-orchd.go handle: Mode lacks ModeSilent`
- `internal/daemon/client/rpc.go RpcCall: Line lacks DeliveryLine, EventLine, MonitorLine, ScreenLine, SnapshotRequiredLine`
- `internal/daemon/client/rpc.go SubscribeEvents: Line lacks DeliveryLine, MonitorLine, ScreenLine`
- `internal/daemon/client/socket.go RequestOutcome: Line lacks DeliveryLine, EventLine, MonitorLine, ScreenLine, SnapshotRequiredLine`
- `internal/daemon/server/handlers/drive.go PeerDrive: PeerDriveKind lacks PeerDriveKindReap`
- `internal/daemon/server/handlers/restart-form.go SwitchForm: StdioKind lacks StdioKindNone`
- `internal/daemon/server/host-events.go activityPatch: NotifyEventKind lacks NotifyEventKindClosed, NotifyEventKindHarness, NotifyEventKindMessage, NotifyEventKindTask`
- `internal/daemon/server/http-envelope.go readStartLine: RouteOutcome lacks NoPath`
- `internal/daemon/server/session-registry.go VerifiedSessionProcess: ProcessPlaceKind lacks ProcessPlaceUnreachable`
- `internal/daemon/server/status-events.go composeBase: AgentState lacks AgentStateDone, AgentStateExited, AgentStateIdle, AgentStateUnknown, AgentStateWaiting, AgentStateWorking`

Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## S2 Exhaustive switches
For each line below: the switch in that function matches a closed set (a named enum, or a sealed set of line types) but skips the values listed.
- Name every skipped value in its own `case`, with the behavior the code has for it today (what the `default` or the fall-through did). Behavior and TypeScript parity stay the same; do not edit TypeScript or a parity fixture.
- Delete a `default:` that only hid values of the set. A switch over the set names every value and has no `default`.
- When two or more skipped values do the same thing, list them in one `case A, B:`.
- Check: `go run ./tools/typed 2>&1 | grep sumswitch` lists none of these lines.
- Verify: `go vet` on the packages you touched (a compile check; it writes no file). A compile error only in a package you did not touch is another agent's work in progress: report pending.

Lines:
- `internal/extensions/claude/hooks.go firstSet: Value lacks Record, boolValue, listValue, numberValue, textValue`
- `internal/extensions/claude/hooks.go modelOf: Value lacks boolValue, listValue, nullValue, numberValue`
- `internal/extensions/claude/record.go fromSchema: Kind lacks Null`
- `internal/hosts/link/link.go greetingOf: Line lacks DeliveryLine, EventLine, MonitorLine, ScreenLine, SnapshotRequiredLine`
- `internal/notify/sinks/ding.go tiersFor: HostOs lacks HostOsWindows`
- `internal/schema/validate.go lengthOf: Kind lacks Bool, Null, Number`
- `internal/schema/validate.go received: Kind lacks Object`
- `internal/schema/validate.go same: Kind lacks Array, Object`
- `internal/schema/value.go StringOf: Kind lacks Object`
- `internal/settings/display.go DisplaySetting: SettingValue lacks ChoiceValue, CompactionValue, LineupValue, ListValue, ModelsValue, MultiValue, PromptValue, SignerValue, SinksValue, TextValue, UnsetValue`
- `internal/settings/display.go DisplayTree: Kind lacks Array, Object`
- `internal/settings/editor.go refusalOf: SettingKindName lacks SettingKindCompaction, SettingKindLineup, SettingKindList, SettingKindModels`
- `internal/settings/editor.go refusalOfValue: SettingValue lacks BooleanValue, PromptValue, SignerValue, TextValue`
- `internal/settings/parse.go parseTextSetting: SettingKindName lacks SettingKindBoolean, SettingKindChoice, SettingKindCompaction, SettingKindLineup, SettingKindList, SettingKindModels, SettingKindMulti, SettingKindNumber, SettingKindSinks, SettingKindText`
- `internal/settings/shell/edit.go EditFocused: SettingKindName lacks SettingKindCompaction, SettingKindLineup, SettingKindModels, SettingKindPrompt, SettingKindSigner, SettingKindSinks`
- `internal/settings/shell/edit.go editShaped: SettingKindName lacks SettingKindBoolean, SettingKindChoice, SettingKindList, SettingKindMulti, SettingKindNumber, SettingKindText`
- `internal/settings/unknown-keys.go valueAtPath: Kind lacks Bool, Null, Number, String`
- `internal/settings/view.go repairActionLabel: RepairChoice lacks RepairChoiceLeave`
- `internal/setup/io.go promptTitle: Phase lacks Active`
- `internal/shared/session/render-view-entry.go RenderViewEntry: SessionViewEntryRole lacks Tool`

Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

