# L17 — Protocol schemas the document leaves out

## How schemas reach `components.schemas`

`exportProtocol()` serializes the explicit `protocolRoot()` object into JSON Schema (`packages/orch/scripts/protocol/export.ts:94-103, 278-310`). Its method schemas come from `methodsSchema()`, which walks `RPC_PARAMS` and pairs each entry with its `RPC_RESULTS` schema (`packages/orch/scripts/protocol/export.ts:37-48`). `openApiDocument()` visits each method, looks up its `ROUTES` entry, and makes the operation's params/result (and request body, when present) into named components (`packages/orch/scripts/protocol/openapi.ts:166-180, 92-148`). This is the route path into `components.schemas`. The other explicitly included schemas are the wire lines, discovery schemas, tuned settings, stream lines, and CLI specs:

```ts
return z.object({
  methods: methodsSchema(),
  lines: z.object({ reply: REPLY_LINE, error: ERROR_LINE, request: REQUEST_LINE, server: SERVER_LINE }),
  discovery: z.object({ registration: DAEMON_REGISTRATION, lock: LOCK_RECORD, port: DAEMON_PORT }),
  settings: z.object({ tuned: tunedSettingsSchema() }),
  streams: z.object(RPC_STREAMS),
  cli: z.object({ commands: z.array(COMMAND_SPEC), globalFlags: z.array(FLAG_SPEC) }),
});
```

`packages/orch/scripts/protocol/export.ts:94-103`

```ts
return tuned.meta({ id: "TunedSettings", description: "Every setting as a read holds it: each key of settings.json, with its default where the file leaves it out." });
```

`packages/orch/scripts/protocol/export.ts:85-91` (the explicit `TunedSettings` schema)

The export passes `schema.$defs` to `openApiDocument`; that function initializes `components` from those defs and assigns it to `components.schemas` (`packages/orch/scripts/protocol/export.ts:309-310`; `packages/orch/scripts/protocol/openapi.ts:171-173, 196-198`). The export comment states the naming rule: `.meta({ id })` names a component, and reused schemas need an id (`packages/orch/scripts/protocol/export.ts:10-12`). Thus `ServerLine` is included explicitly in `lines.server`, and `TunedSettings` is built and named explicitly; neither needs a route (`packages/orch/scripts/protocol/export.ts:97, 99`).

## Exported zod schemas

`id key` means the schema's `.meta({ id })` value is present as a `components.schemas` key. `Type` lists an explicitly exported type inferred from that schema; `—` means none. The two exported schema maps `RPC_PARAMS` and `RPC_RESULTS`, and the stream map `RPC_STREAMS`, are excluded because they are maps of schemas, not individual schema declarations (`packages/orch/src/protocol/methods.ts:28, 309`; `packages/orch/src/protocol/lines.ts:68`).

