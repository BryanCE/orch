# ST1 — resolved settings

## Sections

| section | hand | generated |
|---|---|---|
| runtime | `orchd.OrchRuntime`, 1 field | absent |
| enabled | `OrchSettingsEnabled`, 2 fields | absent |
| defaults | `OrchSettingsDefaults`, 8 fields | inline struct, 5 fields |
| fleet | `OrchSettingsFleet`, 8 fields | inline struct, 6 fields |
| mail | `OrchSettingsMail`, 3 fields | inline struct, 3 fields |
| models | `OrchSettingsModels`, 2 fields | absent |
| workers | `OrchSettingsWorkers`, 6 fields | inline struct, 4 fields |
| orchs | `OrchSettingsOrchs`, 1 field | inline struct, 1 field |
| agents | `OrchSettingsAgents`, 2 fields | inline struct, 2 fields |
| queue | `OrchSettingsQueue`, 2 fields | inline struct, 2 fields |
| retention | `OrchSettingsRetention`, 9 fields | inline struct, 9 fields |
| lock | `OrchSettingsLock`, 3 fields | inline struct, 3 fields |
| questions | `OrchSettingsQuestions`, 2 fields | inline struct, 2 fields |
| monitor | `OrchSettingsMonitor`, 2 fields | inline struct, 2 fields |
| monitor_tool | `OrchSettingsMonitorTool`, 3 fields | inline struct, 3 fields |
| logging | `OrchSettingsLogging`, 4 fields | inline struct, 4 fields |
| timeouts | `OrchSettingsTimeouts`, 15 fields | inline struct, 15 fields |
| servers | `OrchSettingsServers`, 4 fields | inline struct, 4 fields |
| notify | `[]NotifyEntry`, 1 field | absent |
| notification | `NotificationSettings`, 2 fields | inline struct, 2 fields |
| locked_commands | `OrchSettingsCommandPolicy`, 2 fields | `TunedCommandRule`, 2 fields |
| gated_commands | `[]string`, 1 field | `[]string`, 1 field |
| denied_commands | `OrchSettingsCommandPolicy`, 2 fields | `TunedCommandRule`, 2 fields |
| settings_file | `OrchSettingsSettingsFile`, 1 field | inline struct, 1 field |
| project | `OrchSettingsProject`, 1 field | inline struct, 1 field |
| hosts | `map[string]HostSettings`, 1 field | absent |
| links | `OrchSettingsLinks`, 16 fields | inline struct, 16 fields |
| spaces | `map[string]string`, 1 field | absent |
| daemon | `OrchSettingsDaemon`, 14 fields | inline struct, 14 fields |
| pty | `OrchSettingsPty`, 4 fields | inline struct, 4 fields |
| attach | `OrchSettingsAttach`, 2 fields | inline struct, 2 fields |
| doctor | `OrchSettingsDoctor`, 1 field | inline struct, 1 field |
| grants | `GrantSettings`, 4 fields | inline struct, 4 fields |
| update | `UpdateSettings`, 6 fields | absent |
| tiling | `OrchSettingsTiling`, 1 field | inline struct, 1 field |
| worktrees | `WorktreeConfig`, 6 fields | inline struct, 6 fields |
| counts | `OrchSettingsCounts`, 2 fields | inline struct, 2 fields |
| council | `OrchSettingsCouncil`, 8 fields | inline struct, 8 fields |
| skills | `OrchSettingsSkills`, 3 fields | inline struct, 3 fields |

Hand section declarations are at `packages/orch-go/internal/types/settings.go:149-187` and their section types at `:188-381`; generated sections are `packages/orch-go/internal/orchd/orchd.gen.go:9608-10094`.

## Field differences

