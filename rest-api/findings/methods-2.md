# REST lookup, L2 methods (2 of 2)

Source: `packages/orch/src/protocol/methods.ts` (RPC_PARAMS, RPC_RESULTS), `packages/orch/src/daemon/server/handlers/table.ts`, `packages/orch/src/daemon/server/rpc.ts`, streams from `RPC_STREAMS` in `packages/orch/src/protocol/lines.ts:45`.

`gov` means the GOVERNANCE fields: `caller`, `actor`, `actorSpace`, `actorIsOperator`, `steal`, `crossSpace`. Every `gov` method takes them all, all optional.

`harness extension` covers `packages/orch/extensions/*` and `packages/orch/src/agent/*`, the agent-side client a harness bridge runs.

rpc.ts answers none of these 34 methods. Every one is served by `handlers/table.ts` or a handler spread into it.

## Table

method | does | reads or changes state | resource noun | params that name the resource | other params | result | streams | callers | who calls it
--- | --- | --- | --- | --- | --- | --- | --- | --- | ---
doctor | Runs doctor's checks in orchd, and applies every safe fix when fix is true. | reads, or changes when fix is true | daemon | none | fix, only (check names), project (the CLI's project directory) | `{results: CHECK_FINDING[], changes: string[]}` | no | `packages/orch/src/commands/doctor.ts:22` | cli
drop-question | Drops one pending question an agent asked, without an answer. | changes | question | questionId, agentId (the asking agent) | none | OK | no | `packages/orch/extensions/claude/mod.ts:221` | harness extension
end-streams | Ends every CLI stream (orch events, orch monitor) subscribed to this orchd. | changes | daemon | none | none | `{ended: number}` | no | `packages/orch/src/commands/lifecycle/close.ts:87` | cli
enqueue | Adds each text as one task, in order, under one scope and options. All land or none do. | changes | task | scope (agentId, packId, spaceId) | enqueuedBy, texts (array), opts (TASK_OPTIONS) | `{tasks: TASK[]}` | no | `packages/orch/src/commands/queue.ts:109` | cli
environment-labels | Reads the pane labels an agent's environment shows, for its name. | reads | agent | id | none | PANE_LABELS or null | no | `packages/orch/src/agent/harness-bridge.ts:47` | harness extension
fleet | Lists every agent view, presence entry, and entity in the fleet. | reads | agent | none | skipBackends (optional) | `{views: AGENT_VIEW[], presence: PRESENCE_ENTRY[], entities: ENTITY[]}` | no | `packages/orch/src/commands/fleet.ts:9` | cli
grant | Decides a grant request: approve or deny it. | changes | grant | target (the request id) | decision (GRANT_DECISION), gov | `{id, decision, expiresAt}` | no | `packages/orch/src/commands/grant.ts:45`; `packages/orch/src/commands/grant.ts:57` | cli
grant-challenge | Issues the challenge the human signs to approve one grant request. | changes | grant | target (the request id) | gov | `{id, nonce, action: {kind, params}, expiresAt, signer: SIGNER_VIEW}` | no | `packages/orch/src/commands/signer.ts:34` | cli
grant-signed | Takes the human's hex signature over a challenge and approves the request. | changes | grant | target (the request id) | nonce (64 hex), signature (hex), gov | `{id, expiresAt}` | no | `packages/orch/src/commands/signer.ts:36` | cli
grant-signer | Reads the signer orchd holds for this host. | reads | grant | none | none | `{signing: SIGNING_VIEW or null}` | no | `packages/orch/src/commands/signer.ts:15` | cli
grant-signer-set | Sets, changes, or turns off the signer, with an enrolled key when one is named. | changes | grant | to (orch or a signer kind) and key (enrolled key or null) name the signer | gov | union on state: needs-approval `{requestId}`, ready `{keyName}`, or set `{signing: SIGNING_VIEW}` | no | `packages/orch/src/commands/signer.ts:47`; `packages/orch/src/commands/signer.ts:51`; `packages/orch/src/commands/signer.ts:56` | cli
grant-test | Records a test grant request that approves nothing, or uses a test's signed approval once. | changes | grant | test (32 hex id, or null for a new one) | gov | union on state: asked `{requestId, test, signer}` or used `{accepted}` | no | `packages/orch/src/commands/grant.ts:69`; `packages/orch/src/commands/grant.ts:78` | cli
grants | Lists the grant requests on this host and on each linked host, with any host that could not be reached. | reads | grant | none | none | `{requests: GRANT_REQUEST + host[], unreachable: [{host, reason}]}` | no | `packages/orch/src/commands/grant.ts:86` | cli
harness-catalogues | Asks each named harness what models it can run, here or on a linked host. | reads | host | host (null means this machine) | harnesses (ADAPTER_ID[]) | `{catalogues: [{id, models, suggested, compaction, signIn, error}]}` | no | `packages/orch/src/commands/models.ts:32`; `packages/orch/src/commands/machine.ts:22`; `packages/orch/src/daemon/server/handlers/harness.ts:18` (forwards to a linked host) | cli; orchd itself
harness-files-sync | Rewrites each enabled harness's file that settings no longer match, after a settings reread. | changes | setting | none | none | `{written: string[]}` | no | none in `packages/orch/src`, `packages/orch/extensions`, or `packages/web/src` | none found
host-authorize | Logs in once to a host as the person, in a terminal orchd holds under key, to put orch's key there. The login's screen streams on the connection. | changes | host | host (HOST_SETTINGS) | caller, key, cols, rows | OK | yes | `packages/orch/src/commands/host.ts:168` | cli
host-check | Checks a host's link and reports its view. | reads | host | name | none | HOST_LINK_VIEW | no | `packages/orch/src/commands/host.ts:92` | cli
host-forget | Removes a host's link from orch. | changes | host | name | none | `{name}` | no | `packages/orch/src/commands/host.ts:109` | cli
host-key | Gives orch's public key for a host, made the first time it is asked, and how to authorize it there by hand. | changes on first call, reads after | host | host (HOST_SETTINGS) | none | `{publicKey, where, command}` | no | `packages/orch/src/commands/host.ts:225`; `packages/orch/src/commands/host.ts:240` | cli
host-scan | Lists the keys a host presents right now, for the human to confirm. | reads | host | host (HOST_SETTINGS) | caller | `{keys: HOST_KEY[], windows}` | no | `packages/orch/src/commands/host.ts:150` | cli
host-trust | Trusts these keys for a host's links from now on, in place of any it presented before. | changes | host | host (HOST_SETTINGS) | caller, keys (HOST_KEY[]) | OK | no | `packages/orch/src/commands/host.ts:219` | cli
hosts | Lists every linked host with its link view. | reads | host | none | none | `{hosts: HOST_LINK_VIEW[]}` | no | `packages/orch/src/commands/host.ts:86` | cli
lifecycle | Reloads or restarts an agent's harness where it runs, and answers once its bridge is back. | changes | agent | target | request (LIFECYCLE_REQUEST), gov | LIFECYCLE_OUTCOME | no | `packages/orch/src/commands/lifecycle/reload.ts:32`; `packages/web/src/server/orch.ts:128` | cli; web
mail-text | Reads one mail the caller sent or received, by its id or the start of it. | reads | orch | code (mail id or its start) | caller | `{id, text}` | no | `packages/orch/src/commands/orchs.ts:87` | cli
message | Sends a message from one leading orch to another leading orch. | changes | orch | target (recipient orch id) | from (sender orch), text, gov | ACCEPTED | no | `packages/orch/src/commands/orchs.ts:97` | cli
notifier-probe | Reports which notifiers this host can deliver through. | reads | host | host (null means this machine) | none | `{choices: NOTIFIER_CHOICE[]}` | no | `packages/orch/src/commands/settings.ts:354`; `packages/orch/src/commands/setup.ts:221`; `packages/orch/src/daemon/server/handlers/machine.ts:64` (forwards to a linked host) | cli; orchd itself
notify | Receives an agent's state transition or asking event and shows it on that agent's pane. | changes | agent | key | newState and the rest of BRIDGE_NOTIFICATION | OK | no | `packages/orch/src/agent/harness-bridge.ts:62` | harness extension
notify-test | Sends a test event in the given state to every configured notification sink. | changes | setting | none | state (TRANSITION_STATE) | `{results: [{sink, ok}]}` | no | `packages/orch/src/commands/events.ts:135` | cli
orch-pair | Pairs two leading orchs, so each may list and message the other. | changes | orch | orchs (two orch ids) | caller | OK | no | `packages/orch/src/commands/orchs.ts:41` (via PAIR_METHODS) | cli
orch-unpair | Ends a pair between two paired leading orchs. | changes | orch | orchs (two orch ids) | caller | OK | no | `packages/orch/src/commands/orchs.ts:41` (via PAIR_METHODS) | cli
orchs | Lists the leading orchs this caller may see, with the peers it is paired with. | reads | orch | none | caller | `{orchs: PEER_ORCH[]}` | no | `packages/orch/src/commands/orchs.ts:20` | cli
orphans | Lists orphan agents: agents with no live holder. | reads | agent | none | none | `{agents: ORPHAN[]}` | no | `packages/orch/src/commands/lease.ts:47` | cli
owned-agents | Lists the agents the caller holds an open lease on. live keeps only those not known dead. | reads | agent | none | caller, live | `{keys: string[]}` | no | `packages/orch/src/commands/control.ts:129`; `packages/orch/src/commands/lifecycle/index.ts:41` | cli
peer-alive | From a linked host's orchd: whether each of these processes on this host is alive. | reads | agent | processes (HOSTED_PROCESS[]) | none | `{alive: boolean[]}` | no | `packages/orch/src/hosts/link.ts:204` | orchd itself