| Constant (`file:line`) | `.meta({ id })` | ID key | Exported inferred type |
|---|---|---:|---|
| `QUESTION_OPTION` (`packages/orch/src/protocol/bridge.ts:4`) | `QuestionOption` | yes | `QuestionOption` |
| `BRIDGE_MESSAGE` (`bridge.ts:22`) | — | — | `BridgeMessage` |
| `MESSAGE_ROW` (`bridge.ts:28`) | — | — | `MessageRow` |
| `OUTBOX_PAYLOAD` (`bridge.ts:37`) | — | — | `OutboxPayload` |
| `AGENT_NOTICE` (`bridge.ts:41`) | `AgentNotice` | yes | `AgentNotice` |
| `BRIDGE_DELIVERY` (`bridge.ts:51`) | `BridgeDelivery` | yes | `BridgeDelivery` |
| `FLAG_ARITY` (`cli.ts:4`) | `FlagArity` | yes | `FlagArity` |
| `FLAG_SPEC` (`cli.ts:7`) | `FlagSpec` | yes | `FlagSpec` |
| `HELP_SECTION` (`cli.ts:17`) | `HelpSection` | yes | `HelpSection` |
| `COMMAND_SPEC` (`cli.ts:20`) | — | — | `CommandSpec` |
| `DAEMON_REGISTRATION` (`discovery.ts:26`) | `DaemonRegistration` | yes | `DaemonRegistrationRecord` |
| `LOCK_RECORD` (`discovery.ts:38`) | `LockRecord` | yes | `LockRecord` |
| `DAEMON_PORT` (`discovery.ts:47`) | `DaemonPort` | yes | — |
| `ADAPTER_ID` (`enums.ts:23`) | `AdapterId` | yes | — |
| `AGENT_STATE` (`enums.ts:24`) | `AgentState` | yes | — |
| `TRANSITION_STATE` (`enums.ts:25`) | `TransitionState` | yes | — |
| `THINKING_LEVEL` (`enums.ts:26`) | `ThinkingLevel` | yes | — |
| `ROLE` (`enums.ts:27`) | `Role` | yes | — |
| `TASK_STATE` (`enums.ts:28`) | `TaskState` | yes | — |
| `SIGNER_KIND` (`enums.ts:29`) | `SignerKind` | yes | — |
| `KEY_ALGORITHM` (`enums.ts:30`) | `KeyAlgorithm` | yes | — |
| `GRANT_KIND` (`enums.ts:31`) | `GrantKind` | yes | — |
| `MAIL_DELIVERY` (`enums.ts:32`) | `MailDelivery` | yes | — |
| `BACKEND_ID` (`enums.ts:33`) | `BackendId` | yes | — |
| `WORKTREE_PROVIDER` (`enums.ts:34`) | `WorktreeProvider` | yes | — |
| `ORCH_RUNTIME` (`enums.ts:35`) | `OrchRuntime` | yes | — |
| `FORM_ID` (`enums.ts:36`) | `FormId` | yes | — |
| `DELIVERY_ACK` (`enums.ts:37`) | `DeliveryAck` | yes | — |
| `HOST_OS` (`enums.ts:38`) | `HostOs` | yes | — |
| `AGENT_ROLE` (`enums.ts:40`) | `AgentRole` | yes | — |
| `STREAM_VERB` (`enums.ts:42`) | `StreamVerb` | yes | `StreamVerb` |
| `RPC_ERROR_CODE` (`enums.ts:47`) | `ErrorCode` | yes | `RpcErrorCode` |
| `GRANT_DECISION` (`enums.ts:48`) | `GrantDecision` | yes | — |
| `CALLER_KIND` (`enums.ts:49`) | `CallerKind` | yes | — |
| `LIVENESS_STATE` (`enums.ts:52`) | `Liveness` | yes | — |
| `SIGNAL_OUTCOME` (`enums.ts:53`) | `SignalOutcome` | yes | — |
| `HOST_LINK_STATE` (`enums.ts:54`) | `HostLinkState` | yes | — |
| `HOST_SHELL` (`enums.ts:55`) | `HostShell` | yes | — |
| `LOG_LEVEL` (`enums.ts:56`) | `LogLevel` | yes | — |
| `CHECK_STATUS` (`enums.ts:57`) | `CheckStatus` | yes | — |
| `WORKTREE_LANDING` (`enums.ts:58`) | `WorktreeLanding` | yes | — |
| `RESULT_SOURCE` (`enums.ts:59`) | `ResultSource` | yes | — |
| `GUARD_REFUSAL_CODE` (`enums.ts:60`) | `GuardRefusalCode` | **no** | — |
| `QUESTION_OPTION_KIND` (`enums.ts:61`) | `QuestionOptionKind` | yes | — |
| `NOTIFICATION_POSITION` (`enums.ts:62`) | `NotificationPosition` | yes | — |
| `UPDATE_CHANNEL` (`enums.ts:63`) | `UpdateChannel` | yes | — |
| `TILE_FIRST_SPLIT` (`enums.ts:64`) | `TileFirstSplit` | yes | — |
| `COUNCIL_STOP_KIND` (`enums.ts:65`) | `CouncilStopKind` | yes | — |
| `COUNCIL_CONTEXT` (`enums.ts:66`) | `CouncilContext` | yes | — |
| `EVENT_LOG_PLACE` (`event-log-place.ts:3`) | `EventLogPlace` | yes | `EventLogPlace` |
| `HOST_SETTINGS` (`host-settings.ts:5`) | `Host` | yes | `HostSettings` |
| `LANE` (`lane.ts:4`) | — | — | `Lane` |
| `RPC_ERROR` (`lines.ts:8`) | `RPCError` | yes | — |
| `REQUEST_ID` (`lines.ts:13`) | — | — | — |
| `REQUEST_LINE` (`lines.ts:14`) | `RequestLine` | yes | — |
| `REPLY_LINE` (`lines.ts:20`) | `ReplyLine` | yes | — |
| `ERROR_LINE` (`lines.ts:25`) | `ErrorLine` | yes | — |
| `MONITOR_ENTRY` (`lines.ts:39`) | `MonitorEntry` | yes | `MonitorEntry` |
| `SERVER_LINE` (`lines.ts:54`) | `ServerLine` | yes | `RpcLine` |
| `NOTIFY_MAIL` (`notify.ts:39`) | — | — | `NotifyMail` |
| `NOTIFY_EVENT` (`notify.ts:42`) | — | — | `NotifyEvent` |
| `SCREEN_CHUNK` (`screen.ts:11`) | `ScreenChunk` | yes | `ScreenChunk` |
| `CALLER_SESSION` (`shapes/caller.ts:8`) | `CallerSession` | yes | `CallerSession` |
| `PROCESS_INSTANCE` (`shapes/caller.ts:36`) | `ProcessInstance` | yes | — |
| `HOSTED_PROCESS` (`shapes/caller.ts:41`) | `HostedProcess` | yes | `HostedProcess` |
| `CALLER` (`shapes/caller.ts:45`) | `Caller` | yes | `CallerCredential` |
| `STORED_IDENTITY` (`shapes/caller.ts:55`) | `StoredIdentity` | yes | — |
| `GOVERNANCE` (`shapes/caller.ts:68`) | `Governance` | yes | `Governance` |
| `WORKER_CALLER_CONTEXT` (`shapes/caller.ts:79`) | `WorkerCallerContext` | yes | `WorkerCallerContext` |
| `WORKER_REQUEST` (`shapes/caller.ts:91`) | `WorkerRequest` | yes | `WorkerRequest` |
| `SESSION_CLAIM` (`shapes/caller.ts:96`) | — | — | `SessionClaim` |
| `TARGET_REQUEST` (`shapes/caller.ts:109`) | `TargetRequest` | yes | — |
| `RENAME_REQUEST` (`shapes/caller.ts:111`) | `RenameRequest` | yes | — |
| `COUNCIL_REVIEW` (`shapes/council.ts:31`) | `CouncilReview` | yes | — |
| `COUNCIL_STOP` (`shapes/council.ts:41`) | `CouncilStop` | yes | — |
| `AGENT_ENVIRONMENT` (`shapes/fleet.ts:12`) | — | — | `AgentEnvironment` |
| `AGENT_HOLDER` (`shapes/fleet.ts:25`) | — | — | `AgentHolder` |
| `AGENT_TUNING` (`shapes/fleet.ts:33`) | — | — | `AgentTuning` |
| `AGENT_STATUS_ROW` (`shapes/fleet.ts:40`) | `AgentStatusRow` | yes | `AgentStatusRow` |
| `PRESENCE_ENTRY` (`shapes/fleet.ts:71`) | `PresenceEntry` | yes | `PresenceEntry` |
| `AGENT_VIEW` (`shapes/fleet.ts:79`) | `AgentView` | yes | `AgentView` |
| `ENTITY` (`shapes/fleet.ts:98`) | `Entity` | yes | `Entity` |
| `RUN_RECORD` (`shapes/fleet.ts:117`) | `RunRecord` | yes | `RunRecord` |
| `PANE_LABELS` (`shapes/fleet.ts:138`) | `PaneLabels` | yes | `PaneLabels` |
| `PENDING_QUESTION_VIEW` (`shapes/fleet.ts:145`) | `PendingQuestion` | yes | `PendingQuestionView` |
| `DRIVE_STATE` (`shapes/fleet.ts:159`) | `DriveState` | yes | `DriveState` |
| `PEER_STATUS` (`shapes/fleet.ts:168`) | `PeerStatus` | yes | `PeerStatus` |
| `PEER_VIEW_PEER` (`shapes/fleet.ts:171`) | `PeerViewPeer` | yes | `PeerViewPeer` |
| `PEER_VIEW` (`shapes/fleet.ts:184`) | `PeerView` | yes | `PeerView` |
| `CLOSE_TARGET` (`shapes/fleet.ts:193`) | `CloseTarget` | yes | `CloseTargetWire` |
| `REAP_CANDIDATE` (`shapes/fleet.ts:205`) | `ReapCandidate` | yes | `ReapCandidate` |
| `SPACE_ROW` (`shapes/fleet.ts:219`) | `SpaceRow` | yes | `SpaceRow` |
| `SPACE_LISTING` (`shapes/fleet.ts:225`) | `SpaceListing` | yes | `SpaceListing` |
| `ORPHAN` (`shapes/fleet.ts:229`) | `Orphan` | yes | — |
| `registerSessionResponse` (`shapes/fleet.ts:234`) | `RegisteredSession` | yes | — |
| `STATUS_ROW` (`shapes/fleet.ts:242`) | `StatusRow` | yes | `StatusRow` |
| `FLEET_STATUS` (`shapes/fleet.ts:281`) | `FleetStatus` | yes | `FleetStatus` |
| `PEER_FLEET_STATUS` (`shapes/fleet.ts:288`) | `PeerFleetStatus` | yes | `PeerFleetStatus` |
| `FLEET_CAPACITY` (`shapes/fleet.ts:294`) | `FleetCapacity` | yes | `FleetCapacity` |
| `GRANT_REQUEST` (`shapes/grants.ts:4`) | `GrantRequest` | yes | `GrantRequest` |
| `ENROLLED_KEY` (`shapes/grants.ts:13`) | `EnrolledKey` | yes | `EnrolledKey` |
| `SIGNER_VIEW` (`shapes/grants.ts:21`) | `SignerView` | yes | — |
| `SIGNING_VIEW` (`shapes/grants.ts:26`) | `SigningView` | yes | `SigningView` |
| `HOST_ID` (`shapes/host.ts:5`) | `HostId` | yes | — |
| `HOST_IDENTITY` (`shapes/host.ts:7`) | `HostIdentity` | yes | `HostIdentity` |
| `HOST_GREETING` (`shapes/host.ts:13`) | `HostGreeting` | yes | `HostGreeting` |
| `HOST_LINK_VIEW` (`shapes/host.ts:22`) | `HostLinkView` | yes | `HostLinkView` |
| `HOST_KEY` (`shapes/host.ts:37`) | `HostKey` | yes | — |
| `JSON_VALUE` (`shapes/json.ts:8`) | `JsonValue` | yes | — |
| `LOG_RECORD` (`shapes/log.ts:4`) | `LogRecord` | yes | `LogRecord` |
| `OK` (`shapes/machine.ts:4`) | `Ok` | yes | — |
| `ACCEPTED` (`shapes/machine.ts:6`) | `Accepted` | yes | — |
| `MESSAGE_SENT` (`shapes/machine.ts:14`) | `MessageSent` | yes | — |
| `SUBSYSTEM` (`shapes/machine.ts:18`) | `Subsystem` | yes | — |
| `CHECK_FINDING` (`shapes/machine.ts:20`) | `CheckFinding` | yes | `CheckFinding` |
| `NOTIFIER_CHOICE` (`shapes/machine.ts:45`) | `NotifierChoice` | yes | `NotifierChoice` |
| `PEER_ORCH` (`shapes/machine.ts:59`) | `PeerOrch` | yes | `PeerOrch` |
| `TAB_ACTION` (`shapes/pane.ts:8`) | `TabAction` | yes | `TabAction` |
| `CHROME_OUTCOME` (`shapes/pane.ts:20`) | — | — | `ChromeOutcome` |
| `LIFECYCLE_PLACE` (`shapes/pane.ts:24`) | `LifecyclePlace` | yes | `LifecyclePlace` |
| `SCREEN_SIZE` (`shapes/pane.ts:31`) | — | — | — |
| `ABORTED` (`shapes/pane.ts:35`) | `Aborted` | yes | — |
| `PANE_ANSWER` (`shapes/pane.ts:40`) | `PaneAnswer` | yes | — |
| `PANE_ACTION` (`shapes/pane.ts:42`) | `PaneAction` | yes | `PaneAction` |
| `PANE_OUTCOME` (`shapes/pane.ts:53`) | `PaneOutcome` | yes | `PaneOutcome` |
| `LIFECYCLE_REQUEST` (`shapes/pane.ts:60`) | `LifecycleRequest` | yes | `LifecycleRequest` |
| `LIFECYCLE_OUTCOME` (`shapes/pane.ts:67`) | `LifecycleOutcome` | yes | `LifecycleOutcome` |
| `WAITED` (`shapes/pane.ts:71`) | `Waited` | yes | — |
| `PEER_DRIVE` (`shapes/pane.ts:78`) | `PeerDrive` | yes | `PeerDrive` |
| `PEER_DRIVE_RESULT` (`shapes/pane.ts:94`) | `PeerDriveResult` | yes | `PeerDriveResult` |
| `SCREEN_REQUEST` (`shapes/pane.ts:110`) | `ScreenRequest` | yes | — |
| `TILE_AGENT` (`shapes/pane.ts:112`) | `TileAgent` | yes | — |
| `TASK_OPTIONS` (`shapes/queue.ts:8`) | `TaskOptions` | yes | `TaskOptions` |
| `TASK_ATTEMPT_REC` (`shapes/queue.ts:17`) | `TaskAttempt` | yes | `TaskAttemptRec` |
| `TASK_REC` (`shapes/queue.ts:28`) | `Task` | yes | `TaskRec` |
| `PACK_INTAKE_REC` (`shapes/queue.ts:45`) | `PackIntake` | yes | `PackIntakeRec` |
| `TASK` (`shapes/queue.ts:53`) | `TaskEnvelope` | yes | — |
| `QUEUE_TASK_REQUEST` (`shapes/queue.ts:55`) | `QueueTaskRequest` | yes | — |
| `PROMPT_CHANGE` (`shapes/reports.ts:6`) | `PromptChange` | yes | `PromptChange` |
| `BRIDGE_NOTIFICATION` (`shapes/reports.ts:16`) | — | — | `BridgeNotification` |
| `STATUS_PATCH` (`shapes/reports.ts:49`) | `StatusPatch` | yes | `StatusPatch` |
| `RESULT_REPORT` (`shapes/reports.ts:71`) | `ResultReport` | yes | `ResultReport` |
| `SESSION_VIEW_ENTRY` (`shapes/session.ts:9`) | `SessionViewEntry` | yes | `SessionViewEntry` |
| `SESSION_VIEW` (`shapes/session.ts:28`) | `SessionView` | yes | `SessionView` |
| `AGENT_READ` (`shapes/session.ts:48`) | `AgentRead` | yes | `AgentRead` |
| `AGENT_READING` (`shapes/session.ts:69`) | `AgentReading` | yes | `AgentReading` |
| `agentWorktreeSchema` (`shapes/spawn.ts:9`) | `AgentWorktree` | yes | — |
| `ORIGIN_DECISION` (`shapes/spawn.ts:20`) | — | — | — |
| `RELAUNCH` (`shapes/spawn.ts:28`) | `Relaunch` | yes | — |
| `SPAWN_REGISTRATION` (`shapes/spawn.ts:35`) | — | — | `SpawnRegistration` |
| `LEASE_RESULT` (`shapes/spawn.ts:64`) | `LeaseResult` | yes | — |
| `SPAWN_AGENT` (`shapes/spawn.ts:69`) | `SpawnAgent` | yes | — |
| `SPAWN_WORKTREE` (`shapes/spawn.ts:78`) | `SpawnWorktree` | yes | — |
| `SPAWNED_AGENT` (`shapes/spawn.ts:80`) | `SpawnedAgent` | yes | — |
| `HARNESS_TRAITS` (`shapes/spawn.ts:91`) | `HarnessTraits` | yes | `HarnessTraits` |
| `BACKEND_GROUP` (`shapes/spawn.ts:99`) | `BackendGroup` | yes | `BackendGroup` |
| `ENVIRONMENT_ANSWER` (`shapes/spawn.ts:111`) | `EnvironmentAnswer` | yes | — |
| `SPAWNED` (`shapes/spawn.ts:117`) | `Spawned` | yes | — |
| `HARNESS_MODEL` (`shapes/spawn.ts:133`) | `HarnessModel` | yes | `HarnessModel` |
| `WORKTREE_ACTED` (`shapes/worktree.ts:24`) | `WorktreeActed` | yes | `WorktreeActed` |
| `WORKTREES_CLEANED` (`shapes/worktree.ts:41`) | `WorktreesCleaned` | yes | — |
| `REVIEW_ITEM` (`shapes/worktree.ts:10`) | `ReviewItem` | yes | — |
| `TOKEN_TOTALS` (`token-totals.ts:4`) | `TokenTotals` | yes | `TokenTotals` |
| `REPORTED_TOKENS` (`token-totals.ts:10`) | `ReportedTokens` | yes | — |

