CAST | packages/orch/src/daemon/client/reach.ts:140 | `lines[index]!` | array access result type
CAST | packages/orch/src/daemon/server/tabs.ts:43 | `candidates[0]!` | non-empty candidate tuple
CAST | packages/orch/src/daemon/server/setup.ts:139 | `getBackend(id)!` | validated backend lookup result
CAST | packages/orch/src/daemon/server/doctor/runner.ts:71 | `adapterId!` | validated adapter id
CAST | packages/orch/src/daemon/server/doctor/runner.ts:72 | `backendId!` | validated backend id
CAST | packages/orch/src/daemon/server/spawn/index.ts:222 | `prepared[0]!` | non-empty prepared-agent tuple
CAST | packages/orch/src/daemon/server/spawn/index.ts:237 | `prepared[index]!` | checked indexed prepared-agent value
CAST | packages/orch/src/daemon/server/spawn/index.ts:316 | `prepared[0]!` | non-empty prepared-agent tuple
CAST | packages/orch/src/daemon/server/spawn/index.ts:329 | `prepared[0]!` | non-empty prepared-agent tuple
CAST | packages/orch/src/commands/lease.ts:104 | `reaped[0]!` | non-empty reaped-agent tuple
CAST | packages/orch/src/commands/models.ts:102 | `sections[0]!` | non-empty harness-section tuple
PRIM | packages/orch/src/daemon/server/agent-policy.ts:6 | `agentId: string` | AgentId, packages/orch/src/types/agent-place.ts:13
PRIM | packages/orch/src/daemon/server/project-settings.ts:12 | `agentId: string` | AgentId, packages/orch/src/types/agent-place.ts:13
PRIM | packages/orch/src/daemon/server/project-settings.ts:21 | `agentId: string` | AgentId, packages/orch/src/types/agent-place.ts:13
PRIM | packages/orch/src/daemon/server/project-settings.ts:26 | `agentId: string` | AgentId, packages/orch/src/types/agent-place.ts:13
PRIM | packages/orch/src/daemon/server/peer-orchs.ts:25 | `id: string` | AgentId, packages/orch/src/types/agent-place.ts:13
PRIM | packages/orch/src/daemon/server/session-agents.ts:65 | `key: string` | AgentId, packages/orch/src/types/agent-place.ts:13
PRIM | packages/orch/src/daemon/server/session-agents.ts:70 | `key: string` | AgentId, packages/orch/src/types/agent-place.ts:13
PRIM | packages/orch/src/daemon/server/session-agents.ts:75 | `key: string` | AgentId, packages/orch/src/types/agent-place.ts:13
PRIM | packages/orch/src/daemon/server/held.ts:53 | `key: string` | AgentId, packages/orch/src/types/agent-place.ts:13
PRIM | packages/orch/src/commands/spawn/up.ts:10 | `key: string` | AgentId, packages/orch/src/types/agent-place.ts:13
PRIM | packages/orch/src/commands/lifecycle/reset.ts:19 | `target: string` | AgentId, packages/orch/src/types/agent-place.ts:13
PRIM | packages/orch/src/commands/lifecycle/close.ts:98 | `target: string` | AgentId, packages/orch/src/types/agent-place.ts:13
PRIM | packages/orch/src/commands/agent-read.ts:13 | `key: string` | AgentId, packages/orch/src/types/agent-place.ts:13
Not checked: exhaustive switch review and full exported-signature scan for bare identifiers and millisecond values.