- `defaults.adapter` | only hand
- `defaults.backend` | only hand
- `defaults.models` | only hand
- `fleet.max_agents_total` | hand `MaxAgentsTotal *int64` | generated only hand (field absent in generated Fleet)
- `fleet.max_agents_per_space` | hand `MaxAgentsPerSpace map[string]int64` | generated only hand
- `fleet.max_agents_per_pack` | hand `MaxAgentsPerPack int64` | generated `MaxAgentsPerPack int64` (same)
- `workers.allow_tools` | only hand
- `workers.verify_commands` | only hand
- `workers.compact_at_tokens` | hand `CompactionTable` (`map[string]map[string]float64`) | generated `CompactAtTokens map[string]map[string]int64`
- `workers.inherit_mcp` | hand `InheritMCP bool` | generated `InheritMcp bool`
- `workers.inherit_skills` | hand `InheritSkills bool` | generated `InheritSkills bool` (same)
- `council.stop` | hand `Stop CouncilStopMode` | generated `Stop CouncilStopKind`
- `retention.ended_agents_days` | hand `EndedAgentsDays *float64` | generated `EndedAgentsDays *int64`
- `retention.ended_agent_rows_ms` | hand `EndedAgentRowsMS int64` | generated `EndedAgentRowsMs int64`
- `retention.sweep_interval_ms` | hand `SweepIntervalMS *int64` | generated `SweepIntervalMs int64`
- `timeouts.*` | names differ only by `MS`/`Ms`: hand `WaitMS`, `AdapterCommandMS`, `NotifyMS`, `SpawnAttachMS`, `SetupSmokeMS`, `SpawnAttachPollMS`, `LockWaitMS`, `ResetReadyMS`, `ResetPollMS`, `DaemonProbeMS`, `ACPProbeMS`, `ServerReadyMS`, `SessionCloseMS`, `AbortGapMS`, `MachineMS`; generated same names ending in `Ms` (and `AcpProbeMs`)
- `links.*` | names differ only by `MS`/`Ms` for `DeliverTimeout`, `PingInterval`, `ReceiptTTL`, `RequestTimeout`, `ResumeMaxAge`, `RetryAfterLoss`, `RetryResetAfter`, `RetryFloor`, `RetryCap`, `SilenceTimeout`; generated uses `Ms`/`Ttl` spellings. Types otherwise match.
- `daemon.*` | names differ only by `MS`/`Ms` for `BridgeReconnect`, `HarnessEventBatch`, `LivenessPoll`, `OutboxDrain`, `ReportTimeout`, `RequestTimeout`, `ReconnectBase`, `ReconnectCap`, `WorkTick`; generated uses `Ms`. Types otherwise match.
- `servers.idle_ms`, `servers.silence_ms`, `servers.reconnect_ms` | hand `IdleMS`, `SilenceMS`, `ReconnectMS`; generated `IdleMs`, `SilenceMs`, `ReconnectMs` (same types)
- `grants.challenge_ttl_ms`, `grants.call_timeout_ms`, `grants.approval_ttl_ms` | hand `ChallengeTTLMS`, `CallTimeoutMS`, `ApprovalTTLMS`; generated `ChallengeTtlMs`, `CallTimeoutMs`, `ApprovalTtlMs` (same types)
- `notification` | no field difference
- `defaults.thinking_by_harness` | same JSON field; hand map key is `AdapterId`, generated key `string`
- `defaults.forms`, `defaults.extensions`, `models.allowed`, `models.preferred`, and `council.models` | hand uses `AdapterId` map keys; generated uses `string` map keys
- `fleet.min_free_memory_mb` | hand `MinFreeMemoryMB int64` | generated `MinFreeMemoryMb int64`
- `doctor.unclaimed_after_ms` | hand `UnclaimedAfterMS int64` | generated `UnclaimedAfterMs int64`
- `update`, `runtime`, `enabled`, `models`, `notify`, `hosts`, `spaces` | only hand

Hand declarations: `packages/orch-go/internal/types/settings.go:149-381`; generated declarations: `packages/orch-go/internal/orchd/orchd.gen.go:9608-10094`.

## Uses and most-read field names

USES: 188 occurrences of `types.OrchSettings` in non-generated Go files.

Most frequent `Settings.<Section>.<Field>` reads found by grep (ties/remaining entries follow):
- `Defaults.ThinkingByHarness` — 3
- `Defaults.Thinking` — 2
- `Fleet.MaxDepth` — 3
- `Fleet.MaxAgentsPerTab` — 2
- `Timeouts.ServerReadyMS` — 2
- `Defaults.Models` — 1
- `Servers.BackfillMessages` — 1
- `Servers.IdleMS` — 1
- `Servers.ReconnectMS` — 1
- `Timeouts.SpawnAttachPollMS` — 1

## Other declarations in hand file without a TunedSettings counterpart

- Methods/constructors: none declared in this file.
- Non-settings types: `SettingKindName` and constants `:11-24`; `SettingsDefect` `:27`; `SettingsRepairKind` and constants `:37-42`; `SettingsRepair` `:45`; `RepairChoice` and constants `:50-55`; `RepairState` `:58`; `RepairActionType` and constants `:65-70`; `MoveDirection` and constants `:73-78`; `RepairAction` `:81`; aliases/values for `MailDelivery`, `UpdateChannel`, and `NotificationPosition` `:97-127`; `CompactionTable` `:133`; `GlobalSettings` and `GlobalSettingsFleet` `:384-415`; `SettingsWatchOptions` `:417`; `SettingsWatch` `:424`; `SettingSource` and constants `:428-433`; `RowSource` `:436`; `SettingKind` `:441`; `SettingField` `:450`; `EditorSetting` `:455`; `PendingWrite` `:461`; `BrowsingState` `:466`; `EditingState` `:473`; `EditorState` `:481`; `EditorAction` `:489`; `SettingSpec` `:497`.
