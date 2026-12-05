## Rule laws
- I-agent-model-1: `agents.id` is the primary key, distinct from session token, host, process, and handle. Fact to extract: parse `packages/orch/src/db/schema.ts` agents primary key and satellite tables.
- I-agent-model-2: agent kind is operator, session, or agent. Fact to extract: parse kind CHECK in `packages/orch/src/db/schema.ts`.
- I-agent-model-3: agents cannot self-spawn and roots identify themselves. Fact to extract: parse agent CHECKs in `packages/orch/src/db/schema.ts`.
- I-agent-model-5: origin row's only FK is agentId; provenance immutability is not schema-enforced. Fact to extract: parse `agent_origins` columns, uniqueness, and FKs in schema.ts.
- I-agent-model-9: form values are unconstrained text. Fact to extract: parse `agent_forms` CHECKs and indexes in schema.ts.
- I-arch-2: adapter ids derive from ADAPTER_IDS. Fact to extract: parse `ADAPTER_IDS` and `AdapterId` in `packages/orch/src/types/adapter.ts`.
- I-arch-3: backend ids are plexer ids plus headless and held. Fact to extract: parse `BACKEND_IDS` in `packages/orch/src/types/backend.ts`.
- I-arch-5, I-tests-2-39: control strategies have one dispatcher, in src/control. Fact to extract: scan exports/call sites for `dispatchStrategies`, `dispatchControl`, and aliased dispatch names.
- I-arch-6: only src/presence defines presence history filenames (status.json, results.jsonl, outcomes.jsonl). Fact to extract: parse allowlist/scope in `packages/orch/scripts/check-bridge.ts`.
- I-arch-7: ACP protocol imports/method literals are confined to src/acp. Fact to extract: parse `checkAcpScopeLine` and its method list in `packages/orch/scripts/check-bridge.ts`.
- I-arch-10: extension source directories map to stable shipped names. Fact to extract: parse `EXTENSION_SOURCE_DIR` and `extensionBundlePath` in `packages/orch/src/bridge-bundles/metadata.ts`.
- I-commands-2: CLI parsing and help derive from shared CommandSpec. Fact to extract: inspect parse/usage inputs in `packages/orch/src/cli/parse.ts` and `usage.ts`.
- I-commands-3: client/shared server imports are limited to recorded baseline. Fact to extract: parse violation and baseline checks in `packages/orch/scripts/check-layers.ts` and `packages/orch/layers-baseline.json`.
- I-commands-4: handlers pass through runAsCaller except registration exemptions. Fact to extract: parse `REGISTRATION_EXEMPT` and dispatch in `packages/orch/src/commands/index.ts`.
- I-inv-daemon-spawn-2: spawn admission precedes backend resolution and placement. Fact to extract: verify call order in `packages/orch/src/daemon/server/spawn/index.ts`.
- I-inv-daemon-spawn-6: host capacity is enforced by orchd on the execution host. Fact to extract: inspect admission and receiving lifecycle handler.
- I-inv-daemon-spawn-9: one launch key is passed to environment and registration. Fact to extract: compare chosen key, spawnEnv, and registration in placement.ts.
- I-inv-daemon-work-1, I-inv-daemon-work-3: HTTP request processing waits for complete body; /rpc closes when body and owed responses are complete. Fact to extract: parse envelopeReader/exchangeAnswered and RPC completion.
- I-inv-daemon-work-4: delivery attempts are deduplicated by directory/message id while in flight. Fact to extract: inspect inFlight key lifecycle in outbox.ts.
- I-inv-daemon-work-7: wake resolves parked waiters once. Fact to extract: inspect wake/next settled guard in wake.ts.
- I-inv-daemon-work-9: question notifications wake registered waiters and unregister them. Fact to extract: inspect waiter set lifecycle in question-waiters.ts.
- I-inv-hosts-3: WSL is a separate flag, not a host OS. Fact to extract: parse Host type and detectHost in host.ts/types/host.ts.
- I-inv-hosts-4: published host ID is prefixed SHA-256 truncated to 32 hex chars. Fact to extract: inspect publishedHostId in `packages/orch/src/hosts/identity.ts`.
- I-inv-hosts-5: only the recorded host applies relayed agent state locally. Fact to extract: inspect location guard and publication in host-events.ts.
- I-inv-hosts-8: peer views exclude caller and dead agents. Fact to extract: inspect initial filtering in peer-view.ts.
- I-inv-settings-1: settings schema requires schemaVersion 1 and runtime enum node/deno/bun. Fact to extract: parse SETTINGS_FILE_SCHEMA in `packages/orch/src/settings/schema.ts`.
- I-inv-settings-5: settings roots are strict and provider ids closed. Fact to extract: parse strict boundaries and provider enums in schema.ts.
- I-inv-shared-3, I-tests-2-27, I-tests-3-30: agent identity is opaque minted id (10 lowercase alphanumeric), distinct from name/environment/pane; launch env carries it. Fact to extract: inspect agent-id guard/mint and spawn placement/environment.
- I-inv-shared-6: council name regex is `^[A-Za-z0-9][A-Za-z0-9_-]*$`. Fact to extract: parse COUNCIL_NAME in `packages/orch/src/council/layout.ts`.
- I-store-1: every task has exactly one scope. Fact to extract: parse tasks CHECK in schema.ts.
- I-store-4, I-tests-3-2: timeline tables have at most one open row per key and positive closed intervals. Fact to extract: parse partial unique indexes and interval CHECKs in schema.ts.
- I-store-5: host plexer/link intervals have one open row by key and positive closed intervals. Fact to extract: parse indexes and CHECKs in schema.ts.
- I-store-6: leases enforce unique open row, permitted release reason, interval/null pairing, and no self-lease. Fact to extract: parse lease indexes/CHECKs in schema.ts.
- I-tests-3-6: no lifetime/fate-sharing schema column or spawn flag. Fact to extract: scan schema columns and `src/commands/spawn/*.ts` for stated patterns.
- I-tests-3-9: roles are derived, not stored; vocabulary terms have one defining map. Fact to extract: scan schema columns and literals as specified in vocabulary.test.ts.
- I-tests-3-10: provenance root is materialized and agent FK/check constraints hold. Fact to extract: parse agents schema and insertAgent root assignment.
- I-tests-3-17: settings registry keys correspond one-for-one with schema leaves, with scope classification. Fact to extract: compare registry keys and schema leaves, excluding schemaVersion.
- I-tests-3-32: spawn names match `^[a-z][a-z0-9_-]{0,31}$`, are positional/unique, and --name is unknown. Fact to extract: parse name validator and spawn flag spec.
- I-tests-3-35: spawn registration writes only stated axis rows and roots unknown spawners. Fact to extract: inspect registerSpawnedAgent transaction and optional-axis branches.
- I-tests-3-47: session logs parse strictly and use the unified agent reader. Fact to extract: inspect parseSessionLog validation and readAgent routing.

