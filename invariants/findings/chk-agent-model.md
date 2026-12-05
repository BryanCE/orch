## I-agent-model-1 Agent identity is the minted `agents.id`; host, process, session token, and handle are separate facts.
Verdict: confirmed
Why: `agents.id` is the primary key; session token is a separate nullable column and host/process/handle are separate tables (`packages/orch/src/db/schema.ts:185-206,292-321`).
Model: none
Pure function: none

## I-agent-model-2 Every agent has one declared provenance kind: operator, session, or agent.
Verdict: confirmed
Why: `kind` is non-null and its SQL check admits exactly these values (`packages/orch/src/db/schema.ts:193,209`).
Model: none
Pure function: none

## I-agent-model-3 An agent cannot spawn itself, and a root agent has itself as root.
Verdict: confirmed
Why: Both conditions are enforced by table checks (`packages/orch/src/db/schema.ts:207-208`).
Model: none
Pure function: none

## I-agent-model-4 A session token identifies at most one agent.
Verdict: confirmed
Why: `one_agent_per_session` is a unique index; SQLite permits multiple nulls (`packages/orch/src/db/schema.ts:206`).
Model: none
Pure function: none

## I-agent-model-5 Agent origin is optional, immutable provenance, not a foreign-key reference to a remote agent.
Verdict: corrected
Why: The schema ensures at most one origin row per agent and only `agentId` is an FK; it does not enforce immutability, and `spawnerId` is a plain nullable text column (`packages/orch/src/db/schema.ts:240-244`).
Corrected statement: An agent may have at most one `agent_origins` row; `agentId` is its only foreign key, while `askedByHostId` and nullable `spawnerId` are not references. Immutability is not enforced by the schema.
Model: none
Pure function: none

## I-agent-model-6 Every agent has at most one open host/location interval; intervals are nonempty.
Verdict: confirmed
Why: Partial unique index and interval check enforce both properties (`packages/orch/src/db/schema.ts:292-303`).
Model: none
Pure function: none

## I-agent-model-7 Every agent has at most one open process interval; intervals are nonempty.
Verdict: confirmed
Why: Partial unique index and interval check enforce both properties (`packages/orch/src/db/schema.ts:306-316`).
Model: none
Pure function: none

## I-agent-model-8 An agent has at most one open lease, and a closed lease has a release reason iff it is closed.
Verdict: confirmed
Why: The partial unique index, paired-null check, interval check, self-lease check, and release-reason check enforce the statement and stated domain (`packages/orch/src/db/schema.ts:400-414`).
Domain: released, handoff, adopted, expired
Model: none
Pure function: none

## I-agent-model-9 An agent has at most one open form interval.
Verdict: corrected
Why: The index and interval check enforce open-row uniqueness and nonempty closed intervals, but `form` is unconstrained text; the purported form values are documentation only (`packages/orch/src/db/schema.ts:389-398`).
Corrected statement: `agent_forms` permits at most one row per `agentId` with `until IS NULL`; a closed interval requires `until > since`. The schema does not constrain form values.
Model: none
Pure function: none

## I-agent-model-10 Agent states are exactly the declared vocabulary; invalid input maps to `unknown`.
Verdict: confirmed
Why: `isAgentState` checks the declared state list and `agentStateFrom` falls back to `unknown` (`packages/orch/src/agent-state.ts:8-31`).
Domain: idle, working, waiting, blocked, asking, done, error, aborted, exited, unknown
Model: accepted state → itself; all other values → unknown.
Pure function: packages/orch/src/agent-state.ts:agentStateFrom

## I-agent-model-11 Only `done`, `error`, `aborted`, and `exited` end a run; only `working`, `waiting`, and `blocked` are inside a turn.
Verdict: confirmed
Why: The two sets and predicates encode exactly those memberships (`packages/orch/src/agent-state.ts:15-21`).
Domain: idle, working, waiting, blocked, asking, done, error, aborted, exited, unknown
Model: run-end: done=true, error=true, aborted=true, exited=true, idle=false, working=false, waiting=false, blocked=false, asking=false, unknown=false; turn: working=true, waiting=true, blocked=true, idle=false, asking=false, done=false, error=false, aborted=false, exited=false, unknown=false.
Pure function: packages/orch/src/agent-state.ts:isRunEndState, packages/orch/src/agent-state.ts:isTurnState
