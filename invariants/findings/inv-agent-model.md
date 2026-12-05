## I-agent-model-1 Agent identity is the minted `agents.id`; host, process, session token, and handle are separate facts.
Statement: `agents.id` is the primary key; `sessionToken` is a nullable unique pointer, not the identity.
Kind: data
Enforced at: packages/orch/src/db/schema.ts:185, packages/orch/src/db/schema.ts:206
Relied on at: packages/orch/src/identity/self.ts:19
Tested by: agent-key-is-minted-id.test.ts, agent-model-unwelded.test.ts
Strength: enforced

## I-agent-model-2 Every agent has one declared provenance kind: operator, session, or agent.
Statement: `agents.kind` is constrained to `operator`, `session`, or `agent`.
Kind: data
Enforced at: packages/orch/src/db/schema.ts:209
Relied on at: packages/orch/src/identity/self.ts:17
Tested by: agent-origin.test.ts
Strength: enforced
Domain: operator, session, agent

## I-agent-model-3 An agent cannot spawn itself, and a root agent has itself as root.
Statement: non-null `spawnedBy` differs from `id`; when `spawnedBy` is null, `rootAgentId` equals `id`.
Kind: data
Enforced at: packages/orch/src/db/schema.ts:207-208
Relied on at: packages/orch/src/entities/resolve.ts
Tested by: agent-origin.test.ts
Strength: enforced

## I-agent-model-4 A session token identifies at most one agent.
Statement: non-null `agents.sessionToken` values are unique.
Kind: data
Enforced at: packages/orch/src/db/schema.ts:206
Relied on at: packages/orch/src/identity/self.ts:22
Tested by: agent-key-is-minted-id.test.ts
Strength: enforced

## I-agent-model-5 Agent origin is optional, immutable provenance, not a foreign-key reference to a remote agent.
Statement: at most one `agent_origins` row belongs to an agent; it records `askedByHostId` and nullable `spawnerId`, with only the local `agentId` referencing `agents`.
Kind: data
Enforced at: packages/orch/src/db/schema.ts:240
Relied on at: packages/orch/src/entities/resolve.ts
Tested by: agent-origin.test.ts
Strength: enforced

## I-agent-model-6 Every agent has at most one open host/location interval; intervals are nonempty.
Statement: `agent_hosts` permits at most one row per `agentId` with `until IS NULL`; a closed interval requires `until > since`.
Kind: data
Enforced at: packages/orch/src/db/schema.ts:292-303
Relied on at: packages/orch/src/process-place.ts:48
Tested by: store-agent-rows.test.ts, agent-model-unwelded.test.ts
Strength: enforced

## I-agent-model-7 Every agent has at most one open process interval; intervals are nonempty.
Statement: `agent_processes` permits at most one row per `agentId` with `until IS NULL`; a closed interval requires `until > since`.
Kind: data
Enforced at: packages/orch/src/db/schema.ts:306-316
Relied on at: packages/orch/src/process-place.ts:99
Tested by: store-agent-rows.test.ts
Strength: enforced

## I-agent-model-8 An agent has at most one open lease, and a closed lease has a release reason iff it is closed.
Statement: `agent_leases` permits at most one open row per `agentId`; `until` and `releaseReason` are both null or both non-null, intervals are nonempty, and `orchId` differs from `agentId`.
Kind: data
Enforced at: packages/orch/src/db/schema.ts:400-414
Relied on at: packages/orch/src/agent/drive-state.ts:46
Tested by: claim-agent.test.ts, unleased-agents.test.ts
Strength: enforced
Domain: releaseReason: released, handoff, adopted, expired

## I-agent-model-9 An agent has at most one open form interval.
Statement: `agent_forms` permits at most one row per `agentId` with `until IS NULL`; a closed interval requires `until > since`.
Kind: data
Enforced at: packages/orch/src/db/schema.ts:389-398
Relied on at: packages/orch/src/entities/resolve.ts
Tested by: agent-model-unwelded.test.ts, acp-agents.test.ts
Strength: enforced
Domain: documented form values: tui, oneshot, acp

## I-agent-model-10 Agent states are exactly the declared vocabulary; invalid input maps to `unknown`.
Statement: `isAgentState` accepts only `idle`, `working`, `waiting`, `blocked`, `asking`, `done`, `error`, `aborted`, `exited`, `unknown`; `agentStateFrom` returns `unknown` for every other value.
Kind: decision
Enforced at: packages/orch/src/agent-state.ts:8-31
Relied on at: packages/orch/src/agent/drive-state.ts:75
Tested by: agent-view.test.ts
Strength: enforced
Domain: idle, working, waiting, blocked, asking, done, error, aborted, exited, unknown
Model: accepted state → itself; all other values → unknown.

## I-agent-model-11 Only `done`, `error`, `aborted`, and `exited` end a run; only `working`, `waiting`, and `blocked` are inside a turn.
Statement: `isRunEndState` and `isTurnState` recognize only their respective sets.
Kind: decision
Enforced at: packages/orch/src/agent-state.ts:15-21
Relied on at: packages/orch/src/agent/drive-state.ts:75
Tested by: agent-view.test.ts
Strength: enforced
Domain: run-end: done, error, aborted, exited; turn: working, waiting, blocked
Model: run-end: done=true, error=true, aborted=true, exited=true, idle=false, working=false, waiting=false, blocked=false, asking=false, unknown=false; turn: working=true, waiting=true, blocked=true, idle=false, asking=false, done=false, error=false, aborted=false, exited=false, unknown=false.

## Questions
- None.