## Model laws
### I-arch-1 Form/backend compatibility uses mapped stdio
Pure function: `packages/orch/src/types/form.ts:offersForm`
Domain: forms tui, oneshot, acp, server; stdio terminal, pipes, none.
Model: tui→terminal; oneshot→none; acp→pipes; server→pipes; true iff backend offers mapped stdio.
Properties: each form is supported iff its mapped stdio is offered.

### I-arch-4 Adapter lookup rejects unknown ids
Pure function: `packages/orch/src/adapters/registry.ts:resolveAdapter`
Domain: pi, omp, claude, codex, opencode, unknown string.
Model: registered id → adapter; unknown → throw.
Properties: lookup never fabricates an adapter.

### I-arch-9 Backend selection
Pure function: `packages/orch/src/backends/registry.ts:resolveBackend`
Domain: explicit/configured backend id or null; registered backend availability/groupHome.
Model: explicit → validate/return; else configured → validate/return; else first available groupHome backend; else headless.
Properties: explicit choice takes precedence; fallback order is deterministic.

### I-agent-model-10, I-tests-2-26 Agent state validation and normalization
Pure function: `packages/orch/src/agent-state.ts:agentStateFrom`
Domain: idle, working, waiting, blocked, asking, done, error, aborted, exited, unknown; all other values.
Model: declared state → itself; other → unknown.
Properties: accepted states equal the declared vocabulary.

### I-agent-model-11 Run and turn predicates
Pure function: `packages/orch/src/agent-state.ts:isRunEndState, isTurnState`
Domain: idle, working, waiting, blocked, asking, done, error, aborted, exited, unknown.
Model: run-end true only for done/error/aborted/exited; turn true only for working/waiting/blocked.
Properties: the two sets are disjoint.

### I-authority-1, I-authority-2, I-authority-3 Close authority and ownership
Pure function: `packages/orch/src/policy/close-authority.ts:callerAuthority, refuseClose`; ownership/sweep depend on store lookups.
Domain: caller kind operator/agent/session/null; identities; provenance descent; open lease; same/different ids.
Model: operator→human; non-operator with identity→agent, without→null; human allows; agent allows iff self/descendant/open lease; sweep iff different id and owned.
Properties: caller itself is never swept; ownership is self, any-depth descendant, or open lease.

