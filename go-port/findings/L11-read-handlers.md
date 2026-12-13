# L11 — The handlers behind the read routes

Schema names below are the actual `RPC_PARAMS` / `RPC_RESULTS` entries in `packages/orch/src/protocol/methods.ts`; handlers are entries in `rpcHandlers` (`packages/orch/src/daemon/server/handlers/table.ts:88`). Call-tree entries name the implementation and its direct downstream reads/state; shared store helpers are named where relevant.

## `self`
- Schema: params `RPC_PARAMS.self` (`protocol/methods.ts:264`), `{ caller: CALLER }`; result `RPC_RESULTS.self` (`:494`), `{ id, kind, space, view, depth, stored }`.
- Handler: `callerSelf(directory, params)` (`handlers/self.ts:35`); table binding `table.ts:245`.
- Call tree:
  - `callerSelf` (`handlers/self.ts:35`)
    - `selfIdentityOf` (`identity/self.ts:17`): launch id, session-token lookup (`store/agent-rows.ts`), or caller process lookup / ancestry fallback (`identity/self.ts:8-40`, `identity/ancestry.ts:11`); process start token comes from OS probe (`process-identity.ts:125`).
    - `callerKindOf` (`policy/caller.ts:14`): `agentById`; may call `selfIdentityOf` again.
    - `spaceOfAgent` (`identity/self.ts:42`): `environmentOf` (`store/agent-view.ts`).
    - `agentView` (`store/agent-view.ts`) and `depthOf` (`policy/provenance.ts`), which follows agent-view ancestry.
    - `storedIdentity` (`handlers/self.ts:28`): `agentById`; `storedProcess` (`:17`) calls `callerProcess` (`store/interval-rows.ts`), `hostById`, and `presenceEntry` (`presence/store.ts:336`).
    - `presenceEntry` builds/reads held presence (`presence/store.ts:290-325`), including status and latest result queries and process-placement/liveness.
- In-memory / non-store state: presence memo (`presence/store.ts:255-258,290-315`) caches status/result/settled/place/process/liveness by orch dir; initialized from the store, updated by status/run/agent refresh callbacks (`:369-410`), and process liveness is re-probed by the daemon tick (`daemon/server/orchd.ts:260-261`, `presence/store.ts:398-409`). OS caller process identity is probed when no launch/session token resolves (`identity/self.ts:8-40`).
- Side effects: none in this handler; it only reads and returns values.

## `status`
- Schema: params `RPC_PARAMS.status` (`protocol/methods.ts:60`), `{ caller: string | null }`; result `RPC_RESULTS.status` (`:342`), `FLEET_STATUS`.
- Handler: `statusAnywhere(state, params)` (`handlers/status.ts:45`); table binding `table.ts:138`.
- Call tree:
  - `statusAnywhere` (`handlers/status.ts:45`)
    - `fleetStatus(state, caller)` (`daemon/server/state.ts:59`)
      - `fleetLeaseFacts`, `agentViewIndex` (`state.ts:61`)
      - `buildFleetStatus` (`daemon/server/fleet-status.ts:46`)
        - agent view index / live views; `fleetLeaseFacts` if not passed (`fleet-status.ts:48-51`)
        - `buildEntities` / `sortEntities` (`:53`): agent views, `loadPresence`, linked store facts, and live plexer census (`entities/inventory.ts:151-168`)
        - `askingHostNames`, `pendingQuestion`, and `processLookup` (`fleet-status.ts:55-57`); process lookup calls `linkedHosts`, `placeAgentIfAny`, `hostOffline`, and `currentProcesses` (`:32-42`)
        - `statusRowFromEntity` (`fleet-status.ts:57`; `daemon/server/fleet-rows.ts:104`): lease ownership, question, process, presence/session model/status/result facts; possible harness session-view file read (`fleet-rows.ts:54-57,212-220`).
      - `linkAttached(row.key)` (`state.ts:66`), in-memory agent-link state.
    - `hostRows` (`handlers/status.ts:34`): linked-host rows queried concurrently via `link.call("peer-status", {})` (`:37-48`); saves each row's backend into `lastEnvironment` (`:54`).
    - overlays returned host facts; when offline, uses `lastEnvironment` (`:60-67`).
