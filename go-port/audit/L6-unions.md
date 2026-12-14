# L6 Every tagged union and its variants

Union | declaration | `.meta({ id })` | tag | variants (`literal: variant meta; generated name`)
---|---|---|---|---
BRIDGE_MESSAGE | `packages/orch/src/protocol/bridge.ts:22` | unnamed | `action` | `dispatch: none; BridgeMessageDispatch`; `message: none; BridgeMessageMessage`; `answer: none; BridgeMessageAnswer`; `model: none; BridgeMessageModel`; `abort: none; BridgeMessageAbort`
OUTBOX_PAYLOAD | `packages/orch/src/protocol/bridge.ts:37` | unnamed | `action` | `dispatch: none; OutboxPayloadDispatch`; `message: none; OutboxPayloadMessage`; `answer: none; OutboxPayloadAnswer`; `model: none; OutboxPayloadModel`; `abort: none; OutboxPayloadAbort`
NOTIFY_EVENT | `packages/orch/src/protocol/notify.ts:54` | `NotifyEvent` | `type` | `transition: none; NotifyEventTransition`; `asking: none; NotifyEventAsking`; `message: none; NotifyEventMessage`; `closed: none; NotifyEventClosed`; `harness: none; NotifyEventHarness`; `task: none; NotifyEventTask`
ORIGIN_DECISION | `packages/orch/src/protocol/shapes/spawn.ts:20` | unnamed | `decision` | `approve: none; OriginDecisionApprove`; `deny: none; OriginDecisionDeny`
SIGNING_VIEW | `packages/orch/src/protocol/shapes/grants.ts:26` | unnamed | `kind` | `orch: none; SigningViewOrch`; signer object: no literal tag / not a discriminated variant
TAB_ACTION | `packages/orch/src/protocol/shapes/pane.ts:8` | `TabAction` | `kind` | `list: none; TabActionList`; `new: none; TabActionNew`; `rename: none; TabActionRename`; `close: none; TabActionClose`; `focus: none; TabActionFocus`
LIFECYCLE_PLACE | `packages/orch/src/protocol/shapes/pane.ts:24` | `LifecyclePlace` | `kind` | `here: none; LifecyclePlaceHere`; `host: none; LifecyclePlaceHost`
ABORTED | `packages/orch/src/protocol/shapes/pane.ts:35` | `Aborted` | `outcome` | `aborted: none; AbortedAborted`; `answer: none; AbortedAnswer`
PANE_ACTION | `packages/orch/src/protocol/shapes/pane.ts:42` | `PaneAction` | `kind` | `keys: none; PaneActionKeys`; `focus: none; PaneActionFocus`; `zoom: none; PaneActionZoom`; `label: none; PaneActionLabel`; `move: none; PaneActionMove`; `group: none; PaneActionGroup`
PANE_OUTCOME | `packages/orch/src/protocol/shapes/pane.ts:53` | `PaneOutcome` | `kind` | `done: none; PaneOutcomeDone`; `answer` (PANE_ANSWER): `PaneAnswer`; `PaneOutcomeAnswer`
LIFECYCLE_REQUEST | `packages/orch/src/protocol/shapes/pane.ts:60` | `LifecycleRequest` | `verb` | `reload: none; LifecycleRequestReload`; `restart: none; LifecycleRequestRestart`
PEER_DRIVE | `packages/orch/src/protocol/shapes/pane.ts:78` | `PeerDrive` | `action` | `dispatch: none; PeerDriveDispatch`; `message: none; PeerDriveMessage`; `model: none; PeerDriveModel`; `lifecycle: none; PeerDriveLifecycle`; `clear: none; PeerDriveClear`; `rename: none; PeerDriveRename`; `abort: none; PeerDriveAbort`; `close: none; PeerDriveClose`; `reap: none; PeerDriveReap`; `pane: none; PeerDrivePane`; `wait: none; PeerDriveWait`
PEER_DRIVE_RESULT | `packages/orch/src/protocol/shapes/pane.ts:94` | `PeerDriveResult` | `action` | `dispatch: none; PeerDriveResultDispatch`; `message: none; PeerDriveResultMessage`; `model: none; PeerDriveResultModel`; `lifecycle: none; PeerDriveResultLifecycle`; `clear: none; PeerDriveResultClear`; `rename: none; PeerDriveResultRename`; `abort: none; PeerDriveResultAbort`; `close: none; PeerDriveResultClose`; `reap: none; PeerDriveResultReap`; `pane: none; PeerDriveResultPane`; `wait: none; PeerDriveResultWait`
COUNCIL_STOP | `packages/orch/src/protocol/shapes/council.ts:45` | `CouncilStop` | `stop` | `rounds: none; CouncilStopRounds`; `score: none; CouncilStopScore`
ownership | `packages/orch/src/protocol/shapes/fleet.ts:210` | enclosing schema metadata not attached to union | `kind` | `leased: none; OwnershipLeased`; `unleased: none; OwnershipUnleased`
SERVER_LINE | `packages/orch/src/protocol/lines.ts:54` | `ServerLine` | `kind` | `reply` (REPLY_LINE): `ReplyLine`; `error` (ERROR_LINE): `ErrorLine`; `event` (EVENT_LINE): `EventLine`; `delivery` (DELIVERY_LINE): `DeliveryLine`; `monitor` (MONITOR_LINE): `MonitorLine`; `snapshot-required` (SNAPSHOT_REQUIRED_LINE): `SnapshotRequiredLine`; `screen` (SCREEN_LINE): `ScreenLine`
RPC_STREAMS.subscribe-events | `packages/orch/src/protocol/lines.ts:69` | `SubscribeEventsLine` | `kind` | `event` (EVENT_LINE): `EventLine`; `snapshot-required` (SNAPSHOT_REQUIRED_LINE): `SnapshotRequiredLine`
RPC_STREAMS.watch | `packages/orch/src/protocol/lines.ts:70` | `WatchLine` | `kind` | `monitor` (MONITOR_LINE): `MonitorLine`; `snapshot-required` (SNAPSHOT_REQUIRED_LINE): `SnapshotRequiredLine`
PROMPT_CHANGE | `packages/orch/src/protocol/shapes/reports.ts:6` | `PromptChange` | `kind` | `list: none; PromptChangeList`; `add: none; PromptChangeAdd`; `remove: none; PromptChangeRemove`; `clear: none; PromptChangeClear`; `set: none; PromptChangeSet`
WORKTREE_ACTED | `packages/orch/src/protocol/shapes/worktree.ts:24` | `WorktreeActed` | `action` | `review: none; WorktreeActedReview`; `land: none; WorktreeActedLand`; `remove: none; WorktreeActedRemove`
AGENT_READ | `packages/orch/src/protocol/shapes/session.ts:48` | `AgentRead` | `kind` | `result: none; AgentReadResult`; `tail: none; AgentReadTail`; `session: none; AgentReadSession`; `screen: none; AgentReadScreen`; `log: none; AgentReadLog`
lookupOf(...) | `packages/orch/src/protocol/shapes/session.ts:67` | unnamed (returned schema only `.describe`) | `kind` | `found: none; LookupOfFound`; `missing` (READ_MISSING): `ReadMissing`; generic generated name is schema-generator-dependent
AGENT_READING | `packages/orch/src/protocol/shapes/session.ts:73` | `AgentReading` | `kind` | `result: none; AgentReadingResult`; `tail: none; AgentReadingTail`; `session: none; AgentReadingSession`; `screen: none; AgentReadingScreen`; `log: none; AgentReadingLog`
AGENT_READING.screen.lookup | `packages/orch/src/protocol/shapes/session.ts:93` | unnamed (nested) | `kind` | `found: none; AgentReadingScreenLookupFound`; `answer` (PANE_ANSWER): `PaneAnswer`; generated nested name schema-generator-dependent
SCREEN_CHUNK | `packages/orch/src/protocol/screen.ts:12` | `ScreenChunk` | `kind` | `snapshot: none; ScreenChunkSnapshot`; `data: none; ScreenChunkData`; `end: none; ScreenChunkEnd`
methods result `tool-gate` | `packages/orch/src/protocol/methods.ts:347` | unnamed | `ruling` | `run: none; ToolGateResultRun`; `refuse: none; ToolGateResultRefuse`; `lock: none; ToolGateResultLock`
methods result `command-lock` | `packages/orch/src/protocol/methods.ts:353` | unnamed | `verdict` | `run: none; CommandLockResultRun`; `wait: none; CommandLockResultWait`; `gave-up: none; CommandLockResultGaveUp`
methods result `spawn` | `packages/orch/src/protocol/methods.ts:399` | unnamed | `outcome` | environment-answer variants (ENVIRONMENT_ANSWER): literal-specific names not expanded here; `spawned` (SPAWNED): `Spawned`
methods result `council-convene` | `packages/orch/src/protocol/methods.ts:400` | unnamed | `outcome` | environment-answer variants (ENVIRONMENT_ANSWER): literal-specific names not expanded here; `convened: none; CouncilConveneResultConvened`
methods result `tile` | `packages/orch/src/protocol/methods.ts:418` | unnamed | `outcome` | environment-answer variants (ENVIRONMENT_ANSWER): literal-specific names not expanded here; `tiled: none; TileResultTiled`
methods result `tab` | `packages/orch/src/protocol/methods.ts:429` | unnamed | `kind` | `answer: none; TabResultAnswer`; `list: none; TabResultList`; `created: none; TabResultCreated`; `done: none; TabResultDone`
methods result `space-focus` | `packages/orch/src/protocol/methods.ts:445` | unnamed | `outcome` | environment-answer variants (ENVIRONMENT_ANSWER): literal-specific names not expanded here; `focused: none; SpaceFocusResultFocused`
methods result `grant-test` | `packages/orch/src/protocol/methods.ts:487` | unnamed | `state` | `asked: none; GrantTestResultAsked`; `used: none; GrantTestResultUsed`
methods result `grant-signer-set` | `packages/orch/src/protocol/methods.ts:493` | unnamed | `state` | `needs-approval: none; GrantSignerSetResultNeedsApproval`; `ready: none; GrantSignerSetResultReady`; `set: none; GrantSignerSetResultSet`
methods result `await-answer` | `packages/orch/src/protocol/methods.ts:523` | unnamed | `state` | `answered: none; AwaitAnswerResultAnswered`; `dropped: none; AwaitAnswerResultDropped`; `pending: none; AwaitAnswerResultPending`
settings NotifyEntrySchema | `packages/orch/src/settings/schema.ts:44` | unnamed | `id` | `desktop: none; NotifyEntrySchemaDesktop`; `command: none; NotifyEntrySchemaCommand`