### I-authority-4, I-authority-5 Caller identity and classification
Pure function: none
Domain: launch credential; session token resolution; process registration; enclosing agent; claimed row/token match; session marker; self-row kind.
Model: launch→launch id; else resolving token→row id; unresolved truthy token→null; else process→row id; else absent marker plus enclosing→enclosing; otherwise null. Valid claimed launch and matching nonnull token→agent; otherwise marker→session; no marker→self kind or operator.
Properties: credentials without a matching claimed session do not classify as agent.

### I-authority-7 Orphan classification
Pure function: none
Domain: spawner null/non-null; lease absent/present; holder live/non-live.
Model: no spawner→false; spawner/no lease→true; spawner/live holder→false; spawner/non-live holder→true.
Properties: roots are never orphans.

### I-inv-daemon-spawn-3 Spawn depth and pack capacity
Pure function: `packages/orch/src/daemon/server/spawn/admission.ts:spawnPolicyError`
Domain: depth, live pack members, requested count, max_depth, max_agents_per_pack.
Model: depth >= max_depth→refuse; else live+requested > cap→refuse; else allow.
Properties: equality at pack cap is allowed; depth cap is inclusive refusal.

### I-inv-daemon-spawn-4 Tab capacity
Pure function: none
Domain: occupied, requested, configured cap.
Model: occupied+requested <= cap→allow; otherwise refuse.
Properties: exact-capacity requests are allowed.

### I-inv-daemon-spawn-5 Space capacity
Pure function: none
Domain: space null/non-null; cap absent/present; live and requested counts.
Model: null or absent cap→allow; with cap allow iff live+requested <= cap.
Properties: no implicit cap is applied to unspecified space.

### I-inv-daemon-spawn-7 Read-only launch policy
Pure function: none
Domain: read-only request null/non-null; adapter role null/non-null.
Model: request null or role nonnull→allow; otherwise refuse.
Properties: requested read-only requires declared role.

### I-inv-daemon-spawn-8 Spawn form selection
Pure function: `packages/orch/src/daemon/server/spawn/plan.ts:selectSpawnForm`
Domain: form tui/oneshot/acp/server; selection absent/present; adapter support; selected/held backend offers; native form.
Model: no selection + native→native; no native→refuse; unsupported selected→refuse; supported and selected backend offers→selected/backend; else held offers→selected/held; else refuse.
Properties: successful explicit selection requires adapter and backend compatibility.

### I-inv-daemon-spawn-10 Held PTY start
Pure function: none
Domain: key absent, in entries, or in starting; provider pending/success/failure.
Model: absent→mark starting and attempt; present in either set→refuse; settle→remove starting; success→held entry.
Properties: same key cannot start concurrently or while held.

### I-inv-daemon-spawn-11 Session driver
Pure function: `packages/orch/src/daemon/server/session-agents.ts:sessionDriver`
Domain: form tui/oneshot/acp/server; owner orchd/other; role present/absent.
Model: non-orchd→null; orchd tui/oneshot→null; acp/server with role→driver, without→null.
Properties: driver exists only for declared orchd-owned form capability.

### I-inv-daemon-spawn-12 Restart form switch
Pure function: none
Domain: target role, backend offer, session id, shared-session binding.
Model: any required condition absent→refuse; all pass→plan switch.
Properties: no partial switch is planned after a failed precondition.

### I-inv-daemon-work-2 HTTP envelope
Pure function: none
Domain: path, method, Content-Length, configured token, authorization text.
Model: unknown route→404; non-POST→405; invalid/missing length→411; configured token mismatch→401; otherwise `/rpc` or `/next` accepted; optional Bearer prefix is stripped before token match.
Properties: accepted request requires route, POST, valid length, and matching configured token.

### I-inv-daemon-work-5, I-store-10 Outbox delivery outcome
Pure function: none (I/O)
Domain: acked, gone, failed, queued; attempts/maxAttempts; in-flight/closed row.
Model: acked→delivered; gone→undeliverable; failed at cap→undeliverable; queued→awaiting; other failed→retried; in-flight→in-flight; closed→skipped.
Properties: gone is terminal; retries are bounded by maxAttempts.