- In-memory / non-store state: `lastEnvironment` (`handlers/status.ts:27-28`) records most recent remote backend from successful peer-status replies; remote facts come from current SSH/link state (`:37-55`). Local row derivation may read enabled plexer inventories, adapter session views, and agent-link attachment state; phase clock/logging is daemon state (`fleet-status.ts:46-58`, `fleet-rows.ts:212-220`).
- Side effects: records remote environment in `lastEnvironment` (`handlers/status.ts:54`); emits trace timing log (`daemon/server/state.ts:66`); logs failed linked-host calls (`handlers/status.ts:42-45`). No agent/store writes.

## `capacity`
- Schema: params `RPC_PARAMS.capacity` (`protocol/methods.ts:258`), optional `packRootId` / `packSpace`; result `RPC_RESULTS.capacity` (`:488`), `FLEET_CAPACITY`.
- Handler: `capacityOf(state, params)` (`handlers/fleet.ts:41`); table binding `table.ts:237`.
- Call tree:
  - `capacityOf` (`handlers/fleet.ts:41`)
    - `installSettings(state)` (`project-settings.ts`)
    - `heldCapacity(directory, settings)` (`daemon/server/capacity.ts:16`)
      - cached value by `OrchDir`; on miss/settings identity change, `agentViewIndex` + `loadPresence`, `hostIdentity`, then `fleetCapacity` (`:17-21`)
      - `fleetCapacity` (`policy/capacity.ts:79`): live non-ended views filtered by `notDead`, group by root and space, count local host (`:37-112`)
    - `scopeCapacity` (`handlers/fleet.ts:42`; `policy/capacity.ts:115`) scopes packs.
- In-memory / non-store state: per-dir capacity memo (`daemon/server/capacity.ts:10-20`), invalidated by agent refresh (`:12`) and global memo reset; settings object identity controls recomputation. Presence itself is memoized as described above; `hostIdentity` supplies the total's host name/id.
- Side effects: may populate/replace capacity and presence memo; no external or persistent writes.

## `resolve-target`
- Schema: params `RPC_PARAMS["resolve-target"]` (`protocol/methods.ts:263`), `{ caller, target, all?, crossSpace? }`; result `RPC_RESULTS["resolve-target"]` (`:493`), `{ entity, view, holder, callerOwns }`.
- Handler: `resolveTargetEntity(state, params)` (`handlers/resolve.ts:19`); table binding `table.ts:246`.
- Call tree:
  - `resolveTargetEntity` (`handlers/resolve.ts:19`)
    - install settings; build options from `all` / `crossSpace`.
    - `resolveTargetFor` (`entities/resolve.ts:76`): `buildEntities` (`entities/inventory.ts:151`), scope by caller's space (`entities/space.ts`), match exact key/pane/name, suffix, then agent label (`entities/resolve.ts:32-74`).
    - authorization: `callerMayResolveFor` (`entities/resolve.ts:27`) calls `callerKindOf` / `selfIdentityOf`, then `holdsLease` (`store/lease-rows.ts`); operator may resolve any. Foreign target refuses.
    - `agentView` (`handlers/resolve.ts:23`); `ownershipOf` (`:14`) reads `currentLease`, then `callerOwns` (`policy/ownership.ts`).
- In-memory / non-store state: `buildEntities` reads presence memo and held plexer census; caller identity can probe the caller's OS process/ancestors as detailed below. No additional handler state cache.
- Side effects: none. Errors/refusals are the only alternate response.

## `agent-read`
- Schema: params `RPC_PARAMS["agent-read"]` (`protocol/methods.ts:214`), `{ caller, key, read }`; result `RPC_RESULTS["agent-read"]` (`:453`), `{ host, reading }`.
- Handler: `readAgentAnywhere(state, params)` (`handlers/host.ts:102`); table binding `table.ts:193`.
- Call tree:
  - `readAgentAnywhere` (`handlers/host.ts:102`): `callerMayResolveFor` / `refuseForeignTarget` (`entities/resolve.ts:27,40`); then `atAgentHost` (`handlers/host.ts:35`).
    - `placeAgent` (`process-place.ts:55`) from `agentHost` + linked-host store mapping.
    - here: `agentReaderOf` (`handlers/host.ts:96`) supplies directory/logger/held PTYs; `readAgent` (`agent/read.ts:190`) dispatches kind.
      - result: `readAgentResult` (`agent/read.ts:135`): `subjectOf` (view/presence), run queries (`selectRun`, `selectRuns`), session extraction or session log file, logger fallback events.
      - tail/session: `readAgentTail` (`:152`) / `readAgentSession` (`:164`): presence session path, adapter session-view or orchd session-log file.
      - screen: `readAgentScreen` (`:176`): held PTY state; else resolve pane route and screen role read.
      - log: `readLogRecords` (`:205`): orch log records.
    - linked host: require link up then `peer-read` RPC (`handlers/host.ts:41-46,106-110`); peer handler verifies origin and calls `readAgent` for the local agent (`handlers/peer.ts:28,59-63`).