## `z.union` without a discriminator

Union | declaration | metadata | tag | alternatives
---|---|---|---|---
SIGNING_VIEW | `packages/orch/src/protocol/shapes/grants.ts:26` | unnamed | no shared tag | object `kind=orch` (no arm metadata); SIGNER_VIEW
WORKTREES_CLEANED | `packages/orch/src/protocol/shapes/worktree.ts:41` | `WorktreesCleaned` | no shared tag | object with `refused`; object with `found` and `cleaned`
JSON_VALUE | `packages/orch/src/protocol/shapes/json.ts:9` | `JsonValue` (on enclosing lazy schema) | no shared tag | null; boolean; number; string; array of JSON_VALUE; record of JSON_VALUE
LOG_RECORD.fields value | `packages/orch/src/protocol/shapes/log.ts:12` | none | no shared tag | string; number; boolean; null
settings command | `packages/orch/src/settings/schema.ts:61` | none | no shared tag | nonempty string; tuple with nonempty string and string rest

## Numbered generated Go variant/accessor references in non-generated files under `packages/orch-go/internal`

`file:line — matched name`

- `presence/store.go:615` — `AsJsonValue3`
- `settings/shell/prompt.go:24` — `PromptChange0`, `FromPromptChange0`
- `settings/shell/prompt.go:98` — `PromptChange1`, `FromPromptChange1`
- `settings/shell/prompt.go:106` — `PromptChange2`, `FromPromptChange2`
- `settings/shell/prompt.go:114` — `PromptChange4`, `FromPromptChange4`
- `commands/clean.go:54` — `AsWorktreesCleaned0`
- `commands/clean.go:61` — `AsWorktreesCleaned1`
- `commands/lease.go:153` — `AsReapCandidateOwnership0`
- `commands/lease.go:155` — `AsReapCandidateOwnership1`
- `commands/spawn/index/index_test.go:56` — `TileResult1`
- `commands/spawn/index/index_test.go:58` — `TileResult1`
- `commands/spawn/index/index.go:149` — `TileResult1`
- `commands/spawn/index/index.go:222` — `TileResult1`
- `commands/verbs/events.go:530` — `NotifyEvent1`
- `commands/verbs/events_test.go:13` — `NotifyEvent0`
- `adapters/opencode-session_test.go:85` — `FromBridgeDeliveryMessage0`, `BridgeDeliveryMessage0`
- `hosts/link/link.go:734` — `FromScreenChunk1`, `ScreenChunk1`
- `hosts/link/link.go:742` — `FromScreenChunk2`, `ScreenChunk2`
- `daemon/server/host-events.go:254` — `NotifyEvent0`
- `daemon/server/host-events.go:272` — `NotifyEvent1`
- `daemon/server/handlers/grant-signer.go:20` — `FromSigningView0`, `SigningView0`
- `daemon/server/handlers/lifecycle.go:368` — `FromPeerDrive2`, `PeerDrive2`
- `daemon/server/handlers/lifecycle.go:485` — `FromPeerDrive4`, `PeerDrive4`
- `daemon/server/handlers/lifecycle.go:689` — `FromAwaitAnswerResult1`, `AwaitAnswerResult1`
- `daemon/server/handlers/lifecycle.go:705` — `FromAwaitAnswerResult0`, `AwaitAnswerResult0`
- `daemon/server/handlers/lifecycle.go:711` — `FromAwaitAnswerResult2`, `AwaitAnswerResult2`
- `daemon/server/handlers/review.go:64` — `FromWorktreeActed0`, `WorktreeActed0`
- `daemon/server/handlers/review.go:81` — `FromWorktreeActed1`, `WorktreeActed1`
- `daemon/server/handlers/review.go:87` — `FromWorktreeActed2`, `WorktreeActed2`
- `daemon/server/handlers/command-lock.go:88` — `AsNotifyEvent0`
- `daemon/server/handlers/command-lock.go:103` — `FromCommandLockResult0`, `CommandLockResult0`
- `daemon/server/handlers/command-lock.go:110` — `FromCommandLockResult1`, `CommandLockResult1`
- `daemon/server/handlers/command-lock.go:117` — `FromCommandLockResult2`, `CommandLockResult2`
- `daemon/server/handlers/pane.go:96` — `FromPaneOutcome0`, `PaneOutcome0`
- `daemon/server/handlers/pane.go:213` — `PaneAction4`
- `daemon/server/handlers/pane.go:319` — `FromPeerDrive9`, `PeerDrive9`
- `daemon/server/handlers/machine.go:158` — `FromNotifyEvent0`, `NotifyEvent0`
- `daemon/server/handlers/tool-gate.go:57` — `FromToolGateResult1`, `ToolGateResult1`
- `daemon/server/handlers/tool-gate.go:64` — `FromToolGateResult0`, `ToolGateResult0`
- `daemon/server/handlers/tool-gate.go:132` — `FromToolGateResult2`, `ToolGateResult2`
- `daemon/server/handlers/clean.go:72` — `FromWorktreesCleaned0`, `WorktreesCleaned0`
- `daemon/server/handlers/clean.go:102` — `FromWorktreesCleaned1`, `WorktreesCleaned1`
- `daemon/server/handlers/lease.go:380` — `FromReapCandidateOwnership0`, `ReapCandidateOwnership0`
- `daemon/server/handlers/lease.go:389` — `FromReapCandidateOwnership1`, `ReapCandidateOwnership1`
- `daemon/server/handlers/lease.go:538` — `FromPeerDrive5`, `PeerDrive5`
- `daemon/server/handlers/lease.go:539` — `AsPeerDriveResult`, `PeerDriveResult5`
- `daemon/server/handlers/lease.go:625` — `FromPeerDrive8`, `PeerDrive8`
- `daemon/server/handlers/wait.go:70` — `FromPeerDrive10`, `PeerDrive10`
- `daemon/server/handlers/resolve.go:105` — `FromLifecyclePlace0`, `LifecyclePlace0`
- `daemon/server/handlers/resolve.go:112` — `FromLifecyclePlace1`, `LifecyclePlace1`
- `daemon/server/handlers/drive.go:58` — `FromAborted1`, `Aborted1`
- `daemon/server/handlers/drive.go:69` — `FromAborted0`, `Aborted0`
- `daemon/server/handlers/drive.go:87` — `FromPeerDrive6`, `PeerDrive6`
- `daemon/server/handlers/drive.go:186` — `FromPeerDrive7`, `PeerDrive7`
- `daemon/server/handlers/drive.go:249` — `FromPeerDriveResult8`, `PeerDriveResult8`
- `daemon/server/handlers/drive.go:278` — `FromPeerDriveResult0`, `PeerDriveResult0`
- `daemon/server/handlers/drive.go:290` — `FromPeerDriveResult1`, `PeerDriveResult1`
- `daemon/server/handlers/drive.go:302` — `FromPeerDriveResult2`, `PeerDriveResult2`
- `daemon/server/handlers/drive.go:314` — `FromPeerDriveResult3`, `PeerDriveResult3`
- `daemon/server/handlers/drive.go:322` — `FromPeerDriveResult4`, `PeerDriveResult4`
- `daemon/server/handlers/drive.go:334` — `FromPeerDriveResult5`, `PeerDriveResult5`
- `daemon/server/handlers/drive.go:342` — `FromPeerDriveResult6`, `PeerDriveResult6`
- `daemon/server/handlers/drive.go:350` — `FromPeerDriveResult7`, `PeerDriveResult7`
- `daemon/server/handlers/drive.go:362` — `FromPeerDriveResult9`, `PeerDriveResult9`
- `daemon/server/handlers/drive.go:374` — `FromPeerDriveResult10`, `PeerDriveResult10`
- `daemon/server/handlers/write.go:90` — `NotifyEvent2`
- `daemon/server/handlers/write.go:563` — `FromPeerDrive0`, `PeerDrive0`
- `daemon/server/handlers/write.go:564` — `AsPeerDriveResult0`
- `daemon/server/handlers/write.go:687` — `FromPeerDrive1`, `PeerDrive1`
- `daemon/server/handlers/write.go:688` — `AsPeerDriveResult1`
- `daemon/server/spawn/index/index.go:1187` — `TileResult1`
- `daemon/server/handlers/relaunch.go:175` — `LifecycleRequest1`
- `daemon/server/handlers/relaunch.go:239` — `LifecycleRequest1`
- `daemon/server/handlers/relaunch.go:297` — `LifecycleRequest1`
- `daemon/server/handlers/relaunch.go:320` — `LifecycleRequest1`
- `daemon/server/handlers/relaunch.go:345` — `LifecycleRequest1`
- `daemon/server/handlers/relaunch.go:404` — `LifecycleRequest1`
- `daemon/server/handlers/relaunch.go:445` — `LifecycleRequest1`
- `daemon/server/handlers/relaunch.go:512` — `AsLifecycleRequest0`
- `daemon/server/handlers/relaunch.go:520` — `AsLifecycleRequest1`
- `daemon/server/handlers/relaunch.go:547` — `FromPeerDrive3`, `PeerDrive3`
- `daemon/server/handlers/relaunch.go:554` — `AsPeerDriveResult3`
- `daemon/server/host-events_test.go:24` — `NotifyEvent0`
- `daemon/server/host-events_test.go:34` — `NotifyEvent0`
- `daemon/server/host-events_test.go:113` — `NotifyEvent0`
- `daemon/server/host-events_test.go:125` — `FromNotifyEvent3`, `NotifyEvent3`
- `daemon/server/rpc.go:342` — `FromBridgeDeliveryMessage4`, `BridgeDeliveryMessage4`
- `daemon/server/tabs/tabs.go:101` — `AsLifecyclePlace1`
- `daemon/server/tabs/tabs.go:201` — `TabAction1`
- `daemon/server/tabs/tabs.go:262` — `TabAction0`
- `daemon/server/tabs/tabs.go:272` — `TabAction1`
- `daemon/server/tabs/tabs.go:285` — `TabAction2`
- `daemon/server/tabs/tabs.go:291` — `TabAction3`
- `daemon/server/tabs/tabs.go:297` — `TabAction4`
- `daemon/server/tabs/tabs.go:316` — `TabAction2`
- `daemon/server/replay_test.go:28` — `FromNotifyEvent3`, `NotifyEvent3`
