bun test v1.4.0 (34cbb9a40)

packages\orch\test\a-backend-exposes-each-operation-once.test.ts:
(pass) a backend exposes each operation exactly once (2.2) > herdr publishes no operation beside the role that owns it [0.21ms]
(pass) a backend exposes each operation exactly once (2.2) > tmux publishes no operation beside the role that owns it [0.05ms]
(pass) a backend exposes each operation exactly once (2.2) > headless publishes no operation beside the role that owns it [0.06ms]
(pass) a backend exposes each operation exactly once (2.2) > orca publishes no operation beside the role that owns it [0.04ms]

packages\orch\test\a-row-is-not-a-pane.test.ts:
(pass) a row is not evidence that a pane exists (U1, U4) > a recorded handle the plexer does not list is reported as NO pane [178.88ms]
(pass) a row is not evidence that a pane exists (U1, U4) > the agent itself is still there ΓÇö losing a pane costs a shortcut, not a life [68.99ms]
(pass) a row is not evidence that a pane exists (U1, U4) > a handle the plexer DOES list is kept [61.96ms]

packages\orch\test\acp-agents.test.ts:
(pass) harness reports about an agent orchd holds > an agent in the acp form ignores a report-status and a report-result [646.00ms]
(pass) harness reports about an agent orchd holds > an agent in the tui form takes a report-status and a report-result as before [95.96ms]
(pass) an agent orchd holds in the acp form > a first prompt runs a turn: working, then done with its result stored, and the log holds the turn [509.57ms]
(pass) an agent orchd holds in the acp form > a spawn with no work reports idle with its session id and log path [529.77ms]
(pass) an agent orchd holds in the acp form > a spawn with no first prompt creates its session log, empty [521.66ms]
(pass) an agent orchd holds in the acp form > a permission ask is one open question with its options, and answering 1 selects the first option [544.79ms]
(pass) an agent orchd holds in the acp form > abort during a turn sends session/cancel and ends the agent aborted [478.64ms]
(pass) an agent orchd holds in the acp form > the process exits: its link is detached and no pipes are held for it [506.54ms]
(pass) an agent orchd holds in the acp form > the row is removed before the process exits: no rejection escapes and no pipes stay held [498.88ms]
(pass) an agent orchd holds in the acp form > the agent's screen holds the rendered text of the turn's entries [457.52ms]

packages\orch\test\acp-entries.test.ts:
(pass) ACP entries > joins message chunks before a tool call [0.12ms]
(pass) ACP entries > flush emits the pending message only once [0.03ms]
(pass) ACP entries > thoughts separate messages without emitting an entry [0.03ms]
(pass) ACP entries > plan items become status and content lines in one assistant message [0.04ms]
(pass) ACP entries > only final tool updates emit results and retain the tool name [0.07ms]
(pass) ACP entries > retains initial tool content until status-only completion [0.03ms]
(pass) ACP entries > retains intermediate tool content and name until status-only completion [0.03ms]
(pass) ACP entries > retains initial and intermediate raw output until status-only completion [0.04ms]
(pass) ACP entries > empty final content falls back to textual raw output [0.01ms]
(pass) ACP entries > image-only final content falls back to textual raw output [0.02ms]
(pass) ACP entries > joins user chunks and separates roles and message ids [0.05ms]
(pass) ACP entries > ignored updates flush pending text [0.02ms]
(pass) ACP entries > maps every stop reason [0.03ms]

packages\orch\test\acp-far.test.ts:
(pass) an acp agent held on a linked host, from here > dispatch from here runs a turn there, and result here names the host [3685.66ms]
(pass) an acp agent held on a linked host, from here > tail and peek here read the far transcript and name the host [599.05ms]
(pass) an acp agent held on a linked host, from here > a permission ask there is a question here, and answer 2 from here selects the second option [1071.92ms]
(pass) an acp agent held on a linked host, from here > abort from here cancels the turn there [642.15ms]

packages\orch\test\acp-link.test.ts:
(pass) ACP link > a dispatch applies, starts the turn, emits entries, then ends with the last message [1.68ms]
(pass) ACP link > a steer pushed mid-turn waits for the turn to end and is never a cancel [1.14ms]
(pass) ACP link > two asks answered in reverse each resolve their own option, and settle once after the second [0.84ms]
(pass) ACP link > abort with an ask open cancels the session, drops the ask, and ends the turn aborted [0.75ms]
(pass) ACP link > a model push reports the applied model outcome [0.65ms]
(pass) ACP link > a model push on an agent with no model option is an error, applies nothing, and takes no model [0.36ms]
(pass) ACP link > an answer for an unknown question id is an error and applies nothing [0.26ms]
(pass) ACP link reset > a reset starts a fresh session and reports its id [0.63ms]
(pass) ACP link reset > a reset during a turn is refused and leaves the session alone [0.63ms]
(pass) ACP link after close > a dispatch pushed after close reports the closed link once and applies nothing [0.50ms]

packages\orch\test\acp-session.test.ts:
(pass) ACP session > a full turn delivers chunks in order and sends only text [1.54ms]
(pass) ACP session > cancel during a turn notifies the agent and rejects concurrent prompts [0.69ms]
(pass) ACP session > concurrent permissions answered in reverse order retain their option ids [1.11ms]
(pass) ACP session > a disconnect mid-prompt rejects the retained prompt and settles ended with no unhandled rejection [3.99ms]
(pass) ACP session > cancel answers every open ask as cancelled without waiting for the user [0.91ms]
(pass) ACP session > probeAcpAgent reports the agent's name, version and protocol version and opens no session [0.54ms]
(pass) ACP session > load replays all updates before opening resolves [1.87ms]
(pass) ACP session > load and resume require their advertised capability [0.94ms]
(pass) ACP session > a wrong protocol version names both versions and disconnects [0.49ms]
(pass) ACP session > resume reads capabilities and the model selector from real response fields [2.74ms]
(pass) ACP session > no model selector rejects model changes; closing needs no close capability [1.06ms]
(pass) ACP session options > a model the agent does not offer throws by name and sends nothing [0.87ms]
(pass) ACP session options > a thinking level is selected when offered and skipped, with nothing sent, when not [0.82ms]
(pass) ACP session options > an agent with no thinking option takes no level [0.48ms]
(pass) ACP session options > a config_option_update replaces the options the session selects from [5.07ms]
(pass) ACP session options > renew opens a fresh session, carries the selected model over, and closes the old one [0.83ms]

packages\orch\test\adapter-allowlist.test.ts:
(pass) pi worker launch obeys the worker policy > no policy touches which extensions pi loads [0.20ms]
(pass) pi worker launch obeys the worker policy > a lean policy launches pi with no MCP server and no skills [0.03ms]
(pass) pi worker launch obeys the worker policy > a read-only policy names the tools the worker keeps and leaves the built-ins on [0.03ms]
(pass) pi worker launch obeys the worker policy > an inheriting policy restricts neither tools nor built-ins [0.01ms]
(pass) pi worker launch obeys the worker policy > a locked-down policy passes exactly its allowlist and drops the built-ins [0.01ms]
(pass) pi worker launch obeys the worker policy > an explicit tool allowlist from the launcher wins over the policy's [0.01ms]
(pass) pi worker launch obeys the worker policy > headless pi launches under the same policy and keeps the prompt last [0.03ms]
(pass) pi worker launch obeys the worker policy > the model flag lands on the launch line [0.01ms]
(pass) omp worker launch obeys the worker policy through its own harness > no policy touches which extensions omp loads [0.04ms]
(pass) omp worker launch obeys the worker policy through its own harness > a lean policy launches omp with no skills; omp has no MCP switch [0.02ms]
(pass) omp worker launch obeys the worker policy through its own harness > omp drops built-ins with --no-tools, the flag its CLI actually has [0.02ms]
(pass) omp worker launch obeys the worker policy through its own harness > headless omp needs no wrapper binary and keeps the prompt last [0.02ms]

packages\orch\test\adapter-bundle-diagnosis.test.ts:
(pass) adapter bundle installation > reports a missing shipped bundle as a structured diagnosis [1.11ms]
pi extensions:
(pass) adapter bundle installation > diagnoses a missing shipped bundle without writing [3.26ms]

packages\orch\test\adapter-hardening.test.ts:
(pass) adapter and runtime hardening > malformed or empty adapter output never throws and yields no result [3.16ms]
(pass) adapter and runtime hardening > rejects unknown settings keys with a useful path [9.21ms]
(pass) adapter and runtime hardening > doctor returns failures for malformed notifier config and broken agent directories [7.11ms]
(pass) adapter and runtime hardening > headless refuses to spawn without a caller-minted presence key [59.39ms]

packages\orch\test\adapter-model-flag.test.ts:
(pass) interactive launches carry the resolved model (12.6) > pi.interactiveArgv includes --model when set and omits it cleanly when not [1.06ms]
(pass) interactive launches carry the resolved model (12.6) > pi.restrictedInteractiveArgv includes --model when set and omits it cleanly when not [0.12ms]
(pass) interactive launches carry the resolved model (12.6) > claude.interactiveArgv includes --model when set and omits it cleanly when not [0.33ms]
(pass) interactive launches carry the resolved model (12.6) > codex.interactiveArgv includes --model when set and omits it cleanly when not [5.72ms]
(pass) preferred models fill the harness's native picker quicklist > pi interactive builders pass the quicklist as one raw --models argument [0.13ms]
(pass) preferred models fill the harness's native picker quicklist > pi headless builders pass the quicklist as one verbatim argv entry [0.06ms]
(pass) preferred models fill the harness's native picker quicklist > pi omits --models cleanly for an absent or empty quicklist [0.05ms]
(pass) preferred models fill the harness's native picker quicklist > pi keeps quicklist order and provider punctuation intact [0.02ms]
(pass) preferred models fill the harness's native picker quicklist > omp interactive builders pass the quicklist as one raw --models argument [0.02ms]
(pass) preferred models fill the harness's native picker quicklist > omp headless builders pass the quicklist as one verbatim argv entry [0.03ms]
(pass) preferred models fill the harness's native picker quicklist > omp omits --models cleanly for an absent or empty quicklist [0.02ms]
(pass) preferred models fill the harness's native picker quicklist > omp keeps quicklist order and provider punctuation intact
(pass) preferred models fill the harness's native picker quicklist > a model outside the quicklist is still what the launch runs on [0.02ms]

packages\orch\test\adapter-pi.test.ts:
(pass) PiAdapter > uses pi interactively and headlessly, and declares honest capabilities [0.61ms]
(pass) PiAdapter > a worker launch leaves extension discovery to pi [0.09ms]
(pass) PiAdapter > declares its lifecycle slash-commands [0.07ms]
(pass) PiAdapter > reads state from the presence status through store helpers [51.90ms]
(pass) PiAdapter > reads the reported result and falls back to the last assistant session text [17.84ms]
(pass) PiAdapter > parses pi's supported model table without importing harness internals [1.83ms]

packages\orch\test\adapter-roles.test.ts:
(pass) adapter role composition > pi resumes a terminal conversation by id [0.12ms]
(pass) adapter role composition > omp resumes a terminal conversation by id
(pass) adapter role composition > claude resumes a terminal conversation by id [0.02ms]
(pass) adapter role composition > codex resumes a terminal conversation by id [0.01ms]
(pass) adapter role composition > opencode resumes a terminal conversation by id [0.02ms]
(pass) adapter role composition > opencode shares ACP sessions and exits its terminal on restart [0.05ms]
(pass) adapter role composition > the adapter that tests name as unbridged has no link, no steer command and no model pin [0.06ms]
(pass) adapter role composition > fake adapters have no resume role by default [0.02ms]
(pass) adapter role composition > composes complete roles per adapter [0.10ms]
(pass) adapter role composition > answers with zero exit code when a shim role is absent [0.04ms]

packages\orch\test\adapter-session-env.test.ts:
(pass) adapter-owned session environment > resolves each caller harness through the public session resolver [0.55ms]
(pass) adapter-owned session environment > keeps harness env literals inside adapter modules and the one session-env table [56.63ms]
(pass) adapter-owned session environment > a registered adapter resolves a novel marker without resolver changes [0.27ms]

packages\orch\test\agent-harness-selection.test.ts:
(pass) the harness a control verb drives > is the one recorded for the agent, never the configured default [0.11ms]
(pass) the harness a control verb drives > falls back to the selection only for an agent with no record [0.10ms]
(pass) the harness a control verb drives > refuses a --harness that names another harness [0.08ms]
(pass) a model the agent's harness does not offer > names the harness that offers it and the restart that moves the agent there [0.70ms]
(pass) a model the agent's harness does not offer > admits a model the agent's own harness offers [0.04ms]
(pass) a model change on a running session > is refused for a harness that cannot change a running session's model [0.06ms]
(pass) a model change on a running session > passes when the model stays, when nothing was recorded, or when the harness can change it [0.06ms]

packages\orch\test\agent-key-is-minted-id.test.ts:
(pass) presence uses the identity orchd returns > an unspawned interactive session uses the id returned by identify [2.60ms]
(pass) presence uses the identity orchd returns > retries identity after orchd does not know the agent yet [4.82ms]
(pass) presence uses the identity orchd returns > a spawned agent uses its launch credential [0.92ms]
(pass) this process's own identity is the id and nothing else > a spawned agent answers with the id its launch handed it [1.33ms]
(pass) the fleet wall is lifted by the absence of a launch, not by a key's shape > an agent orch launched may not cross into another project's fleet [65.15ms]
(pass) who drives an agent is looked up by its id > the key IS the agent id ΓÇö no segment is split out of it [67.53ms]
(pass) who drives an agent is looked up by its id > a composite key addresses no agent at all [67.35ms]
(pass) doctor reads a presence directory name as an id > a composite directory name is a malformed identity key [2.85ms]
(pass) doctor reads a presence directory name as an id > a minted id is well formed, with or without a status row [60.53ms]

packages\orch\test\agent-links.test.ts:
(pass) bridge links > attach holds the link under the canonical key and push reaches it [60.38ms]
(pass) bridge links > a second attach for the same key replaces the first [57.51ms]
(pass) bridge links > detach removes only the link still held [62.11ms]
(pass) bridge links > push with no link throws LinkDetachedError [61.23ms]
(pass) bridge links > an unknown target is refused before the registry is consulted [52.01ms]
(pass) bridge message guards > accept every action shape [1.91ms]
(pass) bridge message guards > refuse a missing field, an unknown action, and a non-record [0.98ms]
(pass) bridge message guards > a delivery is an id plus a message [1.12ms]

packages\orch\test\agent-model-unwelded.test.ts:
(pass) A1 ΓÇö the four facts are never welded > no table welds identity, provenance, ownership and environment into one row [1.09ms]
(pass) A1 ΓÇö the four facts are never welded > ownership is a lease table, not a second id space [0.42ms]
(pass) A1 ΓÇö the four facts are never welded > the agents hub carries identity and provenance only [0.23ms]
(pass) A1 ΓÇö the four facts are never welded > no table anywhere carries a lifetime [6.71ms]

packages\orch\test\agent-origin.test.ts:
(pass) agent origin > a spawn another host asked for carries that host and its spawner, and names no spawner here [57.50ms]
(pass) agent origin > everything that agent spawns here carries the same origin [55.85ms]
(pass) agent origin > a spawn asked for on this host has no origin [52.98ms]

packages\orch\test\agent-read.test.ts:
(pass) reading an agent from the store that holds it > answers the settled result of the dispatch the agent's status names [51.56ms]
(pass) reading an agent from the store that holds it > says a running dispatch has not settled, naming the agent [52.00ms]
(pass) reading an agent from the store that holds it > answers the newest run's result, then the harness session [121.19ms]
(pass) reading an agent from the store that holds it > an agent with nothing to report is missing, never empty [54.86ms]
(pass) reading an agent from the store that holds it > a tail keeps the last entries asked for and the session path [56.17ms]
(pass) reading an agent from the store that holds it > a tail of an agent with no session file is missing [49.24ms]

packages\orch\test\agent-view.test.ts:
(pass) the agent composer > an agent with no environment rows has every axis absent, not defaulted [56.18ms]
(pass) the agent composer > each axis composes independently, and moving one leaves identity untouched [57.18ms]
(pass) the agent composer > tuning is not environment: it survives a move [59.65ms]
(pass) the agent composer > ownership reads as a live lease, and a released one is not ownership [57.52ms]
(pass) the agent composer > provenance is on the view and is not the same fact as ownership [54.71ms]
(pass) the agent composer > provenance carries the spawner's name, read as a join and never stored twice [52.75ms]
(pass) the agent composer > an agent with no spawner reports no spawner name [53.52ms]
(pass) the agent composer > agentViews is oldest-first and liveAgentViews drops ended agents [57.54ms]
(pass) the agent composer > the axis list is the only place every axis is enumerated [1.79ms]
(pass) the agent composer > the composed shape is exactly the axis list and the location, with nothing extra and nothing missing [56.41ms]
(pass) the agent composer > an unknown agent is null, never an empty shell [61.04ms]

packages\orch\test\allowlist-holds-default.test.ts:
(pass) the allowlist holds the default model > a hand-edited list without the default still shows and admits it [2.21ms]
(pass) the allowlist holds the default model > a default the list already matches is not added twice [1.26ms]
(pass) the allowlist holds the default model > a thinking suffix on the default is not part of the model name [0.11ms]
(pass) the allowlist holds the default model > an empty list stays empty, because it already allows every model [0.01ms]

packages\orch\test\ambiguous-target-says-what-to-do.test.ts:
(pass) an ambiguous target names the failure and the way out (U3) > the message names the failure, the target string, and every candidate [0.22ms]
(pass) an ambiguous target names the failure and the way out (U3) > it says what to send instead, so the caller is not left guessing [0.06ms]
(pass) an ambiguous target names the failure and the way out (U3) > it is a refusal, not an exit ΓÇö the caller can act on it [0.04ms]
(pass) an ambiguous target names the failure and the way out (U3) > resolveAgentView raises that same one message [0.52ms]

packages\orch\test\answer-dispatch.test.ts:
(pass) answer over the bridge > question choices retain order and deliver the selected id and label [78.76ms]
(pass) answer over the bridge > dropping a question prevents an answer [81.24ms]
(pass) answer over the bridge > await-answer returns pending after its wait elapses [85.73ms]
(pass) answer over the bridge > await-answer refuses unknown and foreign question ids [66.93ms]
(pass) answer over the bridge > superseding a question wakes every waiter of the old question [72.36ms]
(pass) answer over the bridge > a question notice refuses unknown option kinds [1.32ms]
(pass) answer over the bridge > option question answered with 2 [85.54ms]
(pass) answer over the bridge > option question answered with 3 [86.27ms]
(pass) answer over the bridge > option question answered with yes [81.68ms]
(pass) answer over the bridge > free-text question is delivered with no option [79.83ms]
(pass) answer over the bridge > pushes the answer and its question id [67.55ms]
(pass) answer over the bridge > returns not-asking without pushing [73.47ms]
(pass) answer over the bridge > reports a detached bridge for a live asking agent [65.14ms]
(pass) answer over the bridge > reports a gone asking agent [73.45ms]
(pass) answer over the bridge > answers with a clear absence when the adapter takes no answers [66.94ms]

packages\orch\test\append-system.test.ts:
(pass) appendedEntries > no file at either level gives null [16.19ms]
(pass) appendedEntries > the global APPEND_SYSTEM.md applies when the project has none [19.06ms]
(pass) appendedEntries > the project's .orch/APPEND_SYSTEM.md wins over the global one [5.69ms]
(pass) appendedEntries > a project that names a missing file gives null, not the global text [7.42ms]
(pass) appendedEntries > a global path is read relative to the global settings directory [7.03ms]
(pass) prompt entries > add appends each entry to the global file and keeps the earlier ones [15.91ms]
(pass) prompt entries > an entry the level already holds is not added again [7.08ms]
(pass) prompt entries > an entry's blank lines are dropped, so it reads back as one entry [6.74ms]
(pass) prompt entries > a multi-line entry stays one entry [9.42ms]
(pass) prompt entries > a local add lands in the project's file and leaves the global one [15.99ms]
(pass) prompt entries > remove drops the numbered entry and keeps the rest in order [29.03ms]
(pass) prompt entries > remove refuses a number the list does not have [7.19ms]
(pass) prompt entries > removing the last entry deletes orch's own file [10.06ms]
(pass) prompt entries > a local clear drops the project's entries, and the global ones apply again [6.81ms]
(pass) prompt entries > clear stops reading a named file and leaves that file on disk [24.18ms]
(pass) the orchs.append_system_prompt key > text is one more entry [5.78ms]
(pass) the orchs.append_system_prompt key > an existing file becomes the setting as an absolute path, and later text adds to it [16.52ms]
(pass) the orchs.append_system_prompt key > --clear drops every entry the level adds [7.76ms]
(pass) the orchs.append_system_prompt key > one word that names no file is refused [3.98ms]
(pass) namePromptFile > a file that exists becomes the level's file, and adds go to it [22.54ms]
(pass) namePromptFile > a missing file is made empty, becomes the level's file, and takes the next entry [26.75ms]

packages\orch\test\attach-keys.test.ts:
(pass) the detach key > is the control byte its chord names [0.13ms]
(pass) the detach key > refuses a chord that is not ctrl- and one character [0.06ms]
(pass) the detach key > passes every other key through untouched [0.61ms]
(pass) the detach key > detaches, sending what came before it and nothing after [0.20ms]
(pass) the viewer's terminal > a snapshot clears the screen before drawing; output is written as is [0.09ms]
(pass) the viewer's terminal > the title names the agent and its host [0.03ms]

packages\orch\test\attach-screen.test.ts:
(pass) a screen line on the wire > carries its agent and its chunk through JSON as is [5.39ms]
(pass) a slow viewer > loses its backlog for a fresh snapshot and never holds the agent up [72.84ms]
(pass) a slow viewer > keeps output that fits the queue, in order [65.77ms]
(pass) attaching to a screen held here > streams a snapshot first and then the output; input and resize reach the holder [119.45ms]
(pass) attaching to a screen held here > closing the viewer only lets go of the screen [90.90ms]
(pass) attaching to a screen held here > refuses input for a screen the connection is not attached to [16.07ms]
(pass) attaching to a screen on a linked host > relays the far holder's screen both ways, and ends when the host goes offline [206.60ms]
(pass) attaching to a screen on a linked host > a far orchd refuses a screen its peer did not ask it to run [144.63ms]

packages\orch\test\backend-headless.test.ts:
(pass) HeadlessBackend > refuses to spawn with no prompt ΓÇö a headless agent runs its prompt and exits [41.56ms]
(pass) HeadlessBackend > spawns a detached process and records its handle [499.35ms]
(pass) HeadlessBackend > completes a headless dispatch round-trip and leaves a readable result [610.98ms]
(pass) HeadlessBackend > records and mirrors the headless log for Codex session-tail parsing [573.19ms]
(pass) HeadlessBackend > signals a matching recorded process through the injected killer [0.38ms]
(pass) HeadlessBackend > refuses to signal a pid whose process instance was replaced [0.17ms]
(pass) HeadlessBackend > never signals a dead pid [0.13ms]

packages\orch\test\backend-herdr-predicates.test.ts:
(pass) herdr environment predicates > neither variable set [0.42ms]
(pass) herdr environment predicates > HERDR_ENV=1 only [0.16ms]
(pass) herdr environment predicates > HERDR_PANE_ID only [0.10ms]
(pass) herdr environment predicates > both variables set [0.10ms]

packages\orch\test\backend-herdr.test.ts:
(pass) HerdrBackend > current identity uses the explicit id, not the launch environment [3.52ms]
(pass) HerdrBackend > composes a complete group role bundle [0.05ms]
(pass) HerdrBackend > starts an authority-bearing herdr agent with the adapter command [2.03ms]
(pass) HerdrBackend > starts the mapped herdr harness kind in the pane it created [0.16ms]
(pass) HerdrBackend > agent_not_ready keeps the pane and does not close it [0.17ms]
(pass) HerdrBackend > a caller pane is split rather than given a new tab [0.09ms]
(pass) HerdrBackend > pane and tab creation always preserves focus [0.21ms]
(pass) HerdrBackend > split direction clamps to herdr's right|down [0.10ms]
(pass) HerdrBackend > env reaches the pane through herdr's --env, not an argv prefix [0.11ms]
(pass) HerdrBackend > a handed-over pane is launched into directly, never split or closed [0.05ms]
(pass) HerdrBackend > a place running a command splits a pane, then types the quoted command into its shell [0.39ms]
(pass) HerdrBackend > a command run into a handed-over place opens nothing [0.08ms]
(pass) HerdrBackend > a group is created with the environment its own pane will launch under [1.70ms]
(pass) HerdrBackend > a group with no coordinate is refused, not placed wherever herdr is focused [0.15ms]
(pass) HerdrBackend > a pane with no coordinate is refused the same way [0.11ms]
(pass) HerdrBackend > the inventory answers which workspace holds a pane, and null for one herdr no longer lists [2.31ms]
(pass) HerdrBackend > a pane is focused when its workspace shows it, not when herdr's one global focus names it [2.09ms]
(pass) HerdrBackend > the pane host closes a pane through herdr [0.12ms]
(pass) HerdrBackend > a planned target pane is split directly, never re-seated afterwards [0.55ms]
(pass) HerdrBackend > a grouped spawn with no planned target splits a pane already in that tab, never the caller's pane [1.02ms]
(pass) HerdrBackend > a same-tab re-seat bounces through a throwaway tab so herdr executes it [0.68ms]
(pass) HerdrBackend > adopts herdr's replacement pane id after move [0.30ms]
(pass) HerdrBackend > refuses a live herdr agent name before start [0.72ms]
(pass) HerdrBackend > reads recent unwrapped pane output [0.10ms]
(pass) HerdrBackend > a refused move surfaces herdr's reason instead of claiming success [0.08ms]
(pass) HerdrBackend > groupLayout reads tab geometry straight off the pane listing [0.18ms]
(pass) HerdrBackend > pane input reports gone handles without retrying and retries plain failures [1766.86ms]
(pass) HerdrBackend > pane rename failure reaches the role caller [0.20ms]
(pass) HerdrBackend > waiting uses agent wait --until, not the removed top-level wait [0.09ms]
(pass) HerdrBackend space home > opens an orch-marked workspace for a pack the caller did not label [1.46ms]
(pass) HerdrBackend space home > a space home the human named keeps that name [0.14ms]
(pass) HerdrBackend space home > create hands back the plexer coordinate, the root tab and the root pane, and says none of them [0.06ms]

packages\orch\test\backend-orca-cli.test.ts:
(pass) Orca CLI > terminals lists rows with JSON [7.63ms]
(pass) Orca CLI > terminals passes a worktree selector [0.05ms]
(pass) Orca CLI > ack surfaces gone handle error codes [0.24ms]
(pass) Orca CLI > json rejects a wrong result shape with a null code [0.77ms]
(pass) Orca CLI > serverStatus reads the app version [0.07ms]
(pass) Orca CLI > serverStatus reports a down server when the status command cannot connect [0.11ms]
(pass) Orca CLI > uses the Orca IDE binary on Linux [0.01ms]

packages\orch\test\backend-orca-hud.test.ts:
(pass) the orca OSC pane HUD > is inactive without an id or outside an orca pane [71.69ms]
(pass) the orca OSC pane HUD > writes working state and suppresses unchanged frames [74.07ms]
(pass) the orca OSC pane HUD > maps asking to waiting and idle to done [66.78ms]
(pass) the orca OSC pane HUD > ignores unknown states [61.45ms]
(pass) the orca OSC pane HUD > re-resolves the tty after a write failure [63.47ms]
(pass) the orca OSC pane HUD > retries a pane whose shell is not up yet [63.87ms]
(pass) the orca OSC pane HUD > does not report to a different pane [64.57ms]

packages\orch\test\backend-orca.test.ts:
(pass) OrcaBackend > placementInventory.list returns terminal targets [0.36ms]
(pass) OrcaBackend > groupHome.list returns terminal groups [0.14ms]
(pass) OrcaBackend > placement.open creates a terminal in the cwd worktree [0.45ms]
(pass) OrcaBackend > placement.open selects a worktree by id [0.07ms]
(pass) OrcaBackend > a caller pane is split rather than given a new tab [0.30ms]
(pass) OrcaBackend > placement.open with a target splits that handle [0.05ms]
(pass) OrcaBackend > screen.read returns the requested tail [0.25ms]
(pass) OrcaBackend > agentInput.submit sends text and enter [0.08ms]
(pass) OrcaBackend > agentInput.sendKeys sends interrupt for C-c [0.06ms]
(pass) OrcaBackend > agentInput.sendKeys sends the Escape byte [0.08ms]
(pass) OrcaBackend > pane input reports gone handles [0.12ms]
(pass) OrcaBackend > serverInfo.running reports the Orca version or null when down [0.11ms]
(pass) OrcaBackend > spawn types the launch environment and adapter command [0.22ms]
(pass) OrcaBackend > spawn intoHandle sends to the handed-over terminal [0.07ms]
(pass) OrcaBackend > identity.current returns the minted id only inside Orca [0.08ms]
(pass) OrcaBackend > isInsideSession mirrors ORCA_PANE_KEY [0.04ms]

packages\orch\test\backend-process-role.test.ts:
(pass) ProcessRole > headless provider records pid and start token and safely kills it [439.90ms]
(pass) ProcessRole > herdr provider records pid and start token and safely kills it [443.02ms]
(pass) ProcessRole > tmux provider records pid and start token and safely kills it [462.09ms]
(pass) ProcessRole > reports replaced when a pid is reused by a different process token [0.43ms]
(pass) ProcessRole > running returns the process identity for a resolved handle [0.16ms]
(pass) ProcessRole > running throws when the environment reports no process [0.23ms]
(pass) ProcessRole > running records a null token when the OS cannot provide one [0.09ms]
(pass) ProcessRole > the default signal refuses orch's own process and its parent [0.07ms]
(pass) ProcessRole > kill signals a live record that carries no start token [0.10ms]

packages\orch\test\backend-space-home.test.ts:
(pass) tmux space home > focus switches the client to the session holding the space [0.42ms]
(pass) tmux space home > create names the session after the space and returns its root window and pane [5.75ms]
(pass) tmux space home > rename and close address the session coordinate [0.15ms]
(pass) tmux space home > list reports every session as a coordinate with a label [0.20ms]
(pass) tmux space home > list with no tmux server running is empty, so a spawn opens a session that starts one [0.74ms]
(pass) tmux space home > list still throws a tmux failure that is not a missing server [0.27ms]
(pass) a home orch opens is never unmarked (E8) > an unlabelled pack home is named for the pack it was opened for [0.20ms]
(pass) a home orch opens is never unmarked (E8) > an unlabelled space home is named for the space, not for the pack [0.13ms]
(pass) a home orch opens is never unmarked (E8) > a subject id the plexer would refuse is made safe, never passed through [0.13ms]
(pass) a home orch opens is never unmarked (E8) > a caller-supplied label is used verbatim [0.09ms]

packages\orch\test\backend-tmux.test.ts:
(pass) TmuxBackend > current identity uses the explicit id, not the launch environment [3.63ms]
(pass) TmuxBackend > does not expose legacy top-level group methods [0.27ms]
(pass) TmuxBackend > composes a complete group role bundle [0.22ms]
(pass) TmuxBackend > exposes tmux pane roles [0.26ms]
(pass) TmuxBackend > reads the pane shell pid as the pane process [0.99ms]
(pass) TmuxBackend > reports tmux availability [15.94ms]
(pass) TmuxBackend > reflects the TMUX environment [0.28ms]
(pass) TmuxBackend > rejects an empty handle without invoking tmux [0.08ms]
(pass) TmuxBackend > the pane inventory surfaces only orch-spawned panes [0.43ms]
(pass) TmuxBackend > status-facing inventory displays the tmux session workspace [0.10ms]
(pass) TmuxBackend > inventory status is read from the pane's presence status.json [55.71ms]
(pass) TmuxBackend > inventory status is null when no presence status.json exists [0.26ms]
(pass) TmuxBackend > waitAgentStatus polls presence status.json until it matches or times out [264.58ms]
(pass) TmuxBackend > waiting fails immediately when the pane has no presence key [0.21ms]
(pass) TmuxBackend > the pane screen returns captured text and throws when capture-pane fails [1777.56ms]
(pass) TmuxBackend > setLabel and renameAgent write two distinct pane options [0.38ms]
(pass) TmuxBackend > placement.open splits the requested target with cwd and environment [0.29ms]
(pass) TmuxBackend > spawn places the agent into an existing group via split-window when opts.group is set [0.33ms]
(pass) TmuxBackend > spawn splits the planned target pane, not whatever pane the window has active [0.11ms]
(pass) TmuxBackend > groupLayout reports every pane in a window with its cell geometry [0.26ms]
(pass) TmuxBackend > spawn opens a new window via new-window when no group is given [0.20ms]
(pass) TmuxBackend > groups() and workspaces() are scoped to windows/sessions containing an orch pane [0.24ms]
(pass) TmuxBackend > createGroup opens a window and reports its root pane, throwing on failure [0.21ms]
(pass) an agent is launched with its fleet's project scope (1.13) > a tmux agent in a worktree carries the FLEET's project, not its own cwd [0.17ms]
(pass) an agent is launched with its fleet's project scope (1.13) > a tmux agent opened in a fresh window carries it too [0.10ms]
(pass) an agent is launched with its fleet's project scope (1.13) > an empty value is dropped rather than exported as a configured blank [0.14ms]

packages\orch\test\bridge-apply.test.ts:
(pass) presence bridge delivery > applies dispatch before ack, dedupes redelivery, and detaches [4.34ms]
(pass) presence bridge delivery > applies model deliveries through model control [13.73ms]
(pass) presence bridge delivery > resolves matching answers and drops answers for other questions [3.23ms]

packages\orch\test\bridge-client.test.ts:
(pass) bridge daemon client > attaches, receives deliveries, acks on the link, and reconnects [1071.37ms]
(pass) bridge daemon client > a refused attach is re-sent on the same link until orchd accepts it [32.17ms]
(pass) bridge daemon client > a request orchd refused on its socket is not sent again on its TCP port [18.43ms]
(pass) bridge daemon client > dead endpoints resolve undefined without invoking handlers [7.48ms]

packages\orch\test\bridge-command-gate.test.ts:
(pass) bridge command gate > every shell call of a known agent asks orchd's tool gate, bash and powershell alike [6.02ms]
(pass) bridge command gate > a refusal blocks the call with orchd's reason [1.43ms]
(pass) bridge command gate > no answer from orchd blocks the call: a gate that cannot rule lets nothing through [1.37ms]
(pass) bridge command gate > a lock ruling runs orchd's command, its timeout grown by the lock wait; no timeout stays none [3.71ms]
(pass) bridge command gate > a tool that runs no shell, or a session orchd does not know, asks nothing [2.71ms]

packages\orch\test\bridge-compaction.test.ts:
(pass) bridge compaction > compacts once a turn ends at the point for the current model [13.29ms]
(pass) bridge compaction > asks once until the running compaction settles [0.09ms]
(pass) bridge compaction > below the point, or on a model with no entry, the harness keeps its default [0.05ms]

packages\orch\test\bridge-link-server.test.ts:
(pass) daemon bridge links > attaches, replies, notifies after the reply write, and pushes deliveries [80.97ms]
(pass) daemon bridge links > a socket close detaches its bridge [89.70ms]
(pass) daemon bridge links > a second socket replaces the first link [95.21ms]
(pass) daemon bridge links > attach for an agent the store does not know is refused and the server keeps serving [78.62ms]
(pass) daemon bridge links > attach without a key is rejected [17.45ms]
(pass) daemon bridge links > server close detaches every bridge [67.20ms]
(pass) daemon bridge links > dropping bridges closes each bridge socket, so the bridge redials [80.11ms]
(pass) daemon bridge links > a bridge link hears when orchd does not know its key [68.89ms]

packages\orch\test\bridge-read-only.test.ts:
(pass) bridge read-only gate > allows writes inside the output directory [3.91ms]
(pass) bridge read-only gate > read-only without an output directory allows reads and refuses writes [2.43ms]
(pass) bridge read-only gate > allows reads and orch tools [2.14ms]
(pass) bridge read-only gate > refuses outside writes and unclassified tools [3.33ms]
(pass) bridge read-only gate > refuses a shell command under a root; without one, pi rewrites nothing itself: orchd rules [2.44ms]

packages\orch\test\bridge-reasserts-pin.test.ts:
(pass) bridge reasserts orch model pins > reasserts after session_start and reports the applied pin [8.01ms]
(pass) bridge reasserts orch model pins > reasserts one time for a foreign level and ignores apply events [7.56ms]
(pass) bridge reasserts orch model pins > a harness clamp does not create a reassert loop [4.39ms]

packages\orch\test\bridge-terminal.test.ts:
(pass) bridge terminal turn seam > empty and tool-only turn_end turns still publish a terminal idle state [60.37ms]
(pass) bridge terminal turn seam > a settled turn with assistant text publishes done [54.54ms]

packages\orch\test\bridge-worker-tools.test.ts:
(pass) bridge tools by role > a lead gets the peer tools [6.13ms]
(pass) bridge tools by role > a worker gets orch_ask and no peer tool [1.19ms]
(pass) bridge tools by role > a worker gets the peer tools when the settings give them to workers [1.41ms]

packages\orch\test\broker-daemon-hardening.test.ts:
(pass) broker daemon hardening > dispatch/steer validation rejects null, arrays, and non-string fields [0.80ms]
(pass) broker daemon hardening > ack is idempotent when the same id is acknowledged twice [51.25ms]
(pass) broker daemon hardening > a throwing delivery is retried and does not poison later messages [53.04ms]
(pass) broker daemon hardening > concurrent drains do not redeliver one message id [53.78ms]

packages\orch\test\broker-governance.test.ts:
(pass) daemon governWrite enforcement > an unscoped actor is refused while a live orch holds the lease [58.83ms]
(pass) daemon governWrite enforcement > an unscoped actor may write to an unleased target [56.75ms]
(pass) daemon governWrite enforcement > the lease holder may write to its own agent [63.43ms]
(pass) daemon governWrite enforcement > a foreign live holder in the same space is refused and named [55.31ms]
(pass) daemon governWrite enforcement > a dead holder is not a collision [59.70ms]
(pass) daemon governWrite enforcement > --steal on a driving verb does not take a live holder's lease [58.06ms]
(pass) daemon governWrite enforcement > a cross-space write is refused by the wall before the lease [54.77ms]
(pass) daemon governWrite enforcement > --space clears the wall but the lease still applies [63.36ms]
(pass) daemon governWrite enforcement > the space operator writes to a same-space leased agent without taking the lease [65.96ms]
(pass) daemon governWrite enforcement > a foreign space's operator still hits the wall [69.08ms]
(pass) daemon governWrite enforcement > a refused enqueue leaves the lease exactly as it was [63.63ms]
(pass) daemon governWrite enforcement > a granted write and its enqueue commit together [67.55ms]
(pass) daemon governWrite enforcement > an unleased target is writable by any same-space actor [59.55ms]

packages\orch\test\broker-ownership.test.ts:
(pass) broker ownership and space governance > the composed holder is the only ownership record, and adoption moves it [66.87ms]
(pass) broker ownership and space governance > refuses cross-space writes unless explicitly overridden [57.21ms]
(pass) broker ownership and space governance > moving an agent between spaces moves the wall, not its identity [66.93ms]

packages\orch\test\build-bin.test.ts:
(pass) build entrypoint > always stamps a node shebang and executable mode [29.53ms]
(pass) the commit a build was made from > is written over every slot in the bundle [27.95ms]
(pass) the commit a build was made from > refuses a bundle that lost its slot, rather than ship unstamped [3.74ms]
(pass) the commit a build was made from > is none when orch runs from source [0.16ms]
(pass) the installed CLI is the packaged build, never live source (K2) > the `orch` bin points at the packaged entrypoint, not bin/orch.ts [0.04ms]
(pass) the installed CLI is the packaged build, never live source (K2) > the packaged entrypoint is built for node, from the source entrypoint [0.02ms]
(pass) the installed CLI is the packaged build, never live source (K2) > a global install cannot happen without a build in front of it [0.04ms]
(pass) the installed CLI is the packaged build, never live source (K2) > the package ships dist/, so what is installed is what was built [0.01ms]

packages\orch\test\caller-kind.test.ts:
(pass) caller kind > id + recorded token is agent [72.27ms]
(pass) caller kind > a harness marker is a session even when its token differs [68.95ms]
(pass) caller kind > a harness marker is a session without a launch credential [64.67ms]
(pass) caller kind > an unregistered terminal is a session: operator is proven, never a default [52.94ms]
(pass) caller kind > a launch credential without a harness marker is never the operator [49.84ms]
(pass) caller kind > a raw terminal registers a row and stays the operator [534.17ms]
(pass) caller kind > an unregistered session asks the daemon registration seam [536.52ms]
(pass) caller kind > self answers with the process and token orchd stored at registration [534.57ms]
(pass) caller kind > override flags are allowed only for the operator [1.63ms]
(pass) caller kind > override flags refuse a driving session [57.70ms]
(pass) caller kind > override flags refuse a spawned agent [60.66ms]

packages\orch\test\capacity.test.ts:
(pass) fleet capacity > one pack per root, each against the per-pack cap; roots never sum into one pack [0.38ms]
(pass) fleet capacity > an ended agent with alive presence does not count toward capacity [0.04ms]
(pass) fleet capacity > a selected root scopes the packs to that one pack [0.06ms]
(pass) fleet capacity > reports configured per-space caps [0.04ms]
(pass) fleet capacity > uses null for an unlimited total [0.03ms]
(pass) fleet capacity > the total is one host's: an agent the fleet runs on another host fills its pack and space, not this host [0.06ms]
(pass) fleet capacity > formats one pack per root, the caller's first, then each space, then the host's total under its name [0.12ms]
(pass) fleet capacity > keeps the caller's single-agent pack and omits other single-agent packs [0.08ms]

packages\orch\test\census-asks-plexers-in-use.test.ts:
(pass) the census asks only the plexers in use > an enabled plexer that is not the default and holds no agent is never asked [53.77ms]
(pass) the census asks only the plexers in use > a plexer a live agent sits in is asked for its panes [61.95ms]

packages\orch\test\check-bridge.test.ts:
(pass) ACP wire code stays in src/acp/ > rejects an SDK import under src/control/ [0.07ms]
(pass) ACP wire code stays in src/acp/ > rejects a wire method under src/adapters/ [0.05ms]
(pass) ACP wire code stays in src/acp/ > allows both files under src/acp/ [0.01ms]
(pass) ACP wire code stays in src/acp/ > rejects every wire method in nested extensions with each quote style [0.07ms]
(pass) ACP wire code stays in src/acp/ > normalizes paths and leaves other scopes and method names alone [0.02ms]
(pass) mods have no Node API > allows a clean relative and alias graph [0.32ms]
(pass) mods have no Node API > names a Node module two files deep [0.04ms]
(pass) mods have no Node API > skips whole and named type-only imports [0.06ms]
(pass) mods have no Node API > allows an unresolved package import [0.02ms]
(pass) mods have no Node API > rejects a bare Node builtin import [0.02ms]
(pass) mods have no Node API > allows the mod to read launch env through Claude [0.02ms]
(pass) harness bundles do not reach the store > clean entry has no store chain [0.08ms]
(pass) harness bundles do not reach the store > finds direct and transitive store imports with full chains [0.14ms]
(pass) harness bundles do not reach the store > ignores import type [0.06ms]
(pass) harness bundles do not reach the store > parses only bun build entries from build scripts [0.12ms]
(pass) presence filenames stay limited to the live protocol > inbox.jsonl is no longer a presence-filename breach [1.63ms]
(pass) presence filenames stay limited to the live protocol > status.json is a state-file breach [0.05ms]
(pass) Rule 18 forbids state files and fs.watch outside their sanctioned sites > status.json is forbidden under src but allowed outside the scanned scopes [0.02ms]
(pass) Rule 18 forbids state files and fs.watch outside their sanctioned sites > fs.watch is forbidden outside src/settings/watch.ts [0.02ms]
(pass) Rule 18 forbids state files and fs.watch outside their sanctioned sites > a cargo target path is cargo's to name [0.05ms]
(pass) 10.1 packages must not import concrete backends/adapters (checkPackageImportLine) > flags a concrete backend implementation import [0.03ms]
(pass) 10.1 packages must not import concrete backends/adapters (checkPackageImportLine) > flags a concrete agent adapter import [0.03ms]
(pass) 10.1 packages must not import concrete backends/adapters (checkPackageImportLine) > allows the registry / port / store / settings seams [0.04ms]
(pass) 10.1 packages must not import concrete backends/adapters (checkPackageImportLine) > passes the clean tree: no line of the real web server is flagged [0.66ms]
(pass) composition happens only at roots (checkCompositionRootLine) > flags ORCH_DIR reads outside src/orch-dir.ts [0.07ms]
(pass) composition happens only at roots (checkCompositionRootLine) > flags createServices calls in a harness extension [0.06ms]
(pass) composition happens only at roots (checkCompositionRootLine) > flags createServices calls outside the three roots [0.02ms]
(pass) composition happens only at roots (checkCompositionRootLine) > flags imports of removed global composition exports [0.09ms]
(pass) composition happens only at roots (checkCompositionRootLine) > allows createServices calls in each composition root [0.05ms]
(pass) composition happens only at roots (checkCompositionRootLine) > allows the ORCH_DIR read in src/orch-dir.ts and the declaration in src/services.ts [0.05ms]
(pass) 10.2 adapter control strategies are dispatcher-only (checkDispatcherCallLine) > flags .steer / .answer / .setModel called from a command [0.06ms]
(pass) 10.2 adapter control strategies are dispatcher-only (checkDispatcherCallLine) > allows the dispatcher itself and the adapter implementations [0.01ms]
(pass) 10.2 adapter control strategies are dispatcher-only (checkDispatcherCallLine) > allows the shared harness model port outside the adapter dispatcher
(pass) 10.2 adapter control strategies are dispatcher-only (checkDispatcherCallLine) > passes the clean tree: every .steer/.answer/.setModel call lives in dispatch.ts [0.45ms]
(pass) worktree providers are reached through their registry (checkCoreScopeLine) > core importing a concrete provider fails, the registry passes [0.12ms]
(pass) 10.4 string-form identity branches are forbidden in core (checkCoreScopeLine) > flags === / !== against a quoted provider or backend id [0.05ms]
(pass) 10.4 string-form identity branches are forbidden in core (checkCoreScopeLine) > flags ?? and || default-provider fallbacks [0.02ms]
(pass) 10.4 string-form identity branches are forbidden in core (checkCoreScopeLine) > allows a benign line with none of those shapes [0.02ms]
(pass) 10.4 string-form identity branches are forbidden in core (checkCoreScopeLine) > the setup smoke test holds no exemption: the branch was deleted, not blessed [0.04ms]
(pass) 10.4 string-form identity branches are forbidden in core (checkCoreScopeLine) > passes the clean tree: setup.ts has no identity-branch line, exempted or otherwise [3.59ms]
(pass) 10.4 spawner reply addresses cannot fall back to owner tokens (checkSpawnerReplyFallbackLine) > flags spawner key and spawnerIdentity key owner-token fallbacks [0.23ms]
(pass) 10.4 spawner reply addresses cannot fall back to owner tokens (checkSpawnerReplyFallbackLine) > allows a benign line [0.02ms]
(pass) 10.4 spawner reply addresses cannot fall back to owner tokens (checkSpawnerReplyFallbackLine) > passes the clean tree: reply addresses never use owner-token fallbacks [1.16ms]
(pass) 10.5 identity construction is issuer-only (checkIdentityConstructionLine) > flags object literals that synthesize an identity [0.18ms]
(pass) 10.5 identity construction is issuer-only (checkIdentityConstructionLine) > flags concatenated and template identity keys [0.14ms]
(pass) 10.5 identity construction is issuer-only (checkIdentityConstructionLine) > allows a fresh spawn mint and the issuer modules [0.02ms]
(pass) 10.5 identity construction is issuer-only (checkIdentityConstructionLine) > no file is exempt from the identity-construction rule [0.02ms]
(pass) 10.5 identity construction is issuer-only (checkIdentityConstructionLine) > passes the clean tree: every identity construction is allowed or registered [0.74ms]
(pass) 10.6 per-harness session parser banned from commands (checkCommandsParserLine) > flags a parseSession import or call [0.05ms]
(pass) 10.6 per-harness session parser banned from commands (checkCommandsParserLine) > allows the port-based read
(pass) 10.6 per-harness session parser banned from commands (checkCommandsParserLine) > passes the clean tree: no command imports parseSession [0.18ms]
(pass) 10.8 environment branches use capabilities, not plexer/harness ids (checkEnvironmentCapabilityLine) > a deleted capability bag or optional method is not exempt [0.36ms]
(pass) 10.8 environment branches use capabilities, not plexer/harness ids (checkEnvironmentCapabilityLine) > the exempted names are the roles the ports actually declare [0.05ms]
(pass) 10.8 environment branches use capabilities, not plexer/harness ids (checkEnvironmentCapabilityLine) > nullable data on the port is not exempted as a role [0.02ms]
(pass) 10.8 environment branches use capabilities, not plexer/harness ids (checkEnvironmentCapabilityLine) > flags plexer and harness identity branches [0.06ms]
(pass) 10.8 environment branches use capabilities, not plexer/harness ids (checkEnvironmentCapabilityLine) > flags method-presence capability checks [0.12ms]
(pass) 10.8 environment branches use capabilities, not plexer/harness ids (checkEnvironmentCapabilityLine) > allows a branch inside a concrete backend
(pass) 10.8 environment branches use capabilities, not plexer/harness ids (checkEnvironmentCapabilityLine) > passes the clean tree: no file in ANY scanned scope branches on an environment id [90.58ms]
(pass) 10.8 environment branches use capabilities, not plexer/harness ids (checkEnvironmentCapabilityLine) > the core-scope allowlist is EMPTY, so no line holds a standing exemption [0.18ms]
(pass) 10.8 environment branches use capabilities, not plexer/harness ids (checkEnvironmentCapabilityLine) > allows capability-driven code [0.05ms]
(pass) 10.7 leases and provenance stay in separate columns (checkLeaseProvenanceLine) > flags INSERT and UPDATE SQL that welds a lease holder into spawned_by [0.25ms]
(pass) 10.7 leases and provenance stay in separate columns (checkLeaseProvenanceLine) > flags lease row types carrying a provenance field [0.02ms]
(pass) 10.7 leases and provenance stay in separate columns (checkLeaseProvenanceLine) > allows separate lease and provenance rows [0.03ms]
(pass) 10.7 leases and provenance stay in separate columns (checkLeaseProvenanceLine) > passes the clean tree: no source line crosses lease and provenance columns [33.92ms]
(pass) launch env reads stay in identity/launch.ts (checkLaunchEnvLine) > flags a launch env read outside launch.ts with the file and constant named [0.22ms]
(pass) launch env reads stay in identity/launch.ts (checkLaunchEnvLine) > allows the launch env read inside identity/launch.ts [0.05ms]
(pass) launch env reads stay in identity/launch.ts (checkLaunchEnvLine) > flags a bare launch env name literal outside launch.ts [0.04ms]
(pass) launch env reads stay in identity/launch.ts (checkLaunchEnvLine) > flags a comment mentioning the launch env name outside launch.ts [0.03ms]
(pass) an integration is named only in its own code > every spelling fails in core: literal, key, identifier, type, constant, comment [0.43ms]
(pass) an integration is named only in its own code > help pages are core [0.06ms]
(pass) an integration is named only in its own code > a word that only contains a name passes; a hyphen still splits words [0.05ms]
(pass) an integration is named only in its own code > citing the rule file names no harness [0.02ms]
(pass) an integration is named only in its own code > an integration's own code names itself and its own kind [0.06ms]
(pass) an integration is named only in its own code > an integration's own code names no integration of the other kind [0.05ms]
(pass) an integration is named only in its own code > the id sets are spelled once each, in their own definition line [1.01ms]

packages\orch\test\check-layers.test.ts:
(pass) the CLI is client, orchd's modules are server, the rest is shared [0.29ms]
(pass) a client or shared module loading server code is a violation; server loading server is not [0.25ms]
(pass) a client module reaching server code through shared modules is traced with its chain [0.24ms]
(pass) the baseline only shrinks: a new load fails, and so does an entry the code no longer has [0.13ms]
(pass) the real tree is scanned: the graph holds the CLI and orchd entry points [162.55ms]

packages\orch\test\claim-agent.test.ts:
(pass) claim agent > unclaimed + A ΓåÆ stamped [60.72ms]
(pass) claim agent > claimed A, claim A ΓåÆ unchanged [57.00ms]
(pass) claim agent > claimed A, reclaimAgent(id) then B ΓåÆ stamped with B [57.95ms]
(pass) claim agent > claimed A, plain claim B ΓåÆ refused claimed-by-other, row unchanged [52.95ms]
(pass) claim agent > unknown id ΓåÆ refused unknown-agent [51.94ms]

packages\orch\test\claude-adapter.test.ts:
(pass) Claude adapter > declares its identity, and composes only the roles it fully implements [0.32ms]
(pass) Claude adapter > lists the models Claude Code reports in its initialize control response [0.96ms]
(pass) Claude adapter > builds the interactive Claude launch command [0.16ms]
(pass) Claude adapter > loads no MCP server unless the worker policy inherits MCP [0.15ms]
(pass) Claude adapter > a worker that does not inherit skills launches without the Skill tool, and the prompt stays last [0.06ms]
(pass) Claude adapter > a read-only worker launches with only the tools that read, and the two that write when it has an output directory [0.10ms]
(pass) Claude adapter > launches with effort for off [0.24ms]
(pass) Claude adapter > launches with effort for minimal [0.08ms]
(pass) Claude adapter > launches with effort for low [0.08ms]
(pass) Claude adapter > launches with effort for medium [0.07ms]
(pass) Claude adapter > launches with effort for high [0.07ms]
(pass) Claude adapter > launches with effort for xhigh [0.08ms]
(pass) Claude adapter > launches with effort for max [0.09ms]
(pass) Claude adapter > launches with effort for $thinking [0.07ms]
(pass) Claude adapter > ignores running-session effort changes [0.05ms]
(pass) Claude adapter > loads orch-owned settings in interactive and headless launches [0.10ms]
(pass) Claude adapter > pins headless print mode to the mod-driven presence path [0.07ms]
(pass) Claude adapter > detects state from a live presence status [50.09ms]
(pass) Claude adapter > extracts results before transcript and native output [6.28ms]
(pass) Claude adapter > reads the final assistant text from a Stop-hook transcript [10.19ms]
(pass) Claude adapter > a launch without the plugin module requires setup [15.76ms]
(pass) worker settings snapshots > policies that differ get two files, each with the install's keys [14.07ms]
(pass) worker settings snapshots > equal policies share a file; a changed install file gives a new one and leaves the old [8.61ms]
(pass) worker settings snapshots > a read-only policy turns the account's connectors off, an inheriting one does not [7.05ms]
(pass) worker settings snapshots > a launch never changes the install file [7.06ms]
(pass) worker settings snapshots > a launch refuses a bad install file [6.70ms]
(pass) worker settings snapshots > headless and resume launches pass a worker file too [6.68ms]
(pass) worker settings snapshots > an argv with no orchDir writes nothing [2.52ms]
(pass) worker settings snapshots > a second publish of the same snapshot succeeds and leaves no temp file [5.95ms]
Claude Code hooks: wrote C:\Users\Bryan\AppData\Local\Temp\orch-claude-workers-oFjttd\claude\settings.hooks.json
  warning: C:\Users\Bryan\AppData\Local\Temp\orch-claude-workers-oFjttd\package\dist\scripts\claude-hooks.js is missing from the install; fix: npm install -g @bryance/orch
Claude Code plugin: wrote C:\Users\Bryan\AppData\Local\Temp\orch-claude-workers-oFjttd\claude\plugin
(pass) worker settings snapshots > an install enables the user's marketplace copy and disables the worker copy [62.31ms]
(pass) worker settings snapshots > setup removes hooks and keeps the user's other keys [43.01ms]
(pass) worker settings snapshots > a mod launch loads the plugin and the install file; a hooks launch loads the hooks file and no plugin [4.39ms]
(pass) worker settings snapshots > a hooks launch refuses a hooks file without every orch hook [7.73ms]
(pass) worker settings snapshots > a hooks worker snapshot keeps orch's hooks and sits beside the hooks file [13.01ms]
(pass) worker settings snapshots > setup writes the hooks file from the install file's keys and orch's hooks [41.78ms]
(pass) worker settings snapshots > setup creates the install file from nothing [39.68ms]

packages\orch\test\claude-asks.test.ts:
(pass) Claude asks > one single-select question has indexed choices and maps its result [0.20ms]
(pass) Claude asks > multiple questions and multi-select use text without choices [0.56ms]
(pass) Claude asks > bad shapes are not intercepted [0.11ms]
(pass) Claude asks > permissions carry suggestions only for allow always [0.23ms]
(pass) Claude asks > without suggestions only allow and reject are offered [0.06ms]

packages\orch\test\claude-event-summary.test.ts:
(pass) a Claude event's summary > names each text, number and boolean field, then the fields one level beneath [0.17ms]
(pass) a Claude event's summary > leaves out what every hook payload of the session repeats [0.03ms]
(pass) a Claude event's summary > is cut at the length asked for [0.03ms]
(pass) a Claude event's summary > is empty for an event that is no object [0.02ms]

packages\orch\test\claude-hooks.test.ts:
(pass) Claude hook command > stores the hooks settings under ORCH_DIR [0.03ms]
(pass) Claude hook command > runs for every Claude session and lets the shim self-gate [5.41ms]
(pass) Claude's Stop > background work or a session cron in flight wakes the session later, so the run goes on [0.06ms]
(pass) Claude's Stop > a Stop with nothing in flight, or with neither list, ends the run [0.01ms]

packages\orch\test\claude-mod-daemon.test.ts:
(pass) Claude mod daemon link > awaits an answer through pending and unreachable replies with bounded long polls [1.53ms]
(pass) Claude mod daemon link > dropped and stopped questions have no answer [0.15ms]
(pass) Claude mod daemon link > maps options and requires the socket [0.05ms]
(pass) Claude mod daemon link > uses the request timeout for caller identity [0.17ms]
(pass) Claude mod daemon link > reports request lines over the socket with ids and timeout [0.14ms]
(pass) Claude mod daemon link > distinguishes refused answers from unreachable exchanges [0.22ms]
(pass) Claude mod daemon link > falls back to the advertised loopback port and token [0.11ms]
(pass) Claude mod daemon link > resolves all supported tool rulings and rejects missing rulings [0.81ms]
(pass) Claude mod daemon link > attaches and resolves delivery lines from the long poll [0.29ms]
(pass) Claude mod daemon link > accepts monitor pushes and posts watch and attach in one body [0.40ms]
(pass) Claude mod daemon link > a watch acknowledgment supplies a cursor without a pushed line [0.30ms]
(pass) Claude mod daemon link > rejects a long poll with no deliveries [0.06ms]

packages\orch\test\claude-mod.test.ts:
(pass) Claude mod > an agent without CLAUDE_PID still reports and attaches without a watch [1.29ms]
(pass) Claude mod > a non-agent without CLAUDE_PID starts no loop [0.10ms]
(pass) Claude mod > a watch answer anchors the next poll before any monitor line [1.53ms]
(pass) Claude mod > headless questions report asking in the notice batch and working after an answer [3.26ms]
(pass) Claude mod > orch answers an interactive question while its dialog remains pending [0.43ms]
(pass) Claude mod > the dialog answering first drops the orch question [1.98ms]
(pass) Claude mod > a headless question never opens a dialog [0.24ms]
(pass) Claude mod > a permission without a decision asks orch and returns the selected rules [0.31ms]
(pass) Claude mod > a permission decision beneath passes through with no question [0.13ms]
(pass) Claude mod > a waiting question consumes answer deliveries as acknowledgments only [3.54ms]
(pass) Claude mod > a tool call that settles drops the question of its permission prompt [3.02ms]
(pass) Claude mod > monitor lines enter a turn as plugin text and advance the next watch cursor [3.21ms]
(pass) Claude mod > unreachable reports retry the same batch before the next report [2.34ms]
(pass) Claude mod > a refused report is not retried and does not block the next report [1.98ms]
(pass) Claude mod > 1: a session orchd never registered watches, asks who it is, and makes no reports or tool gate calls [0.40ms]
(pass) Claude mod > 2: start reports identity and attaches [0.19ms]
(pass) Claude mod > 3: dispatch delivery [1.94ms]
(pass) Claude mod > 5: dropped dispatch [1.49ms]
(pass) Claude mod > 4: steer delivery [1.53ms]
(pass) Claude mod > 5: dropped steer [1.31ms]
(pass) Claude mod > 6: duplicate delivery is acknowledged twice, submitted once [1.36ms]
(pass) Claude mod > abort targets the main turn without an ack [1.59ms]
(pass) Claude mod > abort with no running turn does nothing [1.39ms]
(pass) Claude mod > a notice that Claude waits on a person reports asking, and an idle notice reports nothing [1.43ms]
(pass) Claude mod > 7: completion reports result and cumulative usage [3.94ms]
(pass) Claude mod > a turn that stops with work in flight reports working, and the turn that work wakes settles the run [5.75ms]
(pass) Claude mod > 8: question waits instead of reporting a result [2.11ms]
(pass) Claude mod > 9: aborted, error and refusal [1.42ms]
(pass) Claude mod > 10: subagent completion is ignored [0.18ms]
(pass) Claude mod > 11: only outside non-command prompts are reported [1.31ms]
(pass) Claude mod > 12: clear resets turns; other session ends do nothing [4.89ms]
(pass) Claude mod > a failed tool guard refuses before next is called [0.29ms]
(pass) Claude mod > a model delivery pins main-loop steps and reports its outcome without an ack [3.51ms]
(pass) Claude mod > steps without a pin pass through unchanged [0.16ms]
(pass) Claude mod > a bare model delivery reports no thinking key and preserves step effort [2.05ms]
(pass) Claude mod > 13: tool rulings rewrite, refuse, bypass and fail closed [0.77ms]
(pass) Claude mod > a session orch did not launch is gated once orchd knows it; one orchd never registered runs as it is [0.31ms]
(pass) Claude mod > the events of an agent's session reach orchd in one report after the batch delay [1.87ms]
(pass) Claude mod > an event the engine keeps for itself is passed on and never reported [0.20ms]
(pass) Claude mod > a turn's end sends the events that wait at once and holds the exit for them [1.64ms]
(pass) Claude mod > a session that is no orch agent reports no events [0.13ms]

packages\orch\test\claude-plugin.test.ts:
(pass) Claude plugin files > resolves the settings, plugin and bundle paths [0.04ms]
(pass) Claude plugin files > resolves marketplace and user settings paths [0.06ms]
(pass) Claude plugin files > enables the lead plugin without losing other settings [0.05ms]
(pass) Claude plugin files > writes exactly the three plugin files [0.03ms]
(pass) Claude plugin files > declares orch identity and all daemon options with defaults [0.14ms]
(pass) Claude plugin files > registers the module and exposes each option the mod reads [0.21ms]
(pass) Claude plugin files > reads launch and read-only env names through Claude's env API [0.10ms]

packages\orch\test\claude-tool-gate.test.ts:
(pass) Claude tool gate mapping > gates only tools orch rules [0.02ms]
(pass) Claude tool gate mapping > builds requests with Bash command and environment [0.04ms]
(pass) Claude tool gate mapping > maps run, refuse, and lock rulings [0.04ms]
(pass) Claude tool gate mapping > a PreToolUse payload becomes the call the mod sees, and one without a tool is no call [0.04ms]
(pass) Claude tool gate mapping > the hook prints a refusal, a rewritten input, or nothing to let the call run [0.06ms]
(pass) Claude tool gate mapping > a call orchd gives no ruling on is refused [0.01ms]

packages\orch\test\claude-transcript-usage.test.ts:
(pass) Claude transcript usage > sums each assistant message once, from its last line [0.19ms]
(pass) Claude transcript usage > a missing count reads as zero [0.02ms]
(pass) Claude transcript usage > a transcript with no usage gives none [0.02ms]

packages\orch\test\claude-version.test.ts:
(pass) an installed binary's version > is the version its --version prints, asked once while the file stays the same [2.41ms]
(pass) an installed binary's version > is null for a binary that is not on PATH, which is never run [5.44ms]
(pass) an installed binary's version > is null when the binary fails or prints no version [9.33ms]

packages\orch\test\cli-backends-herdr-headless.test.ts:
(pass) backend registry selection is backend-independent > herdr, headless, held, tmux, and orca are all registered [0.19ms]
(pass) backend registry selection is backend-independent > explicit headless selection resolves the headless backend [0.08ms]
(pass) backend registry selection is backend-independent > unknown explicit backend id throws with the supported list [0.14ms]
(pass) backend registry selection is backend-independent > unknown adapter is rejected with supported adapter ids [0.11ms]
(pass) backend registry selection is backend-independent > Claude fleet selection produces Claude launch commands [0.09ms]
(pass) backend registry selection is backend-independent > Claude and pi remain selectable on every registered backend [0.15ms]
(pass) backend registry selection is backend-independent > implicit selection follows the capability probe, never throwing [19.16ms]
(pass) backend registry selection is backend-independent > implicit selection falls back to headless when no plexer answers [4.45ms]
(pass) headless common path: identity key -> presence > spawn uses the caller-minted key verbatim and creates its presence dir [1069.02ms]
(pass) headless common path: identity key -> presence > spawn refuses a launch with no caller-minted key [1.02ms]
(pass) headless common path: identity key -> presence > one adapter uses the same opaque key across headless and tmux routes [0.15ms]
(pass) headless common path: identity key -> presence > a key carries no environment to read back out of it [0.02ms]

packages\orch\test\cli-backends-tmux.test.ts:
(pass) tmux backend registry and capabilities > is registered [0.14ms]
(pass) tmux backend registry and capabilities > explicit selection resolves the registered backend without a PATH probe [0.08ms]
(pass) tmux backend registry and capabilities > exposes pane roles [0.07ms]
(pass) tmux backend registry and capabilities > reflects the TMUX environment [0.08ms]
(pass) tmux backend registry and capabilities > a tmux agent's key is the minted id, never its pane [0.06ms]
(pass) tmux backend registry and capabilities > selects an available placing environment, whichever one the caller sits in [0.14ms]
(pass) tmux backend registry and capabilities > falls back to headless only when no environment can place an agent [6.38ms]
(pass) tmux backend registry and capabilities > an installed plexer is selectable from outside its session, and refuses in its own words [0.33ms]
(pass) tmux backend registry and capabilities > herdr is selectable from outside a herdr session [0.04ms]
(pass) tmux backend registry and capabilities > refuses a tmux steer into another space without --space [60.83ms]

packages\orch\test\cli-count.test.ts:
(pass) readCount > no -n is no count [0.34ms]
(pass) readCount > a whole number is the count [0.30ms]
(pass) readCount > peek reads the same grammar [0.06ms]
(pass) readCount > refuses "abc" with the usage line [0.21ms]
(pass) readCount > refuses "1.5" with the usage line [0.04ms]
(pass) readCount > refuses "2e3" with the usage line [0.02ms]
(pass) readCount > refuses "99999999999999999999" with the usage line [0.01ms]

packages\orch\test\cli-duration.test.ts:
(pass) the shared duration grammar > --since: a bare number is epoch milliseconds, an age counts back from now, a date/time is itself [0.19ms]
(pass) the shared duration grammar > --timeout: a bare number is milliseconds, an age is its span, a date/time is the time left [0.03ms]
(pass) the shared duration grammar > anything else is a usage refusal [0.11ms]

packages\orch\test\cli-help.test.ts:
(pass) help from the registry > every handler word names a spec, and every spec has a handler [0.22ms]
(pass) help from the registry > the map equals the golden file [2.33ms]
(pass) help from the registry > the map starts with the header and lists every top-level synopsis under its section [0.59ms]
(pass) help from the registry > the map synopsis is the grammar, with [flags] when the topic lists more [0.06ms]
(pass) help from the registry > a topic prints the generated usage, doc, the flag table with spellings and placeholders, subcommands, then globals [0.33ms]
(pass) help from the registry > a missing doc names the path and never throws [0.06ms]
(pass) help from the registry > every shipped command has a doc that reads back, and doctor agrees [17.83ms]
(pass) help from the registry > helpTopic resolves aliases and refuses unknown words [0.57ms]

packages\orch\test\cli-parse.test.ts:
(pass) parseInvocation > positionals stay in order and no-value flags read as has() [0.14ms]
(pass) parseInvocation > a one-value flag takes the next token or the assignment [0.06ms]
(pass) parseInvocation > the value token is taken even when it starts with a dash [0.04ms]
(pass) parseInvocation > a many-value flag collects in argv order, in both syntaxes [0.04ms]
(pass) parseInvocation > an alias records under the long name [0.02ms]
(pass) parseInvocation > a repeated one-value flag is refused: {"argv":["--tab","a","--tab","b"]} [0.30ms]
(pass) parseInvocation > a repeated one-value flag is refused: {"argv":["--tab=a","--tab","b"]} [0.04ms]
(pass) parseInvocation > a repeated one-value flag is refused: {"argv":["--tab","a","-t","b"]} [0.03ms]
(pass) parseInvocation > a repeated one-value flag is refused: {"argv":["-t=a","--tab","b"]} [0.04ms]
(pass) parseInvocation > a repeated one-value flag is refused: {"argv":["--tab","a","--tab"]} [0.04ms]
(pass) parseInvocation > an unknown flag is refused with the usage line built from the spec [0.08ms]
(pass) parseInvocation > a refusal inside a subcommand names the full command path [0.09ms]
(pass) parseInvocation > a one-value flag at the end of argv is refused [0.07ms]
(pass) parseInvocation > a no-value flag with an assignment is refused [0.05ms]
(pass) parseInvocation > a global flag is accepted on any command [0.04ms]
(pass) parseInvocation > a subcommand word routes to the child and the path records the route [0.08ms]
(pass) parseInvocation > openFlags keeps an undeclared flag as bare, assigned, or with the next token [0.04ms]
(pass) parseInvocation > a closed spec refuses an undeclared flag and reports nothing undeclared [0.04ms]
(pass) parseInvocation > no subcommand word stays on the parent [0.02ms]

packages\orch\test\cli-registry.test.ts:
(pass) command registry > every spec has a generated usage line that starts with its path, and a summary [1.49ms]
(pass) command registry > --json is global and never declared per command [0.04ms]
(pass) command registry > no spec declares a retired flag spelling [0.28ms]
(pass) command registry > one flag has one placeholder across every command [0.70ms]
(pass) command registry > lists are 'orch <noun> list' [0.13ms]
(pass) command registry > every flag has a help line, and a placeholder when it takes a value [1.15ms]
(pass) command registry > no spec declares one spelling twice, or shadows a global flag [0.50ms]
(pass) command registry > every top-level command has a section and a unique word; subcommands have neither a section nor a clash [0.23ms]
(pass) command registry > every top-level command has a non-empty doc file in help/ [3.29ms]
(pass) command registry > a command word resolves by name or alias [0.10ms]

packages\orch\test\cli-usage.test.ts:
(pass) usage from the spec > a flag renders by arity [0.03ms]
(pass) usage from the spec > the usage line is the grammar, then every flag the grammar does not name [0.05ms]
(pass) usage from the spec > a flag named in the grammar is not repeated, and a longer name sharing a suffix does not count [0.02ms]
(pass) usage from the spec > a parent with no grammar offers its subcommand words [0.04ms]
(pass) usage from the spec > usageError is a UsageError carrying the reason, then the generated usage [0.06ms]

packages\orch\test\close-always.test.ts:
{"closed":["panename01","panekey001","paneid0001"],"results":[{"target":"panename01","handle":"pane-name","outcome":"done","error":null},{"target":"panekey001","handle":"pane-key","outcome":"done","error":null},{"target":"paneid0001","handle":"pane-id","outcome":"done","error":null}],"requested":3,"ok":3,"stream":false}
(pass) close always works > closes a foreign-space target by name, key, or pane id [124.52ms]
{"closed":[],"results":[{"target":"survives01","handle":"pane-survives","outcome":"error","error":"pane-survives is still listed by headless after the close"}],"requested":1,"ok":0,"stream":false}
(pass) close always works > a successful backend close retains a pane that is still listed [493.77ms]
{"closed":[],"results":[{"target":"signalfai1","handle":"pane-signal-failed","outcome":"error","error":"cannot signal process 11668: orch is running in it"}],"requested":1,"ok":0,"stream":false}
(pass) close always works > a failed signal retains the registry and presence and reports failure [85.06ms]
{"closed":["presence01"],"results":[{"target":"presence01","handle":"pane-presence-only","outcome":"done","error":null}],"requested":1,"ok":1,"stream":false}
(pass) close always works > presence pid without a recorded process closes the pane without signalling and ends the row [85.46ms]
{"closed":["owned00001"],"results":[{"target":"owned00001","handle":"pane-owned","outcome":"done","error":null}],"requested":1,"ok":1,"stream":false}
(pass) close always works > close ignores owner and spawnedBy gates [80.89ms]
{"outcome":"answer","reason":"no-environment-role","text":"this pane environment does not provide abort"}
(pass) close always works > abort ignores owner gate [70.04ms]
{"closed":["duplicate1"],"results":[{"target":"duplicate1","handle":"pane-duplicate","outcome":"done","error":null}],"requested":1,"ok":1,"stream":false}
(pass) close always works > duplicate close targets count once [77.99ms]
{"closed":["deadpane01"],"results":[{"target":"deadpane01","handle":"99999999","outcome":"done","error":null}],"requested":1,"ok":1,"stream":false}
(pass) close always works > dead pane-less close is a successful no-op that ends the row and leaves presence to reap [72.16ms]
(pass) close always works > steer remains blocked by the space wall [61.68ms]

packages\orch\test\close-authority.test.ts:
(pass) who may end an agent (D7) > ownership is self, provenance descendants, or an open lease [53.31ms]
(pass) who may end an agent (D7) > the human may close anything [57.61ms]
(pass) who may end an agent (D7) > a raw terminal with an orch row is still the human [0.20ms]
(pass) who may end an agent (D7) > a harness session with no orch row has no authority [0.02ms]
(pass) who may end an agent (D7) > an orch may close the slaves it owns, at any depth [54.75ms]
(pass) who may end an agent (D7) > an agent may NOT close another orch's slaves, and is told whose it is [52.37ms]
(pass) who may end an agent (D7) > an agent may not close a peer orch either [51.53ms]
(pass) who may end an agent (D7) > an agent may always close itself ΓÇö acting on yourself is not driving a fleet [56.28ms]
(pass) who may end an agent (D7) > adopting grants the right to end, and the spawner keeps it [57.05ms]
(pass) who may end an agent (D7) > a sweep takes the caller's tree and adoptions, never the caller or another tree [55.51ms]
(pass) who may end an agent (D7) > a provenance cycle terminates instead of hanging [57.86ms]

packages\orch\test\close-gone-agent.test.ts:
(pass) agent-closed on an agent that is already gone > a key the store never held is a no-op success [8.09ms]
(pass) agent-closed on an agent that is already gone > a second close of an ended agent changes nothing [58.91ms]

packages\orch\test\close-is-keyed-by-agent-id.test.ts:
(pass) close is keyed by the agent id, never by a plexer coordinate (U10) > an agent whose pane is gone is never handed to the plexer as a pane [92.94ms]
(pass) close is keyed by the agent id, never by a plexer coordinate (U10) > an agent whose pane is gone still ends, and reports done [87.49ms]
(pass) close is keyed by the agent id, never by a plexer coordinate (U10) > what a human is told they closed is the agent, not the plexer's coordinate [84.01ms]
(pass) close is keyed by the agent id, never by a plexer coordinate (U10) > the --json closed list names agents, so a caller can map it back [82.24ms]
(pass) close is keyed by the agent id, never by a plexer coordinate (U10) > the plexer is still handed the real handle when there IS a pane [86.84ms]

packages\orch\test\close-reports-every-target.test.ts:
(pass) close reports an outcome for every target it was given (U2) > --json carries a per-target outcome, not just the successes [101.94ms]
(pass) close reports an outcome for every target it was given (U2) > a failed target reports outcome error WITH the real error text [80.14ms]
(pass) close reports an outcome for every target it was given (U2) > a pane the plexer no longer has is CLOSED, not failed [82.80ms]
(pass) close reports an outcome for every target it was given (U2) > the exit code still reflects whether every target closed [78.13ms]

packages\orch\test\codex-adapter.test.ts:
(pass) CodexAdapter > launches the ACP binding without inventing runtime overrides or session sharing [0.83ms]
(pass) CodexAdapter > uses the codex launch shapes and declares honest capabilities [0.77ms]
(pass) CodexAdapter > a worker that does not inherit skills launches without the skill list [0.62ms]
(pass) CodexAdapter > detects a completed notify turn and marks ambiguous output as fallback [0.74ms]
(pass) CodexAdapter > notify config editor preserves TOML, is idempotent, and refuses foreign hooks [1.01ms]
(pass) CodexAdapter > extracts layered result text from notify, output file, and assistant output [9.68ms]
(pass) CodexAdapter > reads a recorded Codex JSONL session tail and never guesses a path [2.62ms]
(pass) CodexAdapter > notify shim reports done presence and result over orchd [287.04ms]

packages\orch\test\command-gate.test.ts:
(pass) matchedPatterns > matches a pattern at the start, after a separator, after a prefix command, and inside quotes [0.29ms]
(pass) matchedPatterns > never matches a longer word [0.03ms]
(pass) matchedPatterns > ignores a blank pattern [0.01ms]
(pass) matchedPatterns > matches a program run by its full path [0.03ms]
(pass) gated_commands > orch gates no command until the human lists one [0.08ms]
(pass) gated_commands > an agent's listed ssh, scp, sftp or rsync goes to the human for a grant [0.21ms]
(pass) gated_commands > Windows ssh run from WSL by its full path is gated too [0.05ms]
(pass) gated_commands > reading ssh files or pushing with git is not reaching a machine [0.10ms]
(pass) wholeCommandMatch > matches the bare command, with redirects or a pipe after it [0.15ms]
(pass) wholeCommandMatch > never matches the command with arguments of its own [0.02ms]
(pass) lockedCommandLine > wraps a match in orch lock and quotes the original command [0.06ms]
(pass) lockedCommandLine > leaves a command with no match alone [0.01ms]
(pass) lockedCommandLine > never wraps a command that is already wrapped [0.02ms]
(pass) lockedCommandLine > never wraps a command the agent already sent through orch lock
(pass) heldPatterns > reads the patterns an ancestor orch lock exported [0.05ms]
(pass) one ruling for an agent's commands > only orchd's tool gate and the lock handler match a command: no harness matches one itself [25.03ms]

packages\orch\test\command-lock.test.ts:
(pass) command-lock > a free pattern runs and holds the lock until unlock [53.27ms]
(pass) command-lock > a second process waits while a live process holds the pattern [51.40ms]
(pass) command-lock > a lock whose holder is gone is replaced [49.53ms]
(pass) command-lock > a pattern an ancestor holds never waits [50.91ms]
(pass) command-lock > a lock only keeps holders apart: a gated or denied command is the tool gate's to rule [39.96ms]
(pass) command-lock > locked_commands.applies_to picks who waits; the human's own orch lock always does [49.00ms]
(pass) command-lock > a waiting agent is marked waiting once, with the holder named [57.89ms]
(pass) command-lock > a harness report of working keeps waiting; any other state replaces it [58.50ms]
(pass) command-lock > the agent goes back to working when it gets the lock [58.73ms]
(pass) command-lock > a wait past timeouts.lock_wait_ms gives up, runs nothing, and says so [61.31ms]

packages\orch\test\command-paths.test.ts:
(pass) settings commands name no fixed directory > an absolute path in a command is a fixed path [0.04ms]
(pass) settings commands name no fixed directory > a relative path or a token is not [0.01ms]
(pass) settings commands name no fixed directory > settings refuse a fixed path in verify, locked and gated commands [0.34ms]
(pass) settings commands name no fixed directory > settings refuse prose and globs in locked and gated commands [0.11ms]
(pass) the agent's own directory fills the tokens > a WSL drive mount becomes its drive, other WSL paths the distro share [0.11ms]
(pass) the agent's own directory fills the tokens > both tokens are replaced [0.03ms]
(pass) the agent's own directory fills the tokens > the worker header carries the agent's own directory, never another project's [0.19ms]

packages\orch\test\command-refusal.test.ts:
(pass) a command refusal is thrown, not exited > an unresolvable target throws a CommandRefusal instead of killing the process [64.96ms]
(pass) a command refusal is thrown, not exited > the refusal carries the reason a human needs [56.50ms]

packages\orch\test\command-space-fields.test.ts:
(pass) command space fields > status and wall entities use the composed space, and it is nowhere in the key [55.71ms]
(pass) command space fields > skipBackends keeps the authoritative presence entity shape [54.07ms]
(pass) command space fields > status reports a mixed pi and Claude fleet with the same identity fields [58.26ms]

packages\orch\test\commands-clean.test.ts:
{"malformed":[],"closed":0,"removed":["deadagent1"],"worktrees":0}
(pass) commands/clean > the --all sweep reaps dead agent dirs but preserves live processes [1739.32ms]
{"malformed":["herdr~wF~p9"],"closed":2,"removed":[],"worktrees":0}
(pass) commands/clean > bare clean keeps ended agents as history and closes their queued writes [77.13ms]
{"malformed":[],"closed":1,"removed":["deadagent1"],"worktrees":0}
(pass) commands/clean > --all reaps the ended agent and closes its queued writes [97.74ms]
(pass) worktree ownership reads the composed environment > a live agent's worktree is protected and a dead one's is not [0.95ms]
(pass) orch clean is destructive maintenance > a spawned agent is refused the sweep, and the dirs it does not own survive [65.68ms]

packages\orch\test\commands-control.test.ts:
(pass) commands/control > display names fall back to the agent key [0.04ms]
(pass) commands/control > parses dispatch flags without losing prompt words [0.21ms]
(pass) commands/control > parses a rename without changing the target or prompt [0.06ms]
(pass) commands/control > --then is not a dispatch flag [0.26ms]
(pass) commands/control > pipes the source agent name into the destination text [0.04ms]
(pass) commands/control > adds worker header unless raw [0.04ms]

packages\orch\test\commands-daemon.test.ts:
(pass) commands/daemon > parses governance and validates daemon status [0.83ms]
(pass) commands/daemon > reads a lock pid only from a complete lock record [20.24ms]

packages\orch\test\commands-events.test.ts:
(pass) commands/events > owned renderers and tool help do not expose the retired workspace term [0.46ms]
(pass) commands/events > bare events is scoped to this session's agents and renders readable lines [0.20ms]
(pass) commands/events > parses the scope flags [0.06ms]
(pass) commands/events > parses the wake-up flags [0.03ms]
(pass) commands/events > a target is named with --agent, never as a bare word [0.13ms]
(pass) commands/events > --hide names the states to drop and is never the default [0.13ms]
(pass) commands/events > --only keeps just the states it names [0.03ms]
(pass) commands/events > a state list that names nothing is refused [0.03ms]
(pass) commands/events > the monitor shows only the monitor.on states and every worker message [0.12ms]
(pass) commands/events > the monitor's states come from settings, not from the code [0.03ms]
(pass) commands/events > the monitor parses the same flags as events under its own usage [0.20ms]
(pass) commands/events > includes an adopted agent whose open lease is mine [0.03ms]
(pass) commands/events > includes a reused pane leased by me even when another session spawned it
(pass) commands/events > includes an unleased agent spawned by this session
(pass) commands/events > excludes an agent spawned by a different session
(pass) commands/events > --all passes agents from both sessions [0.02ms]
(pass) commands/events > excludes an agent while another orch holds its lease
(pass) commands/events > describes sequence replay across event logs [0.24ms]
(pass) commands/events > names agents by any target form with one repeatable --agent [0.04ms]
(pass) commands/events > a subscription with no daemon keeps redialing instead of exiting [0.43ms]
(pass) commands/events > renders opaque plexer coordinates without relabeling them as spaces [0.41ms]
(pass) commands/events > a message line is its code, its sender, then the text, and nothing else [0.05ms]
(pass) commands/events > a message with no sender drops the from [0.02ms]
(pass) commands/events > a message past monitor.summary_chars keeps its start in view and ends cut [0.04ms]
(pass) commands/events > a done line keeps the report up to monitor.summary_chars, then marks the cut [0.28ms]
(pass) commands/events > an agent in no space gets no empty bracket on its line [0.22ms]
(pass) commands/events > an event line says what happened, never the fleet's books [0.04ms]
(pass) commands/events > rejects malformed event and labels sinks [0.26ms]
(pass) commands/events space ceiling > matches an event's stamped space and lets an unplaced caller hear all [0.03ms]
(pass) commands/events space ceiling > a session hears its workers and its mail, never its own transitions [0.13ms]

packages\orch\test\commands-fleet.test.ts:
(pass) commands/fleet > reads an empty fleet [54.37ms]
(pass) commands/fleet > reads agent views and indexes presence by key [62.11ms]

packages\orch\test\commands-help.test.ts:
(pass) per-command help topics > daemon help names every subcommand and the --yes a stop with held agents needs [0.34ms]
(pass) per-command help topics > aliases resolve to their command's topic [0.46ms]
(pass) per-command help topics > logs help names every filter the command accepts [0.24ms]
(pass) per-command help topics > an unknown name has no topic [0.04ms]
(pass) per-command help topics > every topic is printable text ending in a newline [1.46ms]

packages\orch\test\commands-hosts.test.ts:
(pass) the table orch hosts prints > a link that is up and runs this build has nothing to say [0.26ms]
(pass) the table orch hosts prints > a link that is up on another build says so [0.03ms]
(pass) the table orch hosts prints > a link waiting to redial reads reconnecting, with why and when the next dial is due [0.04ms]
(pass) the table orch hosts prints > a link catching up reads synchronizing [0.02ms]
(pass) the table orch hosts prints > a blocked link says why, whole [0.03ms]

packages\orch\test\commands-index.test.ts:
(pass) commands/index > does not gate help or noninteractive commands [0.04ms]
(pass) commands/index > never reads settings for a command that mends them [0.03ms]
(pass) commands/index > reads the package name and version [0.18ms]
(pass) commands/index > prints the daemon's unleased list and stays silent on an empty one [0.07ms]
(pass) commands/index > dispatches representative commands and reports unknown commands [4.36ms]

packages\orch\test\commands-lease.test.ts:
(pass) lease commands > detach releases the lease and is a no-op when already unleased [55.26ms]
(pass) lease commands > a LIVE foreign holder still excludes everyone else [57.06ms]
(pass) lease commands > adopt takes an unleased agent and a dead holder [52.97ms]
(pass) lease commands > adopt refuses a root: a terminal or a harness session [53.02ms]
(pass) lease commands > adopt takes every named orphan, and the orphan list names them first [74.45ms]
(pass) lease commands > adopt refuses a holder with a live recorded process [60.87ms]
(pass) lease commands > reap refuses when a live descendant exists, regardless of lease [56.85ms]
(pass) lease commands > reap refuses while the recorded process is alive [57.97ms]
(pass) lease commands > reap is never lease-gated and removes the record and presence [62.14ms]
{"outcome":"answer","reason":"no-environment-role","text":"this pane environment does not provide abort"}
(pass) lease commands > abort proceeds with a foreign live-holder lease [81.40ms]
{"closed":["ir87j5o8i9"],"results":[{"target":"ir87j5o8i9","handle":"close-handle","outcome":"done","error":null}],"requested":1,"ok":1,"stream":false}
(pass) lease commands > close proceeds with a foreign live-holder lease [72.53ms]
{"target":"uvl30cqh20","name":"reap-worker","reaped":true}
(pass) lease commands > reap proceeds with a foreign live-holder lease [82.86ms]
(pass) lease commands > reset driving verb refuses a foreign live-holder lease [52.89ms]

packages\orch\test\commands-lifecycle.test.ts:
(pass) commands/lifecycle > an environment that reports no foreground reports nothing running [0.13ms]
(pass) commands/lifecycle > --all targets the agents this orch holds a live lease on, and drops them when it releases [77.91ms]
(pass) commands/lifecycle > restart --all with no agent to act on says so, not the usage line [76.07ms]
(pass) commands/lifecycle > restart --harness quits with the old harness, launches the new one, and records it [713.95ms]
(pass) commands/lifecycle > restart --harness refuses an agent whose environment takes no input [84.54ms]

packages\orch\test\commands-logging.test.ts:
(pass) orch logs > --dispatch selects one dispatch across both sinks, oldest first [73.81ms]
(pass) orch logs > --agent takes a target, resolved to the minted id the records carry [73.02ms]
(pass) orch logs > --level selects one severity [54.83ms]
(pass) orch logs > --since drops everything older than the instant given [66.13ms]
(pass) orch logs > --since 0 keeps every record instead of being read as a missing value [60.71ms]
(pass) orch logs > --since takes an age counted back from now [0.42ms]
(pass) orch logs > --since names the accepted forms when the value fits none [0.21ms]
(pass) orch logs > renders a readable line: instant, level, event, correlation, agent, fields [60.81ms]
(pass) orch logs > --json emits the records themselves [66.13ms]
(pass) command logging > notify test records the diagnosis and keeps user output on stdout [12.88ms]

packages\orch\test\commands-models.test.ts:
(pass) orch models lists the whole catalogue > shows every offered model, quicklisted or not, allowed or not [1.12ms]
(pass) orch models lists the whole catalogue > marks the launch default (thinking suffix removed) and the quicklist members [0.22ms]
(pass) orch models lists the whole catalogue > keeps harness sections in configured order [0.10ms]
(pass) orch models lists the whole catalogue > a harness that enumerates nothing gets an empty section, not another's models [0.12ms]
(pass) orch models filters > --preferred narrows to the quicklist and renumbers what is shown [0.08ms]
(pass) orch models filters > --search matches spec and label case-insensitively [0.34ms]
(pass) orch models filters > filters combine, and no match is an empty result rather than the full list [0.10ms]
(pass) orch models --pick prints one spec > a numeric pick reads the displayed index of a single harness [0.16ms]
(pass) orch models --pick prints one spec > an exact spec pick resolves after filtering [0.11ms]
(pass) orch models --pick prints one spec > ambiguous, missing, zero, and out-of-range picks fail [0.43ms]
(pass) orch models --json > emits the pinned harness/model shape [0.13ms]

packages\orch\test\commands-panes.test.ts:
(pass) commands/panes > pane identity is the minted id alone [0.05ms]
(pass) commands/panes > a plexer-and-space key is not an identity
(pass) commands/panes > listing is 'orch pane list'; the bare parent prints the generated usage [1.34ms]

packages\orch\test\commands-queue.test.ts:
(pass) commands/queue > cmdQueue list emits the selected JSON view [71.21ms]
(pass) commands/queue > round-trips add/list/cancel on an isolated store [54.86ms]
No queue tasks.
(pass) commands/queue > renders empty queues without throwing [0.20ms]

packages\orch\test\commands-resolve.test.ts:
(pass) commands/resolve > resolves one target with its view and ownership [65.06ms]
(pass) commands/resolve > resolves a lifecycle target on this machine to its plexer and handle, and no backend [70.78ms]
(pass) commands/resolve > rejects an unknown target [66.60ms]

packages\orch\test\commands-results.test.ts:
(pass) commands/results > renders daemon questions with the existing JSON shape [75.56ms]
(pass) commands/results > renders exactly the pending questions returned by the daemon [75.61ms]
(pass) commands/results > returns stored options over RPC and prints them in offered order [83.88ms]
(pass) commands/results > surfaces a missing daemon instead of returning an empty list [5104.68ms]
(pass) commands/results > formats invalid and recent timestamps [0.86ms]
(pass) commands/results > routes a seeded results.jsonl through the command module [77.99ms]
(pass) commands/results > answers an ended dispatch whose result has not landed from the status text [75.52ms]
(pass) commands/results > still refuses a dispatch that is running [75.07ms]
(pass) commands/results > keeps every settled dispatch and reports the newest [73.38ms]
(pass) commands/results > falls back to adapter session text when results.jsonl is absent [74.42ms]
(pass) commands/results > uses results.jsonl even when the presence status has no agent [72.62ms]
(pass) commands/results > renders several target results under headers [91.87ms]
(pass) commands/results > renders several target results as a JSON array [105.15ms]
(pass) commands/results > continues after a missing target and sets exit code [88.10ms]
(pass) commands/results > orch tail resolves a non-pi target through that adapter's session view [83.82ms]
(pass) commands/results > orch tail renders pi's per-turn entries with role rows and a tool-call summary [78.39ms]
(pass) commands/results > orch tail -n keeps last-N rendered entries for a pi session [80.46ms]
(pass) commands/results > orch session reports the pi entry count [68.79ms]
(pass) commands/results > orch session shows zero entries for an adapter view without them [67.60ms]

packages\orch\test\commands-review.test.ts:
(pass) commands/review > lists an empty fleet [51.40ms]

packages\orch\test\commands-runs.test.ts:
(pass) commands/runs > lists newest first and honors -n [70.11ms]
(pass) commands/runs > target filter and json preserve RunRecord rows [80.86ms]
(pass) commands/runs > running rows render as running, not zero duration [0.36ms]
(pass) commands/runs > result falls back to durable run history after presence reap [83.99ms]

packages\orch\test\commands-self.test.ts:
(pass) commands/self > reads the caller identity from the daemon [67.70ms]
(pass) commands/self > uses caller depth for worker spawn policy [0.95ms]
(pass) commands/self > refuses non-operator overrides [0.20ms]

packages\orch\test\commands-setup.test.ts:
(pass) commands/setup > reads the setup flags in either spelling, with every --model kept in order [0.35ms]
(pass) commands/setup > resolves noninteractive provider sets and defaults [0.36ms]
Selection recorded in C:\Users\Bryan\AppData\Local\Temp\orch-setup-characterization-8mHljA\settings.json:
  runtime           = node
  adapters          = pi
  default adapter   = pi
  backends          = headless
  default backend   = headless
  model (pi)          = (none)  picker: none, allowed: all offered
(pass) commands/setup > records the composition non-interactive setup resolves, asking orchd only through its probes [88.71ms]
(pass) commands/setup > orchd wires orch's bins into $HOME/.local/bin when none is on PATH [14.43ms]
(pass) commands/setup > resolves the runtime from the flag or the no-preference value, never from PATH [0.22ms]

packages\orch\test\commands-space.test.ts:
(pass) orch space ΓÇö orch's own grouping > a space is created, listed, renamed and deleted with no space-home role [88.89ms]
(pass) orch space ΓÇö orch's own grouping > create refuses a name already in use [71.99ms]
(pass) orch space ΓÇö orch's own grouping > delete refuses a space that still holds agents [70.90ms]
(pass) orch space ΓÇö the plexer's home > create makes a home and records only its coordinate [100.94ms]
(pass) orch space ΓÇö the plexer's home > list reports that a space has a home without naming the coordinate [95.10ms]
(pass) orch space ΓÇö the plexer's home > rename renames orch's space and its home [94.06ms]
(pass) orch space ΓÇö the plexer's home > delete closes the home and drops its coordinate [89.51ms]
(pass) orch space ΓÇö the plexer's home > focus focuses the recorded coordinate [87.68ms]
(pass) orch space ΓÇö the plexer's home > a home made in another plexer is not this environment's to focus [74.52ms]
(pass) orch space ΓÇö absence is an answer > focus with no space-home role names the space and what is missing [75.98ms]
(pass) orch space ΓÇö absence is an answer > the plain-text answer names the space too [74.94ms]
(pass) orch space ΓÇö vocabulary and wiring > cmdSpace lists through the resolved environment [54.72ms]
(pass) orch space ΓÇö vocabulary and wiring > orch ws is gone [0.78ms]
(pass) orch space ΓÇö vocabulary and wiring > space help never says workspace and offers create/rename/delete [1.15ms]
(pass) orch space ΓÇö vocabulary and wiring > no space output ever says workspace [95.53ms]

packages\orch\test\commands-spawn.test.ts:
(pass) commands/spawn > parses one form for every name and refuses unknown forms [0.72ms]
(pass) commands/spawn > selects the native form without changing the backend [0.20ms]
(pass) commands/spawn > uses per-harness forms and lets the request override them [0.05ms]
(pass) commands/spawn > refuses unavailable harness forms and incompatible backend stdio [0.09ms]
(pass) commands/spawn > places a pipes-capable harness in held when the terminal backend cannot run its form [0.07ms]
(pass) commands/spawn > refuses an invalid name before resolving or creating a workspace [9.15ms]
(pass) commands/spawn > refuses spawn without a name before any spawn mutations [61.91ms]
(pass) commands/spawn > rejects removed spawn cap flag as unknown [0.26ms]
(pass) commands/spawn > rejects --detached as an unknown spawn flag [14.97ms]
(pass) commands/spawn > the positionals are the agent names [0.20ms]
(pass) commands/spawn > --tab names the tab, and no --tab leaves it to the rolled label [0.07ms]
(pass) commands/spawn > the removed harness and plexer spellings are unknown flags [0.20ms]
(pass) commands/spawn > collects repeated prompts in agent order [0.07ms]
(pass) commands/spawn > collects repeated files and models in order [0.08ms]
(pass) commands/spawn > collects repeated models in order [0.07ms]
(pass) commands/spawn > each harness selects its own form and backend [2.50ms]
(pass) commands/spawn > a far spawn leaves resolution to the far orchd [1.14ms]
(pass) commands/spawn > one --harness launches every agent on that harness [1.05ms]
(pass) commands/spawn > one --harness per name launches each agent on its own harness [1.11ms]
(pass) commands/spawn > a read-only agent on a harness that cannot hold it is refused at plan time [1.09ms]
(pass) commands/spawn > refuses an incorrect number of harnesses [1.24ms]
(pass) commands/spawn > resolves each agent's model against its own harness [0.98ms]
(pass) commands/spawn > resolves one prompt file per agent [4.34ms]
(pass) commands/spawn > reuses one prompt file for every agent [7.86ms]
(pass) commands/spawn > --with hands a bare path to every agent and <name>=<path> to that agent only [2.44ms]
(pass) commands/spawn > --with treats a prefix that names no agent as part of the path [3.11ms]
(pass) commands/spawn > refuses an incorrect number of prompt files [2.02ms]
(pass) commands/spawn > refuses stdin prompt files more than once [1.22ms]
(pass) commands/spawn > resolves one model per agent [0.94ms]
(pass) commands/spawn > refuses an incorrect number of models [0.93ms]
(pass) commands/spawn > each pi flavor launches its own binary and preserves raw prompt [0.11ms]
(pass) commands/spawn > --read-only and --out > an ordinary spawn asks for no read-only agent [0.82ms]
(pass) commands/spawn > --read-only and --out > --read-only alone gives each agent no output directory [0.76ms]
(pass) commands/spawn > --read-only and --out > --out is one directory for all, or one per name, taken from --dir [1.09ms]
(pass) commands/spawn > --read-only and --out > --out without --read-only and a wrong count are refused [1.09ms]
(pass) commands/spawn > --read-only and --out > a read-only agent is planned with its read-only request [1.23ms]

packages\orch\test\commands-status.test.ts:
(pass) commands/status > renders forms and preserves them in JSON rows [1.64ms]
(pass) commands/status > reads fleet rows from the served daemon [72.34ms]
(pass) commands/status > empty message reports the live agents outside the caller's ownership [0.44ms]
(pass) commands/status > dead rows never display stale live state [0.03ms]
(pass) commands/status > shared row boundary normalizes stale state for every renderer [0.06ms]
(pass) commands/status > a human at a terminal has no identity to narrow by and no space to be held inside [0.18ms]
(pass) commands/status > the key --agent resolved to narrows to its one row, exited or not [0.11ms]
(pass) commands/status > --agent resolves a name through orchd to the agent's key [84.98ms]
(pass) commands/status > --hide splits column names from states; --only keeps just its states [0.38ms]
(pass) commands/status > a stray word is a usage error built from the spec [0.21ms]
(pass) commands/status > an agent sees its live owned agents > the caller appears first, followed by its live descendants and adopted agents [0.07ms]
(pass) commands/status > an agent sees its live owned agents > --all keeps the existing space ceiling [0.03ms]
(pass) commands/status > derives status row fields from seeded presence [1.16ms]
(pass) commands/status > marks dead presence as exited [0.20ms]
(pass) commands/status > asking presence is surfaced as a question while still reporting live state [0.18ms]
(pass) commands/status > shared status row carries presence-derived fields [0.25ms]
(pass) commands/status > status owner ignores spawning provenance when no lease exists [0.31ms]
(pass) commands/status > lease-backed status attribution distinguishes my lease, another lease, and unleased rows [69.96ms]
(pass) commands/status > default table separates minted identity from pane environment [0.46ms]
(pass) commands/status > marks the caller as orchestrator when it owns another live row [0.21ms]
(pass) commands/status > status omits owner details when every other row is held by the caller [0.20ms]
(pass) commands/status > human table shows harness and working directory facts [0.10ms]
(pass) commands/status > a row with no stored process has no pid and still names the host it runs on [0.07ms]
(pass) commands/status > a row carries its kind, creation instant, and the stored process and host [0.19ms]
(pass) commands/status > capacity footer uses configured caps and shows one pack per root [0.24ms]
(pass) commands/status > formats workspace labels [0.04ms]

packages\orch\test\commands-target.test.ts:
(pass) commands/target > reads only structured result text [0.04ms]

packages\orch\test\commands-whoami.test.ts:
(pass) orch whoami > a plain shell is the human, with no row and no harness marker [10.74ms]
(pass) orch whoami > a registered session prints its row, what orchd stored, and what it sent [13.55ms]
(pass) orch whoami > a pi row stored under a plain shell is flagged [11.69ms]
(pass) orch whoami > --json prints the credential sent and the answer orchd gave [10.38ms]

packages\orch\test\compaction-env.test.ts:
(pass) launch compaction > a read-only policy says so beside the compaction point, and names its output directory [0.14ms]
(pass) launch compaction > claude takes its point as env for the launch model [0.03ms]
(pass) launch compaction > codex takes its point as a config override in every launch form [0.11ms]
(pass) launch compaction > pi's launch adds nothing: its bridge compacts live [0.07ms]
(pass) launch compaction > a model with no entry keeps the harness default [0.06ms]
(pass) launch compaction > a harness that takes no compaction point gets nothing, whatever the table holds [0.03ms]
(pass) compaction points key the concrete model > claude reports the model an alias runs now [0.13ms]
(pass) compaction points key the concrete model > an alias launch takes the point of the model it runs now [0.20ms]
(pass) compaction points key the concrete model > a point keyed by an alias does nothing: it would follow the alias to the next model [0.05ms]

packages\orch\test\control-ack.test.ts:
(pass) control delivery acknowledgements > waits for the matching reader acknowledgement [0.16ms]
(pass) control delivery acknowledgements > captures an acknowledgement arriving during delivery [0.04ms]
(pass) control delivery acknowledgements > reports sent, never consumed, for a channel with no reader [0.04ms]
(pass) control delivery acknowledgements > reports queued when no channel took the write [0.04ms]
(pass) control delivery acknowledgements > reports timed-out, never cancelled, when the reader does not ack in time [3.15ms]
(pass) control delivery acknowledgements > propagates a failed send and removes its waiter [0.25ms]

packages\orch\test\control-dispatch.test.ts:
(pass) deliverControl abort > sends two Escapes for an adapter without a bridge [571.12ms]
(pass) deliverControl abort > calls the link abort once and sends no keys [61.47ms]
(pass) deliverControl abort > sends two Escapes when the attached link cannot abort [563.34ms]
(pass) deliverControl abort > delivers abort past a live foreign lease [67.70ms]
(pass) deliverControl abort > an abort through keys leaves a working agent aborted [568.79ms]
(pass) deliverControl abort > an abort through keys leaves a blocked agent aborted [565.28ms]
(pass) deliverControl abort > an abort through keys leaves a idle agent idle [565.17ms]
(pass) deliverControl bridge dispatch > pushes run and steer with their action ids [59.20ms]
(pass) deliverControl bridge dispatch > steers through a link when the adapter has no bridge [50.64ms]
(pass) deliverControl bridge dispatch > queues dispatch for a detached adapter bridge [54.02ms]
(pass) deliverControl bridge dispatch > reports a detached bridge for a live agent [48.57ms]
(pass) deliverControl bridge dispatch > reports a gone agent before pushing to its link [53.44ms]
(pass) deliverControl bridge dispatch > answers only when status has no pending question [69.25ms]
(pass) deliverControl bridge dispatch > pushes an answer with the asking question id [62.73ms]
  warning: pi --list-models failed; pi lists no models (pi --list-models failed after 2 attempts: Executable not found in $PATH: "pi")
(pass) deliverControl bridge dispatch > pushes model changes and waits for the control outcome [579.21ms]
  warning: pi --list-models failed; pi lists no models (pi --list-models failed after 2 attempts: Executable not found in $PATH: "pi")
(pass) deliverControl bridge dispatch > rejects an outcome whose applied pin differs from the request [582.05ms]
(pass) deliverControl bridge dispatch > uses the backend input path when the adapter bridge takes no steers [65.08ms]
(pass) deliverControl bridge dispatch > a claude agent on the hooks gets typed text that its prompt report acks; one on the mod gets its link [71.27ms]
(pass) deliverControl bridge dispatch > a session the human started gets typed text with no link, and its link when it holds one [75.38ms]

packages\orch\test\council-command.test.ts:
(pass) orch council > scores prints a row per member and a column per round [78.08ms]
(pass) orch council > scores --json prints the reviews [71.56ms]
(pass) orch council > close with no member running says so [84.41ms]
(pass) orch council > scores names a council that was never convened [69.69ms]
(pass) orch council > convene needs a subject [64.58ms]
(pass) orch council > convene with no member and no council.models says how to set one [65.37ms]
(pass) orch council > convene takes --model only with named members [59.43ms]
(pass) orch council > steer needs its text [58.70ms]
(pass) orch council > round needs its text [62.75ms]

packages\orch\test\council-handlers.test.ts:
(pass) the council handlers > scores refuses a council that was never convened [53.47ms]
(pass) the council handlers > scores joins each review with its run [56.73ms]
(pass) the council handlers > a round waits for the one before it [56.66ms]
(pass) the council handlers > a council that has run its rounds takes no more [55.33ms]
(pass) the council handlers > a council's round limit is its directory's project setting [62.13ms]
(pass) the council handlers > a council in score mode takes no round after a mean at or above the target [59.72ms]
(pass) the council handlers > a council in score mode with patience 1 goes on after one flat round [70.52ms]
(pass) the council handlers > a council in score mode with patience 1 stops after two flat rounds [94.80ms]
(pass) the council handlers > a member with no score is left out of the mean [57.83ms]
(pass) the council handlers > scores name why a stopped council takes no round [60.16ms]
(pass) the council handlers > a fresh council clears each member before round 2, and a member it cannot clear is refused that round [65.47ms]
(pass) the council handlers > a closed council takes no round [56.36ms]
(pass) the council handlers > a council with no member running takes no round [55.95ms]
(pass) the council handlers > a steer with no member still writing the round says where to put it [52.14ms]
(pass) the council handlers > a closed council takes no steer [53.96ms]
(pass) the council handlers > close with no member running closes the council [54.76ms]

packages\orch\test\council-lineup-pick.test.ts:
(pass) picking the council's lineup > offers each harness the models it lists and may launch, with the recorded ones checked [11.13ms]
(pass) picking the council's lineup > asks each member's thinking level, starting on its recorded level or the launch default, and writes it on the member [3.78ms]
(pass) picking the council's lineup > a member and an allowlist recorded under the concrete name keep the alias the harness now lists [9.80ms]
(pass) picking the council's lineup > an empty pick seats nobody from that harness [10.95ms]
(pass) picking the council's lineup > a harness that lists nothing keeps its recorded members, and a cancel changes nothing [7.84ms]

packages\orch\test\council-lineup.test.ts:
(pass) the council lineup > is one member per model, named for the council and the model [0.15ms]
(pass) the council lineup > numbers a model that sits twice [0.03ms]
(pass) the council lineup > is empty when the setting names no model [0.01ms]
(pass) the tabs a council's members sit in > is the council's own tab when one tab holds them all [0.07ms]
(pass) the tabs a council's members sit in > spreads members evenly over numbered tabs when they outnumber one tab [0.05ms]

packages\orch\test\council-prompt.test.ts:
(pass) council layout > builds council and member paths [0.09ms]
(pass) council layout > accepts council name plan-review [0.02ms]
(pass) council layout > accepts council name ui_2
(pass) council layout > accepts council name A1
(pass) council layout > rejects council name 
(pass) council layout > rejects council name -plan
(pass) council layout > rejects council name a/b
(pass) council layout > rejects council name ..
(pass) council layout > rejects council name a b
(pass) council member prompt > includes the first-round review instructions [0.24ms]
(pass) council member prompt > scores every check with file and line evidence, and derives the score from the PASS count [0.09ms]
(pass) council member prompt > caps a blocker FAIL at half of any scale [0.03ms]
(pass) council member prompt > holds the member to a hard bar on the path to the goal, and makes the convener's text an author's claim [0.06ms]
(pass) council member prompt > tells a later round to judge the convener's reasons for skipped changes [0.03ms]
(pass) council member prompt > includes other reviews and the current-round path in round two [0.03ms]
(pass) council member prompt > starts a later round from the member's own last review and holds the bar [0.04ms]
(pass) council member prompt > makes the improvements a path to the top score, and ends the review there [0.04ms]
(pass) council member prompt > gives a fresh member in a later round its stance and the brief again [0.04ms]
(pass) council member prompt > omits the other-members clause when there are none [0.02ms]
(pass) council member prompt > reads the layout the prompt asks the member to write [0.22ms]

packages\orch\test\council-round-file.test.ts:
(pass) council round file > names and layouts [0.03ms]
(pass) council round file > parses improvements and continuations [0.09ms]
(pass) council round file > reports malformed score and missing heading [0.08ms]

packages\orch\test\council-score-run.test.ts:
(pass) scoring a finished council run > stores the score in its file [81.86ms]
(pass) scoring a finished council run > records a member that wrote no file [54.30ms]
(pass) scoring a finished council run > records a file with no score line [86.26ms]
(pass) scoring a finished council run > leaves a run still going waiting [55.59ms]
(pass) scoring a finished council run > records a run that ended another way [60.79ms]
(pass) scoring a finished council run > ignores a run that is no council round [59.82ms]
(pass) scoring a finished council run > scores a review once [67.22ms]
(pass) scoring a finished council run > writes the score to the member's history [65.48ms]

packages\orch\test\council-scores-render.test.ts:
(pass) council scores table > renders no rounds [0.10ms]
(pass) council scores table > names the target and patience of a council in score mode [0.03ms]
(pass) council scores table > shows a closed council [0.02ms]
(pass) council scores table > renders multiple rounds, models, and costs [0.34ms]
(pass) council scores table > reports a file without a score [0.09ms]
(pass) council scores table > prints why a stopped council takes no round under the table [0.04ms]
(pass) council scores table > shows a dash for a member without a review [0.03ms]

packages\orch\test\cross-pack-result-delivery.test.ts:
(pass) results go to the enqueuer as mail > a result is an outbox row for the enqueuer, not the runner [64.76ms]
(pass) results go to the enqueuer as mail > a failed task reports its error in the mail body [60.76ms]
(pass) results go to the enqueuer as mail > a cross-wall enqueuer gets no row and the task stays settled [82.98ms]
(pass) acceptMail > refuses a message across the space wall by its reason [73.35ms]
(pass) acceptMail > requires non-empty from, target, and text [59.93ms]
(pass) acceptMail > queues a mail payload naming its sender, routed by direction when it is delivered [60.79ms]

packages\orch\test\daemon-capacity-hold.test.ts:
(pass) orchd holds the fleet capacity > serves the held value until a view changes, then recomputes [66.64ms]
(pass) orchd holds the fleet capacity > forgetCapacity drops the held value [57.01ms]

packages\orch\test\daemon-credential.test.ts:
(skip) the token file is the whole credential > the token is 0600
(skip) the token file is the whole credential > $ORCH_DIR is 0700, so same-uid is a boundary the filesystem enforces
(skip) the token file is the whole credential > a token left loose by an earlier run is tightened, not trusted
(skip) the token file is the whole credential > a runtime directory the daemon creates is 0700 too
(pass) the token file is the whole credential > nothing else is enrolled: there is no allowlist beside the token [12.52ms]

packages\orch\test\daemon-decision-trail.test.ts:
(pass) daemon decision trail > records a lease refused against a live holder [86.71ms]
(pass) daemon decision trail > records a lease allowed over a dead holder [96.25ms]
(pass) daemon decision trail > records a not-placed boundary answer with its reason [106.03ms]

packages\orch\test\daemon-events.test.ts:
(pass) daemon presence events > a report for an unregistered agent throws and publishes nothing [2.10ms]
(pass) daemon presence events > reports publish only changed-state transitions [75.12ms]
(pass) daemon presence events > an RPC subscriber receives a presence transition [94.70ms]
(pass) daemon presence events > a dispatched transition writes the full run row [77.37ms]
(pass) daemon presence events > a result report stores the complete result text [79.81ms]
(pass) daemon presence events > a prompt taken at launch settles a run its reports never name [83.46ms]
(pass) daemon presence events > a prompt no delivery carried starts the launch run still waiting [74.55ms]
(pass) daemon presence events > a result that names no model or usage keeps what the working run recorded [69.85ms]
(pass) daemon presence events > a result's own usage replaces the working run's [64.52ms]
(pass) daemon presence events > a status report after the result leaves the settled run alone [63.46ms]
(pass) daemon presence events > a prompt report refuses a delivery with unknown without changing status [63.46ms]
(pass) daemon presence events > a prompt report refuses a delivery with wrong target without changing status [77.14ms]
(pass) daemon presence events > a prompt report refuses a delivery with wrong action without changing status [73.64ms]
(pass) daemon presence events > a prompt report refuses a delivery with foreign run without changing status [67.61ms]
(pass) daemon presence events > a prompt report binds the run to the dispatch that carried it [68.77ms]
(pass) daemon presence events > a prompt report with no delivery binds the dispatch orchd typed, by its echo, and acks it [65.32ms]
(pass) daemon presence events > a steer or an answer keeps the run it lands in [69.68ms]
(pass) daemon presence events > an answer orchd typed keeps the run it lands in, so the run still ends [67.16ms]
(pass) daemon presence events > a prompt no delivery carried into a run still open keeps that run [66.37ms]
(pass) daemon presence events > a result report with no dispatch id settles the run its status row holds [74.61ms]
(pass) daemon presence events > a prompt no delivery carried opens a run that is no dispatch of orch's, once the last run started [77.17ms]
(pass) daemon presence events > repeated transitions upsert one run and only terminal states set finishedAt [63.80ms]
(pass) daemon presence events > a status without a dispatch id does not write history [67.16ms]
orch: a queued store write failed 72 | 		const params = query.params.length === 0 ? query.params : fillPlaceholders(query.params, placeholderValues);
73 | 		logger.logQuery(sql, params);
74 | 		if (resultKind === "sync") try {
75 | 			return executors.run(params);
76 | 		} catch (e) {
77 | 			throw new DrizzleQueryError(sql, params, e);
              ^
DrizzleQueryError: Failed query: insert into "runs" ("dispatch_id", "agent_key", "adapter", "model", "space", "task", "state", "started_at", "finished_at", "tokens_in", "tokens_out", "cache_read", "cache_write", "cost", "turns", "result", "last_error") values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?) on conflict ("runs"."dispatch_id") do update set "agent_key" = ?, "adapter" = ?, "model" = ?, "space" = ?, "task" = ?, "state" = ?, "finished_at" = ?, "tokens_in" = ?, "tokens_out" = ?, "cache_read" = ?, "cache_write" = ?, "cost" = ?, "turns" = ?, "result" = ?, "last_error" = ?
params: dispatch-broken,runsbroken,pi,,,,working,1767484800000,,,,,,,,,,runsbroken,pi,,,,working,,,,,,,,,
  query: "insert into \"runs\" (\"dispatch_id\", \"agent_key\", \"adapter\", \"model\", \"space\", \"task\", \"state\", \"started_at\", \"finished_at\", \"tokens_in\", \"tokens_out\", \"cache_read\", \"cache_write\", \"cost\", \"turns\", \"result\", \"last_error\") values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?) on conflict (\"runs\".\"dispatch_id\") do update set \"agent_key\" = ?, \"adapter\" = ?, \"model\" = ?, \"space\" = ?, \"task\" = ?, \"state\" = ?, \"finished_at\" = ?, \"tokens_in\" = ?, \"tokens_out\" = ?, \"cache_read\" = ?, \"cache_write\" = ?, \"cost\" = ?, \"turns\" = ?, \"result\" = ?, \"last_error\" = ?",
 params: [
  "dispatch-broken", "runsbroken", "pi", null, null, null, "working", 1767484800000, null,
  null, null, null, null, null, null, null, null, "runsbroken", "pi", null, null, null,
  "working", null, null, null, null, null, null, null, null, null
],

      at run (C:\dev\personal\orch\node_modules\drizzle-orm\sqlite-core\async\session.js:77:10)
      at <anonymous> (C:\dev\personal\orch\packages\orch\src\store\run-rows.ts:67:8)
      at withTransaction (C:\dev\personal\orch\packages\orch\src\store\connection.ts:425:20)
      at drainOneByOne (C:\dev\personal\orch\packages\orch\src\store\connection.ts:302:7)
      at drainWrites (C:\dev\personal\orch\packages\orch\src\store\connection.ts:319:3)
      at orm (C:\dev\personal\orch\packages\orch\src\store\connection.ts:327:3)
      at latestResultTexts (C:\dev\personal\orch\packages\orch\src\store\run-rows.ts:85:16)
      at <anonymous> (C:\dev\personal\orch\packages\orch\src\presence\store.ts:425:18)
      at upsertRun (C:\dev\personal\orch\packages\orch\src\store\run-rows.ts:69:40)
      at acceptStatusReport (C:\dev\personal\orch\packages\orch\src\daemon\server\status-report.ts:101:70)

70 | 		const { query, logger, executors, fastPath, resultKind } = this;
71 | 		const sql = query._sql ? query._sql.join(" ") : query.sql;
72 | 		const params = query.params.length === 0 ? query.params : fillPlaceholders(query.params, placeholderValues);
73 | 		logger.logQuery(sql, params);
74 | 		if (resultKind === "sync") try {
75 | 			return executors.run(params);
                         ^
error: history disabled
 errcode: 1811,
  errstr: "constraint failed",
    code: "ERR_SQLITE_ERROR"

      at run (C:\dev\personal\orch\node_modules\drizzle-orm\sqlite-core\async\session.js:75:21)
      at <anonymous> (C:\dev\personal\orch\packages\orch\src\store\run-rows.ts:67:8)
      at withTransaction (C:\dev\personal\orch\packages\orch\src\store\connection.ts:425:20)
      at drainOneByOne (C:\dev\personal\orch\packages\orch\src\store\connection.ts:302:7)
      at drainWrites (C:\dev\personal\orch\packages\orch\src\store\connection.ts:319:3)
      at orm (C:\dev\personal\orch\packages\orch\src\store\connection.ts:327:3)
      at latestResultTexts (C:\dev\personal\orch\packages\orch\src\store\run-rows.ts:85:16)
      at <anonymous> (C:\dev\personal\orch\packages\orch\src\presence\store.ts:425:18)
      at upsertRun (C:\dev\personal\orch\packages\orch\src\store\run-rows.ts:69:40)

orch: a queued store write failed 72 | 		const params = query.params.length === 0 ? query.params : fillPlaceholders(query.params, placeholderValues);
73 | 		logger.logQuery(sql, params);
74 | 		if (resultKind === "sync") try {
75 | 			return executors.run(params);
76 | 		} catch (e) {
77 | 			throw new DrizzleQueryError(sql, params, e);
              ^
DrizzleQueryError: Failed query: insert into "runs" ("dispatch_id", "agent_key", "adapter", "model", "space", "task", "state", "started_at", "finished_at", "tokens_in", "tokens_out", "cache_read", "cache_write", "cost", "turns", "result", "last_error") values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?) on conflict ("runs"."dispatch_id") do update set "agent_key" = ?, "adapter" = ?, "model" = ?, "space" = ?, "task" = ?, "state" = ?, "finished_at" = ?, "tokens_in" = ?, "tokens_out" = ?, "cache_read" = ?, "cache_write" = ?, "cost" = ?, "turns" = ?, "result" = ?, "last_error" = ?
params: dispatch-broken,runsbroken,pi,,,,done,1767484800000,1767484860000,,,,,,,,,runsbroken,pi,,,,done,1767484860000,,,,,,,,
  query: "insert into \"runs\" (\"dispatch_id\", \"agent_key\", \"adapter\", \"model\", \"space\", \"task\", \"state\", \"started_at\", \"finished_at\", \"tokens_in\", \"tokens_out\", \"cache_read\", \"cache_write\", \"cost\", \"turns\", \"result\", \"last_error\") values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?) on conflict (\"runs\".\"dispatch_id\") do update set \"agent_key\" = ?, \"adapter\" = ?, \"model\" = ?, \"space\" = ?, \"task\" = ?, \"state\" = ?, \"finished_at\" = ?, \"tokens_in\" = ?, \"tokens_out\" = ?, \"cache_read\" = ?, \"cache_write\" = ?, \"cost\" = ?, \"turns\" = ?, \"result\" = ?, \"last_error\" = ?",
 params: [
  "dispatch-broken", "runsbroken", "pi", null, null, null, "done", 1767484800000, 1767484860000,
  null, null, null, null, null, null, null, null, "runsbroken", "pi", null, null, null,
  "done", 1767484860000, null, null, null, null, null, null, null, null
],

      at run (C:\dev\personal\orch\node_modules\drizzle-orm\sqlite-core\async\session.js:77:10)
      at <anonymous> (C:\dev\personal\orch\packages\orch\src\store\run-rows.ts:67:8)
      at withTransaction (C:\dev\personal\orch\packages\orch\src\store\connection.ts:425:20)
      at drainOneByOne (C:\dev\personal\orch\packages\orch\src\store\connection.ts:302:7)
      at drainWrites (C:\dev\personal\orch\packages\orch\src\store\connection.ts:319:3)
      at orm (C:\dev\personal\orch\packages\orch\src\store\connection.ts:327:3)
      at latestResultTexts (C:\dev\personal\orch\packages\orch\src\store\run-rows.ts:85:16)
      at <anonymous> (C:\dev\personal\orch\packages\orch\src\presence\store.ts:425:18)
      at upsertRun (C:\dev\personal\orch\packages\orch\src\store\run-rows.ts:69:40)
      at acceptStatusReport (C:\dev\personal\orch\packages\orch\src\daemon\server\status-report.ts:101:70)

70 | 		const { query, logger, executors, fastPath, resultKind } = this;
71 | 		const sql = query._sql ? query._sql.join(" ") : query.sql;
72 | 		const params = query.params.length === 0 ? query.params : fillPlaceholders(query.params, placeholderValues);
73 | 		logger.logQuery(sql, params);
74 | 		if (resultKind === "sync") try {
75 | 			return executors.run(params);
                         ^
error: history disabled
 errcode: 1811,
  errstr: "constraint failed",
    code: "ERR_SQLITE_ERROR"

      at run (C:\dev\personal\orch\node_modules\drizzle-orm\sqlite-core\async\session.js:75:21)
      at <anonymous> (C:\dev\personal\orch\packages\orch\src\store\run-rows.ts:67:8)
      at withTransaction (C:\dev\personal\orch\packages\orch\src\store\connection.ts:425:20)
      at drainOneByOne (C:\dev\personal\orch\packages\orch\src\store\connection.ts:302:7)
      at drainWrites (C:\dev\personal\orch\packages\orch\src\store\connection.ts:319:3)
      at orm (C:\dev\personal\orch\packages\orch\src\store\connection.ts:327:3)
      at latestResultTexts (C:\dev\personal\orch\packages\orch\src\store\run-rows.ts:85:16)
      at <anonymous> (C:\dev\personal\orch\packages\orch\src\presence\store.ts:425:18)
      at upsertRun (C:\dev\personal\orch\packages\orch\src\store\run-rows.ts:69:40)

(pass) daemon presence events > a throwing history write does not stop event delivery [73.03ms]
(pass) daemon presence events > a flapping status file cannot storm the stream with repeat transitions [0.32ms]
(pass) daemon presence events > a genuine repeat of the same transition for new work still publishes [0.07ms]
(pass) daemon presence events > a repeat transition publishes again once the suppression window passes [0.07ms]
(pass) daemon presence events > repeated observations cannot slide the suppression window forever [0.03ms]
(pass) daemon presence events > a working-to-done repeat after the dedupe window is emitted [0.05ms]
(pass) daemon presence events > presence transitions resolve the human name before emission [66.52ms]
(pass) daemon presence events > presence transitions use the normalized agent name after rename [62.08ms]
(pass) daemon presence events > status rows preserve the complete asking transition payload [59.82ms]
(pass) daemon presence events > transition events use blocked messages while asking events use pending questions [68.98ms]
(pass) daemon presence events > an asking report publishes an asking event [71.68ms]
(pass) daemon presence events > an asking transition drives command sink delivery [101.38ms]
(pass) daemon presence events > liveness announces a dead process as exited, then reaps its rows [77.41ms]
(pass) status history > only a state change appends a line, holding what moved and the open question [67.50ms]
(pass) harness events > a reported event is published about its agent, with its time and a summary cut at the setting [58.94ms]
(pass) harness events > an event about an agent the store does not hold is refused [1.33ms]
(pass) harness events > a harness event never repeats, reaches no monitor, and notifies for no state [59.57ms]

packages\orch\test\daemon-held-stop.test.ts:
(pass) stopping orchd while it holds agents > daemon-status counts the held agents [11.61ms]
(pass) stopping orchd while it holds agents > reload names how many agents it would end and refuses without --yes [14.25ms]
(pass) stopping orchd while it holds agents > stop refuses with held agents, or when orchd cannot say, unless confirmed [0.68ms]

packages\orch\test\daemon-lifecycle.test.ts:
(pass) daemon lifecycle > acquires once and refuses a second live owner [11.51ms]
(pass) daemon lifecycle > reclaims a dead lock only when its socket does not answer [6.43ms]
(pass) daemon lifecycle > reclaims an unreadable lock, which a crash truncated and no daemon owns [19.60ms]
(pass) daemon lifecycle > refuses an unreadable lock while the socket still answers [2.10ms]
(pass) daemon lifecycle > clears the lock, socket and port a departed daemon owned, keeping the log [2.77ms]
(pass) daemon lifecycle > refuses a stale lock when the socket probe cannot answer [9.09ms]
(pass) daemon lifecycle > retries if a stale lock disappears during reclaim [3.68ms]
Bun is a fast JavaScript runtime, package manager, bundler, and test runner. (1.4.0+34cbb9a40)

Usage: bun <command> [...flags] [...args]

Commands:
  run       ./my-script.ts       Execute a file with Bun
            lint                 Run a package.json script
  test                           Run unit tests with Bun
  x         nuxi                 Execute a package binary (CLI), installing if needed (bunx)
  repl                           Start a REPL session with Bun
  exec                           Run a shell script directly with Bun

  install                        Install dependencies for a package.json (bun i)
  add       elysia               Add a dependency to package.json (bun a)
  remove    underscore           Remove a dependency from package.json (bun rm)
  update    @shumai/shumai       Update outdated dependencies
  audit                          Check installed packages for vulnerabilities
  dedupe                         Remove duplicate versions from the lockfile
  prune                          Remove packages that are not in the lockfile from node_modules
  outdated                       Display latest versions of outdated dependencies
  link      [<package>]          Register or link a local npm package
  unlink                         Unregister a local npm package
  publish                        Publish a package to the npm registry
  patch <pkg>                    Prepare a package for patching
  pm <subcommand>                Additional package management utilities
  info      hono                 Display package metadata from the registry
  why       react                Explain why a package is installed

  build     ./a.ts ./b.jsx       Bundle TypeScript & JavaScript into a single file

  init                           Start an empty Bun project from a built-in template
  create    vite                 Create a new project from a template (bun c)
  upgrade                        Upgrade to latest version of Bun.

  <command> --help               Print help text for command.

Learn more about Bun:            https://bun.com/docs
Join our Discord community:      https://bun.com/discord
(pass) daemon lifecycle > daemonizes to an explicit orch dir and supports attached foreground mode [132.47ms]
(pass) daemon lifecycle > reexecs with the current argv and hands over the lock [11.69ms]
Bun is a fast JavaScript runtime, package manager, bundler, and test runner. (1.4.0+34cbb9a40)

Usage: bun <command> [...flags] [...args]

Commands:
  run       ./my-script.ts       Execute a file with Bun
            lint                 Run a package.json script
  test                           Run unit tests with Bun
  x         prettier             Execute a package binary (CLI), installing if needed (bunx)
  repl                           Start a REPL session with Bun
  exec                           Run a shell script directly with Bun

  install                        Install dependencies for a package.json (bun i)
  add       @shumai/shumai       Add a dependency to package.json (bun a)
  remove    @parcel/core         Remove a dependency from package.json (bun rm)
  update    hono                 Update outdated dependencies
  audit                          Check installed packages for vulnerabilities
  dedupe                         Remove duplicate versions from the lockfile
  prune                          Remove packages that are not in the lockfile from node_modules
  outdated                       Display latest versions of outdated dependencies
  link      [<package>]          Register or link a local npm package
  unlink                         Unregister a local npm package
  publish                        Publish a package to the npm registry
  patch <pkg>                    Prepare a package for patching
  pm <subcommand>                Additional package management utilities
  info      react                Display package metadata from the registry
  why       lyra                 Explain why a package is installed

  build     ./a.ts ./b.jsx       Bundle TypeScript & JavaScript into a single file

  init                           Start an empty Bun project from a built-in template
  create    svelte               Create a new project from a template (bun c)
  upgrade                        Upgrade to latest version of Bun.

  <command> --help               Print help text for command.

Learn more about Bun:            https://bun.com/docs
Join our Discord community:      https://bun.com/discord
(pass) daemon lifecycle > rejects a recycled pid identity [28.49ms]
(pass) daemon lifecycle > foreign machine registration cannot be signalled for another store [19.66ms]
(pass) daemon lifecycle > only a provable lock owner may be signalled [52.23ms]
(pass) daemon lifecycle > hash is stable and changes when entrypoint content changes [17.43ms]

packages\orch\test\daemon-link-identify.test.ts:
(pass) daemon link identity > uses the launch credential without an RPC when there is no session token [12.09ms]
(pass) daemon link identity > registers a session and returns the id from the RPC [620.03ms]
(pass) daemon link identity > returns the launch credential without an RPC when a session token exists [17.37ms]
(pass) daemon link identity > claims the session once attached when spawn registers the row after the launch [609.96ms]
(pass) daemon link identity > lets go of the link when another session holds the id [642.28ms]

packages\orch\test\daemon-log-tail.test.ts:
(pass) daemon log tail > skips a CLI line after the daemon line [15.33ms]
(pass) daemon log tail > a crash reads as its event and its message on one line [9.51ms]

packages\orch\test\daemon-no-peer-credentials.test.ts:
(pass) the daemon asks for a token and nothing else > no peer-credential or ancestry syscall appears in the daemon at all [9.73ms]
(pass) the daemon asks for a token and nothing else > a caller the daemon has no relationship to is accepted on the token alone [530.10ms]
(pass) the daemon asks for a token and nothing else > that same stranger without the token is refused, so the token is what decided [21.48ms]

packages\orch\test\daemon-registration.test.ts:
(pass) machine daemon registration > refuses a second start and names the live socket [11.51ms]
(pass) machine daemon registration > the refusal a second start prints names the live daemon's pid [10.80ms]
(pass) machine daemon registration > doctor names both when a second daemon is live beside the registered one [19.17ms]
(pass) machine daemon registration > evicts a registration whose process instance no longer matches [18.58ms]
(pass) machine daemon registration > routes a different orch dir to its own runtime files [9.32ms]
(pass) machine daemon registration > doctor distinguishes registered-but-dead from live-and-registered [21.83ms]
(pass) the environment orchd starts with > drops a package runner's node_modules/.bin folders from PATH and keeps the rest [0.24ms]

packages\orch\test\daemon-renags-questions.test.ts:
(pass) question persistence > keeps multiple pending questions and supersedes them on request [70.12ms]
(pass) question persistence > returns question options in offered order [54.66ms]
(pass) question re-ask policy > nothing due emits nothing [0.48ms]
(pass) question re-ask policy > an overdue question emits its first re-ask [0.08ms]
(pass) question re-ask policy > an emitted re-ask waits for the interval before emitting again [0.11ms]
(pass) question re-ask policy > a settled question emits no further re-asks [0.06ms]
(pass) question re-ask policy > the limit emits one final gave-up event and then stays silent [0.13ms]

packages\orch\test\daemon-rpc-identity.test.ts:
(pass) daemon identity RPCs > claim-identity stamps a minted id [577.33ms]
(pass) daemon identity RPCs > claim-identity refuses an unknown id by naming it [485.63ms]
(pass) daemon identity RPCs > register-session mints one id per session token [826.13ms]
(pass) daemon identity RPCs > the removed method is unknown [0.26ms]

packages\orch\test\daemon-rpc.test.ts:
(pass) daemon RPC > rejects a hello response with a malformed optional field [0.41ms]
(pass) daemon RPC > hello translates an absent daemon instead of reading a missing token [5052.59ms]
(pass) daemon RPC > an unreachable agent yields a boundary answer, and the outbox is not left pending [5946.76ms]
(pass) daemon RPC > round-trips a call over the real unix socket [9.30ms]
(pass) daemon RPC > capacity answers the scoped fleet capacity [10.77ms]
(pass) daemon RPC > logs one rpc record when a request is answered [8.00ms]
(pass) daemon RPC > issues one session identity to sequential invocations from one session [922.96ms]
(pass) daemon RPC > enqueue returns a queued task visible to listTasks [2788.12ms]
(pass) daemon RPC > hello returns live spawned agents with no live holder, never a root [1208.65ms]
(pass) daemon RPC > hello returns an empty unleased list when none exist [561.29ms]
(pass) daemon RPC > a TCP hello with the daemon token gets an identity [506.80ms]
(pass) daemon RPC > refuses a hello that reports no session pid [15.31ms]
(pass) daemon RPC > refuses a hello without its environment [13.94ms]
(pass) daemon RPC > same session pid keeps its id and a different session pid gets another [1443.12ms]
(pass) daemon RPC > refuses a TCP hello without a token [9.38ms]
(pass) daemon RPC > refuses a TCP hello with a wrong token [11.68ms]
(pass) daemon RPC > writes the daemon token with owner-only permissions [14.24ms]
(pass) daemon RPC > returns an error for an unknown method [9.23ms]
(pass) daemon RPC > reports malformed lines and keeps the connection alive [21.65ms]
(pass) daemon RPC > delivers pushed subscription events [73.56ms]
(pass) daemon RPC > replays durable events after a daemon restart without a gap [346.04ms]
(pass) daemon RPC > knows which agent watches through an open stream, and forgets it when the stream closes [71.95ms]
(pass) daemon RPC > refuses a second orch monitor from one watcher, keeps its other streams, and arms again after the first closes [138.03ms]
(pass) daemon RPC > removes a stale unix socket when the daemon owns the lock [18.37ms]
(pass) daemon RPC > has a catchable absent-daemon error [0.90ms]
(pass) daemon RPC > calls a slow daemon unreachable, not absent [110.92ms]
(pass) daemon RPC > says a request orchd took may have run when its answer times out [108.36ms]
(pass) daemon RPC > calls a refused endpoint absent so a wedged daemon is still reclaimable [3.13ms]
(pass) daemon RPC > dispatch waits for and reports a bridge acknowledgement [6859.84ms]
(pass) daemon RPC > dispatch reports queued while a live agent has no bridge [6320.26ms]
(pass) daemon RPC > attach reports open rows and re-pushes them [6176.21ms]

packages\orch\test\daemon-status-lease.test.ts:
(pass) daemon status lease payload > reports the current holder and its liveness [63.39ms]
(pass) daemon status lease payload > distinguishes a known unleased agent from an unknown key [55.78ms]

packages\orch\test\daemon-transport-parity.test.ts:
(pass) both transports carry one mechanism > a bound TCP port does not displace the unix socket or become its own service [11.47ms]
(pass) both transports carry one mechanism > the credential is demanded identically on both [14.46ms]
(pass) both transports carry one mechanism > a missing credential is refused identically on both [17.07ms]
(pass) both transports carry one mechanism > the same token registers the same session whichever transport carried it [821.44ms]

packages\orch\test\dead-agents-end.test.ts:
(pass) a dead agent that owns nothing running is ended > a dead orch pinned by the row of an agent that ended on another host is ended, and its rows stay [61.75ms]
(pass) a dead agent that owns nothing running is ended > a dead orch pinned by the ending of an agent it closed is ended [58.38ms]
(pass) a dead agent that owns nothing running is ended > a dead tree with nothing running ends whole in one pass [58.06ms]
(pass) a dead agent that owns nothing running is ended > a dead orch with an agent still running under it stays open [53.91ms]
(pass) a dead agent that owns nothing running is ended > a dead orch with an agent still running on another host stays open [53.76ms]
(pass) a dead agent that owns nothing running is ended > a dead orch that holds a running agent it adopted stays open [52.84ms]
(pass) a dead agent that owns nothing running is ended > a running agent is never ended [53.93ms]
(pass) an ended agent stays in the store for the retention window > its rows stay until keepMs after it ended, then go [56.63ms]

packages\orch\test\delivery-report.test.ts:
(pass) delivery report > formats acknowledged delivery [0.09ms]
(pass) delivery report > formats queued delivery [0.01ms]
(pass) delivery report > formats a write no reader confirms
(pass) delivery report > appends a suffix
(pass) delivery report > writes a broadcast delivery record [0.34ms]
(pass) delivery report > writes one json line [0.17ms]

packages\orch\test\dispatch-channel-first.test.ts:
(pass) work reaches an agent through its link > a headless agent receives a dispatch through the link [60.33ms]
(pass) work reaches an agent through its link > a capless adapter still gets the not-placed boundary answer [61.17ms]

packages\orch\test\dispatch-prompt-file.test.ts:
(pass) a dispatch prompt can come from a file instead of argv > --file is parsed off the positionals [0.26ms]
(pass) a dispatch prompt can come from a file instead of argv > the file body is the prompt, apostrophes and newlines intact [2.80ms]
(pass) a dispatch prompt can come from a file instead of argv > without --file the positionals after the target are the prompt [0.08ms]
(pass) a dispatch prompt can come from a file instead of argv > a typed prompt and --file together is a refusal, never a silent winner [1.80ms]
(pass) a dispatch prompt can come from a file instead of argv > an empty file is refused: a dispatch with no prompt is not a dispatch [1.67ms]
(pass) a dispatch prompt can come from a file instead of argv > a missing file names itself in the refusal [0.27ms]
(pass) --with points the agent at context it opens on demand > --with is repeatable and parsed off the positionals [0.22ms]
(pass) --with points the agent at context it opens on demand > a file reference is absolute and typed as a file [1.81ms]
(pass) --with points the agent at context it opens on demand > a directory reference is typed as a directory [1.01ms]
(pass) --with points the agent at context it opens on demand > a missing path dies at dispatch, naming the flag [0.15ms]
(pass) --with points the agent at context it opens on demand > the task tells the agent where to look and to open paths only when needed; content is never inlined [0.05ms]
(pass) --with points the agent at context it opens on demand > no references leaves the instructions untouched [0.01ms]

packages\orch\test\doctor-backends.test.ts:
(pass) doctor backend and presence checks > reports every registered backend and composed roles [17.19ms]
(pass) doctor backend and presence checks > passes with herdr active while an enabled tmux sits outside a session [0.05ms]
(pass) doctor backend and presence checks > marks the active backend and renders one backend per line [0.08ms]
(pass) doctor backend and presence checks > warns (not fails) when the available active backend is outside a live session [0.07ms]
(pass) doctor backend and presence checks > fails when any enabled backend is unavailable, active or not [0.03ms]
(pass) doctor backend and presence checks > honours the configured default over the probe order [0.02ms]
(pass) doctor backend and presence checks > reports only records missing the current schema stamp [2.99ms]

packages\orch\test\doctor-checks.test.ts:
(pass) doctor provenance-depth checks > finds a live agent deeper than fleet.max_depth [58.27ms]
(pass) doctor provenance-depth checks > accepts a live agent at fleet.max_depth [54.11ms]
(pass) doctor unclaimed-agent checks > finds an old unclaimed live agent with its age [66.19ms]
(pass) doctor unclaimed-agent checks > ignores a claimed agent [51.77ms]
(pass) doctor unclaimed-agent checks > ignores a fresh unclaimed agent under the threshold [57.89ms]
(pass) doctor notification-sink checks > reports no sinks as healthy [2.70ms]
(pass) doctor notification-sink checks > rejects a webhook with a malformed URL [13.40ms]
(skip) doctor notification-sink checks > uses the notify-send prerequisite install command in desktop remediation
(pass) doctor notification-sink checks > warns for a command binary missing from PATH [16.76ms]
(pass) doctor notification-sink checks > accepts a command binary present on the injected PATH [5.81ms]
(pass) doctor notification-sink checks > warns when a notifier omits done from its on list [12.69ms]
(pass) doctor notification-sink checks > does not warn when a notifier includes done in its on list [4.25ms]
(pass) doctor notification-sink checks > keeps unavailable notifier failures when done is omitted [12.25ms]
(pass) doctor notification-sink checks > warns for a notifier that is set up and whose program is not running now [15.46ms]
(pass) doctor notification-sink checks > fails a notifier that cannot deliver and is not merely stopped [3.51ms]
(pass) grant signing > null settings skip the check [0.76ms]
(pass) grant signing > not chosen warns that no grant can be approved [59.14ms]
(pass) grant signing > off by choice and a signer set are both ok, and say which [193.60ms]

packages\orch\test\doctor-claude-hooks.test.ts:
Claude Code hooks: wrote C:\Users\Bryan\AppData\Local\Temp\orch-doctor-claude-hooks-orchdir-rIPeJ9\claude\settings.hooks.json
  warning: C:\Users\Bryan\AppData\Local\Temp\orch-doctor-claude-package-ARv4CE\dist\extensions\claude-mod.js is missing from the install; fix: npm install -g @bryance/orch
(pass) doctor Claude hooks shim check > a missing hooks file warns, and the fix writes it from the install file's keys and orch's hooks [146.13ms]
Claude Code hooks: wrote C:\Users\Bryan\AppData\Local\Temp\orch-doctor-claude-hooks-orchdir-rIPeJ9\claude\settings.hooks.json
  warning: C:\Users\Bryan\AppData\Local\Temp\orch-doctor-claude-package-ARv4CE\dist\extensions\claude-mod.js is missing from the install; fix: npm install -g @bryance/orch
(pass) doctor Claude hooks shim check > the hooks run on the declared runtime, node [163.30ms]
Claude Code hooks: wrote C:\Users\Bryan\AppData\Local\Temp\orch-doctor-claude-hooks-orchdir-rIPeJ9\claude\settings.hooks.json
  warning: C:\Users\Bryan\AppData\Local\Temp\orch-doctor-claude-package-ARv4CE\dist\extensions\claude-mod.js is missing from the install; fix: npm install -g @bryance/orch
(pass) doctor Claude hooks shim check > the hooks run on the declared runtime, deno [152.71ms]
Claude Code hooks: wrote C:\Users\Bryan\AppData\Local\Temp\orch-doctor-claude-hooks-orchdir-rIPeJ9\claude\settings.hooks.json
  warning: C:\Users\Bryan\AppData\Local\Temp\orch-doctor-claude-package-ARv4CE\dist\extensions\claude-mod.js is missing from the install; fix: npm install -g @bryance/orch
(pass) doctor Claude hooks shim check > the hooks run on the declared runtime, bun [150.05ms]
(pass) doctor Claude hooks shim check > hooks that point at another shim are stale [65.24ms]
Claude Code hooks: wrote C:\Users\Bryan\AppData\Local\Temp\orch-doctor-claude-hooks-orchdir-rIPeJ9\claude\settings.hooks.json
  warning: C:\Users\Bryan\AppData\Local\Temp\orch-doctor-claude-package-ARv4CE\dist\extensions\claude-mod.js is missing from the install; fix: npm install -g @bryance/orch
(pass) doctor Claude hooks shim check > a change to the install file's keys makes the hooks file stale [103.75ms]
(pass) doctor Claude hooks shim check > a missing shim asks for setup [2.85ms]
(pass) doctor Claude hooks shim check > a malformed install file fails and offers no rewrite that would lose the user's keys [2.55ms]

packages\orch\test\doctor-claude-plugin.test.ts:
Claude Code hooks: wrote C:\Users\Bryan\AppData\Local\Temp\orch-doctor-claude-plugin-P6ddUk\claude\settings.hooks.json
  warning: C:\Users\Bryan\AppData\Local\Temp\orch-claude-package-TmyD1m\dist\scripts\claude-hooks.js is missing from the install; fix: npm install -g @bryance/orch
Claude Code plugin: wrote C:\Users\Bryan\AppData\Local\Temp\orch-doctor-claude-plugin-P6ddUk\claude\plugin
(pass) doctor Claude plugin check > accepts current settings and plugin files [61.16ms]
Claude Code hooks: wrote C:\Users\Bryan\AppData\Local\Temp\orch-doctor-claude-plugin-6tGC7M\claude\settings.hooks.json
  warning: C:\Users\Bryan\AppData\Local\Temp\orch-claude-package-oLCfOD\dist\scripts\claude-hooks.js is missing from the install; fix: npm install -g @bryance/orch
Claude Code plugin: wrote C:\Users\Bryan\AppData\Local\Temp\orch-doctor-claude-plugin-6tGC7M\claude\plugin
Claude Code hooks: wrote C:\Users\Bryan\AppData\Local\Temp\orch-doctor-claude-plugin-6tGC7M\claude\settings.hooks.json
  warning: C:\Users\Bryan\AppData\Local\Temp\orch-claude-package-oLCfOD\dist\scripts\claude-hooks.js is missing from the install; fix: npm install -g @bryance/orch
Claude Code plugin: wrote C:\Users\Bryan\AppData\Local\Temp\orch-doctor-claude-plugin-6tGC7M\claude\plugin
(pass) doctor Claude plugin check > repairs missing user plugin keys and keeps other settings [106.22ms]
Claude Code hooks: wrote C:\Users\Bryan\AppData\Local\Temp\orch-doctor-claude-plugin-STZKvp\claude\settings.hooks.json
  warning: C:\Users\Bryan\AppData\Local\Temp\orch-claude-package-T43Zjo\dist\scripts\claude-hooks.js is missing from the install; fix: npm install -g @bryance/orch
Claude Code plugin: wrote C:\Users\Bryan\AppData\Local\Temp\orch-doctor-claude-plugin-STZKvp\claude\plugin
(pass) doctor Claude plugin check > fails on malformed user settings without offering a fix [54.32ms]
Claude Code hooks: wrote C:\Users\Bryan\AppData\Local\Temp\orch-doctor-claude-plugin-uHL7eo\claude\settings.hooks.json
  warning: C:\Users\Bryan\AppData\Local\Temp\orch-claude-package-0ZpAgo\dist\scripts\claude-hooks.js is missing from the install; fix: npm install -g @bryance/orch
Claude Code plugin: wrote C:\Users\Bryan\AppData\Local\Temp\orch-doctor-claude-plugin-uHL7eo\claude\plugin
Claude Code hooks: wrote C:\Users\Bryan\AppData\Local\Temp\orch-doctor-claude-plugin-uHL7eo\claude\settings.hooks.json
  warning: C:\Users\Bryan\AppData\Local\Temp\orch-claude-package-0ZpAgo\dist\scripts\claude-hooks.js is missing from the install; fix: npm install -g @bryance/orch
Claude Code plugin: wrote C:\Users\Bryan\AppData\Local\Temp\orch-doctor-claude-plugin-uHL7eo\claude\plugin
(pass) doctor Claude plugin check > warns when the marketplace file is missing [114.34ms]
(pass) doctor Claude plugin check > warns when the mod bundle is missing [2.85ms]
Claude Code hooks: wrote C:\Users\Bryan\AppData\Local\Temp\orch-doctor-claude-plugin-OhKihR\claude\settings.hooks.json
  warning: C:\Users\Bryan\AppData\Local\Temp\orch-claude-package-l59HCh\dist\scripts\claude-hooks.js is missing from the install; fix: npm install -g @bryance/orch
Claude Code plugin: wrote C:\Users\Bryan\AppData\Local\Temp\orch-doctor-claude-plugin-OhKihR\claude\plugin
Claude Code hooks: wrote C:\Users\Bryan\AppData\Local\Temp\orch-doctor-claude-plugin-OhKihR\claude\settings.hooks.json
  warning: C:\Users\Bryan\AppData\Local\Temp\orch-claude-package-l59HCh\dist\scripts\claude-hooks.js is missing from the install; fix: npm install -g @bryance/orch
Claude Code plugin: wrote C:\Users\Bryan\AppData\Local\Temp\orch-doctor-claude-plugin-OhKihR\claude\plugin
(pass) doctor Claude plugin check > rewrites a plugin file with different text [101.02ms]
Claude Code hooks: wrote C:\Users\Bryan\AppData\Local\Temp\orch-doctor-claude-plugin-GoWo40\claude\settings.hooks.json
  warning: C:\Users\Bryan\AppData\Local\Temp\orch-claude-package-6V7e86\dist\scripts\claude-hooks.js is missing from the install; fix: npm install -g @bryance/orch
Claude Code plugin: wrote C:\Users\Bryan\AppData\Local\Temp\orch-doctor-claude-plugin-GoWo40\claude\plugin
(pass) doctor Claude plugin check > writes missing settings and plugin files [59.32ms]
(pass) doctor Claude plugin check > fails on malformed settings and offers no fix [13.98ms]
Claude Code hooks: wrote C:\Users\Bryan\AppData\Local\Temp\orch-doctor-claude-plugin-ZwopVs\claude\settings.hooks.json
  warning: C:\Users\Bryan\AppData\Local\Temp\orch-claude-package-kMQLBQ\dist\scripts\claude-hooks.js is missing from the install; fix: npm install -g @bryance/orch
Claude Code plugin: wrote C:\Users\Bryan\AppData\Local\Temp\orch-doctor-claude-plugin-ZwopVs\claude\plugin
(pass) doctor Claude plugin check > keeps user settings keys through a rewrite [53.33ms]
Claude Code hooks: wrote C:\Users\Bryan\AppData\Local\Temp\orch-doctor-claude-plugin-FDcMIi\claude\settings.hooks.json
  warning: C:\Users\Bryan\AppData\Local\Temp\orch-claude-package-AAPeSR\dist\scripts\claude-hooks.js is missing from the install; fix: npm install -g @bryance/orch
Claude Code plugin: wrote C:\Users\Bryan\AppData\Local\Temp\orch-doctor-claude-plugin-FDcMIi\claude\plugin
(pass) doctor Claude plugin check > removes the old hooks key on rewrite [51.90ms]
Claude Code hooks: wrote C:\Users\Bryan\AppData\Local\Temp\orch-doctor-claude-plugin-pi9EvV\claude\settings.hooks.json
  warning: C:\Users\Bryan\AppData\Local\Temp\orch-claude-package-tTFkjm\dist\scripts\claude-hooks.js is missing from the install; fix: npm install -g @bryance/orch
Claude Code plugin: wrote C:\Users\Bryan\AppData\Local\Temp\orch-doctor-claude-plugin-pi9EvV\claude\plugin
Claude Code hooks: wrote C:\Users\Bryan\AppData\Local\Temp\orch-doctor-claude-plugin-pi9EvV\claude\settings.hooks.json
  warning: C:\Users\Bryan\AppData\Local\Temp\orch-claude-package-tTFkjm\dist\scripts\claude-hooks.js is missing from the install; fix: npm install -g @bryance/orch
Claude Code plugin: wrote C:\Users\Bryan\AppData\Local\Temp\orch-doctor-claude-plugin-pi9EvV\claude\plugin
(pass) doctor Claude plugin check > follows workers.inherit_mcp for the connector switch [112.06ms]
Claude Code hooks: wrote C:\Users\Bryan\AppData\Local\Temp\orch-doctor-claude-plugin-SmXlZE\claude\settings.hooks.json
  warning: C:\Users\Bryan\AppData\Local\Temp\orch-claude-package-Ud5D9V\dist\scripts\claude-hooks.js is missing from the install; fix: npm install -g @bryance/orch
Claude Code plugin: wrote C:\Users\Bryan\AppData\Local\Temp\orch-doctor-claude-plugin-SmXlZE\claude\plugin
(pass) doctor Claude plugin check > a mod that the installed Claude refuses fails with its reason and offers no fix [76.40ms]
Claude Code hooks: wrote C:\Users\Bryan\AppData\Local\Temp\orch-doctor-claude-plugin-IeaFxj\claude\settings.hooks.json
  warning: C:\Users\Bryan\AppData\Local\Temp\orch-claude-package-ewku56\dist\scripts\claude-hooks.js is missing from the install; fix: npm install -g @bryance/orch
Claude Code plugin: wrote C:\Users\Bryan\AppData\Local\Temp\orch-doctor-claude-plugin-IeaFxj\claude\plugin
(pass) doctor Claude plugin check > a mod that the installed Claude takes is ok, and stale files are reported before Claude is asked [77.14ms]

packages\orch\test\doctor-dead-agents.test.ts:
(pass) doctor dead agent rows > describes a dead agent by name and project, not a bare key [159.37ms]
(pass) doctor dead agent rows > offers no fix and never touches the agent's history [163.37ms]
(pass) doctor dead agent rows > a live agent is not reported [155.56ms]

packages\orch\test\doctor-declared-vs-reality-tuning.test.ts:
(pass) doctor declared tuning versus reality > matching model and effort produces no finding [69.60ms]
(pass) doctor declared tuning versus reality > different effort reports both ladder specs [61.12ms]
(pass) doctor declared tuning versus reality > different model reports both ladder specs [63.77ms]
(pass) doctor declared tuning versus reality > missing status produces no tuning finding [69.07ms]

packages\orch\test\doctor-declared-vs-reality.test.ts:
(pass) doctor declared-vs-reality > describes composed and absent backend roles [22.33ms]
(pass) doctor declared-vs-reality > reports a lease whose recorded holder process is dead [62.59ms]
(pass) doctor declared-vs-reality > reports an environment handle missing from its plexer [60.95ms]
(pass) doctor declared-vs-reality > reports a live agent with no lease and no live spawner [63.96ms]
(pass) doctor declared-vs-reality > surfaces a missing task scope row as unrunnable [146.83ms]
(pass) doctor declared-vs-reality > doctor -y does not delete an unrunnable task [136.04ms]

packages\orch\test\doctor-runtime.test.ts:
(pass) shebangRuntime > reads #!/usr/bin/env node as node [5.77ms]
(pass) shebangRuntime > reads #!/usr/bin/env bun as bun [4.68ms]
(pass) shebangRuntime > reads #!/usr/bin/env deno as deno [8.81ms]
(pass) shebangRuntime > reads #!/usr/bin/env -S deno run -A as deno [11.39ms]
(pass) shebangRuntime > reads #!/usr/local/bin/node as node [3.03ms]
(pass) shebangRuntime > does not mistake a longer binary name for a runtime [2.44ms]
(pass) shebangRuntime > returns null for a file with no shebang [14.88ms]
(pass) shebangRuntime > returns null for an unreadable path [1.16ms]
(pass) runningRuntime > reports the runtime this suite is executing under [0.08ms]
(pass) doctor runtime verdict table > declared == actual (node) is ok, no runtime privileged [6.12ms]
(pass) doctor runtime verdict table > declared == actual (deno) is ok, no runtime privileged [4.05ms]
(pass) doctor runtime verdict table > declared == actual (bun) is ok, no runtime privileged [2.82ms]
(pass) doctor runtime verdict table > launching under bun while declaring node is fine [3.75ms]
(pass) doctor runtime verdict table > launching under node while declaring bun is fine [5.10ms]
(pass) doctor runtime verdict table > entrypoint shebang mismatch fails even when the running runtime matches [4.01ms]
(pass) doctor runtime verdict table > declared runtime absent from PATH fails [3.70ms]
(pass) doctor runtime verdict table > an unresolvable orch entrypoint is not itself a failure [3.10ms]
(pass) doctor runtime verdict table > remediation names both directions ΓÇö rebuild, or re-record the declaration [4.89ms]
(pass) doctor runtime verdict table > skips rather than throwing when settings cannot be read [1.25ms]

packages\orch\test\doctor-settings-defects.test.ts:
(pass) doctor settings defects > accepts an absent settings file [0.94ms]
(pass) doctor settings defects > accepts a clean settings file and keeps its path detail [3.28ms]
(pass) doctor settings defects > reports malformed JSON as a file defect [1.62ms]
(pass) doctor settings defects > reports a read failure instead of throwing [1.08ms]
(pass) doctor settings defects > warns about a key another build wrote, which this orch ignores [14.73ms]
(pass) doctor settings defects > fails on a typo with the value that was written [14.92ms]
(pass) doctor settings defects > offers no repair for a file that is not JSON [1.27ms]
(pass) doctor settings defects > repairs a key whose shape changed and keeps every key it can read [31.10ms]
(pass) doctor settings defects > reports a typo with its suggested key [7.17ms]
(pass) doctor settings defects > reports the expected schema version [3.61ms]
(pass) doctor settings defects > skips settings-dependent checks with a short repair hint [130.55ms]
(pass) project settings > accepts no project file [4.07ms]
(pass) project settings > rejects install-only keys [10.15ms]
(pass) project settings > rejects bad JSON [4.96ms]

packages\orch\test\doctor-settings-preservation.test.ts:
(pass) doctor settings preservation > yes mode leaves existing settings.json byte-identical [117.67ms]

packages\orch\test\doctor-unscoped-tasks.test.ts:
(pass) doctor task scopes > a facade-enqueued task has exactly one typed scope [64.52ms]
(pass) doctor task scopes > the database rejects an unscoped task instead of keeping a legacy queue row [56.73ms]
(pass) doctor task scopes > doctor lists unrunnable tasks and deliberate resolutions without deleting [58.88ms]

packages\orch\test\doctor.test.ts:
(pass) runDoctor > detects DrvFs paths by mount path segment [0.06ms]
(pass) runDoctor > runs on an unconfigured install without failing for want of settings.json [89.69ms]
(pass) runDoctor > checks a healthy store [91.82ms]
(pass) runDoctor > warns when the store is absent [0.72ms]
(pass) runDoctor > fails when the store predates orch's migrations [51.89ms]
(pass) runDoctor > fails and names a missing store table [58.79ms]
(pass) runDoctor > reports a normal ORCH_DIR on the Linux filesystem [80.86ms]
(pass) runDoctor > reports an absent daemon as optional [79.56ms]
(pass) runDoctor > reports and fixes a stale daemon lock [79.09ms]
(pass) runDoctor > accepts a live daemon and the socket it serves [78.13ms]
(pass) runDoctor > warns when the live daemon code hash is stale [75.71ms]
(pass) runDoctor > fails on an invalid lock and an orchd with no socket bound [79.22ms]
(pass) runDoctor > warns when the extension bundle is absent for a matching live hash [45.69ms]
(pass) runDoctor > warns when the extension bundle is absent for a stale live hash [41.43ms]
(pass) runDoctor > warns when the extension bundle is absent for a live status without a hash [56.33ms]
(pass) runDoctor > reports a dead presence pid and leaves its history alone [101.87ms]
(pass) runDoctor > bins check is driven by the enabled set and offers no fix [44.50ms]
(pass) runDoctor > applyFixes reports exactly the changes it applies [5.91ms]
(pass) runDoctor > -y applies the fixes a first round uncovers, then stops at a round with nothing new [0.41ms]
(pass) runDoctor > validates configured notifier adapters [343.04ms]
(pass) runDoctor > reports invalid settings and accepts missing settings [189.58ms]
(pass) runDoctor > never throws when individual checks encounter broken inputs [161.67ms]

packages\orch\test\environment-dictates-what-is-possible.test.ts:
(pass) the environment dictates what is possible, and nothing negotiates it (E15) > a MOVE is a new environment record, and what is possible follows it at once [55.41ms]
(pass) the environment dictates what is possible, and nothing negotiates it (E15) > a move closes the interval it left, so history says WHERE it was and WHEN [49.87ms]
(pass) the environment dictates what is possible, and nothing negotiates it (E15) > moving one axis leaves every other axis exactly where it was [48.97ms]
(pass) the environment dictates what is possible, and nothing negotiates it (E15) > an UPGRADE is a NEW host_plexers row, not an overwrite of the old one [47.02ms]
(pass) the environment dictates what is possible, and nothing negotiates it (E15) > re-declaring the SAME version is not an upgrade and opens no second row [48.68ms]
(pass) the environment dictates what is possible, and nothing negotiates it (E15) > nothing anywhere records what an agent CAN do [41.28ms]

packages\orch\test\errno-guard.test.ts:
(pass) errnoCode reads a syscall error code, and only a real one > returns the code of a real node syscall error [0.23ms]
(pass) errnoCode reads a syscall error code, and only a real one > a plain Error carries no code, so there is none to report [0.05ms]
(pass) errnoCode reads a syscall error code, and only a real one > a non-object never yields a code instead of crashing on it [0.13ms]
(pass) errnoCode reads a syscall error code, and only a real one > a code-shaped field of the wrong type is not a code [0.09ms]
(pass) isAgentState verifies the state rather than asserting it > accepts a declared state [0.04ms]
(pass) isAgentState verifies the state rather than asserting it > rejects anything not declared, including non-strings [0.03ms]

packages\orch\test\event-bus.test.ts:
(pass) event bus > a throwing handler does not stop later handlers and is logged once [0.20ms]
(pass) event bus > unsubscribe removes only its own handler [0.04ms]
(pass) event bus > emit with no handlers is a no-op [0.03ms]

packages\orch\test\event-identity.test.ts:
(pass) published event identity > stamps a per-agent ordinal so a redelivery is recognizable [2.79ms]
(pass) the work loop is not a second presence-transition source > an agent state change publishes nothing from the queue loop [175.92ms]

packages\orch\test\events-open-with-pending-questions.test.ts:
rpc handler not stubbed
(pass) events pending-question snapshot > a late watcher receives every open question through the event writer [76.18ms]

packages\orch\test\events-scope-notice.test.ts:
(pass) events scope notice > names the default live scope and its wideners [0.08ms]
(pass) events scope notice > names the all-agent live scope and its history widener [0.02ms]
(pass) events scope notice > a redirected stream is a harness reading transitions, and gets no banner [0.01ms]
(pass) events scope notice > does not announce when history was requested [0.02ms]
(pass) events scope notice > writes one notice before starting the live transport [0.12ms]
(pass) events scope notice > does not write a notice when history was requested [0.04ms]
(pass) events scope notice > says only mail arrives when the caller owns no agents [0.05ms]
(pass) events scope notice > an --all stream watches the space, and gets no owned-agents notice [0.02ms]
(pass) events scope notice > the empty notice names the verb that armed the stream [0.02ms]
(pass) events scope notice > stays out of a --json stream, which a parser is reading [0.03ms]
(pass) events scope notice > does not announce when explicit targets were requested [0.02ms]

packages\orch\test\every-agent-has-a-link.test.ts:
(pass) every agent has an attached link > agents in placed, headless, and handleless environments receive the same push [55.28ms]
(pass) every agent has an attached link > an agent with no handle is still addressable through its link [68.59ms]

packages\orch\test\form.test.ts:
(pass) forms and backend stdio > selects the native form from the first offered stdio [0.05ms]
(pass) forms and backend stdio > checks whether a backend offers a form's stdio [0.02ms]
(pass) forms and backend stdio > declares each backend's offered stdio [0.03ms]

packages\orch\test\governance-stamp.test.ts:
(pass) stampGovernance > refuses a governed write that carries no credential [1.19ms]
(pass) stampGovernance > stamps an unclaimed launch credential as its agent, never the operator [56.74ms]
(pass) stampGovernance > drops a forged actor when the caller resolves to nobody [833.98ms]
(pass) stampGovernance > rejects steal from a driving session [0.99ms]
(pass) governedParams > a write a linked host's orchd asks for needs no credential and names no actor here [0.64ms]
(pass) governedParams > a local write with no credential is still refused [0.62ms]

packages\orch\test\grant-decide.test.ts:
(pass) deciding a grant > an agent's or a session's approval is refused, and the request stays pending [112.15ms]
(pass) deciding a grant > with nothing chosen, even the operator's approval is refused, and says to choose [90.70ms]
(pass) deciding a grant > with orch's own grants, the operator approves in a terminal [85.95ms]
(pass) deciding a grant > with a signer set, even the operator's plain approval is refused, and orch grant signs instead [165.37ms]

packages\orch\test\grant-linked.test.ts:
(pass) grants for a linked host > a request held for the asking host is not this host's to answer [69.76ms]
(pass) grants for a linked host > only the asking host's approval passes, once [71.01ms]
(pass) grants for a linked host > another host cannot decide it [50.74ms]
(pass) grants for a linked host > a denial leaves nothing to spend [51.82ms]
(pass) grants for a linked host > the origin guard refuses every human decision [0.79ms]
(pass) grants for a linked host > peer-grant takes only the asking host [52.56ms]
(pass) grants for a linked host > the human's approval here for a linked host is not listed as a request [86.68ms]

packages\orch\test\grant-signer.test.ts:
(pass) the grant signer > only the operator sets a signer [60.00ms]
(pass) the grant signer > with none set, a new signer is told the name to enroll under [73.90ms]
(pass) the grant signer > with none set, the operator's key becomes the signer [98.80ms]
(pass) the grant signer > a garm signer does not give way to orch's own grants without its signature [155.83ms]
(pass) the grant signer > with nothing chosen, the operator chooses orch's own grants without a signature [77.29ms]
(pass) the grant signer > with orch's own grants, the operator sets a garm signer without a signature [100.80ms]
(pass) the grant signer > a garm signer gives way to orch's own grants only with its own signature [270.86ms]
(pass) the grant signer > another key's signature does not move it [206.30ms]
(pass) the grant signer > garm wins: while it holds a signer, a choice of orch's own grants written into the store approves nothing plain [197.90ms]
(pass) the grant signer > a chosen garm whose history was deleted refuses everything, and says so [115.19ms]
(pass) orch grant test > only the operator tests the signer [86.89ms]
(pass) orch grant test > with nothing chosen or orch's own grants, there is nothing to test [90.87ms]
(pass) orch grant test > the test asks for a signature over an action that approves nothing [137.95ms]
(pass) orch grant test > an approval nobody signed fails the test [157.03ms]

packages\orch\test\grant-word.test.ts:
(pass) grant means the human's approval of one action > only the grant system says grant or revoke [49.18ms]

packages\orch\test\held-drive.test.ts:
(pass) a held agent on a linked host, driven from here > dispatch to a fresh agent reaches its bridge there and is acknowledged [570.83ms]
(pass) a held agent on a linked host, driven from here > dispatch to an agent that finished a turn resets it there first, as orch dispatch does [844.88ms]
(pass) a held agent on a linked host, driven from here > dispatch --rename renames it in both stores, then delivers [538.99ms]
(pass) a held agent on a linked host, driven from here > steer reaches its bridge there and is acknowledged [510.45ms]
(pass) a held agent on a linked host, driven from here > answer settles the question pending there, through its bridge [543.07ms]
(pass) a held agent on a linked host, driven from here > model switches the running agent there and records what it applied [545.35ms]
(pass) a held agent on a linked host, driven from here > reset types the harness's reset into its PTY there and answers once it is idle again [756.31ms]
(pass) a held agent on a linked host, driven from here > abort sends two Escapes into its PTY there [1000.85ms]
(pass) a held agent on a linked host, driven from here > abort with text cancels the turn, then steers the text in its place [1005.05ms]
(pass) a held agent on a linked host, driven from here > broadcast --all counts it among the operator's live agents and steers it there [510.78ms]

packages\orch\test\held-lifecycle.test.ts:
(pass) reload and restart of an agent held on a linked host > reload types the harness's reload into its PTY there and answers once its bridge reports again [578.56ms]
Pre-trusted C:\Users\Bryan\AppData\Local\Temp\orch-held-cwd-ij2V3y in C:\Users\Bryan\AppData\Local\Temp\orch-test-home\.pi\agent\trust.json
(pass) reload and restart of an agent held on a linked host > restart relaunches the harness in a fresh PTY there; the agent, its viewers and its screen carry on [912.95ms]
Pre-trusted C:\Users\Bryan\AppData\Local\Temp\orch-held-cwd-N1UQBB in C:\Users\Bryan\AppData\Local\Temp\orch-test-home\.pi\agent\trust.json
(pass) reload and restart of an agent held on a linked host > restart with --model relaunches on that model, and both hosts record it [849.62ms]
(pass) reload and restart of an agent held on a linked host > restart with another --harness relaunches the PTY on that harness, and both hosts record it [896.88ms]
Pre-trusted C:\Users\Bryan\AppData\Local\Temp\orch-held-cwd-BbzN76 in C:\Users\Bryan\AppData\Local\Temp\orch-test-home\.pi\agent\trust.json
(pass) reload and restart of an agent held on a linked host > a liveness tick in the middle of a restart never reads the agent as gone [912.56ms]
Pre-trusted C:\Users\Bryan\AppData\Local\Temp\orch-held-cwd-5nEGwI in C:\Users\Bryan\AppData\Local\Temp\orch-test-home\.pi\agent\trust.json
(pass) reload and restart of an agent held on a linked host > a restart whose harness never reports back says so, as it does here [4123.57ms]
(pass) waiting on an agent held on a linked host > wait --status done answers once its bridge reports done there [668.93ms]
(pass) waiting on an agent held on a linked host > wait --status idle answers at once for an idle agent [519.22ms]
(pass) waiting on an agent held on a linked host > a wait that times out answers with the state the agent is in [615.34ms]
(pass) rename, close and reap of an agent held on a linked host > rename renames it in both stores; a held agent has no border to show it [556.73ms]
(pass) rename, close and reap of an agent held on a linked host > close ends the far agent's program, records the ending on both hosts, and ends the viewers here [546.01ms]
(pass) rename, close and reap of an agent held on a linked host > reap refuses a far agent still running, naming its host [542.93ms]
(pass) rename, close and reap of an agent held on a linked host > reap after close deletes the agent on both hosts [558.58ms]
(pass) an agent held on a linked host that exits on its own > its exit reaches here: the agent reads ended here and the viewers here end [566.78ms]

packages\orch\test\held-pty.test.ts:
(pass) writer screens > replays earlier text and follows live output through the held feed [4.18ms]
(pass) writer screens > a relaunch starts its program with the env it is given, not the old one's [3.19ms]
(pass) writer screens > drops viewer input and resizes the screen without a PTY [3.00ms]
(pass) writer screens > close delivers pending output before ending an attached feed once [1.80ms]
(pass) writer screens > detaching a viewer leaves the writer screen open [2.25ms]
(pass) writer screens > a writer and a PTY cannot hold the same key [0.69ms]
(pass) writer screens > killAll ends writer screens as well as PTYs [2.11ms]
(pass) the PTY holder > starts the program in a PTY sized and typed by the pty settings [0.36ms]
(pass) the PTY holder > refuses a second PTY for a key it already holds [0.28ms]
(pass) the PTY holder > the snapshot reflects what the program printed [2.79ms]
(pass) the PTY holder > a subscriber gets each chunk and then the exit [2.56ms]
(pass) the PTY holder > a program's exit is reported with the screen it left [1.67ms]
(pass) the PTY holder > an unsubscribed viewer gets nothing more [1.89ms]
(pass) the PTY holder > write and resize reach the PTY [0.44ms]
(pass) the PTY holder > the held backend types a submit and keys into the PTY running the handle's pid [0.34ms]
(pass) the PTY holder > kill ends the program and the PTY is no longer held [2.15ms]
(pass) the PTY holder > killAll ends every held PTY [0.60ms]
(pass) the PTY holder > a key it does not hold is refused [0.05ms]

packages\orch\test\held-read.test.ts:
(pass) reading an agent held on another host, from this host's orchd > peek reads the far PTY's screen, and names the host [502.39ms]
(pass) reading an agent held on another host, from this host's orchd > result reads what the far agent reported there [532.19ms]
(pass) reading an agent held on another host, from this host's orchd > result reads the far run's result once the far dispatch settles [464.38ms]
(pass) reading an agent held on another host, from this host's orchd > tail, session and logs answer as the far orchd answers its own caller [512.95ms]
(pass) reading an agent held on another host, from this host's orchd > a question the far agent asks is listed here [519.65ms]
(pass) following an agent held on another host, from this host's orchd > its transitions reach this orchd's subscribers, naming the host it runs on [532.53ms]
(pass) attaching to an agent held on another host, from this host's orchd > streams the far PTY both ways, and ends when the far agent ends [619.83ms]
59 | async function until(what: string, ready: () => boolean): Promise<void> {
60 |   for (let attempt = 0; attempt < 400; attempt += 1) {
61 |     if (ready()) return;
62 |     await new Promise((resolve) => setTimeout(resolve, 5));
63 |   }
64 |   throw new Error(`timed out waiting for ${what}`);
                 ^
error: timed out waiting for the snapshot
      at until (C:\dev\personal\orch\packages\orch\test\held-read.test.ts:64:13)
      at async <anonymous> (C:\dev\personal\orch\packages\orch\test\held-read.test.ts:214:11)
(fail) attaching to an agent held on another host, from this host's orchd > a link that drops and comes back streams the screen again from a fresh snapshot [3031.18ms]
(pass) attaching to an agent held on another host, from this host's orchd > a link that comes back to find the agent gone ends the viewer here [652.95ms]
(pass) the status row of an agent held on another host > shows what the far orchd knows: held there, the model it runs now, its state, task and cost [467.52ms]
(pass) the status row of an agent held on another host > every row says what it is, who made it, where it runs and when it was made [519.40ms]
(pass) the status row of an agent held on another host > keeps the state its host last reported while the link is down, and says the host is offline and since when [568.87ms]
(pass) the status row of an agent held on another host > an agent that ended because its host's orchd restarted says so [548.98ms]

packages\orch\test\held-spawn.test.ts:
(pass) a spawn another host asks for > a local terminal form uses the existing held start path and records its form [496.90ms]
(pass) a spawn another host asks for > runs the interactive harness in a PTY orchd holds, recorded as held, with its prompt queued [525.94ms]
(pass) a spawn another host asks for > a spawn with no work starts the agent and queues nothing: it idles for its first dispatch [477.33ms]
(pass) a spawn another host asks for > is refused once this host is at its own fleet.max_agents_total, naming the host, and starts no PTY [433.17ms]
(pass) a spawn another host asks for > a headless spawn here with no prompt is refused: it would exit before any dispatch [2.01ms]
(pass) a spawn another host asks for > its queued first prompt waits for its bridge and reaches it once the bridge attaches [418.25ms]

packages\orch\test\hello-environment.test.ts:
(pass) hello records the environment in full > the plexer the caller registered in is on the agent, not only on the host [64.48ms]
(pass) hello records the environment in full > the place the caller occupies in its plexer is recorded at hello [61.21ms]
(pass) hello records the environment in full > a session that moved to another place re-registers with the new one, and one row stays open [57.33ms]
(pass) hello records the environment in full > the space the caller registered in is recorded at hello, not inferred later [52.02ms]
(pass) hello records the environment in full > a session in no space and no plexer records neither, and that is an answer [54.00ms]
(pass) hello records the environment in full > re-registering the same session does not re-root or re-place it [50.70ms]
(pass) hello records the environment in full > the claim carries every environment fact hello has to record [50.13ms]

packages\orch\test\herdr-hud-environment.test.ts:
(pass) the herdr HUD reads its pane from the composer, never from the key > a herdr-placed agent reports the handle its environment carries [56.85ms]
(pass) the herdr HUD reads its pane from the composer, never from the key > the handle follows the agent when it moves pane [53.76ms]
(pass) the herdr HUD reads its pane from the composer, never from the key > an agent on another plexer is not a herdr pane [52.81ms]
(pass) the herdr HUD reads its pane from the composer, never from the key > a process orch never launched is not a herdr pane [2.35ms]
(pass) the herdr HUD reads its pane from the composer, never from the key > a key that is not a minted id resolves to no pane at all [1.28ms]

packages\orch\test\herdr-notify-busy.test.ts:
(pass) a herdr notification is delivered only when herdr says it was shown > shown is a delivery [0.68ms]
(pass) a herdr notification is delivered only when herdr says it was shown > busy is NOT a delivery, however herdr exited [0.05ms]
(pass) a herdr notification is delivered only when herdr says it was shown > every other refusal herdr can answer with is also not a delivery [0.06ms]
(pass) a herdr notification is delivered only when herdr says it was shown > output that is not a herdr answer is never read as a delivery [0.10ms]
(pass) a busy herdr is waited out, not dropped > a toast shown on the first try is sent once and waits for nothing [0.13ms]
(pass) a busy herdr is waited out, not dropped > the toast shows in the configured corner [0.03ms]
(pass) a busy herdr is waited out, not dropped > a busy herdr is retried after a wait, and the retry is the delivery [0.05ms]
(pass) a busy herdr is waited out, not dropped > a herdr that stays busy gives up rather than blocking the daemon forever [0.04ms]
(pass) a busy herdr is waited out, not dropped > a refusal that waiting cannot fix is not retried [0.02ms]

packages\orch\test\herdr-notify-hardening.test.ts:
(pass) herdr and notification hardening > uses a non-empty agent name and preserves shell command as one argv value [1.41ms]
(pass) herdr and notification hardening > falls back to a valid name when the identity key contains herdr-invalid separators [0.47ms]
(pass) herdr and notification hardening > nameless notifications use a space label, never a bare pane key [0.58ms]

packages\orch\test\hermetic-env.test.ts:
(pass) the test suite is hermetic > no plexer environment leaks in from the shell that launched bun [0.16ms]

packages\orch\test\holder-death-costs-a-driver.test.ts:
(pass) holder death costs a driver, not a life (D2) > the task in flight finishes and its result survives the holder [54.24ms]
(pass) holder death costs a driver, not a life (D2) > the lease closes `expired` ΓÇö not `released`, because no caller held it [53.21ms]
(pass) holder death costs a driver, not a life (D2) > the agent stays alive, unleased and adoptable ΓÇö nothing closes it [50.99ms]
(pass) holder death costs a driver, not a life (D2) > it receives no new work: the death hands the agent to nobody [51.04ms]
(pass) holder death costs a driver, not a life (D2) > expiry is recorded once and does not erase who held it [54.88ms]
(pass) holder death costs a driver, not a life (D2) > clearing a dead holder's lease is never refused, and is idempotent [59.29ms]

packages\orch\test\host-events.test.ts:
(pass) an event from a linked host lands on this host's row for the agent and is published naming the host [60.02ms]
(pass) a far closed event ends the agent here [56.24ms]
(pass) a far agent whose process exited ends here [61.43ms]
(pass) an event about an agent from a host that does not run it changes nothing here [55.83ms]

packages\orch\test\host-identity.test.ts:
(pass) which host this process runs on > is a hashed id, the same on every call, never the hostname [0.12ms]

packages\orch\test\host-reconcile.test.ts:
(pass) reloading the state of this host's agents on a linked host > an agent the far orchd no longer holds ends here, saying which host let go of it [59.05ms]
(pass) reloading the state of this host's agents on a linked host > an agent the far orchd holds as ended ends here, with why it ended there [53.84ms]
(pass) reloading the state of this host's agents on a linked host > a running agent takes the state the far orchd holds now, with what a monitor prints for it [59.21ms]
(pass) reloading the state of this host's agents on a linked host > an agent this host asked for after the state was read is left alone: it is not in it [57.79ms]
(pass) reloading the state of this host's agents on a linked host > an agent on another host is not this host's to answer for [52.74ms]

packages\orch\test\host.test.ts:
(pass) host > maps supported platforms [0.03ms]
(pass) host > rejects unsupported platforms [0.04ms]
(pass) host > guards host operating systems [0.04ms]
(pass) host > detects WSL from distro name or kernel release [0.04ms]
(pass) host > detects the current host [0.08ms]

packages\orch\test\hosts-authorize.test.ts:
(pass) which hosts land in Windows > a Windows OpenSSH server announces itself in its version line [0.04ms]
(pass) the orch a host reports > is the last report line, and none when that line is empty [0.09ms]
(pass) the one login that installs orch's key > logs in as the person with their own ssh setup, checked against the key they confirmed [0.31ms]
(pass) the one login that installs orch's key > on a Windows host, hands PowerShell the script encoded, whatever shell sshd runs [0.18ms]
(pass) the one login that installs orch's key > on a POSIX host, runs the script through sh [0.03ms]
(pass) the Windows script > for WSL, fills in the WSL account's shell and asks that shell for orch [0.03ms]
(pass) the Windows script > for Windows itself, finds orch on the Windows PATH and pins no shell [0.02ms]
(pass) the Windows script > drops any line orch's key had before adding the new one [0.03ms]
(skip) the POSIX script, run > replaces orch's old line, keeps the others, pins the account's shell, and reports its orch

packages\orch\test\hosts-keys.test.ts:
(skip) orch's own ssh identity > is made once, in orch's own ssh dir, with no passphrase and private permissions
(skip) orch's own ssh identity > a scanned host key comes back with the fingerprint a person compares
(skip) orch's own ssh identity > trusting a host's keys again replaces what it presented before

packages\orch\test\hosts-link.test.ts:
(pass) a link to another host > says the far side runs another build when its greeting cannot be read [2.31ms]
(pass) a link to another host > comes up, binds the name to the machine that answered, and records the link [138.19ms]
(pass) a link to another host > asks the far side whether a process there is alive [135.74ms]
(pass) a link to another host > refuses a different machine answering on a name another machine holds [150.41ms]
(pass) a link to another host > says orch is missing there when the far shell cannot find it [43.43ms]
(pass) a link to another host > goes down when the far side ends, and a question to it fails rather than waits [140.52ms]
(pass) a link to another host > refuses a name settings does not give a host [2.18ms]
(pass) events over a link > a first link reloads the state of this host's agents there, then follows their events, and only theirs [187.18ms]
(pass) events over a link > a dropped link resumes right after the last event taken: what it missed comes once, and nothing is reloaded [281.66ms]
(pass) events over a link > a place read from a store the far host has since replaced is dropped: the far orchd demands a reload, and the place moves back [216.41ms]
(pass) events over a link > a place older than links.resume_max_age_ms is not resumed from: the state is reloaded [213.69ms]
(pass) a link's stages, heartbeat and redials > a link synchronizes before it is up: connect settles only once the state of this host's agents there is reloaded [75.67ms]
(pass) a link's stages, heartbeat and redials > events sent while the state reloads wait for it: what it already holds is dropped, the rest follow it in order [88.90ms]
(pass) a link's stages, heartbeat and redials > a far side that sends nothing for links.silence_timeout_ms is dropped, then redialed [573.52ms]
(pass) a link's stages, heartbeat and redials > a working link that drops redials soon, and a host that stays unreachable waits longer each time [335.31ms]
(pass) a link's stages, heartbeat and redials > a link that stayed up for links.retry_reset_after_ms starts its waits over; one that dropped sooner keeps climbing [621.56ms]
(pass) a link's stages, heartbeat and redials > closing a link that waits to redial ends the wait: it is down and never dials again [53.36ms]
(pass) a link's stages, heartbeat and redials > tells orchd when a host's link opens and when it closes [61.76ms]
(pass) reading an agent wherever it runs > an agent on a linked host is read from that host's store, and the answer names the host [150.93ms]
(pass) driving an agent wherever it runs > a dispatch to an agent on a linked host is delivered by that host's orchd, and nothing is queued here [159.80ms]
(pass) driving an agent wherever it runs > a worker dispatch to a linked agent is composed there, with that host's project rules [153.32ms]
(pass) driving an agent wherever it runs > closing an agent on a linked host closes it there, then records the ending here [161.53ms]
(pass) driving an agent wherever it runs > abort reaches an agent on a linked host past a live foreign lease: kill verbs are never gated [153.16ms]
(pass) driving an agent wherever it runs > a lifecycle target on a linked host resolves to that host by name, never to a pane here [144.38ms]
(pass) driving an agent wherever it runs > renaming an agent on a linked host renames it in both stores, and its host answers for the border [144.84ms]
(pass) driving an agent wherever it runs > clearing the session of an agent on a linked host is that host's orchd's clear, with its own refusal [147.94ms]
(pass) driving an agent wherever it runs > an agent on a host orch has no link to refuses a drive by name, and nothing is queued here [154.93ms]
(pass) driving an agent wherever it runs > a question an agent on a linked host asks is listed here, read from that host's store [158.09ms]
(pass) driving an agent wherever it runs > answering an agent on a linked host is that host's orchd's answer, with its own refusal [143.24ms]
(pass) a request a host must do once > is sent again under the same id when the link drops before the answer, and is answered once the link is back [66.65ms]
(pass) a request a host must do once > a refusal from the host is its answer, and is not sent again [79.03ms]
(pass) a request a host must do once > a host that never answers is given up on after links.deliver_timeout_ms [203.82ms]
(pass) a request a host must do once > a host that is offline before anything was sent is refused at once [13.65ms]

packages\orch\test\hosts-serve.test.ts:
(pass) orch host serve > says hello to this host's orchd as the pinned origin, and the orchd's greeting comes back first [13.14ms]
(pass) orch host serve > carries the origin's requests to this host's orchd and its answers back [13.91ms]
(pass) orch host serve > a process the origin recorded on another host is refused, never probed here [13.35ms]
(pass) a far orchd's peer methods > answer only a connection that said hello with this orchd's token [8.56ms]
(pass) reading a far agent over the link > the origin reads the result of an agent it asked for, from the far store [62.62ms]
(pass) reading a far agent over the link > an agent another host asked for is refused, never read [62.09ms]
(pass) driving a far agent over the link > a peer may not drive or close an agent another host asked for [66.05ms]
(pass) driving a far agent over the link > the origin closes an agent it asked for, and the far orchd records the ending [64.28ms]

packages\orch\test\hosts-ssh.test.ts:
(pass) the ssh command line a host link runs > reads no ssh config and offers only orch's own key [0.14ms]
(pass) the ssh command line a host link runs > trusts only orch's own known hosts, and refuses a host it does not know [0.03ms]
(pass) the ssh command line a host link runs > gives up on a host by the link settings, on the port the host names [0.04ms]
(pass) the ssh command line a host link runs > runs orch through the account's own shell, interactive and login, so its terminal's PATH finds it [0.02ms]
(pass) the ssh command line a host link runs > sets ORCH_DIR on the far side when the host names one, quoted [0.01ms]
(pass) the ssh command line a host link runs > runs orch inside WSL on a Windows host, through the WSL account's shell [0.01ms]
(pass) the ssh command line a host link runs > runs orch on Windows itself, setting ORCH_DIR through cmd when the host names one [0.07ms]
(pass) the ssh command line a host link runs > refuses a far word that would need quoting [0.02ms]
(pass) the authorized_keys line for orch's key > pins the key to orch host serve with nothing else allowed [0.01ms]
(pass) the authorized_keys line for orch's key > escapes the inner quotes a WSL host's command carries [0.01ms]

packages\orch\test\identity-is-not-environment.test.ts:
(pass) A1 ΓÇö identity carries no environment > Identity declares no plexer and no plexer grouping [0.04ms]
(pass) A1 ΓÇö identity carries no environment > a key is the minted id itself, with no separator to split [0.03ms]
(pass) A1 ΓÇö identity carries no environment > the module never spells the sentinels that stand in for a missing place [0.02ms]
(pass) A1 ΓÇö identity carries no environment > minted ids are unique per spawn [0.56ms]

packages\orch\test\identity-launch.test.ts:
(pass) an unset launch credential is absent [0.10ms]
(pass) a minted launch credential is accepted [0.07ms]
(pass) a malformed launch credential is refused, never exited [0.07ms]

packages\orch\test\identity-self.test.ts:
(pass) selfIdentityOf > returns the launch id without touching the store [1.27ms]

packages\orch\test\identity.test.ts:
(pass) serializeIdentity / parseIdentity > a key is the minted id verbatim [0.02ms]
(pass) serializeIdentity / parseIdentity > round-trips a minted id [0.01ms]
(pass) serializeIdentity / parseIdentity > a key is one flat filesystem-safe segment with nothing to split [0.05ms]
(pass) serializeIdentity / parseIdentity > two spawns never collide, so no plexer is needed to namespace them [0.25ms]
(pass) isAgentId > accepts a minted id
(pass) isAgentId > rejects everything that is not one [0.04ms]
(pass) malformed input > rejects malformed ids [0.02ms]

packages\orch\test\launch-model-gate.test.ts:
(pass) the model gate rules by harness membership, not by format > accepts a listed spec, with or without a thinking suffix [1.48ms]
(pass) the model gate rules by harness membership, not by format > refuses a ladder shorthand and names what the harness does offer [1.14ms]
(pass) the model gate rules by harness membership, not by format > accepts each harness's own vocabulary rather than one shared grammar [1.45ms]
(pass) the model gate rules by harness membership, not by format > cannot check a harness that publishes no catalogue, and does not pretend to [1.33ms]
(pass) short model names expand against the allowed harness catalogue > expands a short name with one listed match [2.95ms]
(pass) short model names expand against the allowed harness catalogue > reports multiple matches as ambiguous in sorted order [2.24ms]
(pass) short model names expand against the allowed harness catalogue > passes through a full listed spec [2.61ms]
(pass) short model names expand against the allowed harness catalogue > does not expand a match excluded by models.allowed [2.38ms]
(pass) the settings allowlist applies on top of harness membership > an empty allowlist restricts nothing beyond the harness list [2.29ms]
(pass) the settings allowlist applies on top of harness membership > a configured allowlist refuses a listed model outside its patterns [2.08ms]
(pass) the settings allowlist applies on top of harness membership > a spec no harness lists is refused by the harness, not the allowlist [3.55ms]
(pass) the settings allowlist applies on top of harness membership > the configured default is admitted though the allowlist omits it [9.79ms]
(pass) admission expands a short name through the same gate > expands a short name and keeps its thinking suffix [2.57ms]
(pass) admission expands a short name through the same gate > refuses an ambiguous short name by naming every candidate [2.79ms]
(pass) admission expands a short name through the same gate > a short name whose only matches the allowlist excludes is an allowlist refusal [2.24ms]
(pass) admission expands a short name through the same gate > the allowlist narrows an otherwise ambiguous short name to one match [7.29ms]
(pass) a model passes the gate under any name its harness gives it > an allowlist that holds the concrete name admits the alias [2.42ms]
(pass) a model passes the gate under any name its harness gives it > the concrete name expands to the alias the harness takes [1.51ms]

packages\orch\test\launch-policy.test.ts:
(pass) launchPolicy > an agent that is not read-only takes its project's policy, compaction point included [10.58ms]
(pass) launchPolicy > default settings disable git editor and credential prompts [6.72ms]
(pass) launchPolicy > a project with no point launches with the default env [6.50ms]
(pass) launchPolicy > two projects give two policies [15.02ms]
(pass) launchPolicy > a read-only agent takes the read-only policy [5.83ms]
(pass) launchPolicy > a worker launches with the role env alongside default env [10.51ms]
(pass) launchPolicy > a harness that cannot refuse a tool call is refused read-only, with the one message [1.36ms]

packages\orch\test\lease-authority.test.ts:
(pass) C3 foreign agents are untouchable > every driving verb is refused while a live foreign orch holds the lease [56.17ms]
(pass) C3 foreign agents are untouchable > a DEAD foreign holder is not a collision [52.88ms]
(pass) C3 foreign agents are untouchable > the composed holder IS the open lease, with nothing beside it [51.89ms]
(pass) C4 steal > adopt refuses a live holder, and --steal takes it [55.10ms]
(pass) C4 steal > detach refuses a live holder, and --steal releases it [53.84ms]
(pass) C4a fencing token > lease ids are monotonic across handoff and adoption [53.72ms]
(pass) C4a fencing token > a stale fence cannot release the current holder's lease [52.33ms]
(pass) C4a fencing token > openLeaseId is null when nothing is leased [50.02ms]
(pass) C4b reads are never gated > status and events read straight through a live foreign lease [51.82ms]
(pass) C4c/C4d name resolution > duplicate names are legal and an ambiguous target asks for the id [50.98ms]
(pass) C4c/C4d name resolution > a unique name resolves, and an unknown target is a lookup miss [50.13ms]
(pass) C4e naming at creation > a nameless spawn is refused [0.56ms]
(pass) C4e naming at creation > a self-registering session gets <harness>-<first 8 of its id> [53.44ms]
(pass) C4f self-rename > an agent renames itself whether or not a lease is in force [52.98ms]
(pass) C4f self-rename > renaming another agent is driving and obeys the lease [54.12ms]
(pass) C4f self-rename > an invalid name is refused [50.78ms]
(pass) C5 a transfer does not disturb the agent > adoption writes lease rows and touches nothing else [66.44ms]
(pass) C7 live by lease, history by provenance > adoption moves the live view and leaves provenance untouched [53.66ms]

packages\orch\test\lifecycle-reports-a-partial-run.test.ts:
(pass) a partial reload or restart is reported, not exited > reload --json writes the whole payload and sets exitCode, never exits [68.76ms]
(pass) a partial reload or restart is reported, not exited > restart --json writes the whole payload and sets exitCode, never exits [80.73ms]

packages\orch\test\lifecycle-targets.test.ts:
(pass) lifecycle target resolution > prefers one live agent over dead ones sharing its name [0.14ms]
(pass) lifecycle target resolution > reports the target and disambiguating ids for live ambiguity [0.14ms]
(pass) lifecycle target resolution > cleanup can still resolve a dead agent when no live match exists [0.02ms]
(pass) lifecycle target resolution > an agent is addressable by its id, its name, or its pane handle [0.04ms]
(pass) lifecycle target resolution > the pane is environment: moving it leaves every other address intact [0.02ms]
(pass) lifecycle target resolution > an agent on another host has no pane here, so no handle addresses it

packages\orch\test\log-level.test.ts:
(pass) the configured log level reaches every logger > the env var wins over settings.json [11.49ms]
(pass) the configured log level reaches every logger > settings.json is used when the env var is unset [9.68ms]
(pass) the configured log level reaches every logger > an unrecognised env value falls back to the configured level [3.05ms]
(pass) the configured log level reaches every logger > the CLI logger honours the configured level [11.21ms]
(pass) the configured log level reaches every logger > the CLI logger drops records below the configured level [1.64ms]
(pass) the configured log level reaches every logger > the daemon logger resolves through the same helper [9.99ms]
(pass) the configured log level reaches every logger > setLevel updates existing children [8.74ms]

packages\orch\test\log-record.test.ts:
(pass) the one log record shape > writes one JSONL record per call, with an epoch-millis instant [8.28ms]
(pass) the one log record shape > a record below the configured level is not written at all [15.26ms]
(pass) the one log record shape > a correlation id rides every record of one dispatch, so one grep finds its whole life [16.37ms]
(pass) the one log record shape > agentId carries orch's minted id; a plexer handle is a field, never the identity [9.58ms]
(pass) the one log record shape > every level is orderable, lowest to highest [0.07ms]
(pass) the one log record shape > a malformed line is rejected by the guard rather than trusted [0.28ms]

packages\orch\test\loop-watchdog.test.ts:
(pass) loop watchdog > logs a stalled loop when the interval max delay passes the threshold [400.18ms]
(pass) loop watchdog > logs one long pause once, not on every later tick [600.56ms]
(pass) loop watchdog > does not log when the loop stays below the threshold [151.71ms]

packages\orch\test\memory.test.ts:
(pass) spawn memory floor > refuses a spawn under the floor and names the setting and the way out [0.04ms]
(pass) spawn memory floor > allows a spawn at or over the floor [0.02ms]
(pass) spawn memory floor > the capacity line marks memory under the floor [0.05ms]
(pass) spawn memory floor > reads a whole number of MiB from the machine [0.15ms]

packages\orch\test\nested-spawn-unleased.test.ts:
(pass) a grandchild becomes unleased, never falls to the grandparent (D5) > the middle agent's death leaves the grandchild unleased, held by nobody [62.42ms]
(pass) a grandchild becomes unleased, never falls to the grandparent (D5) > the grandchild stays alive and adoptable, and keeps its own provenance [52.76ms]
(pass) a grandchild becomes unleased, never falls to the grandparent (D5) > the grandparent holding the middle agent does not extend to the grandchild [54.47ms]

packages\orch\test\no-placement-row-over-the-composed-view.test.ts:
(pass) no Placement row is reassembled over the composed view (2.1) > there is no second lookup module projecting the environment into a flat row [0.19ms]
(pass) no Placement row is reassembled over the composed view (2.1) > the space wall reads the OPEN space interval, so a moved agent is walled by where it IS [63.98ms]
(pass) no Placement row is reassembled over the composed view (2.1) > a string that names no registered agent is in no space rather than an error [53.89ms]

packages\orch\test\no-sibling-relay.test.ts:
(pass) a worker with no reachable spawner does not relay (L6) > an unset spawner refuses, and the refusal names the agent's own report path [60.81ms]
(pass) a worker with no reachable spawner does not relay (L6) > the refusal never suggests another agent as an alternative route [56.40ms]
(pass) a worker with no reachable spawner does not relay (L6) > a spawner recorded by orch but with no live status refuses by NAME and still says to report [55.39ms]

packages\orch\test\no-stderr-writes.test.ts:
(pass) orch has one diagnosis channel (the logger) and one output channel (stdout) > no runtime source writes to process.stderr [26.52ms]
(pass) orch has one diagnosis channel (the logger) and one output channel (stdout) > the scan actually covers the tree it claims to [2.13ms]

packages\orch\test\notifier-adapters.test.ts:
(pass) notifier registry and built-in adapters > reports notifier reachability from one configured entry [0.75ms]
(pass) notifier registry and built-in adapters > webhook POST contains the canonical payload [0.57ms]
(pass) notifier registry and built-in adapters > a notifier error is the caller's real error [0.20ms]

packages\orch\test\notify-ding.test.ts:
(pass) notify/ding > the sound sink is a declared sink that takes no configuration [0.27ms]
(pass) notify/ding > this host names the players it would use, and says how to get one [0.08ms]
(pass) notify/ding > a command string runs through the host's own shell; argv is passed through untouched [0.04ms]

packages\orch\test\notify-event.test.ts:
(pass) notify events > accepts every event member [2.69ms]
(pass) notify events > rejects invalid event shapes [0.16ms]
(pass) notify events > reads agent state only from state events [0.03ms]

packages\orch\test\notify-events-format.test.ts:
(pass) notification and presence event formatting > spaceColor is stable and returns a palette hex [0.08ms]
(pass) notification and presence event formatting > nameless events use an identity-derived agent label [0.09ms]
(pass) notification and presence event formatting > named events prefer the human name over the harness id [0.02ms]
(pass) notification and presence event formatting > notificationText pins the canonical done, error, and blocked golden vectors [0.07ms]
(pass) notification and presence event formatting > message notification titles contain delivered mail text [0.04ms]
(pass) notification and presence event formatting > webhook payload includes space and spaceColor [0.56ms]
(pass) notification and presence event formatting > presence eventTask strips worker preamble, truncates plain tasks, and formats questions [51.81ms]
(pass) notification and presence event formatting > transitionEventFromRow composes the space from the agent's environment [48.05ms]

packages\orch\test\notify-router.test.ts:
(pass) notify router > delivers only when on includes the event state [4.12ms]
(pass) notify router > passes typed webhook and command configuration [0.43ms]
(pass) notify router > surfaces notifier errors [0.19ms]

packages\orch\test\notify-sinks.test.ts:
(pass) notification entries > desktop entries use the canonical notifier registry [0.25ms]

packages\orch\test\notify.test.ts:
(pass) notification routing > an excluded state does not invoke its notifier [0.29ms]

packages\orch\test\one-bind-for-the-unix-endpoint.test.ts:
(pass) one bind for the unix endpoint (2.4) > the unix endpoint is claimed in exactly one place [0.07ms]
(pass) one bind for the unix endpoint (2.4) > reclaiming a stale socket yields the endpoint a first bind produces [21.27ms]

packages\orch\test\one-control-dispatcher.test.ts:
(pass) there is exactly one control dispatcher > no module outside src/control declares a control dispatcher [18.19ms]
(pass) there is exactly one control dispatcher > no dispatcher is exported under two names [17.70ms]

packages\orch\test\one-query-stack-over-the-connection.test.ts:
(pass) one query stack over the connection (2.3) > the store exposes no raw-SQL port beside the typed one [0.06ms]
(pass) one query stack over the connection (2.3) > nothing in the repo prepares a statement through the deleted port [78.74ms]

packages\orch\test\one-retry-policy.test.ts:
(pass) one retry policy > retries flaky async and sync operations through the shared helper [0.34ms]
(pass) one retry policy > uses the policy's declared backoff schedule [0.11ms]
(pass) one retry policy > surfaces the last error after exactly attempts tries [0.29ms]

packages\orch\test\one-shape-only.test.ts:
(pass) one current shape only > a live presence record with a malformed identity is a doctor failure [2.45ms]
(pass) one current shape only > doctor backend reports have one detection spelling [14.81ms]

packages\orch\test\one-spelling-per-fact.test.ts:
(pass) one spelling per shared fact > host OS and the store agree for an injected Windows platform [55.16ms]
(pass) one spelling per shared fact > the shared record guard rejects arrays and null [0.32ms]
(pass) one spelling per shared fact > removed identity method has no source spelling [0.04ms]
(pass) one spelling per shared fact > settings reads have no literal fallbacks [22.30ms]
(pass) one spelling per shared fact > launch env has one spelling [67.12ms]
(pass) one spelling per shared fact > removed spawn cap has no source or README spelling [26.79ms]

packages\orch\test\one-terminal-credential.test.ts:
(pass) the human in a test > only the agent helper builds the terminal credential [17.52ms]

packages\orch\test\one-writer-records-a-spawned-agent.test.ts:
(pass) one writer records a spawned agent (2.1) > registerSpawnedAgent alone writes the COMPLETE record ΓÇö space and lease included [60.51ms]
(pass) one writer records a spawned agent (2.1) > a spawn leaves NOTHING for a second writer to fill in [458.20ms]
(pass) one writer records a spawned agent (2.1) > a spawn into NO space records no space and hands the plexer only its coordinate [457.62ms]
(pass) one writer records a spawned agent (2.1) > the presence store no longer offers a second way to record an agent [0.79ms]

packages\orch\test\opencode-server.test.ts:
(pass) opencode server form > the server is opencode serve --stdio on a loopback port, started with the owner's password [11.63ms]
(pass) opencode server form > every agent borrows the one server [5.96ms]
(pass) opencode server form > the server closes once the last agent has been gone for the idle wait, and the next borrow starts a fresh one [130.68ms]
(pass) opencode server form > a borrow inside the idle wait keeps the server [126.29ms]
(pass) opencode server form > a new session is created in the agent's directory on the launch model, with the thinking level as its variant [6.39ms]
(pass) opencode server form > the session gets the agent's variables [8.69ms]
(pass) opencode server form > off is opencode's none variant; a level the model does not offer is skipped with a warning [11.11ms]
(pass) opencode server form > a model opencode does not offer refuses the launch by name [1024.26ms]
(pass) opencode server form > a model spec without a provider refuses the launch [7.14ms]
(pass) opencode server form > a dispatch is queued as a prompt, and the turn runs from execution started to succeeded with the last message's text [7.20ms]
(pass) opencode server form > a steer is sent with steer delivery [6.96ms]
(pass) opencode server form > a failed execution ends the turn in error with opencode's message [4.64ms]
(pass) opencode server form > events of another session are ignored [7.58ms]
(pass) opencode server form > a permission ask is a question with opencode's replies, and an answer replies to it [5.98ms]
(pass) opencode server form > abort interrupts the session and the interrupted execution ends the turn aborted, dropping open asks [8.54ms]
(pass) opencode server form > reset starts a fresh session on the same model and reports its id; events follow the new session [7.66ms]
(pass) opencode server form > a reset of an unused session keeps it [5.48ms]
(pass) opencode server form > a reset during a turn is refused [7.65ms]
(pass) opencode server form > a model push switches the model and reports the outcome [4.97ms]
(pass) opencode server form > reopening a recorded session reads it and switches it to the launch model and environment [8.44ms]
(pass) opencode server form > a turn that ended while the stream was down is caught up from the session's messages [28.77ms]
(pass) opencode server form > a turn that started while the stream was down is caught up as running [32.22ms]
(pass) opencode server form > permission asks are caught up after a gap [52.83ms]
(pass) opencode server form > a server that exits ends the running turn in error [9.47ms]
(pass) opencode server form > a server that never announces its url fails the borrow within the wait [1002.20ms]

packages\orch\test\opencode-terminal.test.ts:
(pass) opencode terminal form > a terminal agent's session is opened first, and its terminal program attaches to it [7.56ms]
(pass) opencode terminal form > the attached session is driven like the server form [5.01ms]
(pass) opencode terminal form > a reset opens a fresh session and relaunches the terminal program on it [7.05ms]
(pass) opencode terminal form > a relaunch that fails leaves the session as it was [8.24ms]
(pass) opencode terminal form > a reset of an unused session keeps it [7.36ms]
(pass) opencode terminal form > releasing a terminal agent hands the server back [126.74ms]
(pass) opencode terminal form > doctor's probe starts a server, reads its version and closes it [130.83ms]

packages\orch\test\orch-bugs-4-5.test.ts:
(pass) orch bugs 4 and 5 launch contracts > interactive launch routes use one argv composition [0.12ms]
(pass) orch bugs 4 and 5 launch contracts > headless launch routes use one argv composition [0.03ms]

packages\orch\test\orchd-rpc-http.test.ts:
(pass) the HTTP envelope reader > passes bare JSON lines through and writes nothing [0.12ms]
(pass) the HTTP envelope reader > opens one exchange and counts each body line as owed [0.29ms]
(pass) the HTTP envelope reader > rejects a body line beyond Content-Length without dispatch [0.06ms]
(pass) the HTTP envelope reader > accumulates chunks and dispatches the final line without a newline [0.13ms]
(pass) the HTTP envelope reader > does not dispatch a partial body when its peer stops sending [0.02ms]
(pass) the HTTP envelope reader > ends an /rpc exchange that has no body [0.03ms]
(pass) the HTTP envelope reader > keeps a /next exchange open after its body [0.03ms]
(pass) the HTTP envelope reader > refuses an unknown path [0.03ms]
(pass) the HTTP envelope reader > refuses a method that is not POST [0.01ms]
(pass) the HTTP envelope reader > refuses a request with no length [0.02ms]
(pass) the HTTP envelope reader > refuses a length that is not a number
(pass) the HTTP envelope reader > refuses an exchange without the token where one is required [0.05ms]
(pass) the HTTP envelope reader > accepts an exchange that carries the required token [0.03ms]
(pass) orchd RPC over HTTP > a request line for a method with no params parses with its id [0.09ms]
(pass) orchd RPC over HTTP > watch wire requests and monitor lines round trip with strict shapes [0.49ms]
(pass) orchd RPC over HTTP > a watch without since answers the newest sequence after 0 events [64.66ms]
(pass) orchd RPC over HTTP > a watch without since answers the newest sequence after 2 events [57.94ms]
(pass) orchd RPC over HTTP > a /next watch answers, filters scope and state, then ends at its first monitor line [67.99ms]
(pass) orchd RPC over HTTP > an unresolved watcher matches nothing until its caller registers [63.15ms]
(pass) orchd RPC over HTTP > a watch with since replays only the first matching monitor event after its answer [65.32ms]
(pass) orchd RPC over HTTP > answers one request line and ends the response [8.03ms]
(pass) orchd RPC over HTTP > answers a 400 for an overlong body without invoking its request [7.75ms]
(pass) orchd RPC over HTTP > answers a final request line without a newline [10.64ms]
(pass) orchd RPC over HTTP > answers every line of a body: a reply, a handler error, bad params and bad JSON [10.07ms]
(pass) orchd RPC over HTTP > a /next response carries the attach answer, then ends at the first delivery [70.05ms]
(pass) orchd RPC over HTTP > a newer /next ends the old response and receives the delivery [64.86ms]
(pass) orchd RPC over HTTP > a Claude link abort writes an ephemeral delivery to its socket [68.05ms]
(pass) orchd RPC over HTTP > a /next response ends at once when the attach is refused [56.01ms]
(pass) orchd RPC over HTTP > requires the daemon token on the TCP transport [14.40ms]

packages\orch\test\orchd-rpc-reconnect.test.ts:
(pass) RPC JSON framing > rejects malformed object that only has an id [0.06ms]
(pass) RPC JSON framing > parses split and multiple newline-delimited frames [9.34ms]
(pass) subscribeEvents reconnect > resubscribes and receives events after the daemon restarts [342.07ms]
(pass) subscribeEvents reconnect > close stops the retry loop so a returning daemon delivers nothing [1087.37ms]

packages\orch\test\orchd-rpc-replay.test.ts:
(pass) orchd RPC replay buffer > a linked host resumes from a place in this log, and only with events about its own agents [56.32ms]
(pass) orchd RPC replay buffer > a place that does not continue in this log is refused: another log, a sequence never issued, pruned events [50.08ms]

packages\orch\test\orchd-rpc-subscribe.test.ts:
(pass) orchd event subscription > replays only events missed between subscriptions [85.51ms]

packages\orch\test\orchd-rpc-transport.test.ts:
(pass) orchd RPC transports > round-trips over the default unix transport [7.56ms]
(pass) orchd RPC transports > round-trips over the TCP fallback transport [11.78ms]

packages\orch\test\os-executors.test.ts:
(pass) cross-OS execution is a backend, not a peer daemon > the local side supplies start, is-alive and kill [0.21ms]
(pass) cross-OS execution is a backend, not a peer daemon > an OS side with no executor answers, and never runs the body [0.13ms]
(pass) cross-OS execution is a backend, not a peer daemon > the local side runs the body and hands back its value [0.06ms]
(pass) cross-OS execution is a backend, not a peer daemon > doctor passes a daemon registered on the side orch is running on [7.80ms]
(pass) cross-OS execution is a backend, not a peer daemon > doctor answers, rather than failing, for a daemon on a side with no executor [8.85ms]

packages\orch\test\outbox-ack.test.ts:
(pass) socket outbox acknowledgements > an ack settles an awaiting row and later delivery skips it [53.18ms]
(pass) socket outbox acknowledgements > a detached bridge retries a pending row and logs the reason [65.87ms]
(pass) socket outbox acknowledgements > a gone agent settles its row as undeliverable on the first attempt [49.99ms]
(pass) socket outbox acknowledgements > failed delivery at the cap settles, while one attempt earlier retries [63.22ms]
(pass) socket outbox acknowledgements > redelivery covers every open row for one target, regardless of nextAttemptAt [55.43ms]
(pass) socket outbox acknowledgements > open-row selection excludes settled rows [48.36ms]
(pass) socket outbox acknowledgements > malformed stored payloads are rejected [51.45ms]

packages\orch\test\outbox-replay.test.ts:
(pass) outbox restart replay > replays failed messages after restart without duplicates [51.79ms]

packages\orch\test\outbox.test.ts:
(pass) outbox delivery > selects pending messages and delivers each message once [51.08ms]
(pass) outbox delivery > checks one message's pending state without scanning the outbox [51.68ms]
(pass) outbox delivery > keeps failed messages pending until their backoff expires [51.29ms]

packages\orch\test\owner-scoping.test.ts:
(pass) fleet ownership scoping > fleet visibility follows provenance depth, not caller environment [60.62ms]
(pass) fleet ownership scoping > owner token is this process's own registered id, and nothing before it registers [57.79ms]
(pass) fleet ownership scoping > spawn stamps the caller's registered id as the holder on its record [430.62ms]
(pass) fleet ownership scoping > close --all from an unregistered shell is refused and sweeps nothing: it has no tree [88.59ms]
(pass) fleet ownership scoping > close --all from a raw terminal sweeps its own tree, never itself or another tree [76.93ms]
{"closed":["klmine0001"],"results":[{"target":"klmine0001","handle":"mine","outcome":"done","error":null}],"requested":1,"ok":1,"stream":false}
(pass) fleet ownership scoping > close --all closes only the caller's panes, never a foreign one or the user's own [84.07ms]
(pass) fleet ownership scoping > driving verbs remain gated against a live foreign holder [348.93ms]
(pass) fleet ownership scoping > result refuses a foreign-owned agent and names its owner [88.36ms]
(pass) fleet ownership scoping > pane mutations refuse a foreign-owned agent and name its owner [101.71ms]
(pass) fleet ownership scoping > close has no force option and remains unconditional without it [526.03ms]
{"closed":["kmismatch1"],"results":[{"target":"kmismatch1","handle":"{\"pid\":28952,\"key\":\"kmismatch1\"}","outcome":"done","error":null}],"requested":1,"ok":1,"stream":false}
(pass) fleet ownership scoping > close cleans up a mismatched recorded process without signalling [483.28ms]
(pass) a spawned agent touches only what it spawned > a spawned agent acts as its own minted id, not its launch key [1.73ms]
(pass) a spawned agent touches only what it spawned > --space outside its own from a spawned agent is refused [66.06ms]
(pass) a spawned agent touches only what it spawned > close --all from an AGENT sweeps only its own subtree [78.39ms]
(pass) a spawned agent touches only what it spawned > the HUMAN sweeps only its own tree, and closes another tree's agent by name [87.09ms]
(pass) a spawned agent touches only what it spawned > close from a spawned agent is REFUSED when the target is not its own [68.19ms]
(pass) a spawned agent touches only what it spawned > close from a spawned agent SUCCEEDS on a slave it spawned itself [79.65ms]
(pass) a spawned agent touches only what it spawned > the workspace operator keeps control of an agent-owned fleet [76.83ms]

packages\orch\test\pack-gets-its-own-home.test.ts:
(pass) a pack gets its own marked plexer home (E8, E9, E10) > the coordinate is STORED against the pack and is never orch's own id [80.02ms]
(pass) a pack gets its own marked plexer home (E8, E9, E10) > the home orch opens is MARKED as orch's, never a bare directory name [83.11ms]
(pass) a pack gets its own marked plexer home (E8, E9, E10) > a space's home and a pack's home use the SAME role and different tables [89.04ms]
(pass) a pack gets its own marked plexer home (E8, E9, E10) > a home recorded in another plexer is not this one's to drive [79.74ms]
(pass) a pack gets its own marked plexer home (E8, E9, E10) > closing a pack's home clears the row, so the next open is a fresh one [86.96ms]

packages\orch\test\pack-membership.test.ts:
(pass) a pack is the provenance root > a registered session is an orch of a pack of one [53.11ms]
(pass) a pack is the provenance root > membership is inherited from the spawner at any depth, never re-rooted [53.25ms]
(pass) a pack is the provenance root > every agent is in exactly one pack, and two packs never share a member [52.59ms]
(pass) a pack is the provenance root > a pack of one grows without re-rooting, and the root stays the orch [59.03ms]
(pass) a pack is the provenance root > a lease or a move never changes which pack an agent is in [52.04ms]
(pass) a pack is the provenance root > an agent cannot be spawned by someone who does not exist [51.89ms]

packages\orch\test\peer-identity.test.ts:
(pass) spawner provenance > the registry keeps the exact spawning session distinct from the lease holder [57.47ms]
(pass) peer identity in messaging > peer summaries take provenance and worktree facts from the daemon view [51.97ms]
(pass) peer identity in messaging > peer summaries render an unplaced agent without a local place name [54.21ms]
(pass) peer identity in messaging > orch_send reports the peer's NAME and calls the message RPC [60.86ms]
(pass) peer identity in messaging > orch_send reports queued when the message is not acknowledged [53.65ms]
(pass) peer identity in messaging > orch_send reports when the daemon is unreachable [54.91ms]
(pass) peer identity in messaging > peer resolution errors list names and disambiguate duplicate names [62.11ms]
(pass) peer identity in messaging > peers resolve by display name exactly like by key [54.55ms]
(pass) peer identity in messaging > "spawner" reaches the recorded spawner session across fleet scoping [56.45ms]
(pass) peer identity in messaging > the spawner resolves by its recorded name [57.08ms]
(pass) peer identity in messaging > a spawner with no live status record is refused BY NAME, not with a bare key [51.90ms]

packages\orch\test\peer-lease-visibility.test.ts:
(pass) peer summaries carry ownership as a lease > a peer the caller holds reports the caller as the live holder [63.34ms]
(pass) peer summaries carry ownership as a lease > a peer nobody ever took reports no orch driving it [59.93ms]
(pass) peer summaries carry ownership as a lease > a dead holder is not a live one [52.43ms]
(pass) the compact listing separates orphans from live work > unleased peers sit in their own bucket, below the driven ones [55.54ms]
(pass) the compact listing separates orphans from live work > a held peer names its holder, and an unleased one never reads as yours [54.58ms]
(pass) the compact listing separates orphans from live work > with nothing unleased the bucket does not appear at all [51.97ms]

packages\orch\test\peer-orchs.test.ts:
(pass) a leading orch > is a harness session with no spawner, or one a raw terminal started [53.49ms]
(pass) a leading orch > is never a spawned agent, nor a session started inside one [54.03ms]
(pass) mail between two leading orchs > is refused while fleet.orch_peers is off [55.13ms]
(pass) mail between two leading orchs > passes the space wall while fleet.orch_peers is on [74.59ms]
(pass) mail between two leading orchs > to another orch's worker still obeys the space wall [55.16ms]
(pass) where mail between two leading orchs lands > follows mail.to_orch, never mail.to_worker [53.19ms]
(pass) where mail between two leading orchs lands > goes to the monitor while the human is in the other orch's pane and it watches [56.95ms]
(pass) where mail between two leading orchs lands > types into the other orch's input while the human is in its pane and it watches nothing [58.57ms]
(pass) where mail between two leading orchs lands > types into the other orch's input while its pane is not in view [58.35ms]
(pass) readMail > gives the sender and the recipient the full text by the start of its id, and no one else [61.43ms]
(pass) peerOrchs > lists every other live leading orch, never the caller, a dead one, or a worker [65.23ms]
(pass) peerOrchs > refuses while fleet.orch_peers is off [55.32ms]
(pass) peerOrchs > refuses a caller that is not a leading orch [52.46ms]
(pass) matchOrchs > a name or id wins over a project [0.29ms]
(pass) matchOrchs > a project's name or path names every orch working in it [0.09ms]
(pass) matchOrchs > an unknown target matches nothing [0.02ms]

packages\orch\test\peer-project-scope.test.ts:
(pass) peer discovery walls on the project > a same-workspace peer from another project is invisible by default [64.55ms]
(pass) peer discovery walls on the project > all_workspaces deliberately lifts the project wall [56.16ms]
(pass) peer discovery walls on the project > a cross-project target does not resolve for sends without the explicit flag [54.87ms]
(pass) peer discovery walls on the project > a record with no project stamp is not walled: it belongs to no other project [57.13ms]
(pass) peer discovery walls on the project > a spawned agent's all_workspaces flag is ignored [60.71ms]
(pass) peer discovery walls on the project > a worker sees its orchestrator in visible and peers [60.05ms]

packages\orch\test\peer-tools-registration.test.ts:
(pass) peer tool registration > does not register orch_send without a launch credential [4.51ms]
(pass) peer tool registration > registers orch_send when a launch credential exists [0.92ms]

packages\orch\test\phase-clock.test.ts:
(pass) phase clock > names the milliseconds each phase spent, from one lap to the next [0.09ms]

packages\orch\test\pi-model-control.test.ts:
(pass) splitThinkingSuffix > splits a valid ladder effort off the bare id [0.03ms]
(pass) splitThinkingSuffix > leaves a bare model untouched
(pass) splitThinkingSuffix > keeps a trailing colon token that is not a thinking level as part of the id [0.03ms]
(pass) resolveRegistryModel ΓÇö task 12.7 suffixed lookup > looks up the BARE id and returns the effort suffix separately [0.22ms]
(pass) resolveRegistryModel ΓÇö task 12.7 suffixed lookup > retries until a still-booting registry answers [2.72ms]
(pass) resolveRegistryModel ΓÇö task 12.7 suffixed lookup > throws when the registry never yields the model [0.25ms]
(pass) resolveRegistryModel ΓÇö task 12.7 suffixed lookup > rejects a token without a provider/id shape [0.09ms]
(pass) createModelControl.applyControlCommand > applies a suffixed model command and reports a success outcome [0.35ms]
(pass) createModelControl.applyControlCommand > reports a failure outcome when the model is rejected [1757.38ms]

packages\orch\test\pi-monitor-watch.test.ts:
(pass) a watched command > sends the lines that arrive within one batch window as one event [30.94ms]
(pass) a watched command > sends the lines read before an exit, then how it ended [6.96ms]
(pass) a watched command > is stopped when it sends more events a minute than its limit [85.50ms]
(pass) a watched command > is stopped at its timeout, and never without one [41.82ms]
(pass) a watched command > keeps only the newest lines for a view [21.54ms]
(pass) a watched command > ends once, however many times it is stopped [0.28ms]

packages\orch\test\pid-liveness.test.ts:
(pass) pidAlive liveness contract (shared by pi peers) > EPERM means the process exists under another user ΓÇö alive [0.13ms]
(pass) pidAlive liveness contract (shared by pi peers) > ESRCH means no such process ΓÇö dead [0.02ms]
(pass) pidAlive liveness contract (shared by pi peers) > the current process is alive [0.05ms]
(pass) pidAlive liveness contract (shared by pi peers) > non-positive and non-numeric pids are rejected without signalling [0.03ms]

packages\orch\test\plan-sections.test.ts:
(pass) plan file sections > each '## ' heading starts one task, in file order [0.25ms]
(pass) plan file sections > the text above the first heading starts every task [0.03ms]
(pass) plan file sections > a '## ' line inside a code fence is task text [0.02ms]
(pass) plan file sections > a file with no heading holds no task [0.01ms]
(pass) plan file sections > a '### ' heading stays inside its task [0.02ms]

packages\orch\test\plexer-versions.test.ts:
(pass) plexer version support > a floor admits every version at or above it [1.01ms]
(pass) plexer version support > compares numeric versions rather than lexical strings [0.05ms]
(pass) plexer version support > rotates one open host install row when the plexer changes version [62.82ms]
(pass) plexer version support > doctor names both versions and tells the operator to update the plexer [0.24ms]
(pass) plexer version support > a supported plexer the user never installed is not a complaint [0.03ms]
(pass) plexer version support > an in-range install reports ok with the version it read [0.06ms]
(pass) plexer version support > a compatible server rides along on the row without complaint [0.04ms]
(pass) plexer version support > a server the installed client outgrew fails and names the restart [0.05ms]
(pass) plexer version support > a server that reports no compatibility is unknown, never a failure [0.02ms]
(pass) plexer version support > a plexer with no server running says nothing about one [0.05ms]
(pass) plexer version support > only an installed plexer that cannot report a version warns [0.06ms]

packages\orch\test\port-has-no-shell.test.ts:
(pass) the backend port has no dead workspace shell > backend types contain neither deleted declaration [0.27ms]
(pass) the backend port has no dead workspace shell > src contains no workspaceNames calls or BackendWorkspace references [20.64ms]

packages\orch\test\port-no-optional-methods.test.ts:
(pass) the environment port declares capability by composition, never by optionality > src/types/backend.ts has no optional methods on any port interface [0.51ms]
(pass) the environment port declares capability by composition, never by optionality > the deleted capability flags bag is gone, not merely unimplemented [0.13ms]
(pass) the environment port declares capability by composition, never by optionality > src/types/adapter.ts has no optional methods on the harness port either [0.29ms]

packages\orch\test\port-seam-boundary.test.ts:
(pass) port seam command boundary > headless target is answered without invoking its pane role [0.04ms]
(pass) port seam command boundary > paned environment without a role is answered at the boundary [0.01ms]
(pass) port seam command boundary > an invocation preserves the provider failure [0.05ms]

packages\orch\test\port-seam-channel.test.ts:
(pass) orch bridge links and capture roles > headless delivery reaches the link and the ack settles its outbox row [62.59ms]
(pass) orch bridge links and capture roles > live session delivery settles mail without a bridge or pane route [61.57ms]
(pass) orch bridge links and capture roles > a spawned agent whose bridge is detached stays queued for that bridge [61.11ms]
(pass) orch bridge links and capture roles > worker mail to its spawner under mail.to_spawner prompt waits for the spawner's bridge [65.71ms]
(pass) orch bridge links and capture roles > worker mail to its spawner under mail.to_spawner events settles on the spawner's stream [59.33ms]
(pass) orch bridge links and capture roles > worker mail to a spawner whose pane the human is in settles on the stream it watches under prompt-unless-focused [64.23ms]
(pass) orch bridge links and capture roles > worker mail to a spawner whose pane the human is in waits for the bridge when it watches nothing [59.56ms]
(pass) orch bridge links and capture roles > peer mail typed into an orch that watches nothing says how to keep talking [61.98ms]
(pass) orch bridge links and capture roles > peer mail typed into an orch that watches says only how to reply [54.75ms]
(pass) orch bridge links and capture roles > worker mail to a spawner whose pane the human is in still waits for the bridge under prompt [67.81ms]
(pass) orch bridge links and capture roles > worker mail to a spawner whose pane is unfocused waits for the bridge under prompt-unless-focused [67.64ms]
(pass) orch bridge links and capture roles > spawner mail to its worker follows mail.to_worker, not mail.to_spawner [68.84ms]
(pass) orch bridge links and capture roles > spawner mail to its worker under mail.to_worker events settles on the worker's stream [71.18ms]
(pass) orch bridge links and capture roles > events mail to a dead recipient is undeliverable [64.16ms]
(pass) orch bridge links and capture roles > dead session without a bridge or pane route is undeliverable [56.38ms]
(pass) orch bridge links and capture roles > capture reads status and result from the store [56.92ms]

packages\orch\test\port-seam-errors.test.ts:
(pass) port seam error contract > provider mutation errors preserve argv, exit status, stderr, and stdout [3.56ms]
(pass) port seam error contract > provider query errors throw instead of returning a sentinel [0.17ms]

packages\orch\test\prerequisites.test.ts:
(pass) binding prerequisites > finds the declared binding on PATH [1.28ms]
(pass) binding prerequisites > a missing binding warns without failing its harness [0.90ms]
(pass) binding prerequisites > a null role adds no prerequisite [0.04ms]
(pass) one orch install > a second orch on PATH fails doctor and names both [1.67ms]
(pass) binding answers > a binding that answers shows its name, version and protocol version [3.19ms]
(pass) binding answers > a binding that never answers is reported as not answering [21.82ms]
(pass) a recommended tool installs everywhere > exactly one backend is recommended [0.05ms]
(pass) a recommended tool installs everywhere > herdr has an install command for each host OS and a docs page for NixOS [0.08ms]
(pass) setup offers a missing binding > a missing codex-acp is queued with its install command, after bun [2.44ms]
(pass) setup offers a missing binding > a codex-acp on PATH is not queued [1.08ms]

packages\orch\test\presence-dirs-are-reaped-not-migrated.test.ts:
(pass) a presence dir in the old shape is reaped, never migrated (J4) > a composite-named dir is not presence, whatever its file claims [53.66ms]
(pass) a presence dir in the old shape is reaped, never migrated (J4) > the sweep REMOVES it rather than leaving it for a migration that never comes [98.76ms]
(pass) a presence dir in the old shape is reaped, never migrated (J4) > nothing renames, rewrites or re-keys the old directory [44.60ms]
(pass) a presence dir in the old shape is reaped, never migrated (J4) > a dead dir in the CURRENT shape is still reaped the ordinary way [55.06ms]

packages\orch\test\presence-history-queue.test.ts:
(pass) presence history queue > appendStatusHistory writes only when flushed [11.31ms]
(pass) presence history queue > preserves call order for multiple appends [2.38ms]
(pass) presence history queue > writes results and outcomes in one flush [9.95ms]
(pass) presence history queue > reports a failed append without throwing [1.90ms]

packages\orch\test\process-identity-stamped.test.ts:
(skip) pidStampedWith > returns the stamped shell rather than its child
(skip) pidStampedWith > returns null for an unknown value

packages\orch\test\process-place.test.ts:
(pass) a process on this machine > is placed here and asked of the OS here [49.72ms]
(pass) a process on a linked host > is placed on that host, never here, even when its pid is alive here [45.84ms]
(pass) an agent this orchd asked a linked host to run > leaves a reference here and no process row [51.66ms]
(pass) an agent this orchd asked a linked host to run > reads unknown while its link is down, never dead [60.57ms]
(pass) an agent this orchd asked a linked host to run > reads alive while its link is up, and unknown once it drops [51.87ms]
(pass) an agent this orchd asked a linked host to run > is dead only once its ending is recorded [50.91ms]
(pass) a process on a host orch has no link to > is unreachable and unknown, never asked of the OS here [49.15ms]

packages\orch\test\project-directory.test.ts:
(pass) an agent's project directory > a spawned agent takes its spawner's project, not the directory it launches in [55.53ms]
(pass) an agent's project directory > a spawner with no project recorded gives the directory the spawn was asked from [54.80ms]
(pass) an agent's project directory > the human's spawn gives the directory it was asked from [51.18ms]
(pass) an agent's project directory > the launch environment carries the launch's project, never this process's own [53.87ms]

packages\orch\test\project-settings-orchd.test.ts:
(pass) orchd reads an agent's project > an agent's settings are its project's [57.22ms]
(pass) orchd reads an agent's project > two agents of two projects read their own [58.79ms]
(pass) orchd reads an agent's project > an agent that has not reported takes its spawner's project [58.98ms]
(pass) orchd reads an agent's project > the lock ruling reads the asking agent's project [53.00ms]
(pass) orchd reads an agent's project > an unknown agent's lock ruling reads the directory asked from [43.64ms]
(pass) orchd reads an agent's project > an invalid project file leaves the install's lock list [52.43ms]
(pass) orchd reads an agent's project > the worker header names the target's project commands [53.71ms]
(pass) orchd reads an agent's project > a worker header refuses an invalid project file, naming it [54.35ms]
(pass) orchd reads an agent's project > a read-only agent's header names no verify command [53.73ms]

packages\orch\test\project-settings.test.ts:
(pass) projectSettings > an absent file gives the install's settings [5.19ms]
(pass) projectSettings > a project key overrides the install's and leaves its siblings [2.67ms]
(pass) projectSettings > a list replaces the whole list [3.04ms]
(pass) projectSettings > an explicit empty list empties the locks [3.07ms]
(pass) projectSettings > bad JSON is invalid and leaves the install's settings [2.07ms]
(pass) projectSettings > an install-only key is refused by name [12.28ms]
(pass) projectSettings > a project's models.allowed and workers.allow_tools take effect [4.04ms]
(pass) projectSettings > two directories read their own files [2.99ms]
(pass) projectSettings > a subdirectory does not read its parent's file [2.47ms]
(pass) projectSettings > the install's own directory has no project file [1.51ms]
(pass) projectSettings > the project schema's sections are the ones the merge handles [0.10ms]
(pass) projectSettings > a project file never holds what guards agents: gated and denied commands, the agent grant list [0.06ms]
(pass) project writes > the first write creates the file and its directory [5.75ms]
(pass) project writes > a project write leaves the install file alone and wins over it [5.11ms]
(pass) project writes > an install-only key is refused on write, by name [3.48ms]
(pass) project writes > a clear removes the project's value so the install's applies [7.20ms]
(pass) project writes > a clear removes each section it leaves empty, and keeps a section that still holds a key [20.09ms]
(pass) project writes > any write to a project file drops its empty sections [15.65ms]
(pass) project writes > a write to an invalid project file is refused [4.01ms]
(pass) project writes > the install's own directory has no project manager [1.62ms]
(pass) project writes > a view reads the merged settings and writes the install file [12.16ms]

packages\orch\test\provenance.test.ts:
(pass) the one provenance walk > ancestors are parent-first, root last [0.09ms]
(pass) the one provenance walk > depth counts hops to the root [0.02ms]
(pass) the one provenance walk > an unknown id is its own root at depth 0
(pass) the one provenance walk > an unknown parent ends the chain instead of throwing [0.02ms]
(pass) the one provenance walk > descendant is any depth, never self, never a sibling tree [0.03ms]
(pass) the one provenance walk > a cycle terminates [0.02ms]

packages\orch\test\queue-cli-scope.test.ts:
(pass) Cq2: all three scopes are choosable at enqueue > --agent, --pack and --space each select exactly one typed scope [68.33ms]
(pass) Cq2: all three scopes are choosable at enqueue > a name resolves through the one target resolver, which asks for the key when ambiguous [72.18ms]
(pass) Cq2: all three scopes are choosable at enqueue > two scope flags at once are refused [56.78ms]
(pass) Cq9: reading the queue is open > listing and history carry no caller and hide no other pack's work [70.28ms]

packages\orch\test\queue-reaping.test.ts:
(pass) Cq10/Cq11: unrunnable is a fact, stale is a clock, and only one of them is reapable > a failed task whose scope is gone is unrunnable and survives every retention sweep [57.38ms]
(pass) Cq10/Cq11: unrunnable is a fact, stale is a clock, and only one of them is reapable > unrunnable is about who is alive now ΓÇö a new pack member makes it claimable again [57.61ms]
(pass) Cq10/Cq11: unrunnable is a fact, stale is a clock, and only one of them is reapable > stale is surfaced beside its state and never deleted on age [52.78ms]
(pass) Cq12: an orphaned task has take-on, leave and reap, all deliberate > take-on re-scopes to the taker's own pack and the work becomes claimable there [55.59ms]
(pass) Cq12: an orphaned task has take-on, leave and reap, all deliberate > take-on refuses a taker that is not itself live [52.96ms]

packages\orch\test\queue-scope.test.ts:
(pass) queue scope invariants > a failed pack task retries on another pack member, while an agent task stays pinned [60.40ms]
(pass) queue scope invariants > cancel is allowed for the enqueuer or a lease holder of a targeted agent [57.99ms]
(pass) queue scope invariants > cancel refuses a caller who is neither enqueuer nor targeted lease holder [55.02ms]
(pass) queue scope invariants > edit is allowed only for the enqueuer while queued [65.15ms]
(pass) queue scope invariants > an orphan has exactly take-on, leave, and reap resolutions [55.26ms]
(pass) queue scope invariants > stale queued work is surfaced distinctly and never deleted by age [56.57ms]
(pass) queue scope invariants > two concurrent claims have one winner and one one_open_attempt violation [409.92ms]

packages\orch\test\queue-space-replay.test.ts:
(pass) queue replay keeps typed scope > stored scope offers pack work only to that pack [56.64ms]

packages\orch\test\queue.test.ts:
(pass) queue facade on tasks and attempts > malformed task options are refused instead of handed back as TaskOptions [53.49ms]
(pass) queue facade on tasks and attempts > enqueue selects exactly one typed scope and defaults to the enqueuer pack [59.87ms]
(pass) queue facade on tasks and attempts > agent scope requires the enqueuer to lease the target [55.02ms]
(pass) queue facade on tasks and attempts > Cq1: the gate is on enqueuing into a scope, and adoption earns it [52.88ms]
(pass) queue facade on tasks and attempts > Cq1: a pack drains its queue with its orch dead and no lease in force [59.42ms]
(pass) queue facade on tasks and attempts > claiming excludes another pack and space claims require open intake [57.88ms]
(pass) queue facade on tasks and attempts > Cq3: a space-scoped task is an offer, and only an opted-in pack consumes it [61.53ms]
(pass) queue facade on tasks and attempts > a failed pack attempt retries on another member, never outside the pack [53.10ms]
(pass) queue facade on tasks and attempts > Cq5: an agent-scoped binding is to the agent and survives adoption [58.97ms]
(pass) queue facade on tasks and attempts > Cq13: adoption carries the queue ΓÇö pack work comes with the agents [49.90ms]
(pass) queue facade on tasks and attempts > a task that names a harness or a model goes only to an agent that runs it [54.57ms]
(pass) queue facade on tasks and attempts > a task filed under a lane goes only to an agent in that lane [55.29ms]
(pass) queue facade on tasks and attempts > a batch lands in the order given, and the queue takes it in that order [57.27ms]
(pass) queue facade on tasks and attempts > a batch with one refused scope adds nothing [50.75ms]
(pass) queue facade on tasks and attempts > a claim is an insert and a lost race returns false [57.21ms]
(pass) queue facade on tasks and attempts > cancel rights are enqueuer, targeted agent's leasing orch, or human [53.12ms]
(pass) queue facade on tasks and attempts > Cq7: origin_workspace is gone from the tasks table, scope replaces it [49.90ms]
(pass) queue facade on tasks and attempts > state and attempt-derived values have no legacy flattened fields [52.89ms]

packages\orch\test\read-only.test.ts:
(pass) readOnlyGate > a launch that was not read-only has no gate [0.67ms]
(pass) readOnlyGate > a read-only launch has a gate, with its output directory when it was given one [0.08ms]
(pass) readOnlyGate > the env a launch sets reads back as the same gate [0.07ms]
(pass) readOnlyRefusal > a read runs, wherever it reads [2.28ms]
(pass) readOnlyRefusal > with no output directory every other call is refused, a write included [0.07ms]
(pass) readOnlyRefusal > a write inside the output directory runs [0.10ms]
(pass) readOnlyRefusal > a write to the output directory itself or outside it is refused, and the refusal names the file [0.09ms]
(pass) readOnlyRefusal > with an output directory, a tool that is neither a read nor a write of one file is refused [0.02ms]
(pass) readOnlyTools > the reads alone, and the writes too when there is an output directory [0.02ms]

packages\orch\test\reap-drops-settled-work.test.ts:
(pass) reap drops a dead agent's settled work > settled tasks it enqueued, ran or cancelled no longer pin it [56.88ms]
(pass) reap drops a dead agent's settled work > a queued task keeps its dead enqueuer until it settles [56.63ms]
(pass) reap drops a dead agent's settled work > reaping an agent leaves its grants in garm [132.26ms]

packages\orch\test\reap-picker.test.ts:
(pass) reapCandidates > classifies unleased dead holders and leased dead processes [0.27ms]
(pass) reapCandidates > classifies empty input [0.03ms]
(pass) cmdReap > prints the --dead --json result shape [65.37ms]
(pass) cmdReap > refuses bare reap when stdin is not a TTY [0.51ms]

packages\orch\test\reap-walks-provenance.test.ts:
(pass) reap walks the provenance tree (H3) > a dead agent with a live descendant is NOT reaped [48.91ms]
(pass) reap walks the provenance tree (H3) > the tree is reaped from the LEAF up [55.94ms]
(pass) reap walks the provenance tree (H3) > a LIVE descendant blocks the reap of every ancestor [53.24ms]
(pass) reap walks the provenance tree (H3) > provenance has no ON DELETE CASCADE, so no reap can erase a subtree [55.14ms]

packages\orch\test\receipts.test.ts:
(pass) what orchd answered to a request sent to be done once > the same id runs once and gets the first answer again [0.23ms]
(pass) what orchd answered to a request sent to be done once > a request sent again while the first still runs waits for it [0.09ms]
(pass) what orchd answered to a request sent to be done once > a refusal is the answer too: it is given again and nothing runs twice [0.08ms]
(pass) what orchd answered to a request sent to be done once > two ids both run [0.04ms]
(pass) what orchd answered to a request sent to be done once > a receipt older than its time to live is forgotten [0.06ms]
(pass) a subscriber that reads too slowly > nothing bounds it when no limit is set
(pass) a subscriber that reads too slowly > it is behind only past the limit

packages\orch\test\recipient-label.test.ts:
(pass) agent identity shown to an operator > names the agent and its harness, never the transport key [0.03ms]
(pass) agent identity shown to an operator > drops the routing prefix when nothing is known about it [0.01ms]
(pass) agent identity shown to an operator > a nameless agent gets a stable logical name, not its key [0.05ms]

packages\orch\test\rename-syncs-the-pane-border.test.ts:
(pass) orch rename syncs the pane border in one command (U5) > one rename sets orch's name AND the plexer chrome [75.30ms]
(pass) orch rename syncs the pane border in one command (U5) > the response states the two outcomes SEPARATELY [71.89ms]
(pass) orch rename syncs the pane border in one command (U5) > a plexer that refuses the chrome never unwrites orch's own name [72.12ms]
(pass) orch rename syncs the pane border in one command (U5) > --pane still gives the border something DIFFERENT, and leaves the name alone [80.14ms]

packages\orch\test\reset-build-safety.test.ts:
(pass) build reset safety > --build dry-run never names a path inside ORCH_DIR [1628.82ms]

packages\orch\test\restart-form.test.ts:
(pass) restart in another form > an acp agent restarted to tui ends its session, releases its pipes and runs the resume argv in a PTY, same agent [833.64ms]
(pass) restart in another form > that agent restarted back to acp ends the PTY, loads the session and replays the whole log [1258.64ms]
(pass) restart in another form > a binding that offers resume and not load receives session/resume [854.13ms]
(pass) restart in another form > a restart with no form on an acp agent starts the binding again on its session id [834.18ms]
(pass) restart in another form is refused before anything is ended > a harness without the role the form needs [437.91ms]
(pass) restart in another form is refused before anything is ended > a backend that does not offer the stdio the form needs [55.19ms]
(pass) restart in another form is refused before anything is ended > an agent with no recorded session id [421.86ms]
(pass) restart in another form is refused before anything is ended > a binding that does not share sessions with its TUI [413.60ms]
(pass) restart in another form is refused before anything is ended > a binding that offers neither load nor resume [435.85ms]
(pass) restart in another form is refused before anything is ended > restarting an acp agent whose binding offers neither load nor resume, with a session id recorded [441.98ms]
(pass) a restart that fails after the old form is ended > a start that throws during a switch leaves the open form the old one [516.04ms]
(pass) a restart that fails after the old form is ended > a session/load the agent rejects leaves the session log holding what it held [1677.68ms]
(pass) restart through the lifecycle handler > a tui agent on a backend with no pipes, restarted to acp, is refused and keeps running in tui [61.07ms]

packages\orch\test\retention.test.ts:
(pass) retention sweep > retention windows are independently configurable [55.73ms]
(pass) retention sweep > a null ended_agents_days is the user's own choice, never the default [44.95ms]
(pass) retention sweep > uses each table's own window and keeps queued and claimed tasks [63.82ms]
(pass) retention sweep > returns zero counts when every row is inside its window [54.80ms]
(pass) retention sweep > continues sweeping when one table delete fails [57.20ms]
(pass) retention sweep > reaps a gone agent by identity, taking every satellite with it [56.65ms]
(pass) retention sweep > a dead parent goes in the same reap as its dead child [56.94ms]
(pass) retention sweep > a dead parent stays while a live child still points at it [57.57ms]
(pass) retention sweep > a dead agent a task still points at stays for a later reap [56.47ms]
(pass) retention sweep > the sweep leaves a dead agent's rows alone and keeps its young history [56.24ms]
(pass) retention sweep > removes a gone agent's history once its last write is past the window [52.86ms]
(pass) retention sweep > keeps history whose newest file is inside the window [57.67ms]
(pass) retention sweep > a null window keeps history forever [53.26ms]
(pass) retention sweep > never reaps a live agent or its history regardless of age [55.81ms]
(pass) retention sweep > sweeps old logs but preserves logs for live agents [56.26ms]
(pass) retention sweep > does not sweep again one minute after the first tick [61.17ms]
(pass) retention sweep > prunes orch's own logs past the age cap [40.57ms]
(pass) retention sweep > prunes orch's own logs past the size cap even when freshly written [47.86ms]

packages\orch\test\routing-hardening.test.ts:
(pass) store hardening > stores hostile values as data and preserves pack selection [53.84ms]
(pass) store hardening > a fresh store creates the full current schema with WAL enabled [52.07ms]
(pass) store hardening > the store refuses a second open holding, so ownership cannot fork [53.98ms]
(pass) store hardening > adoption closes the prior holding in the same step that opens the new one [53.42ms]
(pass) store hardening > the attempt insert claim is exactly once [59.53ms]

packages\orch\test\seat-index.test.ts:
(pass) seat pure seams > errorMessage preserves non-Error thrown values [0.09ms]
(pass) seat pure seams > hasTheme discriminates missing and valid themes [0.85ms]
(pass) seat pure seams > hasTheme accepts pi's theme, a Proxy with only a get trap [0.37ms]
(pass) seat pure seams > countStates groups active, blocked, failed, and settled states [0.29ms]
(pass) seat pure seams > formatSeatStatus renders state counts and view hint [10.28ms]
(pass) seat pure seams > reconcileDashboardSelection preserves id and guards missing snapshots [0.14ms]

packages\orch\test\self-actor-identity.test.ts:
(pass) a driving session's write-actor is the agent orch registered for it > the session token resolves to the id hello minted, so the actor equals its own lease holder [56.56ms]
(pass) a driving session's write-actor is the agent orch registered for it > a token orch has never seen resolves to nothing rather than a fabricated id [44.06ms]
(pass) a driving session's write-actor is the agent orch registered for it > one session keeps ONE id across calls, whatever pid the shell reports [55.77ms]

packages\orch\test\session-claim-names-its-process.test.ts:
(pass) a session claim names the session's own process > a plain shell registers as the human under its own process [11.94ms]
(pass) a session claim names the session's own process > a harness marker with no session id and no pid is refused [2.65ms]
(pass) a session claim names the session's own process > a bridge inside the harness registers the harness process itself [2.30ms]

packages\orch\test\session-env.test.ts:
(pass) shim environment > allows the launch environment variable [1.52ms]

packages\orch\test\session-log.test.ts:
(pass) orchd session logs > appends entries across calls and parses them in order [12.77ms]
(pass) orchd session logs > reports the line number of malformed JSON and malformed entries [0.24ms]
(pass) orchd session logs > accepts every entry field, an empty log and a final line without a newline [0.07ms]
(pass) orchd session logs > readAgent reads an orchd transcript for a recorded form [58.23ms]

packages\orch\test\session-provenance.test.ts:
(pass) a harness session records the terminal it started in > a pi typed into a registered terminal is that terminal's, and the terminal holds it [391.71ms]
(pass) a harness session records the terminal it started in > a harness started outside any registered terminal is a root [394.51ms]
(pass) a process with no harness marker inside a live agent's tree is that agent > registering it mints no row and answers with the enclosing agent [450.66ms]
(pass) a process with no harness marker inside a live agent's tree is that agent > its identity and kind are the enclosing agent's, never the operator's [56.93ms]
(pass) a process with no harness marker inside a live agent's tree is that agent > a plain terminal no row names is a session, never the operator by default [54.88ms]
(pass) a process with no harness marker inside a live agent's tree is that agent > the store refuses an operator row with a spawner [64.65ms]

packages\orch\test\session-refresh-repoints-identity.test.ts:
(pass) session refresh identity continuity > same process with a new token repoints the existing agent and preserves its lease [60.61ms]
(pass) session refresh identity continuity > same token with a new process keeps the agent and repoints its process interval [55.24ms]
(pass) session refresh identity continuity > a new token and a new process mint a new agent [62.69ms]
(pass) session refresh identity continuity > a process anchored by an ended agent mints instead of repointing [56.08ms]

packages\orch\test\session-sees-only-held-agents.test.ts:
(pass) session agent visibility > shows the rows marked owned by the current session [0.21ms]
(pass) session agent visibility > an operator sees every agent in every space [0.06ms]
(pass) session agent visibility > a session cannot reset a foreign-held agent [76.91ms]
(pass) session agent visibility > a session cannot read runs by the exact key of a foreign-held agent [69.00ms]
(pass) session agent visibility > a session cannot widen status with --all [438.66ms]
(pass) session agent visibility > a session cannot resolve a foreign target, even when it shares provenance [55.05ms]

packages\orch\test\session.test.ts:
(pass) parseSession > returns an empty view for null and missing paths [0.16ms]
(pass) parseSession > handles model, thinking, user, assistant, tool, and unknown entries [8.26ms]
(pass) parseSession > joins text blocks and ignores non-text blocks [7.49ms]

packages\orch\test\settings-command.test.ts:
(pass) orch settings > every registered setting is reachable through --json [422.14ms]
(pass) orch settings > every registered setting is printed in the table [415.08ms]
(pass) orch settings > --json reports value + source per setting, settings.json winning over defaults [420.33ms]
(pass) orch settings > --harness switches defaults.adapter between enabled ids and rejects a non-enabled id [507.40ms]
(pass) orch settings > reports each harness's picker quicklist and launch gate as separate rows [447.98ms]
(pass) orch settings > a load error surfaces loudly with no partial table [13.38ms]
(pass) orch settings > sets a boolean through its registry entry [451.42ms]
(pass) orch settings > sets an integer through its registry entry [499.46ms]
(pass) orch settings > single-setting set delegates to the registry writer [527.57ms]
(pass) orch settings > sets a choice through its registry entry [527.92ms]
(pass) orch settings > sets a multi value through its registry entry [493.10ms]
(pass) orch settings > sets a list value through its registry entry [544.47ms]
(pass) orch settings > refuses an invalid boolean and names the allowed values [506.03ms]
(pass) orch settings > refuses an invalid integer and names the allowed range [450.99ms]
(pass) orch settings > refuses an invalid choice and names the allowed choices [500.41ms]
(pass) orch settings > refuses an invalid multi value and names the allowed choices [517.75ms]
(pass) orch settings > refuses an invalid list and names JSON as the allowed format [496.63ms]
(pass) orch settings > refuses an unknown key and suggests nearest valid keys [484.60ms]
(pass) orch settings > refuses read-only runtime and names the editing subcommand [484.85ms]
(pass) orch settings from an agent > the human sets any writable key [474.90ms]
(pass) orch settings from an agent > a raw terminal with an orch row is still the human [82.68ms]
(pass) orch settings from an agent > an agent sets an allowed key [74.72ms]
(pass) orch settings from an agent > an agent is refused a key it is not allowed and told what it may set [62.83ms]
(pass) orch settings from an agent > an agent never widens its own allow list [69.59ms]
(pass) orch settings from an agent > the human allows a key and the agent then sets it [467.31ms]
(pass) orch settings from an agent > the human disallows a key and the agent is refused it [486.84ms]
(pass) orch settings from an agent > allow is idempotent and refuses an unknown, read-only, or self key [484.09ms]
(pass) orch settings from an agent > an agent never allows or disallows [67.98ms]
(pass) orch settings from an agent > the table and --json say which rows an agent may write [445.25ms]
(pass) orch settings in a project > a write lands in the global file, which every project inherits [478.54ms]
(pass) orch settings in a project > --local writes the project file, created on first write [459.80ms]
(pass) orch settings in a project > --local refuses a global-only key [467.75ms]
(pass) orch settings in a project > an agent in a project writes only with --local [86.42ms]
(pass) orch settings in a project > --clear --local removes the project's value [447.74ms]
(pass) orch settings in a project > --local with no key lists the local file's values alone [432.82ms]
(pass) orch settings in a project > the table and --json name the project as the source [455.00ms]
(pass) orch settings in a project > an invalid project file shows its error and refuses a write [503.14ms]

packages\orch\test\settings-defects.test.ts:
(pass) settingsDefects > returns no defects for an absent file [1.09ms]
(pass) settingsDefects > returns no defects for a valid settings file [2.78ms]
(pass) settingsDefects > reports unparsable JSON as one file defect [1.10ms]
(pass) settingsDefects > suggests a near-match for a stale key [4.22ms]
(pass) settingsDefects > a key far from every declared key is ignored, not a defect [6.73ms]
(pass) settingsDefects > settings_file.typo_max_edits sets how near a key must be to count as a typo [6.86ms]
(pass) settingsDefects > reports the expected pinned schema value [2.76ms]
(pass) settingsDefects > reports a wrong value type on a real key [9.69ms]

packages\orch\test\settings-editor.test.ts:
(pass) settings editor reducer > moves focus down and up without running off either end [0.38ms]
(pass) settings editor reducer > opens the focused setting for editing [0.07ms]
(pass) settings editor reducer > cancel leaves value unchanged and returns to browsing [0.09ms]
(pass) settings editor reducer > commit updates value and produces a pending write [0.33ms]
(pass) settings editor reducer > refuses invalid values with a reason and stays open [0.10ms]
(pass) settings editor reducer > refuses opening a read-only setting with a reason [0.12ms]
(pass) settings editor reducer > cancelling without a commit yields zero writes [0.03ms]

packages\orch\test\settings-edits.test.ts:
(pass) settingsEdits > sets a nested leaf [0.17ms]
(pass) settingsEdits > creates a missing file [0.12ms]
(pass) settingsEdits > drops one leaf [0.05ms]
(pass) settingsEdits > drops leaves from a removed section [0.01ms]
(pass) settingsEdits > treats a list as one leaf [0.02ms]
(pass) settingsEdits > replaces a value with a section [0.07ms]
(pass) settingsEdits > never counts the schema version as an edit [0.03ms]
(pass) settingsEdits > rejects invalid base text [0.08ms]
(pass) settingsEdits > maps edits to registered keys [0.17ms]

packages\orch\test\settings-manager.test.ts:
(pass) settings manager > currentOrNull returns null and current reports an absent file [1.11ms]
(pass) settings manager > parses valid fixture text [1.05ms]
(pass) settings manager > holds one parsed object until reload [0.65ms]
(pass) settings manager > does not cache malformed text as a value [0.61ms]
(pass) settings manager > reloads file settings after the file changes [4.75ms]
(pass) settings manager > update > file manager lands text and current reflects it without reload [6.75ms]
(pass) settings manager > update > in-memory manager lands text and current reflects it [0.86ms]
(pass) settings manager > update > removes a stale lock before updating [20.67ms]
(pass) settings manager > update > refuses a held lock and leaves settings and lock untouched [5.96ms]

packages\orch\test\settings-notify.test.ts:
(pass) orch settings notify > records a sink with the field that sink declares [503.74ms]
(pass) orch settings notify > re-adding one sink replaces it in place and keeps the fields the call omits [589.41ms]
(pass) orch settings notify > accepts asking as a first-class sink state [473.62ms]
(pass) orch settings notify > remove drops only the named sink [527.17ms]
(pass) orch settings notify > list reports each sink with the states it fires on, defaults included [506.04ms]
(pass) orch settings notify > an empty notify array lists as none configured [487.01ms]
(pass) orch settings notify > the notify row lists every sink, the states it may fire on, and the fields each carries [463.80ms]
(pass) orch settings notify > the notify row writes the picked sinks, states included, and drops the ones left off [22.52ms]
(pass) orch settings notify > the notify row refuses an unknown sink, a carrying sink with nothing to carry, and an unknown state [9.63ms]

packages\orch\test\settings-precedence.test.ts:
(pass) settings precedence > parses notify entries and hosts into expected shapes [7.30ms]
(pass) settings precedence > reports a helpful validation error for invalid settings [7.43ms]

packages\orch\test\settings-prompt-rpc.test.ts:
(pass) prompt-entries RPC > add then list [15.35ms]
(pass) prompt-entries RPC > remove keeps the other entry [11.10ms]
(pass) prompt-entries RPC > clear empties the level [3.52ms]
(pass) prompt-entries RPC > set names a file [11.87ms]
(pass) prompt-entries RPC > an agent may not write prompts [46.93ms]
(pass) prompt-entries RPC > a linked host cannot chain [3.19ms]

packages\orch\test\settings-registry.test.ts:
(pass) settings registry > declares every schema setting exactly once [0.74ms]
(pass) settings registry > every registry read resolves against loaded settings [11.96ms]
(pass) settings registry > fleet help explains what each limit counts [0.39ms]
(pass) settings registry > fleet.max_depth round-trips through the full-tree writer [8.76ms]
(pass) settings registry > fleet.max_depth rejects zero through the registered writer [3.84ms]
(pass) settings registry > fleet.max_depth writes its value to settings.json [10.74ms]
(pass) settings registry > retention.ended_agents_days is an integer that accepts none [0.22ms]
(pass) settings registry > retention.ended_agents_days writes null and reads it back as null [15.02ms]
(pass) settings registry > an integer without none refuses none [0.15ms]
(pass) settings registry > contains no duplicate keys [0.09ms]
(pass) settings registry > agents.writable_settings writes a list of registered keys [14.60ms]
(pass) settings registry > agents.writable_settings refuses an unknown key [2.90ms]
(pass) settings registry > agents.writable_settings refuses a read-only key [1.06ms]
(pass) settings registry > the allow list never names a guard setting, itself included [0.98ms]
(pass) settings registry > the model rows open the model picker and still parse JSON on the CLI [0.13ms]
(pass) settings registry > the council's models open the lineup picker and still parse JSON on the CLI [0.02ms]
(pass) settings registry > the prompt entries row opens the entries editor and still takes text on the CLI [0.04ms]
(pass) settings registry > a council's stop, target score, patience and context are settings the editor offers [0.11ms]
(pass) setting scope > every install-only key is a registered setting, or a section of registered ones, all of scope install [0.75ms]
(pass) setting scope > every other registered setting has scope project [0.44ms]

packages\orch\test\settings-repair-roundtrip.test.ts:
(pass) repairing a settings.json the schema rejects > reports every rejected key without touching the file [28.58ms]
(pass) repairing a settings.json the schema rejects > a removed key is never guessed at - it offers no rename [10.84ms]
(pass) repairing a settings.json the schema rejects > the choices a person makes leave the file loadable [56.86ms]
(pass) repairing a settings.json the schema rejects > a typo keeps its value: renaming carries it to the real key [14.90ms]
(pass) repairing a settings.json the schema rejects > leaving every defect alone writes nothing at all [12.65ms]

packages\orch\test\settings-repair-screen.test.ts:
(pass) repair action labels > names the key a rename lands on, so the destination is never a guess [0.05ms]
(pass) repair action labels > names the value a set writes [0.01ms]
(pass) repair action labels > drop and leave say only what they do [0.01ms]
(pass) repair frame > shows every defect with the value the person wrote [0.54ms]
(pass) repair frame > promises that nothing changes before a save, because nothing does [0.05ms]
(pass) repair frame > every defect starts at leave, so opening the screen destroys nothing [0.03ms]
(pass) repair frame > a chosen repair is shown as what it will do [0.07ms]
(pass) repair frame > the focused row's offered keys are shown, so no choice has to be guessed [0.04ms]
(pass) repair frame > the count reads as English for one defect and for many [0.03ms]
(pass) repair frame > no row runs past the terminal width, tag included [0.06ms]
(pass) repair frame > the file being repaired is named in the header [0.01ms]

packages\orch\test\settings-repair-write.test.ts:
(pass) applySettingsRepairs > rename carries the value to the new key [14.71ms]
(pass) applySettingsRepairs > rename onto an occupied key throws and leaves the file untouched [3.27ms]
(pass) applySettingsRepairs > set writes a value at a dotted path [6.31ms]
(pass) applySettingsRepairs > drop deletes a value and the section it left empty [4.39ms]
(pass) applySettingsRepairs > applies several repairs in one call [17.86ms]
(pass) applySettingsRepairs > repairs a schema-rejected file before readSettingsFile validates it [16.39ms]

packages\orch\test\settings-repair.test.ts:
(pass) settings repair choices > offers rename, set, drop, then leave when all repairs apply [0.11ms]
(pass) settings repair choices > offers only rename when there is only a suggestion [0.01ms]
(pass) settings repair choices > offers only set when there is only an expected value [0.01ms]
(pass) settings repair choices > always offers leave, and cannot drop a file-level defect [0.02ms]
(pass) settings repair reducer > starts every defect at leave and focus at zero [0.03ms]
(pass) settings repair reducer > refuses choices the focused defect does not offer and reports why [0.09ms]
(pass) settings repair reducer > clamps focus at both ends and clears a prior reason [0.05ms]
(pass) settings repair reducer > maps non-leave choices to repairs in defect order [0.06ms]
(pass) settings repair reducer > leave produces no repair [0.01ms]
(pass) settings repair reducer > empty defects make every action a no-op [0.02ms]

packages\orch\test\settings-shell.test.ts:
(pass) one editor, two files > both editors show the same rows, and a local value names the global value it replaces [6.84ms]
(pass) one editor, two files > orch settings saves to the global file, and every project without a local value gets it [14.41ms]
(pass) one editor, two files > a global save under a local value says the local value still applies [27.78ms]
(pass) one editor, two files > orch settings --local saves and clears in the local file and leaves the global file alone [12.19ms]
(pass) one editor, two files > orch settings --local refuses a global-only key [4.15ms]
(pass) one editor, two files > ctrl+d in orch settings clears the global value [8.85ms]
(pass) settings shell decisions > non-TTY takes the print path [0.11ms]
(pass) settings shell decisions > registered writes use the registry entry [7.99ms]
(pass) settings shell decisions > a committed choice shows its saved value on the next screen [11.85ms]
(pass) settings shell decisions > the a key flips whether an agent may write the focused row [11.47ms]
(pass) settings shell decisions > registry exposes writable subcommand entries [0.21ms]
(pass) the grant signer row > the signer shows first among the grants rows, as orchd holds it [2.76ms]
(pass) the grant signer row > with orchd silent, there is no signer row [2.39ms]
(pass) the grant signer row > the signer row takes no reset and is never agent-writable [3.13ms]

packages\orch\test\settings-thinking.test.ts:
(pass) orch settings thinking > writes the global default and reads back through loadSettings [10.55ms]
(pass) orch settings thinking > writes a per-harness override without disturbing the global default [7.19ms]
thinking  xhigh
(pass) orch settings thinking > the command sets the level a user names [447.61ms]
thinking (pi)  low
(pass) orch settings thinking > the command sets a per-harness level with --harness [443.04ms]
(pass) orch settings thinking > a level orch does not know is refused, naming the valid levels [1761.22ms]
(pass) orch settings thinking > clearing a per-harness override falls back to the global default [14.84ms]

packages\orch\test\settings-unknown-keys.test.ts:
(pass) a key this build does not declare > a key another build wrote is ignored on read [10.88ms]
(pass) a key this build does not declare > a typo is refused and names the key it misspells [5.97ms]
(pass) a key this build does not declare > a bad value on a declared key still fails [7.81ms]
(pass) a key this build does not declare > a write keeps the keys another build wrote on disk [17.85ms]

packages\orch\test\settings-view.test.ts:
(pass) settings view > visibleEntryIndices matches key and group case-insensitively [0.24ms]
(pass) settings view > visibleEntryIndices matches the shown value, so a search finds a setting by what it holds [0.03ms]
(pass) settings view > windowBounds keeps the focus inside the budget and clamps at both ends [0.04ms]
(pass) settings view > frame shows group headers, values, provenance tags, and the focused help [0.46ms]
(pass) settings view > a local value says it overrides the global one, and its focused row shows the global value [0.08ms]
(pass) settings view > frame with a filter narrows the list and draws the filter line [0.05ms]
(pass) settings view > frame in search mode draws the search line with a cursor and the search keybar [0.04ms]
(pass) settings view > frame reports an empty filter match instead of a blank screen [0.02ms]
(pass) settings view > a long list is windowed with more-above/more-below markers [0.32ms]
(pass) settings view > overlays render choices, checkboxes, and input with error [0.15ms]
(pass) settings view > a checkbox row shows what its choice carries [0.03ms]
(pass) settings view > displayValue keeps scalars bare and JSON-encodes shapes [0.02ms]

packages\orch\test\settings-watch.test.ts:
(pass) watchSettings > loads initially and applies a valid edit after the debounce [27.05ms]
(pass) watchSettings > keeps the last-good settings, warns once, and recovers [403.76ms]
(pass) watchSettings > reloads when asked, without a settings edit [26.58ms]
(pass) watchSettings > stop prevents further callbacks [411.79ms]

packages\orch\test\settings-write-rpc.test.ts:
(pass) settings-write RPC > peer write lands [13.64ms]
(pass) settings-write RPC > peer cannot change grant approval settings [2.83ms]
(pass) settings-write RPC > concurrent different-key writes retain both [12.04ms]
(pass) settings-write RPC > linked host writes require operator [2.32ms]
(pass) settings-write RPC > operator write returns changed text [11.71ms]

packages\orch\test\settings.test.ts:
(pass) loadSettings > loads per-harness default forms and rejects unknown forms [10.08ms]
(pass) loadSettings > refuses to invent settings when settings.json is missing [1.18ms]
(pass) loadSettings > requires a top-level runtime and never defaults it [11.48ms]
(pass) loadSettings > rejects an unrecognized runtime naming the accepted values [12.04ms]
(pass) loadSettings > a runtime misplaced under defaults is not the declared runtime [3.98ms]
(pass) loadSettings > reads the declared runtime [1.97ms]
(pass) loadSettings > parses every supported settings section [4.63ms]
(pass) loadSettings > reads question re-ask and retention sweep settings [2.43ms]
(pass) loadSettings > rejects a file without the current schemaVersion [2.25ms]
(pass) loadSettings > rejects invalid JSON loudly [1.55ms]
(pass) loadSettings > names the key path for invalid fields [10.55ms]
(pass) loadSettings > rejects a misspelled settings key by name [4.93ms]
(pass) loadSettings > parses models.allowed as a per-harness pattern map [7.29ms]
(pass) loadSettings > loads the fleet keys [8.27ms]
(pass) loadSettings > a key far from every declared key is ignored, never read as a setting [54.80ms]
(pass) loadSettings > rejects legacy notify type and unknown ids [16.91ms]
(pass) loadSettings > applies every settings default when sections are absent [2.11ms]
(pass) loadSettings > preserves configured values while defaulting each missing section value [10.73ms]
(pass) loadSettings > rejects non-positive and non-integer retention windows [11.82ms]
(pass) loadSettings > rejects a host without dest [9.27ms]
(pass) loadSettings > rejects an unknown id in enabled.adapters [2.26ms]
(pass) loadSettings > rejects defaults.adapter not present in enabled.adapters [1.75ms]
(pass) loadSettings > reads the council's models [9.59ms]
(pass) loadSettings > a harness with no allowlist takes any council model [7.43ms]
(pass) loadSettings > rejects when settings.json is absent but a legacy config.toml exists [1.15ms]
(pass) allowedModelPatterns > restricts nothing when settings contain no patterns [2.13ms]
(pass) allowedModelPatterns > returns the configured patterns when set [1.67ms]
(pass) writeSettingsRuntime > records the runtime as a top-level scalar with no defaults or enabled entry [1.99ms]
(pass) writeSettingsRuntime > re-recording the same runtime leaves the file unchanged [4.48ms]
(pass) writeSettingsRuntime > a different runtime replaces the single value in place [3.48ms]
(pass) reapUnreadableSettings > moves an out-of-schema file aside so setup can re-record [4.47ms]
(pass) reapUnreadableSettings > leaves a readable file alone [1.78ms]
(pass) writeSettingsEnabled > round-trips both provider arrays [11.75ms]
(pass) writeSettingsDefault > creates settings.json with the schemaVersion stamp and records entries [11.05ms]
(pass) writeSettingsDefault > replaces an existing entry without disturbing other sections [10.32ms]
(pass) writeSettingsDefault > is idempotent when rewriting the same value [8.49ms]
(pass) writeSettingsDefault > refuses to write through an out-of-version settings file [3.02ms]
(pass) writeSettingsDefault > switches defaults.adapter between two enabled ids and loads clean [12.89ms]
(pass) writeSettingsFullTree > round-trips defaults without inventing max_agents_total [11.96ms]
(pass) settings precedence > uses the fallback when settings.json omits a setting [2.13ms]
(pass) settings precedence > uses the settings.json value over the fallback [1.70ms]
(pass) settings precedence > uses an explicit flag over settings.json [0.04ms]
(pass) resolveWithSource > puts the project between the flag and the install [0.05ms]
(pass) resolveWithSource > ignores a settings.json value with the wrong shape [0.03ms]
(pass) resolveWithSource > reports the winning source at each precedence level [0.02ms]
(pass) models.preferred and models.allowed are independent > loadSettings parses a per-harness preferred quicklist [1.74ms]
(pass) models.preferred and models.allowed are independent > an absent preferred map normalizes to an empty map, not to allowed [9.05ms]
(pass) models.preferred and models.allowed are independent > writing one list leaves the other byte-for-value intact [29.69ms]
(pass) models.preferred and models.allowed are independent > a default model always joins its harness's allowlist [36.44ms]
(pass) models.preferred and models.allowed are independent > an empty list is recorded as no list at all, so a cleared picker really clears [11.61ms]
(pass) models.preferred and models.allowed are independent > the full tree seeds both maps when absent and preserves both when present [23.09ms]
(pass) models.preferred and models.allowed are independent > the allowlist gate reads models.allowed only [7.24ms]

packages\orch\test\setup-flags.test.ts:
(pass) setup model flags > rejects a bare model when multiple harnesses are selected [1.36ms]
(pass) setup model flags > binds each model flag to its own harness [4.46ms]
(pass) setup model flags > allows a bare model for one harness [0.03ms]
(pass) setup model flags > rejects a model bound to an unselected harness [0.17ms]
(pass) setup model flags > rejects duplicate model flags for one harness [0.03ms]

packages\orch\test\setup-io.test.ts:
(pass) setup prompt answer validation > refuses a single answer that was not offered [0.09ms]
(pass) setup prompt answer validation > refuses multi-select answers containing an unoffered value [2.72ms]

packages\orch\test\setup-notifiers.test.ts:
(pass) notifier setup logic > probes the built-in adapters [6.90ms]
(pass) notifier setup logic > lists unavailable notifiers with remediation and disables selection [0.13ms]
(pass) notifier setup logic > collects only declared fields and rejects a missing webhook URL [0.07ms]
(pass) notifier setup logic > renders a command entry that loadSettings can parse [3.29ms]
(pass) notifier setup logic > builds valid entries and reports invalid selections [0.09ms]
(pass) notifier setup logic > renders a sink for one plexer by its id, and refuses an id no sink has [0.06ms]

packages\orch\test\setup-smoke.test.ts:
(pass) runSetupSmoke (12.5) > a clean round-trip returns true and reports orch can deliver work [0.77ms]
(pass) runSetupSmoke (12.5) > the agent is launched on the prompt it built [0.33ms]
(pass) runSetupSmoke (12.5) > an agent that launches but yields no result times out and fails non-zero [0.77ms]
(pass) runSetupSmoke (12.5) > a rejected spawn fails loudly and never polls for a result [0.77ms]

packages\orch\test\setup-wizard.test.ts:
(pass) setup model picker > switches large catalogues to searchable bounded mode and preserves effort [0.21ms]
(pass) setup model picker > keeps the compact selector for small catalogues [0.05ms]
(pass) setup model list picker > large catalogues use the bounded searchable multiselect [0.22ms]
(pass) setup model list picker > the prompt names both jobs the list does, and that an empty one forbids nothing [0.05ms]
(pass) setup model list picker > every row shows the harness's own model name, not only the focused one [0.06ms]
(pass) setup model list picker > the council prompt names the harness, and that an empty pick seats nobody from it [0.11ms]
(pass) setup model list picker > a member recorded under the concrete name the harness now runs as an alias stays checked [0.08ms]
(pass) setup model list picker > the thinking prompt names the member and its harness, offers every level, and starts on the current one [0.08ms]
(pass) setup model list picker > stored values start checked, and clearing them returns an empty selection [0.09ms]

packages\orch\test\shell.test.ts:
(pass) shell rendering > posix quotes each argument, so a space or a quote stays one argument [0.04ms]
(pass) shell rendering > cmd wraps each argument in double quotes and doubles a quote in it [0.01ms]
(pass) shell rendering > a posix launch line sets the env and removes what it dropped [0.04ms]
(pass) shell rendering > a cmd launch line sets each variable first [0.04ms]

packages\orch\test\skill-store-and-links.test.ts:
(pass) skill store and harness links > writes real files to the store and links each harness dir into it [12.99ms]
(pass) skill store and harness links > replaces a real directory left in a harness dir with a link into the store [7.40ms]
(pass) skill store and harness links > doctor reports a harness dir holding a real directory instead of a link [11.36ms]
(pass) skill store and harness links > doctor reports a stale store and its fix reinstalls the packaged skill [21.91ms]
(pass) skill store and harness links > doctor passes once every harness dir links into the store [15.16ms]
(pass) skill store and harness links > doctor skips when the user turned the skill install off [3.59ms]

packages\orch\test\space-policy.test.ts:
(pass) a space is user-created, and absence falls back to the repo root > placing an agent in a space nobody created is refused, not minted [53.42ms]
(pass) a space is user-created, and absence falls back to the repo root > two unspaced agents in the SAME repo root can reach each other [51.23ms]
(pass) a space is user-created, and absence falls back to the repo root > two unspaced agents in DIFFERENT repo roots cannot [57.31ms]
(pass) a space is user-created, and absence falls back to the repo root > an agent placed in no space reports none, even inside a plexer workspace [51.67ms]
(pass) a space is user-created, and absence falls back to the repo root > recording a spawn never conjures the space it names [52.81ms]
(pass) a space is user-created, and absence falls back to the repo root > a space still walls, and it outranks the repo root [57.62ms]
(pass) space policy > reads the space from the environment satellite, and absence is null [58.25ms]
(pass) space policy > resolves space names through records and functions [0.16ms]
(pass) space policy > compares agents by the space each is composed into [55.85ms]
(pass) space policy > enforces the space wall across every plexer alike [52.93ms]
(pass) space policy > scopes agents to the current space [53.07ms]
(pass) space policy > a null current space leaves items unscoped [48.07ms]
(pass) space policy > 2.7 status displays the composed space, not text sliced from a key [57.42ms]
(pass) space policy > 6.6 structured identity drives status and policy, not serialized key text [55.85ms]

packages\orch\test\space-walls.test.ts:
(pass) space helpers > reads space ids from the environment satellite, never from the key [1.03ms]
(pass) space helpers > an agent that moves space keeps its identity and reports the new space [1.14ms]
(pass) space helpers > derives an entity space from the store [0.09ms]
(pass) space helpers > returns the same entities when all spaces are requested [0.27ms]
(pass) space wall writes > allows a write within the same space [0.03ms]
(pass) space wall writes > denies a cross-space write with both spaces in the reason [0.03ms]
(pass) space wall writes > applies the same wall rule whatever plexer the agents sit in [0.07ms]
(pass) space wall writes > allows a cross-space write with an explicit override
(pass) space wall writes > allows unplaced targets
(pass) the repo-root wall and other hosts > an agent on another host is never walled off by a path on this machine's disk [59.34ms]

packages\orch\test\spawn-identity.test.ts:
(pass) one key per pane spawn (12.1) > identity is an opaque minted id ΓÇö never the name, never the pane handle [438.25ms]
(pass) one key per pane spawn (12.1) > a name freed by a dead agent is reusable, and the two agents differ in identity [781.54ms]
(pass) one key per pane spawn (12.1) > a spawned agent resolves to exactly one control-target candidate [425.76ms]
(pass) A1: spawn registration records the space as an environment axis > a spawn into a space writes agent_spaces, and the composer reads it back [56.65ms]
(pass) A1: spawn registration records the space as an environment axis > a spawn stating no space records NO ROW ΓÇö a missing axis is a missing row [53.81ms]
(pass) A1: spawn registration records the space as an environment axis > moving an agent to another space closes the old interval and keeps its identity [56.43ms]

packages\orch\test\spawn-limits.test.ts:
(pass) spawn limits > schema loads global and workspace caps [6.93ms]
(pass) spawn limits > rejects invalid cap %s with file and key [9.17ms]
(pass) spawn limits > rejects invalid cap %s with file and key [8.11ms]
(pass) spawn limits > rejects invalid cap %s with file and key [2.41ms]
(pass) spawn limits > omitted fleet caps normalize to defaults [2.00ms]
(pass) spawn limits > global boundary refusal data counts the whole request [70.39ms]
(pass) spawn limits > one workspace may use the full global allotment [59.11ms]
(pass) spawn limits > workspace cap is independent of global headroom [60.93ms]
(pass) spawn limits > uncapped space is bounded only by global count [54.77ms]
(pass) spawn limits > the total is this host's: agents the fleet runs on another host leave its headroom whole [63.48ms]
(pass) spawn limits > a space cap counts the space's agents on every host [61.79ms]
(pass) spawn limits > foreign pack members do not consume the caller's pack cap [71.01ms]
(pass) spawn limits > an agent whose recorded process is gone frees capacity [53.86ms]
(pass) spawn limits > foreign panes never count [54.87ms]
(pass) spawn limits > doctor reports an unsatisfiable workspace cap without a fix [2.80ms]
(pass) spawn limits > doctor accepts satisfiable limits [7.09ms]

packages\orch\test\spawn-name-list.test.ts:
(pass) spawn names every agent positionally, at creation > the positional arguments are the names, one per pane [0.16ms]
(pass) spawn names every agent positionally, at creation > the pane count is how many names were given [0.02ms]
(pass) spawn names every agent positionally, at creation > spawning with no name at all is refused with the spec's usage [0.46ms]
(pass) spawn names every agent positionally, at creation > a bare count is not a name and is refused [0.04ms]
(pass) spawn names every agent positionally, at creation > the same name twice would collide, so it is refused before anything is created [0.04ms]
(pass) spawn names every agent positionally, at creation > every name is validated, so one bad name creates nothing [0.04ms]
(pass) spawn names every agent positionally, at creation > --name is gone: naming is positional, so the flag is an unknown flag [0.06ms]
(pass) spawn names every agent positionally, at creation > claimSpawnNames takes the resolved names and asserts each is free [45.55ms]

packages\orch\test\spawn-names.test.ts:
(pass) agent name validation > rejects names outside herdr's naming rule [0.26ms]
(pass) agent name validation > accepts lowercase names with hyphens and underscores [0.03ms]
(pass) a live name is claimed and a dead one is released > a live agent holds its name against a second spawn [59.45ms]
(pass) a live name is claimed and a dead one is released > a dead agent frees its name [51.19ms]
(pass) a live name is claimed and a dead one is released > another space's agent never blocks a name here [49.83ms]
(pass) name scope follows the agent's current space, not its birthplace > moving an agent moves the name it holds [52.03ms]
(pass) name scope follows the agent's current space, not its birthplace > the collision names the agent by its minted id [54.48ms]

packages\orch\test\spawn-placement.test.ts:
(pass) outside every plexer, spawn is headless unless the human chose one > a plexer orch only probed, from a plain terminal, spawns headless [9.84ms]
(pass) outside every plexer, spawn is headless unless the human chose one > a chosen plexer stays selected and its home is what the human grants [9.21ms]
(pass) outside every plexer, spawn is headless unless the human chose one > a chosen plexer that cannot open a home still falls back to headless [10.94ms]
(pass) outside every plexer, spawn is headless unless the human chose one > a caller recorded inside the plexer stays in it, chosen or not [6.96ms]
(pass) outside every plexer, spawn is headless unless the human chose one > a named space is placement enough: no chosen backend needed [10.67ms]
(pass) spawn resolves orch's space and the plexer's workspace apart (E8, E9, E10) > a named space is orch's own id, and the workspace is its RECORDED home [79.41ms]
(pass) spawn resolves orch's space and the plexer's workspace apart (E8, E9, E10) > with no space, orch INSIDE the plexer spawns beside itself and opens nothing [60.99ms]
(pass) spawn resolves orch's space and the plexer's workspace apart (E8, E9, E10) > a caller INSIDE the plexer whose recorded place is gone resolves no coordinate, never another [64.12ms]
(pass) spawn resolves orch's space and the plexer's workspace apart (E8, E9, E10) > a caller INSIDE the plexer with NO orch identity (a human's pane) spawns beside itself [59.01ms]
(pass) spawn resolves orch's space and the plexer's workspace apart (E8, E9, E10) > with no space and orch OUTSIDE the plexer, the PACK gets its own marked home [116.15ms]
(pass) spawn resolves orch's space and the plexer's workspace apart (E8, E9, E10) > the same pack spawning again reuses its home and asks the human nothing [114.11ms]
(pass) spawn resolves orch's space and the plexer's workspace apart (E8, E9, E10) > an environment that holds nothing answers with an absence, never a refusal [58.71ms]
(pass) spawn resolves orch's space and the plexer's workspace apart (E8, E9, E10) > a space with no home HERE places the fleet without borrowing another plexer's [74.00ms]
(pass) a human's approval to open a home is spent only by a home that opened > asking whether a home is approved spends nothing [123.68ms]
(pass) a human's approval to open a home is spent only by a home that opened > a home that fails to open leaves the approval for the retry [149.57ms]
(pass) a human's approval to open a home is spent only by a home that opened > a spent approval records no home [74.92ms]

packages\orch\test\spawn-policy.test.ts:
(pass) spawn policy caps > spawn, dispatch, reset, and model share one resolved tuning [8.72ms]
(pass) spawn policy caps > an agent's own pin outranks the default and only this command's flags outrank the pin [7.06ms]
(pass) spawn policy caps > launch env uses the minted agent id name [0.08ms]
(pass) spawn policy caps > worker prompt depth > root worker maySpawn follows max_depth [0.05ms]
(pass) spawn policy caps > allows a pack spawn while under the cap [0.26ms]
(pass) spawn policy caps > blocks an at-cap spawn and offers dispatch or the pack queue [0.08ms]
(pass) spawn policy caps > a slave may not spawn by default: fleet.max_depth is 1 [0.04ms]
(pass) spawn policy caps > fleet.max_depth 2 lets a slave spawn and refuses its child [0.06ms]
(pass) spawn policy caps > reads a pack cap override from settings [8.90ms]
(pass) spawn policy caps > a tab holds at most fleet.max_agents_per_tab agents, counting what it already holds [7.73ms]
(pass) spawn policy caps > a refused cmdSpawn makes no name, registry, or queue mutation [77.19ms]

packages\orch\test\spawn-preferred-models.test.ts:
(pass) the preferred quicklist reaches every launch route > a pane spawn hands the exact array to the backend [410.95ms]
(pass) the preferred quicklist reaches every launch route > two created agents retain their own model tuning [761.26ms]
(pass) the preferred quicklist reaches every launch route > an unconfigured quicklist stays empty rather than becoming a default one [472.05ms]
(pass) the preferred quicklist reaches every launch route > a restart's argv carries the model and the quicklist [1.12ms]
(pass) the preferred quicklist reaches every launch route > a headless launch forwards the quicklist into the adapter's own options [543.59ms]
(pass) orchd takes only the read-only request on a spawn-headless > accepts no request, and a request with or without an out directory [1.65ms]
(pass) orchd takes only the read-only request on a spawn-headless > refuses an absent request, a blank out directory, and a value that is not a request [0.15ms]
(pass) orchd takes only the read-only request on a spawn-headless > a policy the asking host sends is dropped: the launching host builds its own [0.04ms]

packages\orch\test\spawn-registry.test.ts:
(pass) spawn agent registration > records exactly one open form interval in the registration transaction [56.06ms]
(pass) spawn agent registration > writes the hub, environment, tuning, and lease [57.10ms]
(pass) spawn agent registration > an agent that states no plexer and no handle gets neither row [47.10ms]
(pass) spawn agent registration > worktree row is present only for a worktree launch [48.78ms]
(pass) spawn agent registration > an unknown or absent spawner produces a root pack of one and no lease [48.02ms]

packages\orch\test\spawn-tab-label.test.ts:
(pass) spawn rolls a tab label when --tab names none > both word lists hold 50 distinct short lowercase words [1.09ms]
(pass) spawn rolls a tab label when --tab names none > a label is <first>-<second>-<NN>, numbered 01 to 99 [0.21ms]
(pass) spawn rolls a tab label when --tab names none > a source that returns 1 still lands on the last word and number [0.01ms]
(pass) spawn rolls a tab label when --tab names none > a label a live tab carries is rerolled [0.07ms]
(pass) spawn rolls a tab label when --tab names none > a spawn that never rolls a free label is refused with the fix [7.40ms]
(pass) spawn rolls a tab label when --tab names none > only tabs holding a live agent on this plexer are taken; a dead agent's tab is free [0.48ms]

packages\orch\test\spawn-traits.test.ts:
(pass) a spawn's start-up signal follows the form > an acp agent is up when its session link attaches [0.09ms]
(pass) a spawn's start-up signal follows the form > an opencode server agent is up when its session link attaches [0.01ms]
(pass) a spawn's start-up signal follows the form > an opencode tui agent is up when its session link attaches [0.02ms]
(pass) a spawn's start-up signal follows the form > a codex tui agent has no start-up signal [0.01ms]
(pass) a spawn's start-up signal follows the form > a claude tui agent is up when its bridge attaches [0.02ms]
(pass) a spawn's start-up signal follows the form > a claude tui agent on the hooks is up when its hooks report its start, and takes no model pin [0.03ms]
(pass) a spawn's start-up signal follows the form > a pi agent is up when its bridge attaches, in any form [0.03ms]

packages\orch\test\spawn-viewers.test.ts:
(pass) a far spawn shows each agent in a pane of the caller's plexer > a new tab: the first agent takes its root place, the next splits beside it, each running orch attach [40.86ms]
(pass) a far spawn shows each agent in a pane of the caller's plexer > --tab naming an open tab fills it [1.53ms]
(pass) a far spawn shows each agent in a pane of the caller's plexer > --tab naming a new tab opens it named for the host its agents run on [42.80ms]
(pass) a far spawn shows each agent in a pane of the caller's plexer > a tab without room refuses the spawn before anything launches [1.51ms]
(pass) a far spawn shows each agent in a pane of the caller's plexer > a pane that fails costs that pane only [44.63ms]
(pass) no plexer here, no pane > a caller in no plexer gets no viewer plan [1.35ms]
(pass) no plexer here, no pane > a caller in an environment that opens no place a person can see gets none [1.05ms]
(pass) an agent held here shows in a pane of the caller's plexer > a caller in a plexer gets one pane requested, running orch attach for the agent [38.79ms]
(pass) an agent held here shows in a pane of the caller's plexer > a caller in no plexer gets none [2.01ms]
(pass) an agent held here shows in a pane of the caller's plexer > an agent placed in a pane gets none [1.13ms]

packages\orch\test\status-filter-columns.test.ts:
(pass) orch status --hide on columns > drops the named columns from the default table [0.48ms]
(pass) orch status --hide on columns > a hidden owner column leaves no shared-owner footer [0.07ms]
(pass) orch status --hide on columns > drops the named columns from the human table [0.07ms]
(pass) orch status --hide on columns > drops the same facts from a JSON row [0.05ms]

packages\orch\test\status-headless.test.ts:
(pass) headless status visibility > drops an exited agent that finished, however much it recorded [0.08ms]
(pass) headless status visibility > --hide removes the states it names; --agent brings one dead agent back [0.08ms]
(pass) headless status visibility > --hide drops live rows in the states it names [0.05ms]
(pass) headless status visibility > drops a dead row with no result or terminal state [0.02ms]
(pass) headless status visibility > keeps a live row [0.02ms]
(pass) headless status visibility > --all widens the scope without resurrecting empty dead rows [0.01ms]
(pass) headless status visibility > reports the number of live agents outside the caller's ownership [0.03ms]

packages\orch\test\status-linked-host.test.ts:
(pass) status lists an agent on a linked host from its reference, unknown until its host reports, with no pid [50.05ms]
(pass) a far agent reads the state its host's events last reported while the link is up [51.63ms]
(pass) a far agent whose host was never reached reads unknown and says so [57.47ms]
(pass) a far agent whose link dropped reads unknown with when its host was last seen [62.01ms]
(pass) a far agent whose link dropped keeps the state its host last reported, marked unconfirmed [54.90ms]
(pass) the liveness tick never marks a far agent on a downed link exited, nor reaps it [85.85ms]
(pass) a far agent's event is published here naming the session here that spawned and holds it [53.95ms]

packages\orch\test\status-live.test.ts:
(pass) live status renderer > renders a clear screen, timestamped header, and table body [0.46ms]
(pass) live status renderer > renders a refresh failure in the header area [0.11ms]
(pass) live status renderer > coalesces a burst into one pending follow-up refresh [0.25ms]
(pass) live status renderer > keeps the existing table renderer available [0.07ms]

packages\orch\test\status-owner-column.test.ts:
(pass) the rendered status table carries the owner column > each row's OWNER cell holds that row's lease fact, named through the fleet's names [0.62ms]
(pass) the rendered status table carries the owner column > the caller row shows no owner, and its lease does not affect the other rows' column [0.28ms]
(pass) the rendered status table carries the owner column > when every other row is held by the caller, omit owner column and footer [0.11ms]
(pass) the rendered status table carries the owner column > shows the shared-owner footer when a caller-held row is not owned [0.08ms]
(pass) the rendered status table carries the owner column > shows an unknown fallback as '-' only on the caller row [0.19ms]
(pass) the rendered status table carries the owner column > a holder with no name falls back to its id [0.15ms]
(pass) the rendered status table carries the owner column > a dead holder reads as unleased under a table that all shares one owner [0.08ms]

packages\orch\test\status-renders-one-row-shape.test.ts:
(pass) status rendering has one row shape and one table renderer > task and last text use the same spelling in the row and table cell [1.72ms]
(pass) status rendering has one row shape and one table renderer > local and remote rows share the renderer; remote adds only HOST [0.20ms]
(pass) status rendering has one row shape and one table renderer > the fleet builds one row per presence record and needs no caller to do it [80.42ms]

packages\orch\test\status-unleased.test.ts:
(pass) status owner rendering > leased by a live holder shows that holder [57.43ms]
(pass) status owner rendering > a dead holder is shown as unleased with the holder gone [57.32ms]
(pass) status owner rendering > an agent never leased shows no orch driving it [56.11ms]

packages\orch\test\store-agent-rows.test.ts:
(pass) agent store rows > insertAgent writes both NULL; agentById reads both back [60.24ms]
(pass) agent store rows > insertAgent materializes the provenance root [54.92ms]
(pass) agent store rows > endAgent records who closed it, nullable for death [53.91ms]
(pass) agent store rows > liveAgents excludes agents with an ending [52.97ms]
(pass) agent store rows > packMembers selects the materialized root [52.91ms]
(pass) agent store rows > unknown harness is rejected by the foreign key [77.14ms]
(pass) agent store rows > unknown spawnedBy is rejected by the foreign key [46.06ms]
(pass) agent store rows > label maps both null and a value [56.87ms]
(pass) agent store rows > created_at is an INTEGER epoch millisecond [55.68ms]
(pass) agent store rows > worktreeOf distinguishes repo agents from worktree agents [58.34ms]
(pass) agent store rows > renameAgent is id-keyed and leaves identity history unchanged [60.88ms]
(pass) agent store rows > lookup ensure operations are insert-or-ignore [53.52ms]
(pass) agent store rows > childrenOf returns direct descendants [53.60ms]

packages\orch\test\store-catalogue.test.ts:
(pass) catalogue rows > empty store reads an empty Map [42.37ms]
(pass) catalogue rows > write then read round-trips binary, at and stdout [55.53ms]
(pass) catalogue rows > writing the same command twice keeps one row with newer values [53.82ms]
(pass) catalogue rows > an entry with empty stdout is not stored [48.82ms]
(pass) catalogue rows > clearCatalogues empties the store [58.36ms]
(pass) catalogue rows > two commands coexist and updating one does not touch the other [55.89ms]
(pass) model catalogue binary stamp > a stored answer from the same binary is served without asking [66.01ms]
(pass) model catalogue binary stamp > a stored answer from another binary is asked again and replaced [203.01ms]

packages\orch\test\store-connection-guards.test.ts:
(pass) store migration guards > a store predating the migrations is refused, not rebuilt over [58.50ms]
(pass) store migration guards > names live workers as the thing to close before rebuilding [132.11ms]
(pass) a store replaced under an open connection > a store nobody opened, or one left in place, is not replaced [42.75ms]
(skip) a store replaced under an open connection > a deleted or rebuilt file is replaced, and reopening reads the new one
(pass) a slave never reaps or recreates the store > a spawned agent hitting a schema-mismatched store errors and mutates nothing [84.29ms]
(pass) a slave never reaps or recreates the store > a recreate is refused while a live worker exists, for the user too [90.90ms]
(pass) a slave never reaps or recreates the store > a live terminal or harness session never blocks a recreate: it registers again [67.82ms]
(pass) a slave never reaps or recreates the store > the user may recreate once nothing is live [109.88ms]
(pass) a slave never reaps or recreates the store > a spawned agent is refused a recreate even with nothing live [52.17ms]

packages\orch\test\store-council-rows.test.ts:
(pass) council rows > stores a council and its members [62.37ms]
(pass) council rows > refuses a second council in the same directory [52.28ms]
(pass) council rows > a missing member leaves no council behind [54.45ms]
(pass) council rows > tracks the newest review round [53.44ms]
(pass) council rows > returns a waiting review with its council [53.85ms]
(pass) council rows > settles a score once [56.99ms]
(pass) council rows > settles a problem without a score [60.69ms]
(pass) council rows > allows one review per member per round [54.30ms]
(pass) council rows > orders reviews by round then member [50.46ms]
(pass) council rows > closes a council once [57.43ms]

packages\orch\test\store-events.test.ts:
(pass) event store rows > appendEvent assigns increasing sequence numbers and round-trips payload [50.77ms]
(pass) event store rows > appendEvent keeps sequence numbers across store reopen [85.23ms]
(pass) event store rows > pruned sequence numbers are never reused [56.57ms]
(pass) event store rows > selectEventsSince filters by sequence, orders ascending, and honours limit [59.71ms]
(pass) event store rows > oldestEventSeq reports undefined when empty and the surviving lowest sequence after pruning [51.88ms]

packages\orch\test\store-extension-rows.test.ts:
(pass) an agent's extension > an agent orch did not launch runs its harness's default [55.34ms]
(pass) an agent's extension > an agent runs the extension its spawn recorded [51.79ms]
(pass) an agent's extension > a recorded extension the harness does not offer is malformed [48.94ms]
(pass) an agent's extension > a restart onto another harness moves the recorded extension [54.56ms]
(pass) the extension a launch runs > no setting runs the newest extension the installed harness is new enough for [0.53ms]
(pass) the extension a launch runs > a harness too old for every extension is refused with the version the oldest one needs [0.18ms]
(pass) the extension a launch runs > a harness that does not say its version runs the first extension [0.03ms]
(pass) the extension a launch runs > the setting picks one the harness offers [0.05ms]
(pass) the extension a launch runs > a setting that names an extension the installed harness is too old for is refused [0.04ms]
(pass) the extension a launch runs > a setting the harness does not offer is refused with the ones it offers [0.05ms]
(pass) the extension a launch runs > the harness is asked its version with the command timeout it is given [0.10ms]

packages\orch\test\store-identity.test.ts:
(pass) hello agent identity rows > reuses the live agent for the same session process and mints for another [56.85ms]
(pass) hello agent identity rows > first sight creates a named root agent and open process row [53.81ms]
(pass) hello agent identity rows > each path that makes a row stores its kind [72.17ms]

packages\orch\test\store-instants.test.ts:
(pass) epoch-millisecond store instants > a lease records its holding as an integer instant [62.19ms]
(pass) epoch-millisecond store instants > agents order numerically by their creation instant, never lexically [50.15ms]
(pass) epoch-millisecond store instants > all time-named columns use integer declarations [0.72ms]

packages\orch\test\store-interval-rows.test.ts:
(pass) interval satellites > only one open interval is allowed [50.09ms]
(pass) interval satellites > half-open adjacency is legal [52.66ms]
(pass) interval satellites > clearSpace closes without opening [50.99ms]
(pass) interval satellites > agent plexer is immutable one-shot [54.16ms]
(pass) interval satellites > form changes keep interval history and agents without forms have none [60.82ms]
(pass) interval satellites > process restart history closes at the successor since [51.93ms]
(pass) interval satellites > process rows carry host and process identity [51.02ms]
(pass) interval satellites > process start_token round-trips [52.16ms]
(pass) interval satellites > space move history closes at the successor since [81.97ms]
(pass) interval satellites > tuning change history closes at the successor since [62.90ms]
(pass) interval satellites > handle history preserves each renumbered handle [49.03ms]
(pass) interval satellites > interval instants are stored as INTEGER values [56.09ms]
(pass) interval satellites > process wrapper rolls back predecessor close when successor fails [69.05ms]
(pass) interval satellites > space wrapper rolls back predecessor close when successor fails [50.69ms]
(pass) interval satellites > tuning carries model and nullable thinking [51.10ms]

packages\orch\test\store-lane-rows.test.ts:
(pass) agent lanes > an agent with no row is in no lane [49.87ms]
(pass) agent lanes > reads the recorded lane [53.90ms]
(pass) agent lanes > a lane is set once [49.05ms]

packages\orch\test\store-lease-rows.test.ts:
(pass) agent lease rows > fencing ids are monotonic across agents and never reused after reap [51.26ms]
(pass) agent lease rows > a second open lease is rejected [46.50ms]
(pass) agent lease rows > release and expiry close rows with matching reason and exact until [48.87ms]
(pass) agent lease rows > handoff closes current and inserts a newer row without changing prior facts [53.05ms]
(pass) agent lease rows > adoption closes prior and inserts a strictly newer adopter row [48.99ms]
(pass) agent lease rows > adoption with no open lease is plain acquire and leaves closed history untouched [48.93ms]
(pass) agent lease rows > handoff rolls back close when successor insert fails [55.40ms]
(pass) agent lease rows > wrong-holder release and handoff are rejected [51.63ms]
(pass) agent lease rows > an agent cannot lease itself [53.02ms]
(pass) agent lease rows > expiry inserts nothing new [51.50ms]
(pass) agent lease rows > reads return only open rows [48.41ms]

packages\orch\test\store-outbox.test.ts:
(pass) outbox store rows > inserts pending messages and orders them by creation time [52.66ms]
(pass) outbox store rows > reports one message's pending state [59.26ms]
(pass) outbox store rows > bumps attempts and hides a message until its next attempt time [52.93ms]
(pass) outbox store rows > deletes delivered messages older than the cutoff [51.79ms]

packages\orch\test\store-queue.test.ts:
(pass) queue facade storage > state is derived from attempts rather than stored on tasks [53.98ms]
(pass) queue facade storage > retention deletes only settled tasks older than the cutoff [51.48ms]
(pass) queue facade storage > retention never removes a queued task based on its age [54.70ms]
(pass) queue facade storage > agent-scoped tasks become unrunnable when their agent ends [59.48ms]
(pass) queue facade storage > completed tasks stay done after their scope agent ends [59.09ms]
(pass) queue facade storage > a dead orch does not make a pack task unrunnable while a member lives [56.34ms]
(pass) queue facade storage > pack-scoped tasks become unrunnable when every pack member ends [57.65ms]

packages\orch\test\store-read-only-rows.test.ts:
(pass) read-only agents > an agent with no row [57.91ms]
(pass) read-only agents > reads the recorded output directory [50.81ms]
(pass) read-only agents > records no output directory [50.93ms]
(pass) read-only agents > a read-only record is one-shot [49.98ms]

packages\orch\test\store-rebuild-schema.test.ts:
(pass) rebuild schema > rebuild DDL inventory is exact [43.24ms]
(pass) rebuild schema > the store opens migrated, with foreign keys enabled [41.85ms]
(pass) rebuild schema > all twelve partial unique indexes allow only one open row [708.28ms]
(pass) rebuild schema > enforces foreign keys and agent checks [55.76ms]
(pass) rebuild schema > requires exactly one task scope [50.79ms]
(pass) rebuild schema > allows one open attempt only [53.04ms]
(pass) rebuild schema > enforces lease checks and one lease [50.96ms]
(pass) rebuild schema > remaining documented CHECKs and cascades are enforced [54.16ms]
(pass) rebuild schema > task_states derives queued claimed and outcomes [51.85ms]

packages\orch\test\store-runs.test.ts:
(pass) run rows > round-trips every field, including a structured result [53.09ms]
(pass) run rows > upsert updates a row while preserving its original start time [50.93ms]
(pass) run rows > orders by started time, filters by agent, and honours limit [49.40ms]
(pass) run rows > omits absent optional fields instead of returning null [50.56ms]
(pass) run rows > deletes only rows older than the cutoff and returns the count [47.31ms]
(pass) run rows > stays readable after the agent presence directory is deleted [62.72ms]

packages\orch\test\store-task-rows.test.ts:
(pass) task and attempt rows > malformed task rows are refused instead of handed back as typed data [50.73ms]
(pass) task and attempt rows > malformed attempt rows are refused instead of handing back NaN [53.21ms]
(pass) task and attempt rows > enqueue accepts exactly one typed scope and round-trips JSON opts [58.74ms]
(pass) task and attempt rows > queued tasks can be edited only by their enqueuer [65.92ms]
(pass) task and attempt rows > two concurrent claims have one winner and one index violation [72.13ms]
(pass) task and attempt rows > failed attempts remain in history and retries are new attempts [54.11ms]
(pass) task and attempt rows > settlement stores exact integer instants and outcome payloads [52.83ms]
(pass) task and attempt rows > task state precedence covers queued, claimed, failed, done and cancelled [55.56ms]
(pass) task and attempt rows > intakes are half-open history and duplicate open intake is rejected [45.37ms]

packages\orch\test\store-values.test.ts:
(pass) store row values > uses null for optional database values without JSON text [0.04ms]
(pass) store row values > sets only non-null fields [0.03ms]

packages\orch\test\store-write-queue.test.ts:
(pass) store write queue > reads a queued run in the same tick [52.45ms]
(pass) store write queue > closeAllStores drains queued writes [66.41ms]
(pass) store write queue > reports one record per queue drain [51.18ms]
(pass) store write queue > writes queued in a transaction are visible in its body [50.87ms]

packages\orch\test\thinking-resolution.test.ts:
(pass) thinking resolution > resolves every rung in priority order [11.47ms]
(pass) thinking resolution > bare model with no setting yields harness default [8.44ms]
(pass) thinking resolution > pi translates the resolved level through its thinking role [0.20ms]
(pass) thinking resolution > per-harness override beats global default [2.69ms]

packages\orch\test\tiling.test.ts:
(pass) planTilePlacement > a lone pane anchors the split to the only pane [0.07ms]
(pass) planTilePlacement > first_split rules the opening split, however the screen is shaped [0.07ms]
(pass) planTilePlacement > first_split longest-edge leaves the opening split to the tab's own shape [0.04ms]
(pass) planTilePlacement > a tab with no geometry to read still opens the way first_split says [0.03ms]
(pass) planTilePlacement > past the first split, the biggest pane halves its longer side whatever first_split says [0.10ms]
(pass) planTilePlacement > the biggest pane is the target, whatever the caller's own pane is [0.02ms]
(pass) planTilePlacement > equal panes resolve top-left first, so enumeration order cannot decide [0.02ms]
(pass) planTilePlacement > four agents land in a 2x2 grid, not four columns [0.20ms]
(pass) planTilePlacement > four agents on an ultrawide screen still land in a 2x2 grid [0.04ms]
(pass) planTilePlacement > first_split rows stacks the second agent, columns seats it alongside [0.03ms]
(pass) planTilePlacement > longest-edge on an ultrawide screen is the four-thin-columns layout first_split exists to avoid [0.02ms]
(pass) planTilePlacement > the same pane count yields the same grid whatever pane order the plexer reports [0.54ms]

packages\orch\test\tool-dir.test.ts:
(pass) toolDir > follows the tool's own env override [0.13ms]
(pass) toolDir > falls back to the default under the home folder [0.05ms]
(pass) toolDir > an empty override counts as unset [0.05ms]

packages\orch\test\tool-exec-retry.test.ts:
(pass) every command into a harness or plexer retries on timing, not on being wrong > observes each attempt at its end [14.44ms]
(pass) every command into a harness or plexer retries on timing, not on being wrong > a transient refusal is reattempted until it succeeds [11.87ms]
(pass) every command into a harness or plexer retries on timing, not on being wrong > a failure the caller calls permanent is thrown on the FIRST attempt, never retried [0.24ms]
(pass) every command into a harness or plexer retries on timing, not on being wrong > a tool that never recovers exhausts the budget and reports how many attempts it cost [30.64ms]
(pass) every command into a harness or plexer retries on timing, not on being wrong > the seam names no harness: the same policy drives a different binary [1.28ms]
(pass) every command into a harness or plexer retries on timing, not on being wrong > tmux with no server running fails once, never waiting on retries that cannot succeed [1.23ms]

packages\orch\test\tool-gate-rpc.test.ts:
(pass) tool-gate RPC handler > refuses an unknown agent before applying read-only rulings [56.50ms]
(pass) tool-gate RPC handler > runs an unlocked command without read-only env [57.94ms]
(pass) tool-gate RPC handler > locks a matching command and uses configured lock wait [54.93ms]
(pass) tool-gate RPC handler > refuses read-only Bash [56.82ms]
(pass) tool-gate RPC handler > allows read-only writes under the output directory and refuses other writes [59.19ms]
(pass) tool-gate RPC handler > does not refuse reads for a read-only agent [54.08ms]
(pass) tool-gate RPC handler > a gated command is refused until a human approves it, and the approval is spent once [149.67ms]
(pass) tool-gate RPC handler > with nothing chosen, a gated command stays refused: no plain approval reaches it [110.76ms]
(pass) tool-gate RPC handler > a gated command sent through orch lock by hand still needs the grant [85.27ms]
(pass) tool-gate RPC handler > a denied command is refused for a covered role, with no grant, only as the whole command [66.33ms]

packages\orch\test\transcript.test.ts:
(pass) lastAssistantFromJsonl > returns the last assistant text, skipping user and malformed lines [5.55ms]
(pass) lastAssistantFromJsonl > undefined for blank or empty input [0.04ms]
(pass) lastAssistantFromJsonl > an empty-content assistant does not overwrite an earlier real one [0.06ms]
(pass) assistantText > reads role-tagged records [0.02ms]
(pass) assistantText > reads the {type:'assistant'} envelope with a nested message [0.01ms]
(pass) assistantText > undefined for non-assistant roles
(pass) contentText empty-string part handling > empty parts drop out; real parts are joined without blank lines [0.03ms]
(pass) contentText empty-string part handling > an all-empty content array yields undefined [0.01ms]
(pass) contentText empty-string part handling > a bare empty string yields undefined

packages\orch\test\transfer-does-not-disturb.test.ts:
(pass) a transfer touches the lease and nothing else > a handoff changes the holder and leaves every other fact identical [66.28ms]
(pass) a transfer touches the lease and nothing else > the agent's process is not restarted or re-attached [61.26ms]
(pass) a transfer touches the lease and nothing else > no control write is delivered to the agent [64.71ms]
(pass) a transfer touches the lease and nothing else > adoption of an unheld agent disturbs it no more than a handoff does [66.47ms]
(pass) a transfer touches the lease and nothing else > the holding that ended is kept as history, not erased by the transfer [60.55ms]

packages\orch\test\unleased-agents.test.ts:
(pass) orphan agents > lists spawned agents with no live holder, never a root [69.53ms]

packages\orch\test\unleased-stays-adoptable.test.ts:
(pass) unleased and idle stays alive and adoptable (D3) > a decade of sweeps never ages out an unleased idle agent [60.99ms]
(pass) unleased and idle stays alive and adoptable (D3) > and it is still adoptable afterwards ΓÇö the point of keeping it [62.26ms]
(pass) unleased and idle stays alive and adoptable (D3) > the reap takes only agents whose process is GONE, never merely unleased ones [59.99ms]
(pass) unleased and idle stays alive and adoptable (D3) > repeated sweeps are stable: an unleased agent survives every one of them [62.77ms]

packages\orch\test\update.test.ts:
(pass) release versions > a later beta and a final release are newer than a beta [0.13ms]
(pass) checking for a release > reads the channel's dist-tag from the registry, scoped name encoded [1.14ms]
(pass) checking for a release > the installed release is not newer than itself [0.15ms]
(pass) checking for a release > stable reads npm's latest tag and never a beta [0.07ms]
(pass) checking for a release > beta takes a stable release newer than the newest beta [0.04ms]
(pass) checking for a release > a channel with no release yet says so, and stable points at beta [0.08ms]
(pass) checking for a release > an unreachable registry says which [0.05ms]
(pass) updating orch > only the operator updates [0.18ms]
(pass) updating orch > installs the confirmed release, then restarts orchd [0.09ms]
(pass) updating orch > a release the channel moved past is refused, so what installs is what the human saw [0.07ms]
(pass) updating orch > nothing newer installs nothing and keeps orchd running [0.05ms]
(pass) updating orch > a failing install keeps orchd running [0.08ms]
(pass) the install command > runs with name@version appended, and a failure carries its exit and output [262.57ms]
(pass) doctor's release check > a newer release warns and says how to update; check off skips; offline only warns [0.43ms]

packages\orch\test\vocabulary.test.ts:
(pass) vocabulary is a display map, and a role is tree position > a role is derived from the tree, never stored [50.63ms]
(pass) vocabulary is a display map, and a role is tree position > no table carries a role column: there is nothing to disagree with the tree [49.92ms]
(pass) vocabulary is a display map, and a role is tree position > renaming an agent or moving its lease never changes its role [52.26ms]
(pass) vocabulary is a display map, and a role is tree position > every role term orch displays comes from the one map [0.16ms]
(pass) vocabulary is a display map, and a role is tree position > no module outside the map spells a role term into a user-facing string [53.07ms]

packages\orch\test\wake.test.ts:
(pass) wake signal > next resolves on wake [0.12ms]
(pass) wake signal > next resolves after the timeout with no wake [10.82ms]
(pass) wake signal > two concurrent next calls both resolve on one wake [0.24ms]

packages\orch\test\wall-single-owner.test.ts:
(pass) space wall ownership > keeps the wall decision primitive in one source module [111.43ms]

packages\orch\test\work-loop-binding.test.ts:
(pass) work loop attempt binding > statusSpeaksForTask verifies the current attempt dispatch id [0.13ms]
(pass) Cq4: results go to the enqueuer, not the runner > continuous work passes record tick timing [54.41ms]
(pass) Cq4: results go to the enqueuer, not the runner > every task event the work loop publishes is keyed to whoever enqueued it [58.66ms]

packages\orch\test\work-loop-identity.test.ts:
(pass) Cq8/Cq1: the work loop claims as the registered agent, never as a plexer key > a claim records the minted agent id, not the presence key [61.51ms]
(pass) Cq8/Cq1: the work loop claims as the registered agent, never as a plexer key > an idle process with no registered agent row is never handed pack work [55.99ms]
(pass) Cq8/Cq1: the work loop claims as the registered agent, never as a plexer key > Cq1: the pack drains its own queue with its orch dead and no lease in force [57.24ms]

packages\orch\test\work-notify.test.ts:
(pass) orch presence notifications > delivers a presence transition through a configured command sink [95.84ms]

packages\orch\test\work-survives-its-spawner.test.ts:
(pass) work survives its spawner, always (D1) > ending the spawner leaves the child live, unended and still listed [48.44ms]
(pass) work survives its spawner, always (D1) > a grandchild is untouched when the middle agent ends [48.90ms]
(pass) work survives its spawner, always (D1) > the store has no lifetime column and no fate-sharing flag anywhere [0.38ms]
(pass) work survives its spawner, always (D1) > spawn offers no flag that decides whether work outlives its spawner [0.46ms]
(pass) work survives its spawner, always (D1) > closing the spawner never writes an ending for anything it spawned [51.14ms]

packages\orch\test\worker-prompt.test.ts:
(pass) worker prompt capability composition > the context a caller sends carries no rules [1.79ms]
(pass) worker prompt capability composition > a read-only header strips like any other [0.10ms]
(pass) worker prompt capability composition > stripping preserves the task whatever the spawn clause [0.08ms]
(pass) worker prompt capability composition > a stored task keeps the instructions when its context references fill the cap [0.07ms]
(pass) worker prompt capability composition > orch dispatch composition selects the same header per harness [0.03ms]
(pass) worker prompt capability composition > events strip both worker header variants [52.81ms]
(pass) the user's prompt entries > every harness's header ends with the entries, in order [0.19ms]
(pass) the user's prompt entries > the stored task keeps none of the entries [0.03ms]
(pass) the user's prompt entries > no entries leave the header as it was [0.02ms]

packages\orch\test\worker-tools.test.ts:
(pass) worker tool policy > settings alone give a policy that is not read-only [0.14ms]
(pass) worker tool policy > a read-only worker keeps only the harness's read tools and orch's own [0.07ms]
(pass) worker tool policy > context flags drop what the policy does not inherit, a worker's lead tools, and nothing without a policy [0.05ms]
(pass) worker tool policy > an output directory adds the harness's write tools [0.01ms]
(pass) worker tool policy > no configured allowlist restricts nothing [0.03ms]
(pass) worker tool policy > a configured allowlist always carries orch's own tools [0.02ms]
(pass) worker tool policy > peer tools join the allowlist when the fleet enables them [0.01ms]

packages\orch\test\worktree-providers.test.ts:
(pass) git provider > creates under the repository root, forked from the named base [0.17ms]
(pass) git provider > refuses a name that is a path [0.03ms]
(pass) git provider > lands in the checkout that holds the base, not at the root [0.18ms]
(pass) git provider > a conflict aborts the merge and says both branches are untouched [0.08ms]
(pass) git provider > a base no checkout holds moves by fast-forward only [0.04ms]
(pass) git provider > keeps merged work safe and discards only when told [0.05ms]
(pass) finding the worktrunk binary > the first listed name on PATH wins [4.25ms]
(pass) finding the worktrunk binary > WORKTRUNK_BIN beats the list [0.89ms]
(pass) finding the worktrunk binary > Windows Terminal is never taken for worktrunk [2.69ms]
(pass) finding the worktrunk binary > a name the user added is found [1.81ms]
(pass) finding the worktrunk binary > a command the user gave keeps its own arguments [1.18ms]
(pass) finding the worktrunk binary > a path the user gave is used as it stands, spaces included [1.46ms]
(pass) finding the worktrunk binary > nothing found says how to tell orch, and runs nothing [0.61ms]
(pass) provisioning a git worktree > an entry on either side narrows the other [0.17ms]
(pass) provisioning a git worktree > what is included but not ignored stays behind [0.01ms]
(pass) provisioning a git worktree > no .worktreeinclude runs nothing and copies nothing [1.06ms]
(pass) provisioning a git worktree > copies files and directories, keeps links, skips what exists and orch's own directory [10.58ms]
(pass) worktrunk provider > takes the path worktrunk chose and never prompts or moves a shell [0.22ms]
(pass) worktrunk provider > a reply with no path is refused [0.21ms]
(pass) worktrunk provider > provisions from the base, and only what .worktreeinclude names [0.06ms]
(pass) worktrunk provider > lands from inside the worktree, keeping commits and the worktree [0.28ms]
(pass) worktrunk provider > a failed landing aborts the rebase it left behind [0.08ms]
(pass) worktrunk provider > removal waits for the result and only forces on a discard [0.05ms]
(pass) whether a launch wants a worktree > nothing asked, nothing made [0.17ms]
(pass) whether a launch wants a worktree > the setting names the tool for a bare --worktree [0.30ms]
(pass) whether a launch wants a worktree > naming a provider asks for a worktree and beats the setting [0.04ms]
(pass) whether a launch wants a worktree > an unknown provider is refused with the choices [0.12ms]

packages\orch\test\worktree-repository.test.ts:
(pass) repository root > a worktree beside the repository resolves to the repository [9.70ms]
(pass) repository root > a submodule's .git file stands for itself [3.85ms]
(pass) repository root > outside a repository there is no root, and worktree mode refuses [1.07ms]
(pass) repository root > a removed worktree is no repository, even inside one [2.92ms]
(pass) the unspaced wall > a worktree agent and its spawner are one repository [55.99ms]
(pass) the unspaced wall > another repository stays walled off [64.96ms]
(pass) linkedWorktrees > reads every checkout, a detached one included [0.15ms]

packages\web\src\lib\fleet.test.ts:
(pass) web environment projection > novel plexers still render a detached environment [0.50ms]
(pass) web environment projection > missing space is absent rather than local [0.05ms]
(pass) web environment projection > pane coordinates are not chosen names [0.03ms]
(pass) web environment projection > unknown daemon states use the neutral fallback [0.03ms]
(pass) web environment projection > uses names from orch rows and falls back to the minted id [0.04ms]
(pass) web environment projection > uses the orch space name and id [0.03ms]
(pass) web environment projection > history groups ended agents by provenance root [0.07ms]
(pass) web environment projection > live projection excludes ended rows [0.07ms]
(pass) web environment projection > renderers contain no provider-id branches or backend capability imports [1.10ms]

packages\web\src\lib\web-shell.test.ts:
(pass) web shell and fleet views > the app shell scrolls only its content region [0.62ms]
(pass) web shell and fleet views > no route declares a scroll frame of its own [1.39ms]
(pass) web shell and fleet views > unleased agents are partitioned into an orphan bucket [0.24ms]
(pass) web shell and fleet views > history groups exited agents by the agent that spawned them [0.06ms]
(pass) web shell and fleet views > live work groups under its current lease holder [0.10ms]
(pass) web shell and fleet views > adopted work is filed under its current holder [0.06ms]
(pass) web shell and fleet views > unheld agents remain visible under the unheld group [0.04ms]
(pass) web shell and fleet views > dead holders become unheld and do not drive work [0.08ms]
(pass) web shell and fleet views > lease groups preserve every flat space member [0.06ms]
(pass) web shell and fleet views > visible names never expose a plexer coordinate or the forbidden term [0.10ms]

12 tests skipped:
(skip) the token file is the whole credential > the token is 0600
(skip) the token file is the whole credential > $ORCH_DIR is 0700, so same-uid is a boundary the filesystem enforces
(skip) the token file is the whole credential > a token left loose by an earlier run is tightened, not trusted
(skip) the token file is the whole credential > a runtime directory the daemon creates is 0700 too
(skip) doctor notification-sink checks > uses the notify-send prerequisite install command in desktop remediation
(skip) the POSIX script, run > replaces orch's old line, keeps the others, pins the account's shell, and reports its orch
(skip) orch's own ssh identity > is made once, in orch's own ssh dir, with no passphrase and private permissions
(skip) orch's own ssh identity > a scanned host key comes back with the fingerprint a person compares
(skip) orch's own ssh identity > trusting a host's keys again replaces what it presented before
(skip) pidStampedWith > returns the stamped shell rather than its child
(skip) pidStampedWith > returns null for an unknown value
(skip) a store replaced under an open connection > a deleted or rebuilt file is replaced, and reopening reads the new one


1 tests failed:
(fail) attaching to an agent held on another host, from this host's orchd > a link that drops and comes back streams the screen again from a fresh snapshot [3031.18ms]

 2906 pass
 12 skip
 1 fail
 14627 expect() calls
Ran 2919 tests across 371 files. [236.05s]