### I-inv-daemon-work-6, I-tests-3-43 Task dispatch binding
Pure function: `packages/orch/src/daemon/server/work-loop.ts:statusSpeaksForTask`
Domain: status absent/null; dispatch id absent/null/equal/different; current attempt id.
Model: no status→false; absent/null id→true; matching id→true; different id→false.
Properties: a status cannot settle a different dispatch attempt.

### I-inv-daemon-work-8 Event repeat suppression
Pure function: `packages/orch/src/daemon/server/events.ts:isRepeatTransition`
Domain: event types transition/asking/message/closed/task; signature; 120000ms window.
Model: signature seen within window→suppress; otherwise record and publish; message uses empty other signature fields.
Properties: only matching signatures inside window suppress.

### I-inv-hosts-1 Host id validation
Pure function: `packages/orch/src/host.ts:isHostId`
Domain: all JS values.
Model: non-string/empty/surrounding whitespace→false; other nonempty trimmed string→true.
Properties: accepted ids are nonblank and already trimmed.

### I-inv-hosts-2 Host OS mapping
Pure function: `packages/orch/src/host.ts:hostOsOf`
Domain: win32, darwin, linux, every other platform.
Model: win32→windows; darwin→darwin; linux→linux; other→throw.
Properties: OS vocabulary is exactly linux/windows/darwin.

### I-inv-hosts-6 Remote state mapping
Pure function: `packages/orch/src/daemon/server/host-events.ts:stateThere`
Domain: absent/exited/dead row; alive valid or invalid state.
Model: absent/exited/not alive→exited; alive valid state→that state; otherwise null.
Properties: absent or ended remote agents cannot appear active.

### I-inv-hosts-7 Peer orch eligibility
Pure function: `packages/orch/src/daemon/server/peer-orchs.ts:isLeadingOrch`
Domain: row kind; spawner null/operator/other; peers enabled; caller resolved/leading.
Model: non-session→false; session null/operator spawner→true; other spawner→false; peers disabled or caller unresolved/not leading→throw; otherwise list eligible live peers.
Properties: only human-started harness sessions lead peer orchestration.

### I-inv-misc-1 Group name resolution
Pure function: `packages/orch/src/groups.ts:groupsNamed`
Domain: groups and target string.
Model: exact id/label matches if any; otherwise case-insensitive label matches.
Properties: exact matches dominate fallback matches.

### I-inv-misc-2 Retry policy
Pure function: none (operations and waiting have effects)
Domain: sync/async operation; attempts; retryable predicate; result/throw.
Model: success/no retry request→return; retry request before final→wait/retry; retry request final→return value; nonretryable throw→original error; retryable throw before final→wait/retry; exhausted throws→exhausted error.
Properties: operations run no more than attempts.

### I-inv-settings-2 Enabled defaults
Pure function: `packages/orch/src/settings/read.ts:requireEnabledComposition`
Domain: enabled lists or absent; adapter/backend defaults absent, included, excluded.
Model: absent enabled→empty lists; absent or included default→allow; excluded→refuse.
Properties: install defaults cannot select disabled providers.

### I-inv-settings-3 Project install-only key guard
Pure function: `packages/orch/src/settings/project.ts:parseProjectSettingsRoot`
Domain: root keys in/out of INSTALL_ONLY_KEYS.
Model: any install-only key→refuse; otherwise parse.
Properties: project files cannot set install-only keys.

### I-inv-settings-4 Project merge
Pure function: `packages/orch/src/settings/project.ts:mergeProjectSettings`
Domain: project/install maps and defaults.
Model: project value replaces matching key; omitted inherits; list replaces whole list; project defaults must be enabled.
Properties: overlay is key-wise, not recursive for list contents.

### I-inv-commands-1 Flag parsing
Pure function: `packages/orch/src/cli/parse.ts:parseInvocation`
Domain: arity none/one/many; declared/undeclared; openFlags; assignment/next token/repetition.
Model: none assignment refuses else true; one requires value and refuses repeat; many accumulates values; undeclared refuses unless openFlags, then assignment/next non-flag/true. Required value may look like a flag.
Properties: single-value flags occur at most once; unknown flags require openFlags.

### I-shared-1, I-shared-2 Space helpers
Pure function: `packages/orch/src/shared/space.ts:withinSpaceCeiling, scopeToSpace`
Domain: nullable/undefined spaces; all boolean; items.
Model: ceiling null→true; otherwise true iff agent space equal/non-null; all or null current space→original items; otherwise same-space items only.
Properties: filtering uses exact space equality.

