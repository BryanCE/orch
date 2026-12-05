## I-inv-daemon-spawn-1 A spawn request must carry a caller credential.
Statement: `spawner` refuses `ParamsOf<"spawn">` when `caller` is undefined; otherwise identity is resolved by `callerSelf`.
Kind: decision
Enforced at: packages/orch/src/daemon/server/spawn/index.ts:60
Relied on at: packages/orch/src/daemon/server/spawn/index.ts:348
Tested by: none
Strength: enforced
Domain: caller absent | caller credential
Model: absent → refuse; credential → resolve `CallerSelf`.

## I-inv-daemon-spawn-2 Spawn depth and pack capacity are refused before backend resolution or placement.
Statement: `spawnAgents` checks `assertSpawnPolicy` against live views/presence before `plexerRequest`, `planSpawn`, or partition execution; refusal returns no launched fleet.
Kind: structural
Enforced at: packages/orch/src/daemon/server/spawn/index.ts:348, packages/orch/src/daemon/server/spawn/admission.ts:91
Relied on at: packages/orch/src/daemon/server/spawn/index.ts:364
Tested by: none
Strength: enforced

## I-inv-daemon-spawn-3 Spawn policy refuses at maximum depth and when requested members exceed the pack cap.
Statement: `spawnPolicyError` refuses when `depth >= fleet.max_depth` or `live + requested > fleet.max_agents_per_pack`; otherwise it returns no refusal.
Kind: decision
Enforced at: packages/orch/src/daemon/server/spawn/admission.ts:64
Relied on at: packages/orch/src/daemon/server/spawn/admission.ts:91
Tested by: none
Strength: enforced
Domain: depth, live pack members, requested count, `fleet.max_depth`, `fleet.max_agents_per_pack`
Model: depth >= max_depth → refuse; otherwise live + requested > max_agents_per_pack → refuse; otherwise → allow.

## I-inv-daemon-spawn-4 Tab capacity refuses only when occupied plus requested exceeds the configured tab cap.
Statement: `assertTabCapacity` allows `occupied + requested <= fleet.max_agents_per_tab`, refusing otherwise.
Kind: decision
Enforced at: packages/orch/src/daemon/server/spawn/admission.ts:106
Relied on at: packages/orch/src/daemon/server/spawn/index.ts:283
Tested by: none
Strength: enforced
Domain: `occupied`, `requested`, `fleet.max_agents_per_tab`
Model: occupied + requested <= cap → allow; occupied + requested > cap → refuse.

## I-inv-daemon-spawn-5 An explicit space is checked against its configured cap; an unspecified space has no space-cap check.
Statement: `assertSpaceCapacity` returns immediately for `space === null`; for a configured cap it refuses when `spaceLive + requested > spaceCap`.
Kind: decision
Enforced at: packages/orch/src/daemon/server/spawn/admission.ts:114
Relied on at: packages/orch/src/daemon/server/spawn/admission.ts:151
Tested by: none
Strength: enforced
Domain: space null | configured cap absent | configured cap present
Model: null → allow; non-null and cap absent → allow; non-null and live + requested <= cap → allow; non-null and live + requested > cap → refuse.

## I-inv-daemon-spawn-6 Host total and memory limits are enforced by the orchd on the host where agents run.
Statement: local spawn checks host memory and total; remote `spawn-headless` checks the receiving host's capacity when called as a peer.
Kind: structural
Enforced at: packages/orch/src/daemon/server/spawn/admission.ts:165, packages/orch/src/daemon/server/handlers/lifecycle.ts:60
Relied on at: packages/orch/src/daemon/server/handlers/lifecycle.ts:155
Tested by: none
Strength: enforced

