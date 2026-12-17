# TypeScript host identity callers and store skew error

## Part 1: host identity

### Table 1 — production calls

| site | function called | enclosing function | field read | holder in scope |
|---|---|---|---|---|
| src/local-process.ts:24 | boxHostIds | localProcessOf | whole value | none: params only |
| src/local-process.ts:29 | hostIdentity | hostedHere | .id | none: params only |
| src/process-place.ts:40 | hostIdentity | isHere | .id | none: params only |
| src/control/close-attempt.ts:147 | hostIdentity | recordedHere | .id, .name | none: params only |
| src/entities/close-targets.ts:30 | hostIdentity | close-target creation | whole value | none: params only |
| src/entities/close-targets.ts:38 | hostIdentity | close-target creation | whole value | none: params only |
| src/entities/close-targets.ts:77 | hostIdentity | closeTargetAt | .id | none: params only |
| src/entities/inventory.ts:104 | hostIdentity | entityHost | whole value | none: params only |
| src/hosts/greeting.ts:9 | hostIdentity | hostGreeting | whole value | none: params only |
| src/hosts/keys.ts:38 | hostIdentity | key generation | .name | none: params only |
| src/hosts/link.ts:700 | hostIdentity | link operation | .id | this: HostLink |
| src/store/spawn-registration.ts:54 | hostIdentity | registerSpawnedAgent | whole value | none: params only |
| src/daemon/server/capacity.ts:19 | hostIdentity | capacity | whole value | none: params only |
| src/daemon/server/held-ending.ts:18 | hostIdentity | held-ending handler | .name | state: DaemonState |
| src/daemon/server/session-registry.ts:30 | hostIdentity | verifiedSessionProcess | whole value | none: params only |
| src/daemon/server/session-registry.ts:60 | hostIdentity | session registration | whole value | none: params only |
| src/daemon/server/work-loop.ts:146 | hostIdentity | work loop | whole value | state: DaemonState |
| src/daemon/server/handlers/host-add.ts:33 | hostIdentity | handler | .id | state: DaemonState |
| src/daemon/server/handlers/host-add.ts:52 | hostIdentity | handler | .id | state: DaemonState |
| src/daemon/server/handlers/lifecycle.ts:373 | hostIdentity | handler | .id | state: DaemonState |
| src/daemon/server/handlers/machine.ts:45 | hostIdentity | handler | whole value | state: DaemonState |
| src/daemon/server/handlers/screen.ts:91 | hostIdentity | here | .name | none: params only |
| src/daemon/server/handlers/status.ts:38 | hostIdentity | hostRows | .id | state: DaemonState |
| src/daemon/server/handlers/write.ts:45 | hostIdentity | event construction | whole value | state: DaemonState |
| src/daemon/server/spawn/admission.ts:56 | hostIdentity | livePackMembers | whole value | none: params only |
| src/daemon/server/spawn/admission.ts:138 | hostIdentity | assertHostCapacity | whole value | none: params only |
| src/daemon/server/spawn/admission.ts:148 | hostIdentity | assertHostCapacity | .name | none: params only |
| src/daemon/server/spawn/placement.ts:151 | hostIdentity | registerSpawnedTabAgent | .id | services: DaemonContext |
| src/daemon/server/spawn/viewers.ts:65 | hostIdentity | viewerHost | .name | none: params only |
| src/hosts/identity.ts:72 | hostIdentity | boxHostIds | .id | module state |

*Table 1 rows: 30.* Some parameter-only calls are reached by service/daemon code; chains are omitted where not established in this lookup.

### Table 2 — tests