### I-shared-4, I-shared-5 Bridge and notice guards
Pure function: `packages/orch/src/shared/bridge-message.ts:isBridgeMessage, isAgentNotice`
Domain: bridge actions dispatch/steer/answer/model/abort; required fields/options; extra fields allowed.
Model: dispatch/steer require text; answer requires text/questionId and null/string optionId; model requires string model; abort accepted; notices require question fields and valid option kinds; otherwise false.
Properties: additional object properties do not affect acceptance.

### I-shared-7 Council round parsing
Pure function: `packages/orch/src/council/round-file.ts:parseRoundFile`
Domain: score line, decimal score/denominator, council scale, Improvements heading.
Model: missing score, wrong denominator, score above scale, or missing heading→refuse; otherwise accept.
Properties: accepted score never exceeds the council scale.

### I-shared-8, I-shared-9 Council round eligibility
Pure function: none
Domain: review scoredAt null/non-null; council closedAt null/non-null.
Model: unscored review in last round→refuse; none→continue checks; closedAt null→open; nonnull→refuse.
Properties: closed councils never advance; all last-round reviews must be scored.

### I-shared-10 Council stop rule
Pure function: `packages/orch/src/council/stop.ts:stopReason`
Domain: rounds/score mode; run count, means, target, patience.
Model: rounds run>=rounds→stop else continue; score no mean→continue; last mean>=target→stop; else stop when trailing non-rising streak excluding first exceeds patience.
Properties: score target precedes patience evaluation.

### I-store-7 Replay cursor
Pure function: none (ReplayBuffer.resume reads store)
Domain: log mismatch; sequence future/gap; missed count vs REPLAY_WINDOW=1000.
Model: mismatch/future/pruned gap/over-window→null; otherwise buffered events.
Properties: cursors are valid only for the originating retained contiguous range.

### I-store-8 Task state view
Pure function: sql view `task_states`
Domain: cancellation; scope claimability/existence; attempt absent/open/closed and outcome.
Model: cancellation→cancelled; unclaimable+scope gone→unrunnable; no attempt→queued; open latest attempt→claimed; else latest outcome done/failed.
Properties: cancellation has precedence; state is derived from latest attempt.

### I-store-9 Grant state view
Pure function: sql view `grant_states`
Domain: spend, denial, approval presence.
Model: spend→spent; else denial→denied; else no approval→pending; else approved.
Properties: spend outranks denial, which outranks approval.

### I-tests-2-3 Daemon lock acquisition
Pure function: `packages/orch/src/daemon/server/ownership.ts:acquireDaemonLock`
Domain: lock valid/unreadable/stale; pid live/dead; socket probe answers/doesn't/throws; lock disappearance.
Model: fresh first acquire true/second false; dead+no socket reclaimed; answering or probe throw refuses; unreadable reclaimed only when no answer; disappearance during reclaim retries.
Properties: never replaces a lock while a daemon answers.

### I-tests-2-5 Runtime doctor verdict
Pure function: `packages/orch/src/daemon/server/doctor/runtime.ts:checkRuntime`
Domain: declared/running/entrypoint runtime node/deno/bun or null; runtime PATH resolution; settings readable.
Model: matching declared/shebang→ok regardless running runtime; mismatch→fail; declared runtime absent PATH→fail; unresolvable entrypoint→ok; unreadable settings→skip.
Properties: shebang, not current runtime, determines declared-runtime mismatch.

### I-tests-2-7, I-tests-2-8 Lease authority
Pure function: none
Domain: holder live/dead; caller holder/foreign; steal absent/true; verb govern/detach/adopt/rename.
Model: live foreign holder refuses driving verbs; steal adopts or releases; dead holder does not collide and may be adopted; release reason adopted on steal.
Properties: only a live foreign lease requires steal.

### I-tests-2-12 Dead-agent ending
Pure function: `packages/orch/src/presence/store.ts:endDeadAgents`
Domain: process live/dead; running descendants/remote agents/held agents; prior ending.
Model: dead owner ended only when it owns nothing running; live agents never ended; second pass empty; output examples and ordering as specified in tests-2.md.
Properties: endings are idempotent and preserve owners of live work.

### I-tests-3-1 Task state and scope liveness
Pure function: sql view `task_states`
Domain: state queued/claimed/done/failed/cancelled/unrunnable; outcome null/done/failed; scope agent/pack/space; cancellation and live scope members.
Model: no attempt→queued; open→claimed; closed done/failed→outcome; cancellation→cancelled; ended agent scope→unrunnable unless task already done; pack remains claimable while a member runs, otherwise unrunnable.
Properties: cancellation precedes other states; scope liveness affects only unclaimable tasks.