Note: exports such as `SERVER_LINE` and `HOST_SETTINGS` have exported inferred types; some infer-type declarations are named differently than their component id. Utility schemas such as `LANE`, `REQUEST_ID`, and `nonBlank` have no `.meta({ id })`, so they are not independently keyed components. `NOTIFY_EVENT`, `BRIDGE_MESSAGE`, `MESSAGE_ROW`, and `OUTBOX_PAYLOAD` likewise have no explicit id, but their constituent protocol variants are represented through their enclosing exported shapes where those are wired into the protocol root.

## Missing schema

Only `GUARD_REFUSAL_CODE` has an id that is absent from `components.schemas` (`packages/orch/src/protocol/enums.ts:60`; component keys are defined at `packages/orch/protocol/openapi.json:13395-13397`; `GuardRefusalCode` is absent from that key set). It has both an id and description: `GuardRefusalCode`, “Why a grant guard refused a request, as one of the refusal codes.” It is `z.enum(GUARD_REFUSAL_CODES)` (`packages/orch/src/protocol/enums.ts:60`), and `GUARD_REFUSAL_CODES` is the string literal tuple defined at `packages/orch/src/grants/refusal.ts:5`; no other schema is composed into it. Outside `src/protocol/`, the schema is imported in `packages/orch/src/grants/garm/index.ts:8` and used at line 26. No inferred type from this schema is exported; the same-named `GuardRefusalCode` is independently defined from the tuple in `packages/orch/src/grants/refusal.ts:6`.

Exact exporter edit: import `GUARD_REFUSAL_CODE` from `../../src/protocol/enums.ts` alongside the other protocol imports, then include `guardRefusal: GUARD_REFUSAL_CODE` in the object returned by `protocolRoot()` (`packages/orch/scripts/protocol/export.ts:16-29, 95-102`). That makes its id definition part of the root schema `$defs`, which `openApiDocument()` copies into the `components.schemas` object (`packages/orch/scripts/protocol/export.ts:309-310`; `packages/orch/scripts/protocol/openapi.ts:171-173, 196-198`).

The export checks are `routeProblems`, `descriptionProblems`, `generatedNameClashes`, `unnamedShapes`, `repeatedEnums`, `copiedShapes`, and the `z.custom` shape check (`packages/orch/scripts/protocol/export.ts:301-310`). The enum carries a description, is not a `z.custom`, and is not a route schema, object shape, or generated operation-name clash; the only applicable check is duplicate enum values (`repeatedEnums`, `packages/orch/scripts/protocol/export.ts:222-224`). The tuple values at `packages/orch/src/grants/refusal.ts:5` are distinct, so the added schema does not trigger that check.
