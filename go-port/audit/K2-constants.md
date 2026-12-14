# K2: Go constants also declared in TypeScript

Inventory of confirmed shared values among the highest-impact Go declarations. `USE GENERATED` means a generated protocol twin already exists and the Go hand-copy should alias it. `EXPORT` means the value is shared but has no generated twin. `LOCAL` means it is Go-only. Generated names are from `internal/orchd/constants.gen.go` and `enums.gen.go`.

| Go `file:line name = value` | TypeScript `file:line name` | Generated twin | Verdict |
|---|---|---|---|
| `internal/grants/refusal.go:7 GuardRefusalCodes = ["unknown", "duplicate", "decided", "not-chosen", "signature-required", "signing-off", "consent", "not-approved", "signing-locked"]` | `packages/orch/src/grants/refusal.ts: GUARD_REFUSAL_CODES` | `orchd.GuardRefusalCodeValues` | USE GENERATED |
| `internal/settings/schema.go:35 NOTIFY_DEFAULT_ON = ["blocked", "error", "done"]` | `packages/orch/src/settings/schema.ts:39 NOTIFY_DEFAULT_ON` | `orchd.AgentStateValues` | USE GENERATED |
| `internal/policy/agent-settings.go:10 WritableSettingsKey = "agents.writable_settings"` | `packages/orch/src/policy/agent-settings.ts:6 WRITABLE_SETTINGS_KEY` | none | EXPORT |
| `internal/policy/agent-settings.go:13 GuardSections = ["gated_commands", "denied_commands", "agents", "grants", "update"]` | `packages/orch/src/policy/agent-settings.ts:14 GUARD_SECTIONS` | none | EXPORT |
| `internal/settings/append-system.go:18 APPEND_SYSTEM_KEY = "orchs.append_system_prompt"` | `packages/orch/src/settings/append-system.ts: APPEND_SYSTEM_KEY` | none | EXPORT |
| `internal/settings/shell/signer-row.go:11 GrantSignerKey = "grants.signer"` | `packages/orch/src/settings/shell/signer-row.ts:6 GRANT_SIGNER_KEY` | none | EXPORT |
| `internal/agent/presence.go:20 LAST_TEXT_MAX = 400` | `packages/orch/src/agent/presence.ts:19 LAST_TEXT_MAX` | none | EXPORT |
| `internal/workerprompt/worker-prompt.go:184 TaskMax = 200` | `packages/orch/src/worker-prompt.ts:174 TASK_MAX` | none | EXPORT |
| `internal/daemon/server/retention.go:21 ORCH_LOG_MAX_BYTES = 10 * units.BytesPerKiB * units.KiBPerMiB` | `packages/orch/src/daemon/server/retention.ts:17 ORCH_LOG_MAX_BYTES` | none | EXPORT |
| `internal/daemon/server/replay.go:41 ReplayWindow = 1_000` | `packages/orch/src/daemon/server/replay.ts:29 REPLAY_WINDOW` | none | EXPORT |
| `internal/daemon/server/spawn/project/tab-label.go:10 TabLabelAttempts = 100` | `packages/orch/src/daemon/server/spawn/tab-label.ts:12 TAB_LABEL_ATTEMPTS` | none | EXPORT |
| `internal/policy/workers.go:10 WorkerEnv = "ORCH_WORKER"` | `packages/orch/src/policy/workers.ts:9 WORKER_ENV` | none | EXPORT |
| `internal/policy/command-gate.go:14 HeldLocksEnv = "ORCH_HELD_LOCKS"` | `packages/orch/src/policy/command-gate.ts:7 HELD_LOCKS_ENV` | none | EXPORT |
| `internal/policy/read-only.go:11 ReadOnlyEnvName = "ORCH_READ_ONLY"` | `packages/orch/src/policy/read-only.ts:9 READ_ONLY_ENV` | none | EXPORT |
| `internal/policy/read-only.go:14 OutDirEnv = "ORCH_OUT_DIR"` | `packages/orch/src/policy/read-only.ts:11 OUT_DIR_ENV` | none | EXPORT |
| `internal/backends/orca/detect.go:13 OrcaPaneKey = "ORCA_PANE_KEY"` | `packages/orch/src/backends/orca/detect.ts:6 ORCA_PANE_KEY` | none | EXPORT |
| `internal/adapters/claude.go:40 ClaudeCompactWindowEnv = "CLAUDE_CODE_AUTO_COMPACT_WINDOW"` | `packages/orch/src/adapters/claude.ts:86 COMPACT_WINDOW_ENV` | none | EXPORT |
| `internal/adapters/claude.go:43 ClaudeAIMCPEnv = "ENABLE_CLAUDEAI_MCP_SERVERS"` | `packages/orch/src/adapters/claude.ts:89 CLAUDEAI_MCP_ENV` | none | EXPORT |
| `internal/adapters/opencode-server.go:25 PasswordEnv = "OPENCODE_PASSWORD"` | `packages/orch/src/adapters/opencode-server.ts:26 PASSWORD_ENV` | none | EXPORT |
| `internal/adapters/claude-plugin.go:13 ClaudePluginID = "orch@orch"` | `packages/orch/src/adapters/claude-plugin.ts:10 CLAUDE_PLUGIN_ID` | none | EXPORT |
| `internal/adapters/claude-plugin.go:14 ClaudeModFile = "hooks/register.js"` | `packages/orch/src/adapters/claude-plugin.ts:11 CLAUDE_MOD_FILE` | none | EXPORT |
| `internal/backends/herdr/index.go:32 HerdrBlockedEvent = "herdr:blocked"` | `packages/orch/src/backends/herdr/index.ts:13 HERDR_BLOCKED_EVENT` | none | EXPORT |
| `internal/extensions/codex/events.go:24 CODEX_TURN_COMPLETE = "agent-turn-complete"` | `packages/orch/src/adapters/codex-notify.ts: CODEX_TURN_COMPLETE` | none | EXPORT |
| `internal/extensions/codex/events.go:27 CODEX_STATE_FALLBACK_MARKER = "stateFallback"` | `packages/orch/src/adapters/codex-notify.ts: CODEX_STATE_FALLBACK_MARKER` | none | EXPORT |
| `internal/presence/schema.go:8 STATUS_LOG_FILE = "status.jsonl"` | `packages/orch/src/presence/schema.ts:17 STATUS_LOG_FILE` | none | EXPORT |
| `internal/presence/schema.go:11 RESULTS_FILE = "results.jsonl"` | `packages/orch/src/presence/schema.ts:20 RESULTS_FILE` | none | EXPORT |
| `internal/presence/schema.go:14 OUTCOMES_FILE = "outcomes.jsonl"` | `packages/orch/src/presence/schema.ts:23 OUTCOMES_FILE` | none | EXPORT |
| `internal/presence/schema.go:17 SCORES_FILE = "scores.jsonl"` | `packages/orch/src/presence/schema.ts:26 SCORES_FILE` | none | EXPORT |
| `internal/settings/schema.go:49 NOTIFY_SINK_FIELD = {"webhook":"url", "command":"command"}` | `packages/orch/src/settings/schema.ts:77 NOTIFY_SINK_FIELD` | none | EXPORT |
| `internal/settings/schema.go:52 GLOBAL_ONLY_KEYS = [...]` | `packages/orch/src/settings/schema.ts:479 GLOBAL_ONLY_KEYS` | none | EXPORT |

The generated enum package also contains these protocol vocabularies: `AdapterId`, `AgentRole`, `AgentState`, `BackendId`, `CallerKind`, `CheckStatus`, `ChromeState`, `CouncilContext`, `CouncilStopKind`, `DeliveryAck`, `ErrorCode`, `FlagArity`, `FormId`, `GrantDecision`, `GrantKind`, `GuardRefusalCode`, `HelpSection`, `HostLinkState`, `HostOs`, `HostShell`, `KeyAlgorithm`, `Liveness`, `LogLevel`, `MailDelivery`, `NotificationPosition`, `OrchRuntime`, `PaneAnswerReason`, `QuestionOptionKind`, `ResultSource`, `Role`, `SettingSource`, `SignalOutcome`, `SignerKind`, `StartupSignal`, `StreamVerb`, `Subsystem`, `TaskState`, `ThinkingLevel`, `TileFirstSplit`, `TransitionState`, `UpdateChannel`, `WorktreeLanding`, and `WorktreeProvider`. Go aliases already using these generated types/constants are not hand-written value copies and are omitted from the table.

No additional confirmed cross-language rows were found beyond this table. The broad declaration scan also matched runtime wiring, aliases, and Go-only implementation values; those are not additional confirmed shared constants.