### I-tests-3-3 Interval transitions
Pure function: none
Domain: predecessor open/closed; successor timestamp and insert success/failure.
Model: successor starts at predecessor until; both written atomically; failed insert rolls back closure; clear/end closes without successor.
Properties: intervals are gapless half-open history.

### I-tests-3-4 Lease lifecycle
Pure function: none
Domain: holder, release/handoff/adopt/expire; reason; open lease and fence id.
Model: release→released; expire→expired/no successor; handoff→handoff plus newer holder row; adopt→adopted plus newer row; wrong holder/stale fence refuses; no open lease adoption acquires.
Properties: ids increase and are never reused; only holder may release/hand off.

### I-tests-3-8 Orphan listing
Pure function: `packages/orch/src/policy/orphan.ts:orphanAgents`
Domain: spawned/unspawned; lease absent/live/dead.
Model: spawned unheld/dead-held→orphan; live-held/root→not orphan.
Properties: roots are excluded.

### I-tests-3-13 Integration resolution
Pure function: `packages/orch/src/store/integration-rows.ts:agentIntegration, spawnIntegration`
Domain: adapter integrations; setting absent/valid/invalid; recorded value absent/valid/invalid.
Model: absent setting→first integration; offered setting/record→that integration; invalid→refuse/error.
Properties: recorded integration must be offered by harness.

### I-tests-3-14 Thinking/tuning precedence
Pure function: `packages/orch/src/policy/thinking.ts:resolveThinking`; `packages/orch/src/shared/tuning.ts:resolveTuningOrDie`
Domain: flag, model suffix, pin, per-harness/default settings; ThinkingLevel off/minimal/low/medium/high/xhigh/max.
Model: thinking precedence flag→model suffix→pin (tuning)→per-harness→global; model precedence flag→pin→default model.
Properties: explicit command choices dominate stored defaults.

### I-tests-3-19 Settings source precedence
Pure function: `packages/orch/src/settings/read.ts:resolveWithSource`
Domain: flag/project/install/fallback values and expected shape.
Model: first valid flag→project→install; wrong-shaped project/install skipped; fallback otherwise.
Properties: source order is flag, project, install, default.

### I-tests-3-21 Settings unknown-key diagnosis
Pure function: `packages/orch/src/settings/defects.ts` (resolver)
Domain: declared key paths and typo edit threshold.
Model: near undeclared key→defect/suggestion; distant key→newer key, ignored on read and preserved on write.
Properties: diagnosis does not modify settings.

### I-tests-3-22 Repair reducer
Pure function: `packages/orch/src/settings/repair.ts:repairChoicesFor, repairReducer, plannedRepairs`
Domain: choice leave/rename/set/drop; suggestion/expected/path; focus and defects.
Model: choices offered iff supporting field exists, in rename/set/drop/leave order; invalid choice preserves state with reason; movement clamps; non-leave choices become ordered repairs.
Properties: empty defect list is a no-op; every defect starts at leave.

### I-tests-3-24 Agent settings authority
Pure function: `packages/orch/src/policy/agent-settings.ts`
Domain: caller operator/agent; key granted/ungranted/grant-key/read-only/unknown; project/local flag.
Model: agent writes only granted writable keys, never grant key; grant/revoke operator-only; project agent requires --local; operator may write writable keys.
Properties: grants cannot grant themselves.

### I-tests-3-26 Settings editor
Pure function: `packages/orch/src/settings/editor.ts` reducer
Domain: browsing/editing; move/open/cancel/commit; writable/read-only and valid/invalid value.
Model: focus clamps; writable open→editing; read-only open remains browsing; cancel drops draft; valid commit records one pending write; invalid remains editing with reason.
Properties: cancel never writes; invalid commit never queues a write.

### I-tests-3-28 Space wall
Pure function: `packages/orch/src/policy/space.ts:checkWall`
Domain: spaces null/equal/different; crossSpace override; repo roots same/different/unresolvable; plexer.
Model: same space→allow; override→allow; both unspaced use repo roots (same/unresolvable allow, different deny); exactly one unplaced→allow; different spaces→deny.
Properties: plexer does not affect wall decision.

### I-tests-3-31 Spawn-name availability
Pure function: `packages/orch/src/policy/name.ts:assertNameFree`
Domain: matching name; same/different space; holder live/dead; agent moves.
Model: same name+same space+live→refuse; other space/dead→allow; moving transfers name conflict.
Properties: only live agents hold names in their current space.