| site | function called | enclosing function | field read | holder in scope |
|---|---|---|---|---|
| test/a-row-is-not-a-pane.test.ts:64 | hostIdentity | seedAgentInPane | whole value | none (test fixture) |
| test/acp-agents.test.ts:118 | hostIdentity | an agent in the tui form takes a report-status and a report-result as before (test scope) | whole value | none (test fixture) |
| test/acp-far.test.ts:50 | hostIdentity | acpThere | whole value | none (test fixture) |
| test/agent-key-is-minted-id.test.ts:210 | hostIdentity | leased | whole value | none (test fixture) |
| test/agent-origin.test.ts:29 | hostIdentity | spawned | whole value | none (test fixture) |
| test/agent-read.test.ts:35 | hostIdentity | storeWithAgent | whole value | none (test fixture) |
| test/agent-view.test.ts:42 | hostIdentity | an agent with no environment rows has every axis absent, not defaulted (test scope) | whole value | none (test fixture) |
| test/agent-view.test.ts:47 | hostIdentity | an agent with no environment rows has every axis absent, not defaulted (test scope) | whole value | none (test fixture) |
| test/agent-view.test.ts:54 | hostIdentity | each axis composes independently, and moving one leaves identity untouched (test scope) | whole value | none (test fixture) |
| test/agent-view.test.ts:62 | hostIdentity | each axis composes independently, and moving one leaves identity untouched (test scope) | whole value | none (test fixture) |
| test/agent-view.test.ts:78 | hostIdentity | tuning is not environment: it survives a move (test scope) | whole value | none (test fixture) |
| test/agent-view.test.ts:88 | hostIdentity | ownership reads as a live lease, and a released one is not ownership (test scope) | whole value | none (test fixture) |
| test/agent-view.test.ts:89 | hostIdentity | ownership reads as a live lease, and a released one is not ownership (test scope) | whole value | none (test fixture) |
| test/agent-view.test.ts:103 | hostIdentity | provenance is on the view and is not the same fact as ownership (test scope) | whole value | none (test fixture) |
| test/agent-view.test.ts:104 | hostIdentity | provenance is on the view and is not the same fact as ownership (test scope) | whole value | none (test fixture) |
| test/agent-view.test.ts:113 | hostIdentity | provenance carries the spawner (test scope) | whole value | none (test fixture) |
| test/agent-view.test.ts:114 | hostIdentity | provenance carries the spawner (test scope) | whole value | none (test fixture) |
| test/agent-view.test.ts:131 | hostIdentity | an agent with no spawner reports no spawner name (test scope) | whole value | none (test fixture) |
| test/agent-view.test.ts:140 | hostIdentity | agentViews is oldest-first and liveAgentViews drops ended agents (test scope) | whole value | none (test fixture) |
| test/agent-view.test.ts:141 | hostIdentity | agentViews is oldest-first and liveAgentViews drops ended agents (test scope) | whole value | none (test fixture) |
| test/agent-view.test.ts:174 | hostIdentity | the composed shape is exactly the axis list and the location, with nothing extra and nothing missing (test scope) | whole value | none (test fixture) |
| test/ambiguous-target-says-what-to-do.test.ts:32 | hostIdentity | view | whole value | none (test fixture) |
| test/attach-screen.test.ts:109 | hostIdentity | hereAgent | whole value | none (test fixture) |
| test/attach-screen.test.ts:178 | hostIdentity | streams a snapshot first and then the output; input and resize reach the holder (test scope) | whole value | none (test fixture) |
| test/attach-screen.test.ts:233 | hostIdentity | relays the far holder (test scope) | whole value | none (test fixture) |
| test/attach-screen.test.ts:235 | hostIdentity | relays the far holder (test scope) | whole value | none (test fixture) |
| test/attach-screen.test.ts:235 | hostIdentity | relays the far holder (test scope) | whole value | none (test fixture) |
| test/attach-screen.test.ts:271 | hostIdentity | a far orchd refuses a screen its peer did not ask it to run (test scope) | whole value | none (test fixture) |
| test/backend-orca-hud.test.ts:45 | hostIdentity | seedPaneAgent | whole value | none (test fixture) |
| test/broker-governance.test.ts:23 | hostIdentity | freshDir | whole value | none (test fixture) |
| test/broker-governance.test.ts:36 | hostIdentity | agent | whole value | none (test fixture) |
| test/broker-ownership.test.ts:23 | hostIdentity | agent | whole value | none (test fixture) |
| test/caller-kind.test.ts:138 | hostIdentity | self answers with the process and token orchd stored at registration (test scope) | whole value | none (test fixture) |
| test/census-asks-plexers-in-use.test.ts:60 | hostIdentity | seedAgentInTmux | whole value | none (test fixture) |
| test/claim-agent.test.ts:14 | hostIdentity | agent | whole value | none (test fixture) |
| test/close-authority.test.ts:24 | hostIdentity | fixture | whole value | none (test fixture) |
| test/close-authority.test.ts:25 | hostIdentity | fixture | whole value | none (test fixture) |
| test/close-authority.test.ts:26 | hostIdentity | fixture | whole value | none (test fixture) |
| test/close-authority.test.ts:27 | hostIdentity | fixture | whole value | none (test fixture) |
| test/close-authority.test.ts:28 | hostIdentity | fixture | whole value | none (test fixture) |
| test/command-space-fields.test.ts:41 | hostIdentity | writeAgent | whole value | none (test fixture) |
| test/commands-events.test.ts:21 | hostIdentity | transition | whole value | none (test fixture) |
| test/commands-events.test.ts:72 | hostIdentity | the monitor shows only the monitor.on states and every worker message (test scope) | whole value | none (test fixture) |
| test/commands-events.test.ts:73 | hostIdentity | the monitor shows only the monitor.on states and every worker message (test scope) | whole value | none (test fixture) |
| test/commands-events.test.ts:79 | hostIdentity | the monitor shows only the monitor.on states and every worker message (test scope) | whole value | none (test fixture) |
| test/commands-events.test.ts:80 | hostIdentity | the monitor shows only the monitor.on states and every worker message (test scope) | whole value | none (test fixture) |
| test/commands-events.test.ts:135 | hostIdentity | renders opaque plexer coordinates without relabeling them as spaces (test scope) | whole value | none (test fixture) |
| test/commands-events.test.ts:156 | hostIdentity | a message line is its code, its sender, then the text, and nothing else (test scope) | whole value | none (test fixture) |
| test/commands-events.test.ts:161 | hostIdentity | a message with no sender drops the from (test scope) | whole value | none (test fixture) |
| test/commands-events.test.ts:167 | hostIdentity | a message past monitor.summary_chars keeps its start in view and ends cut (test scope) | whole value | none (test fixture) |
| test/commands-events.test.ts:177 | hostIdentity | a done line keeps the report up to monitor.summary_chars, then marks the cut (test scope) | whole value | none (test fixture) |
| test/commands-events.test.ts:185 | hostIdentity | an agent in no space gets no empty bracket on its line (test scope) | whole value | none (test fixture) |
| test/commands-events.test.ts:191 | hostIdentity | an event line says what happened, never the fleet (test scope) | whole value | none (test fixture) |
| test/commands-events.test.ts:199 | hostIdentity | rejects malformed event and labels sinks (test scope) | whole value | none (test fixture) |
| test/commands-events.test.ts:219 | hostIdentity | a session hears its workers and its mail, never its own transitions (test scope) | whole value | none (test fixture) |
| test/commands-lease.test.ts:55 | hostIdentity | agent | whole value | none (test fixture) |
| test/commands-results.test.ts:76 | hostIdentity | seedLiveAgent | whole value | none (test fixture) |
| test/commands-results.test.ts:123 | hostIdentity | commands/results (test scope) | whole value | none (test fixture) |
| test/commands-results.test.ts:144 | hostIdentity | commands/results (test scope) | whole value | none (test fixture) |
| test/commands-results.test.ts:151 | hostIdentity | commands/results (test scope) | whole value | none (test fixture) |
| test/commands-runs.test.ts:67 | hostIdentity | seedPresence | whole value | none (test fixture) |
| test/commands-status.test.ts:31 | hostIdentity | entityFixture | whole value | none (test fixture) |
| test/commands-status.test.ts:129 | hostIdentity | --agent resolves a name through orchd to the agent (test scope) | whole value | none (test fixture) |
| test/commands-status.test.ts:217 | hostIdentity | shared status row carries presence-derived fields (test scope) | whole value | none (test fixture) |
| test/commands-status.test.ts:237 | hostIdentity | lease-backed status attribution distinguishes my lease, another lease, and unleased rows (test scope) | whole value | none (test fixture) |
| test/commands-status.test.ts:238 | hostIdentity | lease-backed status attribution distinguishes my lease, another lease, and unleased rows (test scope) | whole value | none (test fixture) |
| test/commands-status.test.ts:239 | hostIdentity | lease-backed status attribution distinguishes my lease, another lease, and unleased rows (test scope) | whole value | none (test fixture) |
| test/council-command.test.ts:56 | hostIdentity | setup | whole value | none (test fixture) |
| test/council-handlers.test.ts:32 | hostIdentity | seeded | whole value | none (test fixture) |
| test/council-score-run.test.ts:23 | hostIdentity | fixture | whole value | none (test fixture) |
| test/cross-pack-result-delivery.test.ts:52 | hostIdentity | fixture | whole value | none (test fixture) |
| test/cross-pack-result-delivery.test.ts:53 | hostIdentity | fixture | whole value | none (test fixture) |
| test/cross-pack-result-delivery.test.ts:54 | hostIdentity | fixture | whole value | none (test fixture) |
| test/daemon-decision-trail.test.ts:41 | hostIdentity | agent | whole value | none (test fixture) |
| test/daemon-events.test.ts:59 | hostIdentity | seedAgent | whole value | none (test fixture) |
| test/daemon-events.test.ts:473 | hostIdentity | presence transitions use the normalized agent name after rename (test scope) | whole value | none (test fixture) |
| test/daemon-events.test.ts:485 | hostIdentity | status rows preserve the complete asking transition payload (test scope) | whole value | none (test fixture) |
| test/daemon-events.test.ts:625 | hostIdentity | a reported event is published about its agent, with its time and a summary cut at the setting (test scope) | whole value | none (test fixture) |
| test/daemon-rpc-identity.test.ts:42 | hostIdentity | claim-identity stamps a minted id (test scope) | whole value | none (test fixture) |
| test/daemon-rpc.test.ts:48 | hostIdentity | transitionEvent | whole value | none (test fixture) |
| test/daemon-rpc.test.ts:299 | hostIdentity | hello returns live spawned agents with no live holder, never a root (test scope) | whole value | none (test fixture) |
| test/daemon-rpc.test.ts:300 | hostIdentity | hello returns live spawned agents with no live holder, never a root (test scope) | whole value | none (test fixture) |
| test/daemon-rpc.test.ts:301 | hostIdentity | hello returns live spawned agents with no live holder, never a root (test scope) | whole value | none (test fixture) |
| test/daemon-rpc.test.ts:302 | hostIdentity | hello returns live spawned agents with no live holder, never a root (test scope) | whole value | none (test fixture) |
| test/daemon-rpc.test.ts:303 | hostIdentity | hello returns live spawned agents with no live holder, never a root (test scope) | whole value | none (test fixture) |
| test/daemon-status-lease.test.ts:24 | hostIdentity | fixture | whole value | none (test fixture) |
| test/environment-dictates-what-is-possible.test.ts:42 | hostIdentity | seedAgent | whole value | none (test fixture) |
| test/event-bus.test.ts:8 | hostIdentity | event | whole value | none (test fixture) |
| test/event-identity.test.ts:27 | hostIdentity | transition | whole value | none (test fixture) |
| test/events-open-with-pending-questions.test.ts:26 | hostIdentity | a late watcher receives every open question through the event writer (test scope) | whole value | none (test fixture) |
| test/governance-stamp.test.ts:73 | hostIdentity | a write a linked host (test scope) | whole value | none (test fixture) |
| test/held-read.test.ts:280 | hostIdentity | every row says what it is, who made it, where it runs and when it was made (test scope) | whole value | none (test fixture) |
| test/held-read.test.ts:283 | hostIdentity | every row says what it is, who made it, where it runs and when it was made (test scope) | whole value | none (test fixture) |
| test/held-read.test.ts:285 | hostIdentity | every row says what it is, who made it, where it runs and when it was made (test scope) | whole value | none (test fixture) |
| test/held-read.test.ts:285 | hostIdentity | every row says what it is, who made it, where it runs and when it was made (test scope) | whole value | none (test fixture) |
| test/held-read.test.ts:312 | hostIdentity | an agent that ended because its host (test scope) | whole value | none (test fixture) |
| test/held-read.test.ts:317 | hostIdentity | an agent that ended because its host (test scope) | whole value | none (test fixture) |
| test/held-spawn.test.ts:129 | hostIdentity | ask | whole value | none (test fixture) |
| test/hello-environment.test.ts:53 | hostIdentity | register | whole value | none (test fixture) |
| test/helpers/agent.ts:38 | hostIdentity | seedOrch | whole value | none (test fixture) |
| test/helpers/agent.ts:62 | hostIdentity | seedAgentRow | whole value | none (test fixture) |
| test/helpers/agent.ts:90 | hostIdentity | seedOperator | whole value | none (test fixture) |
| test/helpers/agent.ts:126 | hostIdentity | seedAgent | whole value | none (test fixture) |
| test/helpers/agent.ts:137 | hostIdentity | seedLiveProcess | whole value | none (test fixture) |
| test/helpers/events.ts:4 | hostIdentity | module scope | whole value | none (test fixture) |
| test/helpers/far-orchd.ts:86 | hostIdentity | startFarOrchd | whole value | none (test fixture) |
| test/helpers/held-far.ts:108 | hostIdentity | heldFarAgent | whole value | none (test fixture) |
| test/helpers/host.ts:14 | hostIdentity | hosted | whole value | none (test fixture) |
| test/helpers/status-row.ts:14 | hostIdentity | statusRowFixture | whole value | none (test fixture) |
| test/helpers/views.ts:14 | hostIdentity | agentViewFixture | whole value | none (test fixture) |
| test/herdr-hud-environment.test.ts:34 | hostIdentity | seedPaneAgent | whole value | none (test fixture) |
| test/herdr-notify-hardening.test.ts:70 | hostIdentity | event | whole value | none (test fixture) |
| test/holder-death-costs-a-driver.test.ts:33 | hostIdentity | fixture | whole value | none (test fixture) |
| test/holder-death-costs-a-driver.test.ts:34 | hostIdentity | fixture | whole value | none (test fixture) |
| test/holder-death-costs-a-driver.test.ts:89 | hostIdentity | it receives no new work: the death hands the agent to nobody (test scope) | whole value | none (test fixture) |
| test/host-identity.test.ts:7 | hostIdentity | is a hashed id, the same on every call, never the hostname (test scope) | whole value | none (test fixture) |
| test/host-identity.test.ts:9 | hostIdentity | is a hashed id, the same on every call, never the hostname (test scope) | whole value | none (test fixture) |
| test/hosts-authorize.test.ts:37 | hostIdentity | logs in as the person with their own ssh setup, checked against the key they confirmed (test scope) | whole value | none (test fixture) |
| test/hosts-authorize.test.ts:48 | hostIdentity | on a Windows host, hands PowerShell the script encoded, whatever shell sshd runs (test scope) | whole value | none (test fixture) |
| test/hosts-authorize.test.ts:50 | hostIdentity | on a Windows host, hands PowerShell the script encoded, whatever shell sshd runs (test scope) | whole value | none (test fixture) |
| test/hosts-authorize.test.ts:55 | hostIdentity | on a POSIX host, runs the script through sh (test scope) | whole value | none (test fixture) |
| test/hosts-authorize.test.ts:63 | hostIdentity | for WSL, fills in the WSL account (test scope) | whole value | none (test fixture) |
| test/hosts-authorize.test.ts:73 | hostIdentity | for Windows itself, finds orch on the Windows PATH and pins no shell (test scope) | whole value | none (test fixture) |
| test/hosts-authorize.test.ts:74 | hostIdentity | for Windows itself, finds orch on the Windows PATH and pins no shell (test scope) | whole value | none (test fixture) |
| test/hosts-authorize.test.ts:80 | hostIdentity | drops any line orch (test scope) | whole value | none (test fixture) |
| test/hosts-authorize.test.ts:102 | hostIdentity | the POSIX script, run (test scope) | whole value | none (test fixture) |
| test/hosts-authorize.test.ts:104 | hostIdentity | the POSIX script, run (test scope) | whole value | none (test fixture) |
| test/hosts-link.test.ts:171 | hostIdentity | farAgent | whole value | none (test fixture) |
| test/hosts-link.test.ts:180 | hostIdentity | transition | whole value | none (test fixture) |
| test/hosts-link.test.ts:278 | hostIdentity | a first link reloads the state of this host (test scope) | whole value | none (test fixture) |
| test/hosts-link.test.ts:302 | hostIdentity | a dropped link resumes right after the last event taken: what it missed comes once, and nothing is reloaded (test scope) | whole value | none (test fixture) |
| test/hosts-link.test.ts:323 | hostIdentity | a place read from a store the far host has since replaced is dropped: the far orchd demands a reload, and the place moves back (test scope) | whole value | none (test fixture) |
| test/hosts-link.test.ts:349 | hostIdentity | a place older than links.resume_max_age_ms is not resumed from: the state is reloaded (test scope) | whole value | none (test fixture) |
| test/hosts-link.test.ts:506 | hostIdentity | an agent on a linked host is read from that host (test scope) | whole value | none (test fixture) |
| test/hosts-link.test.ts:527 | hostIdentity | a dispatch to an agent on a linked host is delivered by that host (test scope) | whole value | none (test fixture) |
| test/hosts-link.test.ts:544 | hostIdentity | a worker dispatch to a linked agent is composed there, with that host (test scope) | whole value | none (test fixture) |
| test/hosts-link.test.ts:545 | hostIdentity | a worker dispatch to a linked agent is composed there, with that host (test scope) | whole value | none (test fixture) |
| test/hosts-link.test.ts:559 | hostIdentity | closing an agent on a linked host closes it there, then records the ending here (test scope) | whole value | none (test fixture) |
| test/hosts-link.test.ts:570 | hostIdentity | abort reaches an agent on a linked host past a live foreign lease: kill verbs are never gated (test scope) | whole value | none (test fixture) |
| test/hosts-link.test.ts:574 | hostIdentity | abort reaches an agent on a linked host past a live foreign lease: kill verbs are never gated (test scope) | whole value | none (test fixture) |
| test/hosts-link.test.ts:586 | hostIdentity | a lifecycle target on a linked host resolves to that host by name, never to a pane here (test scope) | whole value | none (test fixture) |
| test/hosts-link.test.ts:594 | hostIdentity | renaming an agent on a linked host renames it in both stores, and its host answers for the border (test scope) | whole value | none (test fixture) |
| test/hosts-link.test.ts:604 | hostIdentity | clearing the session of an agent on a linked host is that host (test scope) | whole value | none (test fixture) |
| test/hosts-link.test.ts:614 | hostIdentity | an agent on a host orch has no link to refuses a drive by name, and nothing is queued here (test scope) | whole value | none (test fixture) |
| test/hosts-link.test.ts:626 | hostIdentity | a question an agent on a linked host asks is listed here, read from that host (test scope) | whole value | none (test fixture) |
| test/hosts-link.test.ts:640 | hostIdentity | a message naming a question on an agent on a linked host is that host (test scope) | whole value | none (test fixture) |
| test/hosts-serve.test.ts:122 | hostIdentity | farAgentWithResult | whole value | none (test fixture) |
| test/lease-authority.test.ts:39 | hostIdentity | fixture | whole value | none (test fixture) |
| test/lease-authority.test.ts:44 | hostIdentity | agent | whole value | none (test fixture) |
| test/lease-authority.test.ts:237 | hostIdentity | a self-registering session gets <harness>-<first 8 of its id> (test scope) | whole value | none (test fixture) |
| test/lifecycle-targets.test.ts:28 | hostIdentity | view | whole value | none (test fixture) |
| test/nested-spawn-unleased.test.ts:28 | hostIdentity | fixture | whole value | none (test fixture) |
| test/nested-spawn-unleased.test.ts:29 | hostIdentity | fixture | whole value | none (test fixture) |
| test/nested-spawn-unleased.test.ts:30 | hostIdentity | fixture | whole value | none (test fixture) |
| test/no-sibling-relay.test.ts:85 | hostIdentity | a spawner recorded by orch but with no live status refuses by NAME and still says to report (test scope) | whole value | none (test fixture) |
| test/notifier-adapters.test.ts:13 | hostIdentity | settings | whole value | none (test fixture) |
| test/notify-event.test.ts:15 | hostIdentity | module scope | whole value | none (test fixture) |
| test/notify-event.test.ts:23 | hostIdentity | module scope | whole value | none (test fixture) |
| test/notify-event.test.ts:32 | hostIdentity | module scope | whole value | none (test fixture) |
| test/notify-event.test.ts:40 | hostIdentity | module scope | whole value | none (test fixture) |
| test/notify-event.test.ts:47 | hostIdentity | module scope | whole value | none (test fixture) |
| test/notify-events-format.test.ts:65 | hostIdentity | event | whole value | none (test fixture) |
| test/notify-events-format.test.ts:134 | hostIdentity | message notification titles contain delivered mail text (test scope) | whole value | none (test fixture) |
| test/notify-events-format.test.ts:165 | hostIdentity | webhook payload includes space and spaceColor (test scope) | whole value | none (test fixture) |
| test/notify-events-format.test.ts:203 | hostIdentity | transitionEventFromRow composes the space from the agent (test scope) | whole value | none (test fixture) |
| test/notify-router.test.ts:14 | hostIdentity | settings | whole value | none (test fixture) |
| test/notify-sinks.test.ts:13 | hostIdentity | settings | whole value | none (test fixture) |
| test/notify.test.ts:13 | hostIdentity | settings | whole value | none (test fixture) |
| test/one-writer-records-a-spawned-agent.test.ts:69 | hostIdentity | registerSpawnedAgent alone writes the COMPLETE record — space and lease included (test scope) | whole value | none (test fixture) |
| test/orchd-rpc-http.test.ts:80 | hostIdentity | watchedEvent | whole value | none (test fixture) |
| test/orchd-rpc-reconnect.test.ts:22 | hostIdentity | transitionEvent | whole value | none (test fixture) |
| test/orchd-rpc-replay.test.ts:18 | hostIdentity | transitionEvent | whole value | none (test fixture) |
| test/orchd-rpc-replay.test.ts:50 | hostIdentity | a linked host resumes from a place in this log, and only with events about its own agents (test scope) | whole value | none (test fixture) |
| test/orchd-rpc-subscribe.test.ts:15 | hostIdentity | event | whole value | none (test fixture) |
| test/pack-gets-its-own-home.test.ts:72 | hostIdentity | seedOrch | whole value | none (test fixture) |
| test/pack-membership.test.ts:39 | hostIdentity | spawn | whole value | none (test fixture) |
| test/peer-identity.test.ts:37 | hostIdentity | daemonWithSpawner | whole value | none (test fixture) |
| test/peer-identity.test.ts:253 | hostIdentity | \ (test scope) | whole value | none (test fixture) |
| test/peer-lease-visibility.test.ts:50 | hostIdentity | fixture | whole value | none (test fixture) |
| test/peer-orchs.test.ts:73 | hostIdentity | seedSession | whole value | none (test fixture) |
| test/peer-orchs.test.ts:222 | hostIdentity | lists the live leading orchs paired with the caller, never an unpaired one, a dead one, or a worker (test scope) | whole value | none (test fixture) |
| test/port-seam-channel.test.ts:111 | hostIdentity | live session delivery settles mail without a bridge or pane route (test scope) | whole value | none (test fixture) |
| test/port-seam-channel.test.ts:214 | hostIdentity | session | whole value | none (test fixture) |
| test/reap-picker.test.ts:93 | hostIdentity | cmdReap (test scope) | whole value | none (test fixture) |
| test/reap-walks-provenance.test.ts:30 | hostIdentity | fixture | whole value | none (test fixture) |
| test/reap-walks-provenance.test.ts:31 | hostIdentity | fixture | whole value | none (test fixture) |
| test/reap-walks-provenance.test.ts:32 | hostIdentity | fixture | whole value | none (test fixture) |
| test/restart-form.test.ts:189 | hostIdentity | a backend that does not offer the stdio the form needs (test scope) | whole value | none (test fixture) |
| test/restart-form.test.ts:288 | hostIdentity | a tui agent on a backend with no pipes, restarted to acp, is refused and keeps running in tui (test scope) | whole value | none (test fixture) |
| test/routing-hardening.test.ts:28 | hostIdentity | seedPack | whole value | none (test fixture) |
| test/session-log.test.ts:66 | hostIdentity | readAgent reads an orchd transcript for a recorded form (test scope) | whole value | none (test fixture) |
| test/session-provenance.test.ts:76 | hostIdentity | seedEnclosingWorker | whole value | none (test fixture) |
| test/session-provenance.test.ts:112 | hostIdentity | the store refuses an operator row with a spawner (test scope) | whole value | none (test fixture) |
| test/session-refresh-repoints-identity.test.ts:27 | hostIdentity | session | whole value | none (test fixture) |
| test/session-refresh-repoints-identity.test.ts:35 | hostIdentity | same process with a new token repoints the existing agent and preserves its lease (test scope) | whole value | none (test fixture) |
| test/session-sees-only-held-agents.test.ts:70 | hostIdentity | an operator sees every agent in every space (test scope) | whole value | none (test fixture) |
| test/session-sees-only-held-agents.test.ts:71 | hostIdentity | an operator sees every agent in every space (test scope) | whole value | none (test fixture) |
| test/session-sees-only-held-agents.test.ts:72 | hostIdentity | an operator sees every agent in every space (test scope) | whole value | none (test fixture) |
| test/session-sees-only-held-agents.test.ts:99 | hostIdentity | an operator sees every agent in every space (test scope) | whole value | none (test fixture) |
| test/session-sees-only-held-agents.test.ts:100 | hostIdentity | an operator sees every agent in every space (test scope) | whole value | none (test fixture) |
| test/session-sees-only-held-agents.test.ts:101 | hostIdentity | an operator sees every agent in every space (test scope) | whole value | none (test fixture) |
| test/session-sees-only-held-agents.test.ts:157 | hostIdentity | an operator sees every agent in every space (test scope) | whole value | none (test fixture) |
| test/session-sees-only-held-agents.test.ts:158 | hostIdentity | an operator sees every agent in every space (test scope) | whole value | none (test fixture) |
| test/session-sees-only-held-agents.test.ts:159 | hostIdentity | an operator sees every agent in every space (test scope) | whole value | none (test fixture) |
| test/session-sees-only-held-agents.test.ts:160 | hostIdentity | an operator sees every agent in every space (test scope) | whole value | none (test fixture) |
| test/smoke-seed.ts:43 | hostIdentity | module scope | whole value | none (test fixture) |
| test/space-policy.test.ts:59 | hostIdentity | placeAgent | whole value | none (test fixture) |
| test/space-policy.test.ts:75 | hostIdentity | placeAgentIn | whole value | none (test fixture) |
| test/space-policy.test.ts:109 | hostIdentity | placing an agent in a space nobody created is refused, not minted (test scope) | whole value | none (test fixture) |
| test/space-walls.test.ts:46 | hostIdentity | fakeEntity | whole value | none (test fixture) |
| test/spawn-identity.test.ts:219 | hostIdentity | a spawn into a space writes agent_spaces, and the composer reads it back (test scope) | whole value | none (test fixture) |
| test/spawn-identity.test.ts:227 | hostIdentity | a spawn into a space writes agent_spaces, and the composer reads it back (test scope) | whole value | none (test fixture) |
| test/spawn-identity.test.ts:239 | hostIdentity | a spawn stating no space records NO ROW — a missing axis is a missing row (test scope) | whole value | none (test fixture) |
| test/spawn-identity.test.ts:245 | hostIdentity | a spawn stating no space records NO ROW — a missing axis is a missing row (test scope) | whole value | none (test fixture) |
| test/spawn-identity.test.ts:256 | hostIdentity | moving an agent to another space closes the old interval and keeps its identity (test scope) | whole value | none (test fixture) |
| test/spawn-limits.test.ts:111 | hostIdentity | global boundary refusal data counts the whole request (test scope) | whole value | none (test fixture) |
| test/spawn-limits.test.ts:137 | hostIdentity | uncapped space is bounded only by global count (test scope) | whole value | none (test fixture) |
| test/spawn-limits.test.ts:148 | hostIdentity | the total is this host (test scope) | whole value | none (test fixture) |
| test/spawn-names.test.ts:32 | hostIdentity | seedAgent | whole value | none (test fixture) |
| test/spawn-placement.test.ts:65 | hostIdentity | seedOrch | whole value | none (test fixture) |
| test/spawn-registry.test.ts:21 | hostIdentity | fixture | whole value | none (test fixture) |
| test/spawn-registry.test.ts:41 | hostIdentity | register | whole value | none (test fixture) |
| test/spawn-registry.test.ts:59 | hostIdentity | writes the hub, environment, tuning, and lease (test scope) | whole value | none (test fixture) |
| test/spawn-viewers.test.ts:215 | hostIdentity | a caller in a plexer gets one pane requested, running orch attach for the agent (test scope) | whole value | none (test fixture) |
| test/status-renders-one-row-shape.test.ts:35 | hostIdentity | entityWithQuestion | whole value | none (test fixture) |
| test/status-unleased.test.ts:24 | hostIdentity | fixture | whole value | none (test fixture) |
| test/status-unleased.test.ts:25 | hostIdentity | fixture | whole value | none (test fixture) |
| test/status-unleased.test.ts:26 | hostIdentity | fixture | whole value | none (test fixture) |
| test/status-unleased.test.ts:43 | hostIdentity | entity | whole value | none (test fixture) |
| test/store-agent-rows.test.ts:17 | hostIdentity | agent | whole value | none (test fixture) |
| test/store-agent-rows.test.ts:23 | hostIdentity | insertAgent writes both NULL; agentById reads both back (test scope) | whole value | none (test fixture) |
| test/store-agent-rows.test.ts:31 | hostIdentity | unknown harness is rejected by the foreign key (test scope) | whole value | none (test fixture) |
| test/store-agent-rows.test.ts:32 | hostIdentity | unknown spawnedBy is rejected by the foreign key (test scope) | whole value | none (test fixture) |
| test/store-agent-rows.test.ts:33 | hostIdentity | label maps both null and a value (test scope) | whole value | none (test fixture) |
| test/store-agent-rows.test.ts:33 | hostIdentity | label maps both null and a value (test scope) | whole value | none (test fixture) |
| test/store-agent-rows.test.ts:34 | hostIdentity | created_at is an INTEGER epoch millisecond (test scope) | whole value | none (test fixture) |
| test/store-agent-rows.test.ts:36 | hostIdentity | renameAgent is id-keyed and leaves identity history unchanged (test scope) | whole value | none (test fixture) |
| test/store-agent-rows.test.ts:36 | hostIdentity | renameAgent is id-keyed and leaves identity history unchanged (test scope) | whole value | none (test fixture) |
| test/store-connection-guards.test.ts:166 | hostIdentity | a recreate is refused while a live worker exists, for the user too (test scope) | whole value | none (test fixture) |
| test/store-connection-guards.test.ts:167 | hostIdentity | a recreate is refused while a live worker exists, for the user too (test scope) | whole value | none (test fixture) |
| test/store-council-rows.test.ts:19 | hostIdentity | fixture | whole value | none (test fixture) |
| test/store-extension-rows.test.ts:22 | hostIdentity | fixture | whole value | none (test fixture) |
| test/store-extension-rows.test.ts:24 | hostIdentity | fixture | whole value | none (test fixture) |
| test/store-identity.test.ts:28 | hostIdentity | reuses the live agent for the same session process and mints for another (test scope) | whole value | none (test fixture) |
| test/store-identity.test.ts:31 | hostIdentity | reuses the live agent for the same session process and mints for another (test scope) | whole value | none (test fixture) |
| test/store-identity.test.ts:34 | hostIdentity | reuses the live agent for the same session process and mints for another (test scope) | whole value | none (test fixture) |
| test/store-identity.test.ts:45 | hostIdentity | first sight creates a named root agent and open process row (test scope) | whole value | none (test fixture) |
| test/store-identity.test.ts:53 | hostIdentity | first sight creates a named root agent and open process row (test scope) | whole value | none (test fixture) |
| test/store-identity.test.ts:54 | hostIdentity | first sight creates a named root agent and open process row (test scope) | whole value | none (test fixture) |
| test/store-identity.test.ts:62 | hostIdentity | each path that makes a row stores its kind (test scope) | whole value | none (test fixture) |
| test/store-identity.test.ts:65 | hostIdentity | each path that makes a row stores its kind (test scope) | whole value | none (test fixture) |
| test/store-identity.test.ts:67 | hostIdentity | each path that makes a row stores its kind (test scope) | whole value | none (test fixture) |
| test/store-interval-rows.test.ts:22 | hostIdentity | fixture | whole value | none (test fixture) |
| test/store-interval-rows.test.ts:25 | hostIdentity | fixture | whole value | none (test fixture) |
| test/store-interval-rows.test.ts:87 | hostIdentity | process rows carry host and process identity (test scope) | whole value | none (test fixture) |
| test/store-lane-rows.test.ts:19 | hostIdentity | fixture | whole value | none (test fixture) |
| test/store-lane-rows.test.ts:21 | hostIdentity | fixture | whole value | none (test fixture) |
| test/store-read-only-rows.test.ts:18 | hostIdentity | fixture | whole value | none (test fixture) |
| test/store-read-only-rows.test.ts:20 | hostIdentity | fixture | whole value | none (test fixture) |
| test/transfer-does-not-disturb.test.ts:48 | hostIdentity | workingAgent | whole value | none (test fixture) |
| test/transfer-does-not-disturb.test.ts:52 | hostIdentity | workingAgent | whole value | none (test fixture) |
| test/transfer-does-not-disturb.test.ts:54 | hostIdentity | workingAgent | whole value | none (test fixture) |
| test/unleased-agents.test.ts:21 | hostIdentity | sessionRow | whole value | none (test fixture) |
| test/unleased-agents.test.ts:34 | hostIdentity | lists spawned agents with no live holder, never a root (test scope) | whole value | none (test fixture) |
| test/unleased-agents.test.ts:35 | hostIdentity | lists spawned agents with no live holder, never a root (test scope) | whole value | none (test fixture) |
| test/unleased-agents.test.ts:37 | hostIdentity | lists spawned agents with no live holder, never a root (test scope) | whole value | none (test fixture) |
| test/unleased-stays-adoptable.test.ts:35 | hostIdentity | fixture | whole value | none (test fixture) |
| test/unleased-stays-adoptable.test.ts:36 | hostIdentity | fixture | whole value | none (test fixture) |
| test/unleased-stays-adoptable.test.ts:86 | hostIdentity | the reap takes only agents whose process is GONE, never merely unleased ones (test scope) | whole value | none (test fixture) |
| test/vocabulary.test.ts:38 | hostIdentity | a role is derived from the tree, never stored (test scope) | whole value | none (test fixture) |
| test/vocabulary.test.ts:39 | hostIdentity | a role is derived from the tree, never stored (test scope) | whole value | none (test fixture) |
| test/vocabulary.test.ts:68 | hostIdentity | renaming an agent or moving its lease never changes its role (test scope) | whole value | none (test fixture) |
| test/vocabulary.test.ts:69 | hostIdentity | renaming an agent or moving its lease never changes its role (test scope) | whole value | none (test fixture) |
| test/work-survives-its-spawner.test.ts:37 | hostIdentity | ending the spawner leaves the child live, unended and still listed (test scope) | whole value | none (test fixture) |
| test/work-survives-its-spawner.test.ts:38 | hostIdentity | ending the spawner leaves the child live, unended and still listed (test scope) | whole value | none (test fixture) |
| test/work-survives-its-spawner.test.ts:53 | hostIdentity | a grandchild is untouched when the middle agent ends (test scope) | whole value | none (test fixture) |
| test/work-survives-its-spawner.test.ts:54 | hostIdentity | a grandchild is untouched when the middle agent ends (test scope) | whole value | none (test fixture) |
| test/work-survives-its-spawner.test.ts:55 | hostIdentity | a grandchild is untouched when the middle agent ends (test scope) | whole value | none (test fixture) |
| test/work-survives-its-spawner.test.ts:94 | hostIdentity | closing the spawner never writes an ending for anything it spawned (test scope) | whole value | none (test fixture) |
| test/work-survives-its-spawner.test.ts:95 | hostIdentity | closing the spawner never writes an ending for anything it spawned (test scope) | whole value | none (test fixture) |
| test/work-survives-its-spawner.test.ts:96 | hostIdentity | closing the spawner never writes an ending for anything it spawned (test scope) | whole value | none (test fixture) |

