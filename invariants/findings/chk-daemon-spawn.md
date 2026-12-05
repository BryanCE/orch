## I-inv-daemon-spawn-1 A spawn request must carry a caller credential.
Verdict: confirmed
Why: `spawner` throws on undefined before calling `callerSelf` (packages/orch/src/daemon/server/spawn/index.ts:60).
Model: absent → refuse; credential → resolve `CallerSelf`.
Pure function: none

## I-inv-daemon-spawn-2 Spawn depth and pack capacity are refused before backend resolution or placement.
Verdict: confirmed
Why: `spawnAgents` obtains live views and calls `assertSpawnPolicy` before `plexerRequest`, `planSpawn`, and `spawnPartition` (packages/orch/src/daemon/server/spawn/index.ts:351-369). Refusal throws before launch.
Pure function: packages/orch/src/daemon/server/spawn/admission.ts:spawnPolicyError

## I-inv-daemon-spawn-3 Spawn policy refuses at maximum depth and when requested members exceed the pack cap.
Verdict: confirmed
Why: The depth comparison precedes pack membership/cap comparison; otherwise returns null (packages/orch/src/daemon/server/spawn/admission.ts:79-88).
Model: depth >= max_depth → refuse; otherwise live + requested > max_agents_per_pack → refuse; otherwise → allow.
Pure function: packages/orch/src/daemon/server/spawn/admission.ts:spawnPolicyError

## I-inv-daemon-spawn-4 Tab capacity refuses only when occupied plus requested exceeds the configured tab cap.
Verdict: confirmed
Why: `assertTabCapacity` returns at `<= cap` and throws otherwise (packages/orch/src/daemon/server/spawn/admission.ts:106-109).
Model: occupied + requested <= cap → allow; occupied + requested > cap → refuse.
Pure function: none

## I-inv-daemon-spawn-5 An explicit space is checked against its configured cap; an unspecified space has no space-cap check.
Verdict: confirmed
Why: Null space returns immediately; a non-null space throws only if a configured cap is exceeded (packages/orch/src/daemon/server/spawn/admission.ts:114-126).
Model: null → allow; non-null and cap absent → allow; non-null and live + requested <= cap → allow; non-null and live + requested > cap → refuse.
Pure function: none

## I-inv-daemon-spawn-6 Host total and memory limits are enforced by the orchd on the host where agents run.
Verdict: confirmed
Why: Local admission checks memory and total; a peer-requested launch invokes `assertHostAdmits` on the receiving host (packages/orch/src/daemon/server/spawn/admission.ts:137-167; packages/orch/src/daemon/server/handlers/lifecycle.ts:99-101).
Pure function: none

## I-inv-daemon-spawn-7 A read-only launch is refused unless the adapter declares a read-only role.
Verdict: confirmed
Why: Null requests or a non-null adapter role pass; remaining case refuses (packages/orch/src/daemon/server/launch-policy.ts:31-35).
Model: request null → allow; adapter role non-null → allow; request non-null and adapter role null → refuse.
Pure function: none

## I-inv-daemon-spawn-8 A selected spawn form must be supported by the adapter and offered by a backend.
Verdict: confirmed
Why: `selectSpawnForm` checks support, selected backend offer, then held-backend offer; absent selection resolves a native backend form or refuses (packages/orch/src/daemon/server/spawn/plan.ts:78-94).
Model: no selection + native form exists → native; no selection + none → refuse; selected form unsupported by adapter → refuse; supported and backend offers → selected/backend; supported and held backend offers → selected/held backend; otherwise → refuse.
Pure function: packages/orch/src/daemon/server/spawn/plan.ts:selectSpawnForm

## I-inv-daemon-spawn-9 Spawned agents have one minted launch key, passed in the launch environment and recorded as the agent key.
Verdict: confirmed
Why: Placement chooses provided key or mints one, builds env using that key, and passes that key to registration (packages/orch/src/daemon/server/spawn/placement.ts:176-184).
Pure function: none

## I-inv-daemon-spawn-10 A held PTY key cannot be started twice concurrently or while already held.
Verdict: confirmed
Why: Both `entries` and `starting` are checked; `starting` is removed in `finally` when provider spawn settles (packages/orch/src/daemon/server/held.ts:33-42).
Model: absent → add to starting and attempt provider spawn; present in either → refuse; provider spawn settles → remove from starting; successful spawn → held entry.
Pure function: none

## I-inv-daemon-spawn-11 A session driver exists only for orchd-owned forms with a declared form driver.
Verdict: confirmed
Why: `sessionDriver` checks session ownership then dispatches through the complete `DRIVERS` record (packages/orch/src/daemon/server/session-agents.ts:25-37).
Model: owner not orchd → null; orchd+tui → null; orchd+oneshot → null; orchd+acp with role → driver, without → null; orchd+server with role → driver, without → null.
Pure function: packages/orch/src/daemon/server/session-agents.ts:sessionDriver

## I-inv-daemon-spawn-12 A restart form switch requires a recorded session, backend support, and shared sessions.
Verdict: confirmed
Why: `planSwitch` rejects missing target role, absent backend offer, missing session id, and non-sharing binding (packages/orch/src/daemon/server/handlers/restart-form.ts:109-125).
Model: target null → refuse; backend does not offer → refuse; no session id → refuse; sessions not shared → refuse; all conditions pass → plan switch.
Pure function: none
