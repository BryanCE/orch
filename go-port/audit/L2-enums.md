## MailDelivery
1. Hand: `packages/orch-go/internal/types/settings.go:100`, `string`; `MailDeliveryPrompt="prompt"`, `MailDeliveryPromptUnlessFocused="prompt-unless-focused"`, `MailDeliveryEvents="events"` (`:103-105`).
2. Methods: none.
3. Generated: `packages/orch-go/internal/orchd/orchd.gen.go:5898`; `MailDeliveryEvents="events"`, `MailDeliveryPrompt="prompt"`, `MailDeliveryPromptUnlessFocused="prompt-unless-focused"` (`:1413-1415`).
4. Values only on one side: none.
5. 2 non-test Go files name the hand type/constants; most: `internal/types/settings.go:100`, `internal/daemon/server/mail.go:101`.

## UpdateChannel
1. Hand: `packages/orch-go/internal/types/settings.go:108`, `string`; `UpdateChannelStable="stable"`, `UpdateChannelBeta="beta"` (`:111-112`).
2. Methods: none.
3. Generated: `packages/orch-go/internal/orchd/orchd.gen.go:10055`; `Beta="beta"`, `Stable="stable"` (`:3270-3271`).
4. Values only on one side: none.
5. 2 non-test Go files; `internal/types/settings.go:108`, `internal/daemon/server/update.go:52`.

## NotificationPosition
1. Hand: `packages/orch-go/internal/types/settings.go:115`, `string`; `NotificationPositionTopLeft="top-left"`, `NotificationPositionTopRight="top-right"`, `NotificationPositionBottomLeft="bottom-left"`, `NotificationPositionBottomRight="bottom-right"` (`:118-121`).
2. Methods: none.
3. Generated: `packages/orch-go/internal/orchd/orchd.gen.go:5976`; `BottomLeft="bottom-left"`, `BottomRight="bottom-right"`, `TopLeft="top-left"`, `TopRight="top-right"` (`:1464-1467`).
4. Values only on one side: none.
5. 2 non-test Go files; `internal/types/settings.go:115`, `internal/backends/herdr/notify.go:88`.

## FormId
1. Hand: `packages/orch-go/internal/types/form.go:21`, `string`; `FormIdTui="tui"`, `FormIdOneshot="oneshot"`, `FormIdAcp="acp"`, `FormIdServer="server"` (`:26-29`).
2. Methods: `packages/orch-go/internal/types/form.go:33` — `Valid() bool`.
3. Generated: `packages/orch-go/internal/orchd/orchd.gen.go:5210`; `Acp="acp"`, `Oneshot="oneshot"`, `Server="server"`, `Tui="tui"` (`:936-939`).
4. Values only on one side: none.
5. More than five non-test Go files name it; five with greatest apparent usage: `internal/daemon/server/handlers/restart-form.go:41`, `internal/daemon/server/spawn/plan.go:31`, `internal/daemon/server/session-agents.go:25`, `internal/daemon/server/handlers/lifecycle.go:197`, `internal/commands/spawn/flags.go:28`.

## ThinkingLevel
1. Hand: `packages/orch-go/internal/types/policy.go:26`, `string`; `ThinkingLevelOff="off"`, `ThinkingLevelMinimal="minimal"`, `ThinkingLevelLow="low"`, `ThinkingLevelMedium="medium"`, `ThinkingLevelHigh="high"`, `ThinkingLevelXhigh="xhigh"`, `ThinkingLevelMax="max"` (`:29-35`).
2. Methods: none.
3. Generated: `packages/orch-go/internal/orchd/orchd.gen.go:9375`; same seven named constants and values (`:3117-3123`).
4. Values only on one side: none.
5. More than five non-test Go files name it; five with greatest apparent usage: `internal/agent/model-control.go:16`, `internal/policy/thinking.go:15`, `internal/daemon/server/spawn/index/index.go:129`, `internal/types/adapter.go:42`, `internal/types/settings.go:195`.

## Role
1. Hand: `packages/orch-go/internal/types/policy.go:47`, `string`; `RoleOrch="orch"`, `RoleSlave="slave"` (`:50-51`).
2. Methods: none.
3. Generated: `packages/orch-go/internal/orchd/orchd.gen.go:8032`; `RoleOrch="orch"`, `RoleSlave="slave"` (`:2601-2602`).
4. Values only on one side: none.
5. 2 non-test Go files name the hand type/constants: `internal/types/policy.go:47`, `internal/types/settings.go:297`. (Other lexical `Role` hits refer to unrelated names.)