- In-memory / non-store state: held PTYs/screen and SSH link state; presence memo; adapter registry and adapter-provided session reading; plexer screen routing. Read kinds may open session/transcript/log files (the reader does not use them as state decisions beyond displaying/extracting requested output).
- Side effects: logger info records result fallback/source (`agent/read.ts:82,101,143,147`); no agent/store mutation. Remote read causes a peer RPC.

## `runs`
- Schema: params `RPC_PARAMS.runs` (`protocol/methods.ts:259`), `{ caller, target?, limit? }`; result `RPC_RESULTS.runs` (`:489`), `{ runs: RUN_RECORD[] }`.
- Handler: `runsOf(state, params)` (`handlers/fleet.ts:45`); table binding `table.ts:238`.
- Call tree:
  - `runsOf` (`handlers/fleet.ts:45`)
    - if target given, `reapedExactKey` (`:35`): caller kind, presence lookup, and one `selectRuns` query (`:36-38`); otherwise `resolveTargetFor` (`entities/resolve.ts:76`) with settings, caller, entity inventory and lease authorization.
    - final `selectRuns(directory, { agentKey?, limit? })` (`handlers/fleet.ts:50`; `store/run-rows.ts`).
- In-memory / non-store state: target resolution uses settings, presence memo and live plexer census; caller identity may require OS process probing. Exact-key reaped-operator exception checks caller kind and presence.
- Side effects: none.

## `questions`
- Schema: params `RPC_PARAMS.questions` (`protocol/methods.ts:287`), `{ caller, all? }`; result `RPC_RESULTS.questions` (`:522`), `{ questions: PENDING_QUESTION_VIEW[] }`.
- Handler: `listPendingQuestions(state, params)` (`handlers/lifecycle.ts:406`); table binding `table.ts:268`.
- Call tree:
  - `listPendingQuestions` (`handlers/lifecycle.ts:406`)
    - `questionVisibleTo` (`:347`): `callerKindOf`; for non-operator `selfIdentityOf`, then `holdsLease` for each row.
    - local `pendingQuestions` (`store/question-rows.ts:58`), joined with ordered options; `questionView` (`handlers/lifecycle.ts:355`) adds agent name, host, space (`agentById`, `heldAgentHost`, `spaceOfAgent`).
    - `linkedQuestions` (`handlers/lifecycle.ts:399`): `askLinkedHosts` (`:386`) finds hosts for live hosted agents via `linkedHosts`, `hostsRunningLiveAgents`; calls each `peer-questions`; peer filters to agents originating from asking peer and builds `questionView` (`handlers/peer.ts:64-69`).
    - filter remote results with the same lease visibility function; combine and sort newest first (`handlers/lifecycle.ts:409-412`).
- In-memory / non-store state: host link availability and logger; caller identity and held-presence/process state as above. `all` exists in params but the handler does not read it; visibility is operator-all versus lease-owned agents (`handlers/lifecycle.ts:347-353`).
- Side effects: logs warning for unreachable linked hosts (`handlers/lifecycle.ts:401-403`); no writes.

## `daemon-status`
- Schema: params `RPC_PARAMS["daemon-status"]` (`protocol/methods.ts:29`), `undefined`; result `RPC_RESULTS["daemon-status"]` (`:310-324`), pid/start/uptime/code hash/socket/tcp endpoint/subsystem states/held count.
- Handler: inline function in `rpcHandlers` (`handlers/table.ts:93-106`); table factory `:88`.
- Call tree:
  - inline handler (`table.ts:93`)
    - reads OS `process.pid`, module `startedAt` / `bootCodeHash` (`daemon/server/state.ts:25-26`), `Date.now`, and `state.server` transport/tcp endpoint.
    - reads `state.workLoopRunning`, `state.livenessTick`, `state.settingsWatch`, and `state.held.count()` (`table.ts:101-105`).
- In-memory / non-store state: all result fields are daemon process/runtime state, not store queries. Work-loop status is set by orchd work-loop lifecycle; liveness tick/settings watcher are started/stopped during daemon lifecycle; held count is the in-memory PTY-holder registry (`daemon/server/state.ts:31-53`, `daemon/server/orchd.ts:60-62,133-143,260-262`).
- Side effects: none.