*Table 2 rows: 281.*

### Table 3 — module-level `let` state in `identity.ts`

| site | name | who writes it | who reads it |
|---|---|---|---|
| src/hosts/identity.ts:53 | identity | hostIdentity (line 61) | hostIdentity (line 58), return (line 62) |
| src/hosts/identity.ts:65 | box | boxHostIds (line 76) | boxHostIds (line 66), return (line 77) |

*Table 3 rows: 2.*

## Part 2: store skew error

### Table 4 — error chain to roots

| chain (function and path:line) | first function holding a listed root value |
|---|---|
| applyMigrations (src/store/connection.ts:281) → openDatabase (385) → rawOrm (294) → orm (357) → store row operation → daemon handler → orchd (src/daemon/server/orchd.ts) | none in connection layer; `openDatabase` receives `OrchDir` only |
| applyMigrations (src/store/connection.ts:281) → openDatabase (385) → rawOrm (294) → orm (357) → store row operation → command handler → command root (src/commands/index.ts) | none in connection layer; `openDatabase` receives `OrchDir` only |
| applyMigrations (src/store/connection.ts:281) → openDatabase (385) → withTransaction (457) → store writer → daemon or command root | none in connection layer; `openDatabase` receives `OrchDir` only |

*Table 4 rows: 3.*

### Table 5 — catches that receive or handle this error

| site | what it does with the error |
|---|---|
| src/store/connection.ts:285 | catches migration failure, adds skew/remedy text, then rethrows |
| src/store/connection.ts:245 | `inspectStore` catches its own read-only inspection failure and returns `unreadable`; it does not receive `openRemedy`'s error |
| src/store/connection.ts:323 | catches batch failure and retries writes individually |
| src/store/connection.ts:333 | catches each failed queued write and reports it with `writeFailureReporter` |
| src/store/connection.ts:467 | rolls back transaction and rethrows |
| src/commands/index.ts:242 | top-level command boundary handles and prints error |
| src/daemon/server/orchd.ts:232 | daemon startup boundary handles and reports error |

*Table 5 rows: 7.*