## Notes

Handlers. All paths are under `packages/orch/src/daemon/server/` unless noted.

- doctor: `handlers/machine.ts:18` doctorRun, dispatched at machine.ts:57
- drop-question: table.ts:258, `handlers/lifecycle.ts` dropAgentQuestion
- end-streams: table.ts:197, `handlers/streams.ts` endStreams
- enqueue: table.ts:151, `handlers/lifecycle.ts` enqueue. Not governed.
- environment-labels: table.ts:110, answered inline
- fleet: table.ts:240, `handlers/fleet.ts` fleetSnapshot
- grant: table.ts:228, `handlers/grant-linked.ts` decideGrantAnywhere
- grant-challenge: table.ts:229, `handlers/grant-linked.ts` challengeGrantAnywhere
- grant-signed: table.ts:230, `handlers/grant-linked.ts` approveSignedAnywhere
- grant-signer: table.ts:186, `handlers/grant-signer.ts` readSigner
- grant-signer-set: table.ts:232, `handlers/grant-signer.ts` setSigner
- grant-test: table.ts:231, `handlers/grant-signer.ts` testSigner
- grants: table.ts:185, `handlers/grant-linked.ts` listGrantsEverywhere
- harness-catalogues: table.ts:214, `handlers/harness.ts` harnessCatalogues
- harness-files-sync: table.ts:217, `handlers/harness.ts:51` syncHarnessFiles
- host-authorize: table.ts:193, `handlers/host-add.ts` authorizeHostHandler
- host-check: table.ts:188, `handlers/host.ts` checkHost
- host-forget: table.ts:189, `handlers/host.ts` forgetHost
- host-key: table.ts:192, `handlers/host-add.ts` hostKey
- host-scan: table.ts:190, `handlers/host-add.ts` scanHost
- host-trust: table.ts:191, `handlers/host-add.ts` trustHost
- hosts: table.ts:187, answered inline from `state.hosts.views()`
- lifecycle: table.ts:164, `handlers/relaunch.ts` applyLifecycle
- mail-text: table.ts:255, `mail.ts` readMail
- message: table.ts:153, `handlers/write.ts` message
- notifier-probe: `handlers/machine.ts:61`
- notify: table.ts:120, answered inline
- notify-test: `handlers/machine.ts:72` notifyTest
- orch-pair: table.ts:253, `peer-orchs.ts` pairOrchs
- orch-unpair: table.ts:254, `peer-orchs.ts` unpairOrchs
- orchs: table.ts:252, `peer-orchs.ts` peerOrchs
- orphans: table.ts:251, `handlers/lease.ts` orphans
- owned-agents: table.ts:250, `handlers/owned.ts` ownedAgents
- peer-alive: `handlers/peer.ts:46`, spread into table.ts:220

Streams. Per `RPC_STREAMS` in `packages/orch/src/protocol/lines.ts:45`, only `host-authorize` (SCREEN_LINE) streams in this list.

Callers outside the brief's scope. `packages/orch/test/helpers/rpc-handlers.ts` names `harness-files-sync`. It is a test, so it is not counted above.

Rows the lead should check:
- harness-files-sync has no caller in src, extensions, or web. Only its handler (table.ts:217) and the test helper name it.
- orch-pair and orch-unpair are sent through the `PAIR_METHODS` map at `packages/orch/src/commands/orchs.ts:27`, so a literal grep for the method name misses the call site. Both rows cite orchs.ts:41.
- peer-alive is called by orchd's own link to a linked host (`packages/orch/src/hosts/link.ts:204`). It is answered by that host's orchd, so the lead may want it under peer orchd, not under orchd itself.

Nouns outside the list. `mail-text` and `message` have no mail noun, so both are marked `orch`, since they move mail between leading orchs. `notify-test` and `harness-files-sync` are marked `setting`, since they act on the notification and harness settings. `doctor`, `end-streams` are marked `daemon`.
