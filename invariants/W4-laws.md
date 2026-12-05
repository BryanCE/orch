# W4: one topic of Bend laws per agent

Paths are relative to /home/bryan/orch/packages/orch.

## Before you start
0. Commands. Bryan approved, in this session, running the laws gate's own steps: the ones
   `bun check` runs through its `laws` script. You may run exactly these, and nothing else
   beyond what CLAUDE.md already allows:
   `bun scripts/laws/facts.ts <t>`, `bend laws/<T>Proof.bend`, `bend laws/<T>Proof.bend --verdict`,
   `bend base`, `bend base <Name>`.
1. Read /home/bryan/orch/invariants/bend-guide.md (the output of `bend guide`), all of it. Bend is a dependently typed language with laws and
   proofs. The laws here are real proofs, checked with `--verdict` by a kernel proven in Lean.
2. Read the template topic, end to end: laws/Tasks.bend (the model), laws/TasksLaws.bend (the
   laws), laws/TasksProof.bend (the proofs), scripts/laws/topics/tasks.ts (the extractor that
   runs orch's real `task_states` view over every input and writes laws/TasksFacts.bend), and
   scripts/laws/bend.ts (helpers). Your topic copies that shape exactly.

## Files you own
Exactly four, named in your section: laws/<T>.bend, laws/<T>Laws.bend, laws/<T>Proof.bend,
scripts/laws/topics/<t>.ts. Never edit any other file: not LAWS.bend, PROOF.bend, facts.ts,
bend.ts, source.ts, the Tasks files, nor anything under src/ or test/. A helper bend.ts lacks
goes in your own topic file. The lead adds your topic to LAWS.bend and PROOF.bend.

## The shape
- Model (laws/<T>.bend): the decision as Bend data types and defs, read from the code your
  section names. Prefix every constructor with the topic (`GrantSpent{}`, not `Spent{}`):
  constructor names are global across every file. A `Row` type holds one input plus the output
  the code gave. `disagreements(rows) -> List<String>` lists each row where code and model
  differ, naming the input and both answers. `inputs(rows)` and `domain()` list inputs as lines
  in the same order, so a law can say the extractor covered every input.
- Facts (scripts/laws/topics/<t>.ts): export `facts(): FactsFile` (from ../bend.ts). Run orch's
  own function or view over EVERY input in the domain and emit the rows. A store-backed topic
  works like tasks.ts: a fresh `mkdtemp` orch dir, orch's own row writers from src/store/, the
  read the code itself uses, then `closeAllStores()` and `rmSync` in a `finally`. Raw SQL only
  where your section says so. Never start a process, never touch ~/.orch or $ORCH_DIR, never
  run git, never open a pane. Rules 13 and 16 of /home/bryan/orch/CLAUDE.md hold: no `as`, no
  `any`, no duplicated helper. Importing a typed factory from test/helpers/ is fine.
- Laws (laws/<T>Laws.bend): first `<t>_cover_domain` and `<t>_match_model`, as in TasksLaws.
  Then every property your section lists, each a `law` over the model with `for` binders,
  proven in laws/<T>Proof.bend by cases, induction and rewrites. A property is never proven by
  restating the model as a table.

## Bend traps already hit
- A `match` cannot scrutinize a computed value. Give the value its own def and match its
  parameter there.
- Base already declares constructors like `Done`, `Fail`, `Some`, `None`, `True`, `False`.
- A constructor from another file is written with its import name: `Tasks.NoAttempt{}`, in
  patterns too.
- A variable used twice needs `+` on its binder (Data types only).

## Verify
- `bun scripts/laws/facts.ts <t> && bend laws/<T>Proof.bend --verdict` prints ALL PROOFS CHECK.
- Then prove the law can fail: change one model branch, rerun, see the disagreement line,
  restore it, rerun clean.
- `bunx oxlint -c .oxlintrc.json scripts/laws/topics/<t>.ts` is clean.

## When the code and the model disagree
Never bend the model to fit the code, and never edit src/. Settle the model from what the
code's own docs, names and CLAUDE.md say it means, and report each disagreeing input. That is
the most valuable thing this job can find.

Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <your 4 files>, <n> laws, ALL PROOFS CHECK", or
"finding: <input>: code says <x>, intent says <y> (<where the intent is stated>)", or
"blocked: <exact error>".

## T1 Grants. Files: laws/Grants.bend, laws/GrantsLaws.bend, laws/GrantsProof.bend, scripts/laws/topics/grants.ts
Code: the `grant_states` view, src/db/schema.ts (search `grantStates`). Writers in
src/store/grant-rows.ts: recordGrantRequest, approveGrantRequest, denyGrantRequest, spendGrant.
Read the state with orm(dir).select().from(grantStates), as grant-rows.ts does.
Domain: approval present or not, denial present or not, spend present or not: 8 inputs. For
each, drive the writers in that order. When a writer refuses a combination (throws or returns
false), record it as refused: the model has a second def `grant_reachable(approval, denial,
spend) -> Bool` read from the writers, and a row's output is the view's state or "refused".
Properties:
- a spent grant is spent whatever else holds;
- a denied, unspent grant is denied even when approved;
- a grant is pending iff it has no approval, denial or spend.

## T2 AgentStates. Files: laws/AgentStates.bend, laws/AgentStatesLaws.bend, laws/AgentStatesProof.bend, scripts/laws/topics/agent-states.ts
Code: src/agent-state.ts: isAgentState, agentStateFrom, isRunEndState, isTurnState.
Domain: every member of the AgentState vocabulary in that file, plus the non-states "",
"Idle", "done ", "running", null, 0, undefined. Each row records agentStateFrom's answer and
both predicates' answers.
Properties:
- no state is both a run end and a turn state;
- agentStateFrom of a state is that state, and of `unknown` is `unknown`;
- `unknown`, `idle` and `asking` are neither run ends nor turn states.

## T3 Admission. Files: laws/Admission.bend, laws/AdmissionLaws.bend, laws/AdmissionProof.bend, scripts/laws/topics/admission.ts
Code: spawnPolicyError in src/daemon/server/spawn/admission.ts. Build its `views` and
`presence` maps with the typed factories in test/helpers/ (views.ts, presence.ts).
Domain: spawner depth 0..3 (a provenance chain of that length), fleet.max_depth 1..3, live
pack members 0..4, requested 1..4, fleet.max_agents_per_pack 1..5. Each row records refused or
allowed, and which refusal (depth or cap).
Properties:
- a spawner at depth >= max_depth is refused for depth, whatever the counts;
- live + requested == cap is allowed (when depth allows);
- refusal is monotone: refused at `requested` implies refused at `requested + 1`.

## T4 Leases. Files: laws/Leases.bend, laws/LeasesLaws.bend, laws/LeasesProof.bend, scripts/laws/topics/leases.ts
Code: the `agent_leases` table in src/db/schema.ts and src/store/lease-rows.ts.
Two fact lists:
1. Schema: insert one `agent_leases` row per input with raw SQL (probing the CHECKs is the
   point here). Domain: until NULL / after since / equal to since; release_reason NULL /
   released / handoff / adopted / expired / bogus; orch_id equal to agent_id or not. Record
   accepted or refused.
2. Writers: from a lease held by orch A, each of releaseLease, expireLease, handoffLease,
   adoptLease called by A and by a foreign orch B (and with a stale fence where the writer takes
   one). Record refused, or the closed row's reason and the new holder.
Properties:
- a lease row is closed iff it has a release reason;
- no lease names its own agent as holder;
- only the holder releases or hands off.

## T5 CloseAuthority. Files: laws/CloseAuthority.bend, laws/CloseAuthorityLaws.bend, laws/CloseAuthorityProof.bend, scripts/laws/topics/close-authority.ts
Code: src/policy/close-authority.ts: callerAuthority, ownsAgent, sweeps, refuseClose.
Fixture in a temp store: root R, child C spawned by R, grandchild G spawned by C, unrelated
root U, and L, a root whose lease R holds (acquireLease in src/store/lease-rows.ts).
Domain: callerAuthority over every CallerKind with and without a self identity; ownsAgent and
sweeps over every ordered pair of {R, C, G, U, L}; refuseClose for human and for agent R
over each of the five.
Properties:
- every agent owns itself;
- ownership through descent is transitive;
- no caller sweeps itself;
- a human is never refused.

## T6 Thinking. Files: laws/Thinking.bend, laws/ThinkingLaws.bend, laws/ThinkingProof.bend, scripts/laws/topics/thinking.ts
Code: resolveThinking and ThinkingResolutionInput in src/policy/thinking.ts.
Domain: each source the input type carries, present with a level distinct from every other
source's, or absent. Every combination.
Properties:
- a present flag decides, whatever else holds;
- each source decides only when every source before it is absent;
- with every source absent, the answer is the documented default.

## T7 SettingsSource. Files: laws/SettingsSource.bend, laws/SettingsSourceLaws.bend, laws/SettingsSourceProof.bend, scripts/laws/topics/settings-source.ts
Code: resolveWithSource in src/settings/read.ts.
Domain: flag absent or present; project absent, right-shaped or wrong-shaped; install absent,
right-shaped or wrong-shaped; one fallback. Use a fallback of each shape the code tells apart
(check hasFallbackShape). Record value and source.
Properties:
- a present flag wins;
- a wrong-shaped value is never chosen;
- the source order is flag, project, install, default.

## T8 Orphans. Files: laws/Orphans.bend, laws/OrphansLaws.bend, laws/OrphansProof.bend, scripts/laws/topics/orphans.ts
Code: isOrphan in src/policy/orphan.ts, and what it calls to judge a lease holder live.
Domain: spawnedBy null or set; no lease, a lease whose holder is live, a lease whose holder is
not. Build liveness the way the code reads it (find how its tests do it in test/); never start
or signal a process.
Properties:
- a root is never an orphan;
- an agent whose lease holder is live is never an orphan;
- a spawned agent with no lease is an orphan.