## Credential-to-caller identity: full resolver source
`selfIdentityOf` is the function used by caller resolution (`identity/self.ts:17-40`):

```ts
export function selfIdentityOf(orchDir: OrchDir, credential: CallerCredential): SelfIdentity | null {
  // A spawned agent was handed its own id at launch; that IS orch's record of it.
  // The key is the whole id, so there is nothing to parse out of it — and a key
  // that is not a minted id names no agent orch ever registered.
  if (credential.launch !== null) return { id: credential.launch };
  // A driving session: its harness's session token is the pointer to the row
  // `register-session` minted. The token is environment; the id it resolves to is identity.
  const token = credential.session?.sessionId;
  if (token) {
    const id = agentIdBySessionToken(orchDir, token);
    return id === null ? null : { id };
  }
  // No token: the session IS a process — the harness's own, or the shell that
  // ran this command. Registration filed it under that process, so this
  // resolves the same way, and a plain terminal inside a plexer has an id.
  const process = processOfCaller(credential);
  const id = agentIdByProcess(orchDir, process)
    // No harness marker and no row: a process started inside a live agent's tree is that agent.
    ?? (credential.session === null ? enclosingAgent(orchDir, process) : null);
  return id === null ? null : { id };
}
```
`processOfCaller` (`identity/self.ts:8-10`) combines credential pid with `processStartToken(pid)` and the local host identity; `enclosingAgent` (`identity/ancestry.ts:11-25`) walks OS ancestors and matches a recorded live process.

## Agent liveness: full placement decision and process probe
`placedLiveness` (`process-place.ts:147-163`) decides held presence liveness:

```ts
export function placedLiveness(orchDir: OrchDir, place: AgentPlace, process: StoredProcess | undefined, linked?: ReadonlyMap<HostId, LinkedHost>): Liveness {
  switch (place.kind) {
    case "here":
      return process === undefined ? "dead" : processLiveness(orchDir, process, linked);
    case "linked":
      return hostOffline(orchDir, place.host.id) === null ? "alive" : "unknown";
    case "unreachable":
      return "unknown";
    default: {
      const exhaustive: never = place;
      throw new Error(`unknown agent place ${String(place)}`);
    }
  }
}
```
For a local recorded process, `processLiveness` places it locally and `livenessAt` calls `recordedInstanceIsLive` (`process-place.ts:119-137`). That probe is:

```ts
export function recordedInstanceIsLive(process: LocalProcess, probe: InstanceProbe = OS_PROBE): boolean {
  const { pid, startToken } = process;
  if (!probe.isAlive(pid)) {
    knownStartTokens.delete(pid);
    return false;
  }
  return startToken === null || knownStartToken(pid, probe) === startToken;
}
```
It probes process existence, then checks the OS start token to reject a recycled pid; token probes are platform-specific (Linux `/proc` start ticks, Windows PowerShell process StartTime, otherwise `ps`) (`process-identity.ts:132-139,180-188`). Agent placement/liveness memo is initialized from `agentLocations`, `currentProcesses`, `linkedHosts` (`presence/store.ts:290-315`); agent refresh callbacks update it (`:377-395`), and `probeAllProcesses` reevaluates it (`:398-410`) on orchd's liveness tick (`daemon/server/orchd.ts:260-261`).

## Store-alone answerability
- `capacity`: yes from stored agent views/presence plus configured limits; the total also needs local host identity/name. No process probe, plexer, or remote query is used by the capacity calculation (`policy/capacity.ts:79-112`).
- `runs`: the unfiltered history query (or already-resolved agent key) is store-only; target selection additionally needs caller identity/authorization, settings, presence and plexer inventory (`handlers/fleet.ts:35-50`, `entities/resolve.ts:76-87`).
- `self`: no; identity can require OS process/start-token/ancestor probing, plus host identity and held liveness.
- `status`: no; needs plexer census/session-view data, presence, local host/process facts, and linked-host peer status; bridge attachment is in-memory.
- `resolve-target`: no; entity inventory includes active plexer census, plus settings and caller identity/lease checks.
- `agent-read`: no; needs agent session/result/log/screen source and held PTY / plexer access; linked agents require a peer RPC.
- `questions`: local questions are store-backed, but the route also requires caller/lease visibility and queries linked hosts for their agents' questions.
- `daemon-status`: no; exclusively needs live orchd process/runtime state, not the store.