## I-inv-daemon-spawn-7 A read-only launch is refused unless the adapter declares a read-only role.
Statement: `requireReadOnlyAble` allows null read-only requests or adapters with `readOnly !== null`; otherwise it refuses.
Kind: decision
Enforced at: packages/orch/src/daemon/server/launch-policy.ts:31
Relied on at: packages/orch/src/daemon/server/launch-policy.ts:39, packages/orch/src/daemon/server/spawn/plan.ts:103
Tested by: none
Strength: enforced
Domain: read-only request null | non-null; adapter `readOnly` null | non-null
Model: request null → allow; adapter role non-null → allow; request non-null and adapter role null → refuse.

## I-inv-daemon-spawn-8 A selected spawn form must be supported by the adapter and offered by a backend.
Statement: `selectSpawnForm` refuses unsupported adapter forms and refuses when neither selected backend nor `heldBackend` offers the form; absent selection uses a backend-native form or refuses.
Kind: decision
Enforced at: packages/orch/src/daemon/server/spawn/plan.ts:78
Relied on at: packages/orch/src/daemon/server/spawn/plan.ts:103
Tested by: none
Strength: enforced
Domain: `tui`, `oneshot`, `acp`, `server`; selected form absent/present; backend offers selected form | held backend offers selected form | neither
Model: no selection + native form exists → native; no selection + none → refuse; selected form unsupported by adapter → refuse; supported and backend offers → selected/backend; supported and held backend offers → selected/held backend; otherwise → refuse.

## I-inv-daemon-spawn-9 Spawned agents have one minted launch key, passed in the launch environment and recorded as the agent key.
Statement: `spawnOneIntoTab` chooses `spec.key ?? mintAgentId()`, builds `spawnEnv` with that key, launches, then registers the same key.
Kind: structural
Enforced at: packages/orch/src/daemon/server/placement.ts:154, packages/orch/src/daemon/server/placement.ts:176
Relied on at: packages/orch/src/daemon/server/placement.ts:184
Tested by: none
Strength: enforced

## I-inv-daemon-spawn-10 A held PTY key cannot be started twice concurrently or while already held.
Statement: `PtyHold.start` refuses when `entries` or `starting` contains the key and clears `starting` after provider spawn settles.
Kind: state-machine
Enforced at: packages/orch/src/daemon/server/held.ts:33
Relied on at: packages/orch/src/daemon/server/held.ts:42
Tested by: none
Strength: enforced
Domain: key absent from both sets | key present in `entries` | key present in `starting`
Model: absent → add to starting and attempt provider spawn; present in either → refuse; provider spawn settles → remove from starting; successful spawn → held entry.

## I-inv-daemon-spawn-11 A session driver exists only for orchd-owned forms with a declared form driver.
Statement: `sessionDriver` returns null unless `FORM_SESSION_OWNER[form] === "orchd"`; for `acp` and `server` it also requires the adapter role, while `tui` and `oneshot` return null.
Kind: decision
Enforced at: packages/orch/src/daemon/server/session-agents.ts:34
Relied on at: packages/orch/src/daemon/server/session-agents.ts:43
Tested by: none
Strength: enforced
Domain: `tui`, `oneshot`, `acp`, `server`; session owner `orchd` | other; declared driver present | absent
Model: owner not orchd → null; orchd+tui → null; orchd+oneshot → null; orchd+acp with role → driver, without → null; orchd+server with role → driver, without → null.

## I-inv-daemon-spawn-12 A restart form switch requires a recorded session, backend support, and shared sessions.
Statement: `planSwitch` refuses missing target role, unsupported backend form, missing session id, or a binding without `sharesSessions === true`.
Kind: decision
Enforced at: packages/orch/src/daemon/server/handlers/restart-form.ts:109
Relied on at: packages/orch/src/daemon/server/handlers/restart-form.ts:139
Tested by: none
Strength: enforced
Domain: target role null | present; backend offers form | does not; session id null | present; `sharesSessions` true | other
Model: target null → refuse; backend does not offer → refuse; no session id → refuse; sessions not shared → refuse; all conditions pass → plan switch.

## Questions
- Which test files directly exercise these invariants was not established from the scoped source reads.