### I-tests-3-33 Spawn capacity
Pure function: `packages/orch/src/daemon/server/spawn/admission.ts:spawnPolicyError, assertTabCapacity`; `packages/orch/src/policy/capacity.ts:assertHostCapacity, assertSpaceCapacity`
Domain: live counts, requested count, host, space/pack/root, depth, tab placements, configured caps.
Model: refuse iff total/capacity exceeded; dead and foreign-host agents excluded from host count; space counts across hosts; pack counts same root; depth >= cap refuses; tab placed+requested > cap refuses.
Properties: capacity refusal precedes mutations; exact cap is allowed.

### I-tests-3-34 Spawn placement
Pure function: `packages/orch/src/daemon/server/spawn/placement.ts:resolveSpawnPlacement`
Domain: inside/outside plexer; caller handle; space home current/other plexer/absent; spaceHome; backend choice; grant approved/spent.
Model: space remains orch space; plexer workspace independent; inside uses current handle; outside with approved grant requests pack home; reuse home without ask; absent spaceHome yields none; only successful open spends grant.
Properties: home creation is once per pack and only after approval.

### I-tests-3-36 Status visibility
Pure function: `packages/orch/src/commands/status/options.ts:scopeFleetRows`
Domain: alive/exited; state; named agent; hide set; all flag.
Model: hidden always drops; dead unnamed drops even --all; named dead retained unless hidden; live retained; caller sorts first.
Properties: --all never resurrects dead rows.

### I-tests-3-38 Process placement/liveness
Pure function: `packages/orch/src/process-place.ts:placeProcess, processLiveness, agentLiveness`
Domain: local/linked/unlinked host; link open/dropped; ending absent/recorded.
Model: local asks OS→alive/dead; linked process→unknown locally; unlinked→unreachable/unknown; remote agent unknown offline, alive linked, dead only ended.
Properties: local host never probes a remote pid.

### I-tests-3-40 Tile placement
Pure function: `packages/orch/src/shared/tiling.ts:planTilePlacement, openingPlacement`
Domain: first split rows/columns/longest-edge; pane geometry/count; terminal cell aspect.
Model: one pane rows→down, columns→right, longest edge follows geometry/default right; multiple panes choose largest, tie top-left, split longer side.
Properties: pane report order does not affect result.

### I-tests-3-41 Tool execution retry
Pure function: `packages/orch/src/backends/tool-exec.ts:runTool`
Domain: outcomes; retryable predicate; attempts=4 in test.
Model: success returns; nonretryable failure throws immediately; retryable failures retry to budget then throw; observe once per attempt.
Properties: retry policy depends on caller classification, not harness.

### I-tests-3-42 Tool gate
Pure function: `packages/orch/src/daemon/server/handlers/tool-gate.ts:gateToolCall`; `packages/orch/src/policy/read-only.ts:readOnlyRefusal`
Domain: agent exists; tool; readonly/out dir; locked command.
Model: missing agent refuses first; readonly Bash refuses, reads/outdir writes run, other writes refuse; locked command locks; otherwise run.
Properties: existence precedes policy and locked command checks.

### I-tests-3-43 Work loop ownership
Pure function: `packages/orch/src/daemon/server/work-loop.ts:statusSpeaksForTask`
Domain: status absent/null/matching/different dispatch id; registered live agent; enqueuer.
Model: null false; empty/matching true; different false; only registered live agent receives work; task events keyed to enqueuer and transition claimed→done.
Properties: dispatch identity binds status settlement to current attempt.

### I-tests-3-49 Restart form switch
Pure function: `packages/orch/src/daemon/server/handlers/restart-form.ts:planSwitch`
Domain: acp/tui; adapter role; backend offer; session id; shared session; load/resume capability; startup success.
Model: failed precondition/start leaves old form; success ends old form before starting new; acp→tui resumes PTY; tui→acp loads/resumes session.
Properties: refused switch leaves open form unchanged.

### I-tests-3-50 Request receipts
Pure function: `packages/orch/src/daemon/server/receipts.ts:Receipts.once`
Domain: reused/new id; resolved/pending/rejected run; retained/expired receipt.
Model: retained id returns same promise/result without rerun; new/expired id runs; subscriberBehind false without limit, true only above limit.
Properties: execution is once per retained receipt.

