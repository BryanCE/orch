## I-authority-1 A human caller may close any agent; an agent caller may close only itself, a provenance descendant, or an agent held by open lease
Verdict: confirmed
Why: `callerAuthority` maps operator to human and other kinds with identity to agent; `refuseClose` allows human or `ownsAgent` (`packages/orch/src/policy/close-authority.ts:11,32`).
Model: operator → human; non-operator with identity → agent; non-operator without identity → null. Human → allow; agent → allow iff ownsAgent, otherwise refuse.
Pure function: `callerAuthority` (`packages/orch/src/policy/close-authority.ts`); `refuseClose` also depends on store inputs.

## I-authority-2 Ownership is self, provenance descent at any depth, or an open lease held by the owner
Verdict: confirmed
Why: `ownsAgent` is the disjunction of matching IDs, provenance ancestry, and `holdsLease` (`packages/orch/src/policy/close-authority.ts:17-21`).
Model: same id → true; descendant → true; owner holds lease → true; otherwise → false.
Pure function: none (`ownsAgent` depends on store/provenance lookups).

## I-authority-3 `close --all` sweeps only owned agents and never the caller itself
Verdict: confirmed
Why: `sweeps` requires different caller/agent IDs and `ownsAgent` (`packages/orch/src/policy/close-authority.ts:24-26`).
Model: same id → false; different ids and owned → true; different ids and not owned → false.
Pure function: none (`sweeps` depends on store/provenance lookups).

## I-authority-4 A spawned agent identity comes from its launch credential; session identity resolves from its session token; otherwise identity resolves from process registration or enclosing agent
Verdict: confirmed
Why: `selfIdentityOf` follows launch, truthy session-token lookup, process lookup, then enclosing-agent fallback only when there is no session marker (`packages/orch/src/identity/self.ts:20-42`).
Model: launch present → launch id; else truthy token resolving → row id; truthy token unresolved → null; else process row → row id; else no session marker and enclosing agent → enclosing id; otherwise null.
Pure function: none (`selfIdentityOf` consults process and store state).

## I-authority-5 A caller is an agent only when its launch id has a claimed row with the matching non-null session token; a marker/credential without that match classifies as session
Verdict: confirmed
Why: `callerKindOf` checks claimed row and equal non-null token before marker fallback (`packages/orch/src/policy/caller.ts:12-25`).
Model: launch + claimed row + equal non-null session tokens → agent; otherwise either launch or session marker → session; no markers → self row kind if present, otherwise operator.
Pure function: none (`callerKindOf` depends on store and process identity resolution).

## I-authority-6 Governance actor fields are server-stamped from caller credentials; client-supplied actor fields are deleted
Verdict: corrected
Why: When `caller` exists, `stampGovernance` rejects non-operator steal/crossSpace, deletes supplied actor fields, and stamps resolved values; without `caller`, it returns params untouched (`packages/orch/src/daemon/server/governance.ts:14-31`).
Corrected statement: For governed params with a caller credential, actor fields are deleted and replaced from orchd-resolved identity/space; steal and crossSpace are operator-only. Params without a credential pass through unchanged.
Pure function: none (`stampGovernance` depends on daemon/store identity state).

## I-authority-7 An orphan must have a non-null spawner and no live lease holder; roots are never orphans
Verdict: confirmed
Why: `isOrphan` returns false for null spawner; otherwise returns true when there is no current lease or its orch process is not live (`packages/orch/src/policy/orphan.ts:9-12`).
Model: no spawner → false; spawner and no lease → true; spawner and live holder → false; spawner and non-live holder → true.
Pure function: none (`isOrphan` depends on store/process liveness).

## Questions
- None.