## BackendId
1. Hand: `packages/orch-go/internal/types/backend.go:338`, `string`; `BackendIdHerdr="herdr"`, `BackendIdTmux="tmux"`, `BackendIdOrca="orca"`, `BackendIdHeadless="headless"`, `BackendIdHeld="held"` (`:341-345`).
2. Methods: `packages/orch-go/internal/types/backend.go:348` — `Valid() bool`.
3. Generated: `packages/orch-go/internal/orchd/orchd.gen.go:4169`; same five named constants and values (`:456-460`).
4. Values only on one side: none.
5. More than five non-test Go files name it; five with greatest apparent usage: `internal/setup/composition/composition.go:479`, `internal/backends/shared-hud.go:19`, `internal/backends/pane-environment.go:51`, `internal/daemon/server/launch/setup.go:277`, `internal/settings/read.go:21`.

## TileFirstSplit
1. Hand: `packages/orch-go/internal/types/backend.go:491`, `string`; `TileFirstSplitRows="rows"`, `TileFirstSplitColumns="columns"`, `TileFirstSplitLongestEdge="longest-edge"` (`:494-496`).
2. Methods: `packages/orch-go/internal/types/backend.go:499` — `Valid() bool`.
3. Generated: `packages/orch-go/internal/orchd/orchd.gen.go:9412`; `Columns="columns"`, `LongestEdge="longest-edge"`, `Rows="rows"` (`:3150-3152`).
4. Values only on one side: none.
5. 4 non-test Go files: `internal/types/backend.go:491`, `internal/backends/tiling.go:21`, `internal/daemon/server/spawn/viewers.go:45`, `internal/daemon/server/spawn/placement.go:334`.

## CouncilContext
1. Hand: `packages/orch-go/internal/types/council.go:80`, `string`; `CouncilContextKeep="keep"`, `CouncilContextFresh="fresh"` (`:83-84`).
2. Methods: `packages/orch-go/internal/types/council.go:88` — `Valid() bool`.
3. Generated: `packages/orch-go/internal/orchd/orchd.gen.go:4587`; `Fresh="fresh"`, `Keep="keep"` (`:684-685`).
4. Values only on one side: none.
5. 4 non-test Go files: `internal/types/council.go:80`, `internal/types/settings.go:365`, `internal/council/prompt.go:16`, `internal/daemon/server/council/council.go:451`.

## CouncilStopMode
1. Hand: `packages/orch-go/internal/types/council.go:66`, `string`; `CouncilStopModeRounds="rounds"`, `CouncilStopModeScore="score"` (`:69-70`).
2. Methods: `packages/orch-go/internal/types/council.go:74` — `Valid() bool`.
3. Generated: none.
4. Values only on one side: `rounds`, `score` (hand only).
5. 2 non-test Go files: `internal/types/council.go:66`, `internal/types/settings.go:361`.

## SettingSource
1. Hand: `packages/orch-go/internal/types/settings.go:426`, `string`; `SettingSourceFlag="flag"`, `SettingSourceProject="project"`, `SettingSourceGlobal="global"`, `SettingSourceDefault="default"` (`:429-432`).
2. Methods: none.
3. Generated: none.
4. Values only on one side: `flag`, `project`, `global`, `default` (hand only).
5. 4 non-test Go files: `internal/types/settings.go:426`, `internal/settings/display.go:12`, `internal/settings/read_options.go:18`, `internal/commands/verbs/settings.go:1106`.

## Other matching hand-written enums
- `AdapterId`: hand `packages/orch-go/internal/types/adapter.go:17`; generated `packages/orch-go/internal/orchd/orchd.gen.go:3463`.
- `AgentState`: hand `packages/orch-go/internal/types/store.go:27`; generated `packages/orch-go/internal/orchd/orchd.gen.go:3480`.
- `AgentRole`: hand `packages/orch-go/internal/types/store.go:35`; generated `packages/orch-go/internal/orchd/orchd.gen.go:3496`.
- `HostState`: hand `packages/orch-go/internal/types/host.go:13`; generated `packages/orch-go/internal/orchd/orchd.gen.go:...`.
- `LogLevel`: hand `packages/orch-go/internal/types/settings.go:...`; generated `packages/orch-go/internal/orchd/orchd.gen.go:...`.

Not checked: exact non-test file counts and top-five ranking for types with more than five references; exhaustive inventory of the remaining matching enums beyond those listed.
