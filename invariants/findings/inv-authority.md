## I-authority-1 A human caller may close any agent; an agent caller may close only itself, a provenance descendant, or an agent held by open lease.
Statement: `callerAuthority` maps `operator` to `{ kind: "human" }`, other callers with identity to `{ kind: "agent", agentId }`, and callers without identity to `null`; `refuseClose` permits human or `ownsAgent` and otherwise refuses.
Kind: decision
Enforced at: packages/orch/src/policy/close-authority.ts:11, packages/orch/src/policy/close-authority.ts:30
Relied on at: packages/orch/src/entities/close-targets.ts
Tested by: packages/orch/test/close-authority.test.ts
Strength: enforced
Domain: CallerKind: operator, agent, session, null; CloseAuthority: human, agent
Model: operator → human; non-operator with identity → agent; non-operator without identity → null. Human → allow. Agent → allow iff ownsAgent, otherwise refuse.

## I-authority-2 Ownership is self, provenance descent at any depth, or an open lease held by the owner.
Statement: `ownsAgent(orchDir, ownerId, agentId)` is true iff IDs match, `agentId` is a provenance descendant of `ownerId`, or `ownerId` holds an open lease on `agentId`.
Kind: decision
Enforced at: packages/orch/src/policy/close-authority.ts:15
Relied on at: packages/orch/src/policy/close-authority.ts:30, packages/orch/src/policy/close-authority.ts:37
Tested by: packages/orch/test/close-authority.test.ts
Strength: enforced
Domain: owner/agent identity keys; open lease present or absent
Model: same id → true; descendant → true; open lease held → true; otherwise → false.

## I-authority-3 `close --all` sweeps only owned agents and never the caller itself.
Statement: `sweeps` is true iff `callerId !== agentId` and `ownsAgent` is true.
Kind: decision
Enforced at: packages/orch/src/policy/close-authority.ts:20
Relied on at: packages/orch/src/entities/close-targets.ts
Tested by: packages/orch/test/close-authority.test.ts
Strength: enforced
Domain: caller/agent identity keys
Model: same id → false; different ids and owned → true; different ids and not owned → false.

## I-authority-4 A spawned agent identity comes from its launch credential; session identity resolves from its session token; otherwise identity resolves from process registration or enclosing agent.
Statement: `selfIdentityOf` returns the launch id directly when present; otherwise resolves session token, then process id, then (only with no session marker) enclosing agent; unresolved credentials return null.
Kind: decision
Enforced at: packages/orch/src/identity/self.ts:20
Relied on at: packages/orch/src/policy/caller.ts:17, packages/orch/src/daemon/server/governance.ts:24
Tested by: none
Strength: enforced
Domain: launch credential present/absent; session token present/absent; process row present/absent; enclosing agent present/absent
Model: launch present → launch id; else session token resolving → row id; token unresolved → null; else process row → row id; else no session and enclosing agent → enclosing id; otherwise null.

## I-authority-5 A caller is an agent only when its launch id has a claimed row with the matching non-null session token; a marker/credential without that match classifies as session.
Statement: `callerKindOf` classifies valid claimed launch/session pairing as `agent`; if either session or launch credential exists without that pairing it returns `session`; otherwise the registered self row kind or `operator`.
Kind: decision
Enforced at: packages/orch/src/policy/caller.ts:10
Relied on at: packages/orch/src/policy/close-authority.ts:11, packages/orch/src/daemon/server/governance.ts:16
Tested by: none
Strength: enforced
Domain: launch id null/non-null; session null/non-null; claimedAt null/non-null; row/session token null/non-null and equal/unequal; self row kind
Model: valid claimed launch + equal non-null token → agent; otherwise launch or session marker present → session; no markers → registered self row kind, or operator if absent.

## I-authority-6 Governance actor fields are server-stamped from caller credentials; client-supplied actor fields are deleted.
Statement: `stampGovernance` deletes incoming `actor`, `actorSpace`, and `actorIsOperator`, then stamps identity and space resolved by orchd; `steal` and `crossSpace` are rejected unless caller kind is operator.
Kind: structural
Enforced at: packages/orch/src/daemon/server/governance.ts:15
Relied on at: packages/orch/src/daemon/server/governance.ts:32
Tested by: none
Strength: enforced

## I-authority-7 An orphan must have a non-null spawner and no live lease holder; roots are never orphans.
Statement: `isOrphan` returns false for `spawnedBy === null`, and otherwise true when there is no current lease or the lease's orch process is not live.
Kind: decision
Enforced at: packages/orch/src/policy/orphan.ts:9
Relied on at: packages/orch/src/policy/orphan.ts:16
Tested by: none
Strength: enforced
Domain: spawnedBy null/non-null; lease absent/present; holder process live/dead
Model: no spawner → false; spawner and no lease → true; spawner and live holder → false; spawner and non-live holder → true.

## Questions
- The authority rule specifies named `adopt --steal` and `--all` behavior; handler/CLI implementations need further inspection to establish the complete command decision tables.
