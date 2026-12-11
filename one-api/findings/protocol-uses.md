LOG_RECORD | 14 | refs:  | used by: packages/orch/src/daemon/client/reach.ts, packages/orch/src/log.ts, packages/orch/src/types/core.ts, packages/orch/test/commands-logging.test.ts, packages/orch/test/daemon-decision-trail.test.ts, packages/orch/test/log-level.test.ts, packages/orch/test/log-record.test.ts, packages/orch/test/outbox-ack.test.ts, packages/orch/scripts/bench-daemon.ts
TASK_OPTIONS | 26 | refs:  | used by: packages/orch/src/queue.ts, packages/orch/src/types/queue.ts
TASK_ATTEMPT_REC | 34 | refs:  | used by: packages/orch/src/types/queue.ts
TASK_REC | 44 | refs: TASK_OPTIONS, TASK_ATTEMPT_REC | used by: packages/orch/src/types/queue.ts
PACK_INTAKE_REC | 60 | refs:  | used by: packages/orch/src/types/queue.ts
PANE_LABELS | 62 | refs:  | used by: packages/orch/src/types/plexer.ts
PENDING_QUESTION_VIEW | 64 | refs:  | used by: packages/orch/src/types/daemon.ts
DRIVE_STATE | 76 | refs:  | used by: packages/orch/src/types/agent.ts
PEER_STATUS | 78 | refs:  | used by: packages/orch/src/types/daemon.ts
PEER_VIEW_PEER | 80 | refs: PEER_STATUS | used by: packages/orch/src/types/daemon.ts
PEER_VIEW | 92 | refs: DRIVE_STATE, PEER_VIEW_PEER | used by: packages/orch/src/types/daemon.ts
agentWorktreeSchema | 99 | refs:  | used by: 
CALLER_SESSION | 103 | refs:  | used by: packages/orch/src/types/core.ts
PROCESS_INSTANCE | 107 | refs:  | used by: 
HOSTED_PROCESS | 110 | refs: PROCESS_INSTANCE | used by: packages/orch/src/types/process.ts
CALLER | 112 | refs: CALLER_SESSION | used by: packages/orch/src/types/core.ts
HOST_GREETING | 119 | refs:  | used by: packages/orch/src/hosts/link.ts, packages/orch/src/types/host.ts
HOST_LINK_VIEW | 121 | refs: HOST_GREETING | used by: packages/orch/src/types/host.ts
STORED_IDENTITY | 135 | refs:  | used by: 
GOVERNANCE | 148 | refs: CALLER, Governance | used by: 
Governance | 156 | refs: GOVERNANCE | used by: packages/orch/src/commands/daemon.ts, packages/orch/src/daemon/server/governance.ts, packages/orch/src/daemon/server/handlers/lease.ts, packages/orch/src/daemon/server/handlers/settings.ts, packages/orch/src/daemon/server/handlers/write.ts, packages/orch/test/acp-far.test.ts, packages/orch/test/broker-governance.test.ts, packages/orch/test/governance-stamp.test.ts, packages/orch/test/held-drive.test.ts
WORKER_CALLER_CONTEXT | 161 | refs:  | used by: packages/orch/src/types/core.ts
WORKER_REQUEST | 174 | refs: WORKER_CALLER_CONTEXT | used by: packages/orch/src/types/core.ts
nonBlank | 176 | refs:  | used by: 
READ_ONLY_SPAWN | 178 | refs: nonBlank | used by: 
PROMPT_CHANGE | 179 | refs: nonBlank, PromptChange | used by: 
PromptChange | 186 | refs: PROMPT_CHANGE | used by: packages/orch/src/commands/settings.ts, packages/orch/src/settings/shell/state.ts, packages/orch/test/settings-prompt-rpc.test.ts
ORIGIN_DECISION | 188 | refs:  | used by: 
optionalText | 192 | refs:  | used by: 
RELAUNCH | 194 | refs: nonBlank | used by: 
BRIDGE_NOTIFICATION | 201 | refs: nonBlank, optionalText | used by: packages/orch/src/types/agent.ts
STATUS_PATCH | 215 | refs:  | used by: packages/orch/src/types/presence.ts
RESULT_REPORT | 238 | refs:  | used by: packages/orch/src/types/presence.ts
SESSION_CLAIM | 251 | refs: SessionClaim | used by: 
SessionClaim | 263 | refs: SESSION_CLAIM | used by: packages/orch/src/daemon/server/session-registry.ts, packages/orch/test/daemon-rpc-identity.test.ts
SPAWN_REGISTRATION | 267 | refs: agentWorktreeSchema, HOSTED_PROCESS, nonBlank, READ_ONLY_SPAWN | used by: packages/orch/src/types/store.ts
LEASE_RESULT | 292 | refs:  | used by: 
SPAWN_AGENT | 295 | refs: nonBlank, READ_ONLY_SPAWN | used by: 
SPAWN_WORKTREE | 297 | refs:  | used by: 
SPAWNED_AGENT | 299 | refs:  | used by: 
HARNESS_TRAITS | 312 | refs: HarnessTraits | used by: 
HarnessTraits | 313 | refs: HARNESS_TRAITS | used by: packages/orch/src/commands/spawn/report.ts, packages/orch/src/daemon/server/spawn/index.ts
BACKEND_GROUP | 315 | refs:  | used by: packages/orch/src/types/backend.ts
TAB_ACTION | 326 | refs: nonBlank, TabAction | used by: 
TabAction | 333 | refs: TAB_ACTION | used by: packages/orch/src/commands/panes.ts, packages/orch/src/daemon/server/tabs.ts
COUNCIL_DELIVERY | 336 | refs:  | used by: 
COUNCIL_REFUSAL | 337 | refs:  | used by: 
COUNCIL_SENT | 338 | refs: COUNCIL_DELIVERY, COUNCIL_REFUSAL | used by: 
ENVIRONMENT_ANSWER | 343 | refs:  | used by: 
SPAWNED | 348 | refs: SPAWNED_AGENT, HARNESS_TRAITS | used by: 
COUNCIL | 362 | refs: nonBlank | used by: 
COUNCIL_REVIEW | 364 | refs:  | used by: 
COUNCIL_STOP | 375 | refs:  | used by: 
CHROME_STATE | 382 | refs:  | used by: 
CHROME_OUTCOME | 383 | refs: CHROME_STATE | used by: 
ChromeOutcome | 384 | refs: CHROME_OUTCOME | used by: packages/orch/src/commands/control.ts, packages/orch/src/commands/lifecycle/rename.ts, packages/orch/src/daemon/server/handlers/lease.ts
LIFECYCLE_PLACE | 388 | refs: LifecyclePlace | used by: 
LifecyclePlace | 392 | refs: LIFECYCLE_PLACE | used by: packages/orch/src/daemon/server/handlers/resolve.ts
HOST_KEY | 396 | refs:  | used by: 
SCREEN_SIZE | 397 | refs:  | used by: 
CLOSE_TARGET | 399 | refs: PROCESS_INSTANCE | used by: packages/orch/src/entities/close-targets.ts
REAP_CANDIDATE | 409 | refs:  | used by: packages/orch/src/types/command.ts
SPACE_ROW | 422 | refs:  | used by: packages/orch/src/types/store.ts
SPACE_LISTING | 423 | refs: SPACE_ROW | used by: packages/orch/src/types/store.ts
GRANT_REQUEST | 424 | refs:  | used by: packages/orch/src/types/store.ts
ENROLLED_KEY | 425 | refs:  | used by: packages/orch/src/commands/signer.ts, packages/orch/src/grants/garm/index.ts, packages/orch/src/types/store.ts
SIGNER_VIEW | 426 | refs:  | used by: 
SIGNING_VIEW | 428 | refs: SIGNER_VIEW, SigningView | used by: 
SigningView | 429 | refs: SIGNING_VIEW | used by: packages/orch/src/daemon/server/handlers/grant-signer.ts
TASK | 430 | refs: TASK_REC | used by: 
OK | 432 | refs:  | used by: 
HARNESS_MODEL | 433 | refs:  | used by: packages/orch/src/types/adapter.ts
ACCEPTED | 434 | refs:  | used by: 
SUBSYSTEM | 439 | refs:  | used by: 
CHECK_FINDING | 440 | refs:  | used by: packages/orch/src/types/doctor.ts
NOTIFIER_CHOICE | 457 | refs:  | used by: packages/orch/src/types/notify.ts
ORPHAN | 465 | refs:  | used by: 
PEER_ORCH | 468 | refs: PeerOrch | used by: 
PeerOrch | 469 | refs: PEER_ORCH | used by: packages/orch/src/commands/orchs.ts, packages/orch/src/daemon/server/peer-orchs.ts, packages/orch/test/peer-orchs.test.ts
PANE_ANSWER_REASON | 472 | refs:  | used by: 
ABORTED | 475 | refs: PANE_ANSWER_REASON | used by: 
PANE_ANSWER | 481 | refs: PANE_ANSWER_REASON | used by: 
PANE_ACTION | 486 | refs: nonBlank, PaneAction | used by: 
PaneAction | 494 | refs: PANE_ACTION | used by: packages/orch/src/commands/panes.ts, packages/orch/src/daemon/server/handlers/pane.ts
PANE_OUTCOME | 497 | refs: PANE_ANSWER, PaneOutcome | used by: 
PaneOutcome | 501 | refs: PANE_OUTCOME | used by: packages/orch/src/commands/panes.ts, packages/orch/src/daemon/server/handlers/pane.ts
LIFECYCLE_REQUEST | 506 | refs: nonBlank, LifecycleRequest | used by: 
LifecycleRequest | 510 | refs: LIFECYCLE_REQUEST | used by: packages/orch/src/commands/lifecycle/reload.ts, packages/orch/src/daemon/server/handlers/relaunch.ts
LIFECYCLE_OUTCOME | 515 | refs: RELAUNCH, LifecycleOutcome | used by: 
LifecycleOutcome | 516 | refs: LIFECYCLE_OUTCOME | used by: packages/orch/src/commands/lifecycle/reload.ts, packages/orch/src/daemon/server/handlers/relaunch.ts
WAITED | 519 | refs:  | used by: 
WORKTREE_REVIEW | 521 | refs:  | used by: 
REVIEW_ITEM | 524 | refs:  | used by: 
WORKTREE_ACTED | 542 | refs: WORKTREE_REVIEW, WorktreeActed | used by: 
WorktreeActed | 547 | refs: WORKTREE_ACTED | used by: packages/orch/src/daemon/server/handlers/review.ts
WorktreeAction | 548 | refs: WorktreeActed | used by: packages/orch/src/daemon/server/handlers/review.ts
WORKTREE_CLEANED | 552 | refs:  | used by: 
WORKTREES_CLEANED | 560 | refs: WORKTREE_CLEANED | used by: 
PEER_DRIVE_TARGET | 568 | refs: nonBlank | used by: 
PEER_DRIVE | 569 | refs: WORKER_REQUEST, nonBlank, PANE_ACTION, LIFECYCLE_REQUEST, PEER_DRIVE_TARGET, PeerDrive | used by: 
PeerDrive | 583 | refs: PEER_DRIVE | used by: packages/orch/src/daemon/server/handlers/host.ts
PEER_DRIVE_RESULT | 585 | refs: LEASE_RESULT, CHROME_OUTCOME, ACCEPTED, ABORTED, PANE_OUTCOME, LIFECYCLE_OUTCOME, WAITED, PeerDriveResult | used by: 
PeerDriveResult | 599 | refs: PEER_DRIVE_RESULT | used by: packages/orch/src/daemon/server/handlers/drive.ts, packages/orch/src/daemon/server/handlers/host.ts
registerSessionResponse | 601 | refs: ORPHAN | used by: 
SESSION_VIEW_ENTRY | 609 | refs:  | used by: packages/orch/src/agent/session-log.ts, packages/orch/src/types/adapter.ts
SESSION_VIEW | 618 | refs: SESSION_VIEW_ENTRY | used by: packages/orch/src/types/adapter.ts
READ_MISSING | 631 | refs:  | used by: 
AGENT_READ | 634 | refs: nonBlank | used by: packages/orch/src/types/agent-read.ts
AGENT_READING | 649 | refs: LOG_RECORD, PANE_ANSWER, SESSION_VIEW, READ_MISSING | used by: packages/orch/src/types/agent-read.ts
STATUS_ROW | 678 | refs:  | used by: packages/orch/src/types/command.ts
FLEET_NAMES | 721 | refs:  | used by: 
FLEET_STATUS | 723 | refs: STATUS_ROW, FLEET_NAMES | used by: packages/orch/src/types/daemon.ts
PEER_FLEET_STATUS | 728 | refs: FLEET_STATUS | used by: packages/orch/src/types/daemon.ts
RPC_PARAMS | 730 | refs: TASK_OPTIONS, agentWorktreeSchema, HOSTED_PROCESS, CALLER, GOVERNANCE, WORKER_REQUEST, nonBlank, PROMPT_CHANGE, ORIGIN_DECISION, optionalText, RELAUNCH, BRIDGE_NOTIFICATION, STATUS_PATCH, RESULT_REPORT, SESSION_CLAIM, SPAWN_REGISTRATION, SPAWN_AGENT, SPAWN_WORKTREE, TAB_ACTION, COUNCIL, HOST_KEY, SCREEN_SIZE, ENROLLED_KEY, PANE_ACTION, LIFECYCLE_REQUEST, PEER_DRIVE, AGENT_READ | used by: packages/orch/src/protocol/codec.ts, packages/orch/test/broker-daemon-hardening.test.ts, packages/orch/test/spawn-preferred-models.test.ts, packages/orch/scripts/protocol/export.ts
FLEET_CAPACITY | 1016 | refs:  | used by: packages/orch/src/policy/capacity.ts
RPC_RESULTS | 1022 | refs: TASK_REC, PACK_INTAKE_REC, PANE_LABELS, PENDING_QUESTION_VIEW, PEER_VIEW, HOSTED_PROCESS, HOST_GREETING, HOST_LINK_VIEW, STORED_IDENTITY, SPAWN_REGISTRATION, LEASE_RESULT, SPAWNED_AGENT, HARNESS_TRAITS, BACKEND_GROUP, COUNCIL_SENT, ENVIRONMENT_ANSWER, SPAWNED, COUNCIL_REVIEW, COUNCIL_STOP, CHROME_OUTCOME, LIFECYCLE_PLACE, HOST_KEY, CLOSE_TARGET, REAP_CANDIDATE, SPACE_ROW, SPACE_LISTING, GRANT_REQUEST, SIGNER_VIEW, SIGNING_VIEW, TASK, OK, HARNESS_MODEL, ACCEPTED, SUBSYSTEM, CHECK_FINDING, NOTIFIER_CHOICE, ORPHAN, PEER_ORCH, ABORTED, PANE_OUTCOME, LIFECYCLE_OUTCOME, WAITED, REVIEW_ITEM, WORKTREE_ACTED, WORKTREES_CLEANED, PEER_DRIVE_RESULT, registerSessionResponse, AGENT_READING, FLEET_STATUS, PEER_FLEET_STATUS, FLEET_CAPACITY | used by: packages/orch/src/daemon/client/registration.ts, packages/orch/src/daemon/server/handlers/table.ts, packages/orch/src/hosts/link.ts, packages/orch/test/commands-daemon.test.ts, packages/orch/test/status-linked-host.test.ts, packages/orch/scripts/protocol/export.ts
RpcMethod | 1235 | refs: RPC_PARAMS | used by: packages/orch/src/commands/daemon.ts, packages/orch/src/daemon/server/rpc.ts, packages/orch/src/types/agent.ts, packages/orch/src/types/daemon.ts, packages/orch/test/attach-screen.test.ts, packages/orch/test/held-read.test.ts, packages/orch/test/helpers/daemon-client.ts, packages/orch/test/hosts-serve.test.ts
ParamsOf | 1236 | refs: RPC_PARAMS, RpcMethod | used by: packages/orch/src/commands/council.ts, packages/orch/src/commands/daemon.ts, packages/orch/src/commands/doctor.ts, packages/orch/src/commands/lock.ts, packages/orch/src/commands/spawn/flags.ts, packages/orch/src/daemon/server/council.ts, packages/orch/src/daemon/server/handlers/adopt.ts, packages/orch/src/daemon/server/handlers/clean.ts, packages/orch/src/daemon/server/handlers/close.ts, packages/orch/src/daemon/server/handlers/command-lock.ts, packages/orch/src/daemon/server/handlers/drive.ts, packages/orch/src/daemon/server/handlers/fleet.ts, packages/orch/src/daemon/server/handlers/grant-linked.ts, packages/orch/src/daemon/server/handlers/grant-signer.ts, packages/orch/src/daemon/server/handlers/grant.ts, packages/orch/src/daemon/server/handlers/harness.ts, packages/orch/src/daemon/server/handlers/host-add.ts, packages/orch/src/daemon/server/handlers/host.ts, packages/orch/src/daemon/server/handlers/lease.ts, packages/orch/src/daemon/server/handlers/lifecycle.ts, packages/orch/src/daemon/server/handlers/machine.ts, packages/orch/src/daemon/server/handlers/owned.ts, packages/orch/src/daemon/server/handlers/pane.ts, packages/orch/src/daemon/server/handlers/peer.ts, packages/orch/src/daemon/server/handlers/queue.ts, packages/orch/src/daemon/server/handlers/relaunch.ts, packages/orch/src/daemon/server/handlers/resolve.ts, packages/orch/src/daemon/server/handlers/review.ts, packages/orch/src/daemon/server/handlers/self.ts, packages/orch/src/daemon/server/handlers/settings.ts, packages/orch/src/daemon/server/handlers/space.ts, packages/orch/src/daemon/server/handlers/status.ts, packages/orch/src/daemon/server/handlers/tool-gate.ts, packages/orch/src/daemon/server/handlers/wait.ts, packages/orch/src/daemon/server/handlers/write.ts, packages/orch/src/daemon/server/rpc.ts, packages/orch/src/daemon/server/session-registry.ts, packages/orch/src/daemon/server/setup.ts, packages/orch/src/daemon/server/spawn/admission.ts, packages/orch/src/daemon/server/spawn/index.ts, packages/orch/src/daemon/server/spawn/models.ts, packages/orch/src/daemon/server/spawn/plan.ts, packages/orch/src/daemon/server/status-report.ts, packages/orch/src/daemon/server/tabs.ts, packages/orch/src/daemon/server/update.ts, packages/orch/src/types/agent.ts, packages/orch/src/types/daemon.ts, packages/orch/test/attach-screen.test.ts, packages/orch/test/bridge-command-gate.test.ts, packages/orch/test/codex-adapter.test.ts, packages/orch/test/grant-linked.test.ts, packages/orch/test/held-read.test.ts, packages/orch/test/helpers/daemon-client.ts, packages/orch/test/hosts-serve.test.ts, packages/orch/test/peer-identity.test.ts
ResultOf | 1237 | refs: RPC_RESULTS, RpcMethod | used by: packages/orch/src/commands/clean.ts, packages/orch/src/commands/control.ts, packages/orch/src/commands/council.ts, packages/orch/src/commands/daemon.ts, packages/orch/src/commands/doctor.ts, packages/orch/src/commands/fleet.ts, packages/orch/src/commands/grant.ts, packages/orch/src/commands/host.ts, packages/orch/src/commands/lease.ts, packages/orch/src/commands/lifecycle/close.ts, packages/orch/src/commands/panes.ts, packages/orch/src/commands/resolve.ts, packages/orch/src/commands/review.ts, packages/orch/src/commands/self.ts, packages/orch/src/commands/settings-session.ts, packages/orch/src/commands/settings.ts, packages/orch/src/commands/spawn/index.ts, packages/orch/src/commands/spawn/models.ts, packages/orch/src/commands/spawn/report.ts, packages/orch/src/daemon/server/council.ts, packages/orch/src/daemon/server/handlers/adopt.ts, packages/orch/src/daemon/server/handlers/clean.ts, packages/orch/src/daemon/server/handlers/close.ts, packages/orch/src/daemon/server/handlers/command-lock.ts, packages/orch/src/daemon/server/handlers/drive.ts, packages/orch/src/daemon/server/handlers/fleet.ts, packages/orch/src/daemon/server/handlers/grant-linked.ts, packages/orch/src/daemon/server/handlers/grant-signer.ts, packages/orch/src/daemon/server/handlers/grant.ts, packages/orch/src/daemon/server/handlers/harness.ts, packages/orch/src/daemon/server/handlers/host-add.ts, packages/orch/src/daemon/server/handlers/host.ts, packages/orch/src/daemon/server/handlers/lease.ts, packages/orch/src/daemon/server/handlers/lifecycle.ts, packages/orch/src/daemon/server/handlers/machine.ts, packages/orch/src/daemon/server/handlers/owned.ts, packages/orch/src/daemon/server/handlers/peer.ts, packages/orch/src/daemon/server/handlers/queue.ts, packages/orch/src/daemon/server/handlers/resolve.ts, packages/orch/src/daemon/server/handlers/review.ts, packages/orch/src/daemon/server/handlers/self.ts, packages/orch/src/daemon/server/handlers/settings.ts, packages/orch/src/daemon/server/handlers/space.ts, packages/orch/src/daemon/server/handlers/status.ts, packages/orch/src/daemon/server/handlers/streams.ts, packages/orch/src/daemon/server/handlers/tool-gate.ts, packages/orch/src/daemon/server/handlers/wait.ts, packages/orch/src/daemon/server/setup.ts, packages/orch/src/daemon/server/spawn/admission.ts, packages/orch/src/daemon/server/spawn/index.ts, packages/orch/src/daemon/server/spawn/models.ts, packages/orch/src/daemon/server/tabs.ts, packages/orch/src/daemon/server/update.ts, packages/orch/src/policy/scope.ts, packages/orch/src/policy/spawner.ts, packages/orch/src/settings/shell/state.ts, packages/orch/src/setup/composition.ts, packages/orch/src/types/agent.ts, packages/orch/src/types/command.ts, packages/orch/src/types/daemon.ts, packages/orch/test/bridge-command-gate.test.ts, packages/orch/test/claude-mod-daemon.test.ts, packages/orch/test/claude-mod.test.ts, packages/orch/test/command-lock.test.ts, packages/orch/test/commands-whoami.test.ts, packages/orch/test/council-scores-render.test.ts, packages/orch/test/held-read.test.ts, packages/orch/test/helpers/daemon-client.ts, packages/orch/test/helpers/rpc-handlers.ts, packages/orch/test/peer-identity.test.ts, packages/orch/test/spawn-policy.test.ts
RESULTS_BY_METHOD | 1239 | refs: RPC_RESULTS, RpcMethod, ResultOf | used by: 
daemonResult | 1242 | refs: RpcMethod, ResultOf, RESULTS_BY_METHOD | used by: packages/orch/src/agent/daemon-client.ts, packages/orch/src/commands/attach.ts, packages/orch/src/daemon/client/rpc.ts, packages/orch/src/daemon/client/socket.ts, packages/orch/src/hosts/link.ts
isRpcMethod | 1253 | refs: RPC_PARAMS, RpcMethod | used by: packages/orch/src/protocol/codec.ts, packages/orch/test/one-spelling-per-fact.test.ts, packages/orch/scripts/protocol/export.ts
GovernedMethod | 1257 | refs:  | used by: packages/orch/src/commands/daemon.ts, packages/orch/src/daemon/server/governance.ts
IdentityMethod | 1264 | refs:  | used by: packages/orch/src/daemon/server/rpc.ts, packages/orch/src/types/daemon.ts
HOST_ID | 9 | refs:  | used by: packages/orch/src/daemon/client/protocol.ts
HOST_IDENTITY | 12 | refs: HOST_ID | used by: packages/orch/src/daemon/client/protocol.ts, packages/orch/src/protocol/notify.ts, packages/orch/src/types/host.ts
AGENT_ENVIRONMENT | 16 | refs: HOST_IDENTITY | used by: packages/orch/src/types/store.ts
AGENT_HOLDER | 28 | refs:  | used by: packages/orch/src/types/store.ts
AGENT_TUNING | 33 | refs:  | used by: packages/orch/src/types/store.ts
AGENT_STATUS_ROW | 38 | refs:  | used by: packages/orch/src/daemon/client/protocol.ts, packages/orch/src/store/status-rows.ts
PRESENCE_ENTRY | 68 | refs: AGENT_STATUS_ROW | used by: packages/orch/src/daemon/client/protocol.ts, packages/orch/src/types/presence.ts
AGENT_VIEW | 75 | refs: AGENT_ENVIRONMENT, AGENT_HOLDER, AGENT_TUNING | used by: packages/orch/src/daemon/client/protocol.ts, packages/orch/src/types/store.ts
ENTITY | 92 | refs: HOST_IDENTITY, PRESENCE_ENTRY | used by: packages/orch/src/daemon/client/protocol.ts, packages/orch/src/types/core.ts
RUN_RECORD | 110 | refs:  | used by: packages/orch/src/daemon/client/protocol.ts, packages/orch/src/types/store.ts