## Data laws
- I-agent-model-2: agents: kind CHECK in {operator, session, agent} (schema.ts line 209).
- I-agent-model-3: agents: CHECK spawnedBy differs from id; root row rootAgentId equals id (schema.ts lines 207-208).
- I-agent-model-4: agents: unique sessionToken index (schema.ts line 206).
- I-agent-model-5: agent_origins: unique agentId; only agentId is FK (schema.ts lines 240-244).
- I-agent-model-6, I-store-4, I-tests-3-2: agent_hosts: unique open agent interval and until > since when closed (schema.ts lines 292-303).
- I-agent-model-7, I-store-4, I-tests-3-2: agent_processes: unique open agent interval and until > since when closed (schema.ts lines 306-316).
- I-agent-model-8, I-store-6, I-tests-3-4: agent_leases: one open per agent; null-paired until/releaseReason; positive closed interval; no self-lease; reason in released/handoff/adopted/expired (schema.ts lines 400-418).
- I-agent-model-9, I-store-4: agent_forms: unique open agent interval and until > since; form is unconstrained (schema.ts lines 389-398).
- I-store-1: tasks: exactly one scope column non-NULL (schema.ts lines 470-473).
- I-store-2: task_attempts: one open row per task; until and outcome null together; outcome in done/failed/null (schema.ts lines 489-495).
- I-store-3: task_attempts: failed requires error; result null unless done (schema.ts lines 496-497).
- I-store-5: host_plexers: one open row per host/plexer and positive closed interval (schema.ts lines 128-132).
- I-store-5: host_links: one open row per host and positive closed interval (schema.ts lines 153-158).
- I-tests-3-2: agent_handles, agent_spaces, agent_tunings, space_plexers, pack_plexers, pack_intakes: one open row per key, with positive closed interval (schema.ts lines 324-407; key/index per table).
- I-tests-3-10: agents: spawned_by and harness_id foreign keys (schema.ts agent references).
- I-tests-3-4: agent_leases: AUTOINCREMENT fencing ids (schema.ts lease table).

## Open
- I-authority-6: The authority rule specifies named adopt --steal and --all behavior; handler/CLI implementations need further inspection. (chk-authority.md)
- I-inv-daemon-spawn: Which test files directly exercise these invariants was not established from the scoped source reads. (inv-daemon-spawn.md)
- I-inv-daemon-work: The remaining T5 modules and their directly owning tests were not inspected in this pass. (inv-daemon-work.md)
- I-inv-settings: Exact settings test files were not inspected. (inv-settings.md)
- I-store: Which tests directly exercise these schema constraints and daemon decision tables? (inv-store.md)
- I-tests-2: Sections I-tests-2-34, I-tests-2-37 (partly), and I-tests-2-42 rest on test titles and first assertions; full bodies not read. (tests-2.md)
- I-tests-2: I-tests-2-37 merges log-level and log-record; log-record JSONL record invariant was not read in full. (tests-2.md)
- I-tests-2: I-tests-2-38 hostOsOf import path inferred, not verified by grep. (tests-2.md)
- I-tests-2: I-tests-2-27 identity module import path not verified. (tests-2.md)
- I-tests-2: Unread files in slice include daemon-events, daemon-rpc, doctor-*, hosts-serve/ssh, held-*, opencode-*, outbox, peer-* and others; their laws/models need a further pass. (tests-2.md)
- I-tests-2: Rules 13 and 19 of CLAUDE.md were not applied as invariants. (tests-2.md)
- I-tests-2: I-tests-2-21 retry bands inferred from examples, not source. (tests-2.md)
- I-tests-3: Merged reports rely on delegated source checks; exact source behavior including checkWall order/selectRuns sort should be checked. (tests-3.md)
- I-tests-3: I-tests-3-27 unknown-space setSpace behavior needs source confirmation. (tests-3.md)
- I-tests-3: I-tests-3-33 combines capacity and doctor warning; may split. (tests-3.md)
- I-tests-3: I-tests-3-47 and I-tests-3-48 are weakly generalized; transcript empty-part/last-assistant invariant omitted. (tests-3.md)
- I-tests-3: I-tests-3-14 has unresolved test-title/doc-comment tension about harness default. (tests-3.md)
- I-tests-3: I-tests-3-2's twelve partial-index coverage is unconfirmed against full inventory. (tests-3.md)
- I-tests-3: settings-watch.test.ts fs.watch concern not classified; config may be exempt. (tests-3.md)
- I-tests-3: orphan sort-by-id inferred from one example; may be name order. (tests-3.md)
- I-tests-3: eleven test files omitted (reset-build-safety, shell, setup-io, setup-flags, setup-smoke, setup-wizard, skill-store-and-links, spawn-preferred-models, spawn-tab-label, status-live, status-renders-one-row-shape); lesser laws also omitted. (tests-3.md)
