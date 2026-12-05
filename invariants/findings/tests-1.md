# tests-1 invariants (test files 1 to 121 of packages/orch/test/*.test.ts)

Consolidated. Files read in full: all of acp-*, adapter-*, agent-*, answer-dispatch, append-system, attach-*, backend-*, bridge-*, build-bin, caller-kind, capacity, census-asks-plexers-in-use, check-bridge, check-layers, claim-agent, close-*, cli-backends-*, control-ack, broker-*. Claude mod, plugin, hooks, asks, tool-gate, transcript-usage, mod-daemon, and cli-count/duration/help/parse/registry/usage were read by their assertions. codex-adapter, command-*, commands-*, control-dispatch, council-*, cross-pack-result-delivery, daemon-capacity-hold and daemon-credential were read by test title and selected assertions only (see Questions).

## I-tests-1-1 A backend publishes no operation as a top-level method beside the role that owns it
Statement: for each backend in {HerdrBackend, TmuxBackend, HeadlessBackend, OrcaBackend}, `Reflect.has(backend, name)` is false for every `name` in OPERATION_OWNED_BY_A_ROLE. A capability is present exactly when its role is non-null.
Kind: structural
Tested by: a-backend-exposes-each-operation-once.test.ts: "herdr publishes no operation beside the role that owns it", "tmux ...", "headless ...", "orca ..."; tmux-side negative check in backend-tmux.test.ts: "does not expose legacy top-level group methods"
Code under test: packages/orch/src/backends/herdr/index.ts, src/backends/tmux/index.ts, src/backends/headless/index.ts, src/backends/orca/index.ts, src/types/backend.ts
Domain: backend in {herdr, tmux, headless, orca}; name in {close, list, inventory, focus, sendKeys, read, zoom, renamePane, renameAgent, waitAgentStatus, workspaces, createWorkspace, focusWorkspace, handleFor, pruneLogs, currentIdentity, version}; owning roles placement.close, placementInventory.list, agentInput.sendKeys, screen.read, zooming.setZoom, labeling.setLabel, agentNaming.renameAgent, agentStatus.wait, spaceHome.list/create/focus, handleLookup.handleFor, logPruning.prune, identity.current, versionInfo.installed

## I-tests-1-2 A process role signals a pid only while its recorded start token still matches it, and refuses orch's own process and parent
Statement: `LocalProcessRole.state(handle)` is "alive" when the pid's current start token equals the recorded one and "replaced" when it differs; `kill` throws /replaced/ without signalling in that case. A pid that is not alive throws /dead/ without signalling. `running(handle)` returns `observedHere(pid, token)`, throws /reports no process/ when the environment returns no pid, and records a null token when the OS yields none. `signalOtherProcess` throws /orch is running in it/ for orch's own pid and its parent pid. A record with a null token is still signalled.
Kind: decision
Tested by: backend-process-role.test.ts: "%s provider records pid and start token and safely kills it" (headless, herdr, tmux); "reports replaced when a pid is reused by a different process token"; "running returns the process identity for a resolved handle"; "running throws when the environment reports no process"; "running records a null token when the OS cannot provide one"; "the default signal refuses orch's own process and its parent"; "kill signals a live record that carries no start token". backend-headless.test.ts: "signals a matching recorded process through the injected killer", "refuses to signal a pid whose process instance was replaced", "never signals a dead pid"
Code under test: packages/orch/src/backends/process.ts (LocalProcessRole, signalOtherProcess), src/local-process.ts (observedHere), src/process-identity.ts (processStartToken), src/backends/headless/index.ts, src/backends/herdr/index.ts, src/backends/tmux/index.ts
Domain: token state {matches, changed ("second"), null, undefined}; pid {child process, 41, 42, orch's own pid, orch's parent pid}
Model:
| pid alive | recorded token vs current | state | kill |
| true | equal | alive | signals |
| true | differs | replaced | throws /replaced/, no signal |
| false | any | dead | throws /dead/, no signal |
| true | record token null | alive | signals 41 |
| orch own pid or parent | any | n/a | signalOtherProcess throws /orch is running in it/ |

## I-tests-1-3 A row is not evidence that a pane exists: a recorded handle the plexer does not list means no pane, and the agent stays managed and alive
Statement: `buildEntities(...)` gives `paneId` equal to the recorded handle only when the plexer inventory lists that handle; otherwise `paneId` is null. The entity is `managed === true` and `presence.liveness === "alive"` in both cases while the process lives.
Kind: decision
Tested by: a-row-is-not-a-pane.test.ts: "a recorded handle the plexer does not list is reported as NO pane", "the agent itself is still there — losing a pane costs a shortcut, not a life", "a handle the plexer DOES list is kept"
Code under test: packages/orch/src/process-place.ts (placeHere), src/entities/inventory.ts (buildEntities), src/store/interval-rows.ts (setHandle), src/store/agent-rows.ts, src/presence/schema.ts (PRESENCE_SCHEMA)
Domain: recorded handle {w7:p2B}; plexer listing {[w7:p9Z], [w7:p2B]}
Model:
| recorded handle | plexer lists | paneId | managed | liveness |
| w7:p2B | w7:p9Z only | null | true | alive |
| w7:p2B | w7:p2B | w7:p2B | (not asserted) | (not asserted) |

## I-tests-1-4 Harness reports are applied only to agents in the tui form; an acp agent ignores report-status and report-result
Statement: `report-status` (state "done") and `report-result` for an agent whose form is "acp" leave its state "idle" and write no RESULTS_FILE. For form "tui" the same calls set state "done" and store the result text.
Kind: decision
Tested by: acp-agents.test.ts: "an agent in the acp form ignores a report-status and a report-result", "an agent in the tui form takes a report-status and a report-result as before"
Code under test: packages/orch/src/daemon/server/handlers/table.ts (rpcHandlers), src/daemon/server/rpc.ts, src/daemon/client/rpc.ts (rpcCall), src/presence/history.ts, src/presence/schema.ts (RESULTS_FILE), src/store/spawn-registration.ts, src/store/status-rows.ts (selectAgentStatus)
Domain: form {acp, tui}
Model:
| form | report-status done | report-result | state after |
| acp | ignored | no RESULTS_FILE | idle |
| tui | applied | stored "kept" | done |

## I-tests-1-5 An acp agent runs one turn per queued prompt: working while the turn runs, then done with its text; the session log holds the turn
Statement: after a queued first prompt is delivered, state is "working" during the turn and "done" with `lastText` equal to the turn's assistant text when the stop reason is end_turn. The log at `logPathOf(orchDir, key)` parses to the assistant entries and the last RESULTS_FILE line carries the text. A spawn with no work is "idle" with `sessionId` and `sessionPath` recorded and an empty log file.
Kind: state-machine
Tested by: acp-agents.test.ts: "a first prompt runs a turn: working, then done with its result stored, and the log holds the turn", "a spawn with no work reports idle with its session id and log path", "a spawn with no first prompt creates its session log, empty", "the agent's screen holds the rendered text of the turn's entries"; acp-far.test.ts: "dispatch from here runs a turn there, and result here names the host"
Code under test: packages/orch/src/agent/session-log.ts (parseSessionLog), src/backends/headless/index.ts (logPathOf), src/daemon/server/handlers/lifecycle.ts (spawnHeldLaunch), src/daemon/server/outbox.ts (drainOutbox), src/daemon/server/handlers/write.ts (outboxDeps), src/store/status-rows.ts
Domain: state {idle, working, done}; firstPrompt {null, "do the work"}
Model:
| step | state |
| spawn, no first prompt | idle, sessionId test-session |
| queued prompt delivered | working (observed during onStarted) |
| turn ends, stop reason end_turn | done, lastText = turn text |

## I-tests-1-6 An acp abort sends session/cancel and ends the agent aborted, from the local link or from the far host, with or without an open ask
Statement: abort during a running turn makes the agent send `session/cancel` and the state becomes "aborted". With a permission ask open, the link drops the ask (`dropped:<toolCallId>`), cancels, and ends `aborted`.
Kind: state-machine
Tested by: acp-agents.test.ts: "abort during a turn sends session/cancel and ends the agent aborted"; acp-far.test.ts: "abort from here cancels the turn there"; acp-link.test.ts: "abort with an ask open cancels the session, drops the ask, and ends the turn aborted"
Code under test: packages/orch/src/control/agent-links.ts (attachedLink), src/daemon/server/handlers/drive.ts (abortAnywhere), src/acp/link.ts (openAcpLink), src/acp/session.ts (openAcpSession)
Domain: turn state {working, asking}
Model:
| state before abort | cancel sent | events | state after |
| working | session/cancel | none extra | aborted |
| asking on p1 | session/cancel | dropped:p1, ended:aborted: | aborted |

## I-tests-1-7 An acp permission ask is one open question with four fixed options, and each answer selects exactly the option it names
Statement: an open permission ask for tool call `<id>` has question "Run <id>" and options in order once, always, reject, never (ids `<id>-once|-always|-reject|-never`, kinds allow-once, allow-always, reject-once, reject-always). Answering a numbered choice sends `selected` with that option id to the agent; a cancel sends `{outcome:"cancelled"}`. Two asks answered in reverse each keep their own option, and `settled` fires once after the last answer.
Kind: protocol
Tested by: acp-agents.test.ts: "a permission ask is one open question with its options, and answering 1 selects the first option"; acp-far.test.ts: "a permission ask there is a question here, and answer 2 from here selects the second option"; acp-link.test.ts: "two asks answered in reverse each resolve their own option, and settle once after the second"; acp-session.test.ts: "concurrent permissions answered in reverse order retain their option ids", "cancel answers every open ask as cancelled without waiting for the user"
Code under test: packages/orch/src/daemon/server/handlers/write.ts (answerHere, answer), src/store/question-rows.ts (pendingQuestions), src/acp/link.ts, src/acp/session.ts (AcpSessionHandlers), src/types/held-session.ts (SessionAsk)
Domain: choice number {1, 2}; option kinds {allow-once, allow-always, reject-once, reject-always}; asks {p1, p2}
Model:
| case | answer | agent receives |
| one ask, answer "1" | first option | selected call-1-once |
| far ask, answer "2" | second option | selected call-1-always |
| asks p1, p2; answer p2 with p2-always, then p1 with p1-once | per ask | p2 selected p2-always, then p1 selected p1-once; settled once |
| ask open, cancel | none | cancelled, prompt resolves "cancelled" |

## I-tests-1-8 An acp link delivers each dispatch as applied, started, entries, ended, and a steer waits for the running turn and never cancels it
Statement: a `dispatch` yields `applied:<id>`, `started:<id>`, `entries:<json>`, `ended:<state>:<text>` in that order. A `steer` pushed while an ask is open is not applied and sends no second `session/prompt`; it applies after the turn ends. The session never receives `session/cancel` for a steer.
Kind: state-machine
Tested by: acp-link.test.ts: "a dispatch applies, starts the turn, emits entries, then ends with the last message", "a steer pushed mid-turn waits for the turn to end and is never a cancel"
Code under test: packages/orch/src/acp/link.ts (openAcpLink, AcpLink), src/types/held-session.ts (SessionLinkEvents), src/shared/bridge-message.ts (BridgeDelivery)
Domain: delivery action {dispatch, steer, answer}; link turn state {idle, running with ask open, ended}
Model:
| state | delivery | effect |
| idle | dispatch "hi" | applied, started, entries [assistant "Hello there"], ended:done:Hello there |
| running, ask p1 open | steer "second" | not applied; prompt count stays 1 |
| ask p1 answered, turn ends "one" | queued steer | applied after ended:done:one; prompt count 2 |
| any | steer | no session/cancel |

## I-tests-1-9 An acp stop reason maps to exactly one session outcome
Statement: `outcomeOf(stopReason)` returns `{state, error}` per row below.
Kind: decision
Tested by: acp-entries.test.ts: "maps every stop reason"
Code under test: packages/orch/src/acp/entries.ts (outcomeOf)
Domain: stopReason {end_turn, cancelled, refusal, max_tokens, max_turn_requests}
Model:
| stopReason | state | error |
| end_turn | done | null |
| cancelled | aborted | null |
| refusal | error | "refusal" |
| max_tokens | error | "max_tokens" |
| max_turn_requests | error | "max_turn_requests" |

## I-tests-1-10 A tool result is emitted only at a final status, carrying the latest name and the latest non-empty content or raw output
Statement: `acpEntryBuilder().push` returns [] for `tool_call_update` with status in_progress. A completed or failed update returns one `{role:"tool", tool, text, isError}` with isError true only for failed. `tool` is the latest `name`, else the `tool_call` title, else the toolCallId. `text` is the latest content text, else the raw output (object raw output is JSON-stringified); a status-only completion reuses the stored content. Empty or image-only final content falls back to rawOutput.
Kind: decision
Tested by: acp-entries.test.ts: "only final tool updates emit results and retain the tool name", "retains initial tool content until status-only completion", "retains intermediate tool content and name until status-only completion", "retains initial and intermediate raw output until status-only completion", "empty final content falls back to textual raw output", "image-only final content falls back to textual raw output"
Code under test: packages/orch/src/acp/entries.ts (acpEntryBuilder)
Domain: status {in_progress, completed, failed}; content {text, image}; rawOutput {string, object}
Model:
| tool_call | update | returned |
| title Read, name read_file (later update), content "result" | completed | [{tool read_file, text result, isError false}] |
| (toolCallId failed) | failed, rawOutput "failure" | [{tool failed, text failure, isError true}] |
| title Read, content "initial result" | completed (no content) | [{tool Read, text initial result, isError false}] |
| title Read, content "initial result" | in_progress name read_file, content "updated result" | [] |
| (then) | completed | [{tool read_file, text updated result}] |
| title Read, rawOutput "old output" | in_progress rawOutput {result:"updated output"} | [] |
| (then) | completed | [{tool Read, text {"result":"updated output"}}] |
| no title | completed, content [], rawOutput "raw result" | [{tool call, text raw result}] |
| no title | completed, content image only, rawOutput "image result" | [{tool call, text image result}] |

## I-tests-1-11 Assistant and user text are joined into one entry until a role change, a new message id, a tool call, a plan, or any ignored update flushes it
Statement: consecutive chunks of one role join into one entry; a tool_call update returns the joined assistant text and then the tool-call entry (`toolCalls:[{name, arg: JSON.stringify(rawInput)}]`); a thought chunk ends a message without emitting; a new messageId flushes the prior assistant text; an ignored update (current_mode_update) flushes pending text; `flush()` returns pending text once. A plan becomes one assistant entry of `status content` lines.
Kind: decision
Tested by: acp-entries.test.ts: "joins message chunks before a tool call", "flush emits the pending message only once", "thoughts separate messages without emitting an entry", "plan items become status and content lines in one assistant message", "joins user chunks and separates roles and message ids", "ignored updates flush pending text"
Code under test: packages/orch/src/acp/entries.ts (acpEntryBuilder)
Domain: sessionUpdate {agent_message_chunk, user_message_chunk, agent_thought_chunk, tool_call, plan, current_mode_update}; messageId {first, second}
Model:
| pending | next update | returned |
| assistant "one"+" two"+" three" | tool_call Read rawInput {path:file} | [assistant "one two three", assistant toolCalls Read {"path":"file"}] |
| user "a","b" | agent_message_chunk messageId first "c" | [user "ab"] |
| assistant "c" messageId first | agent_message_chunk messageId second "d" | [assistant "c"] |
| assistant "before", thought "hidden", message "after" | flush | [assistant before, assistant after] |
| assistant "hello" | current_mode_update | [assistant "hello"] |

## I-tests-1-12 An acp session refuses what its agent does not offer, and reports protocol faults before any work
Statement: `openAcpSession` throws `ACP protocol version <agent> does not match client version <client>` when the agent's version differs, and throws naming `session/load` or `session/resume` when that capability is not advertised; in both cases only the initialize request was sent. `setModel(m)` throws `Agent offers no model <m>; it offers <list>` for an unoffered model and sends nothing; with no model selector it rejects with "model config option". `setThinking(level)` returns true and sends `reasoning_effort` only when a thought-level option offers the value, else false and nothing. `setModel` on an offered model sends `set_config_option` with the model-selector id.
Kind: decision
Tested by: acp-session.test.ts: "a wrong protocol version names both versions and disconnects", "load and resume require their advertised capability", "a model the agent does not offer throws by name and sends nothing", "no model selector rejects model changes; closing needs no close capability", "a thinking level is selected when offered and skipped, with nothing sent, when not", "an agent with no thinking option takes no level", "resume reads capabilities and the model selector from real response fields"; acp-link.test.ts: "a model push on an agent with no model option is an error, applies nothing, and takes no model"
Code under test: packages/orch/src/acp/session.ts (openAcpSession, probeAcpAgent, setModel, setThinking), src/acp/link.ts (link.takes)
Domain: offered models {first, next} or {first, late}; thought-level values {low, high}; selector {present, absent}; agent protocol version {match, PROTOCOL_VERSION doubled}
Model:
| condition | result |
| version doubled | throws version mismatch; 1 request |
| load or resume not advertised | throws naming session/load or session/resume; 1 request |
| setModel gpt-other (not offered) | throws "Agent offers no model gpt-other; it offers first, next" |
| setModel next (offered) | set_config_option configId model-selector value next |
| no selector, setModel next | rejects "model config option" |
| effort [low, high], setThinking off | false, no send |
| effort [low, high], setThinking high | true, reasoning_effort = high |
| no effort option, setThinking high | false, no send |

## I-tests-1-13 An acp session's prompt, cancel, disconnect and close follow the ACP sequence and never leak a rejection
Statement: a prompt returns the agent's stop reason; a second prompt while one runs rejects "already running"; `cancel()` sends `session/cancel` and the prompt resolves "cancelled"; `close()` sends `session/close` as the last request; a disconnect mid-prompt rejects the retained prompt, resolves `session.ended`, and raises no unhandledRejection. `probeAcpAgent` reports name, version and protocol version from initialize only. `load` replays every update before opening resolves. `renew()` sends `session/new`, re-sends the model, then `session/close` for the old id.
Kind: protocol
Tested by: acp-session.test.ts: "a full turn delivers chunks in order and sends only text", "cancel during a turn notifies the agent and rejects concurrent prompts", "a disconnect mid-prompt rejects the retained prompt and settles ended with no unhandled rejection", "probeAcpAgent reports the agent's name, version and protocol version and opens no session", "load replays all updates before opening resolves", "a config_option_update replaces the options the session selects from", "renew opens a fresh session, carries the selected model over, and closes the old one"
Code under test: packages/orch/src/acp/session.ts (openAcpSession, probeAcpAgent)
Domain: states {idle, running, disconnected}; stop reasons {end_turn, cancelled}
Model:
| state | action | result |
| idle | prompt "go" | resolves end_turn; request session/prompt text only |
| running | prompt "overlap" | rejects "already running" |
| running | cancel() | session/cancel sent; prompt resolves cancelled |
| running | output stream ends | prompt rejects; ended resolves; no unhandled rejection |
| open | close() | session/close last |

## I-tests-1-14 A link reset starts a fresh session only between turns, and a delivery to a closed link is refused once and applies nothing
Statement: `link.reset()` with no turn running starts a new session and emits `reset:<new id>`; during a turn it rejects "a turn is running" and creates no session. After `link.close()`, a pushed delivery emits exactly one `error:ACP link is closed: dispatch <id> was not sent` and no `applied:` event. An answer whose questionId matches no open ask emits `error:No selectable ACP ask for <id>` and no applied event.
Kind: state-machine
Tested by: acp-link.test.ts: "a reset starts a fresh session and reports its id", "a reset during a turn is refused and leaves the session alone", "a dispatch pushed after close reports the closed link once and applies nothing", "an answer for an unknown question id is an error and applies nothing"
Code under test: packages/orch/src/acp/link.ts (openAcpLink, AcpLink.reset, AcpLink.push)
Domain: turn {idle, running}; link {open, closed}; questionId {nope, none open}
Model:
| state | operation | result |
| idle | reset | reset:test-session-2 |
| running | reset | rejects "a turn is running"; session/new count stays 1 |
| closed | push dispatch late | one error line, nothing applied |
| no open ask | answer nope | error:No selectable ACP ask for nope |

## I-tests-1-15 A dispatch from a linked host runs on that host, and every read from here names the host it came from
Statement: a dispatch to an acp agent held on a linked orchd runs its turn there (state reaches "done" on the far store); `agent-read` from the near orchd returns `host` equal to the far host and the far payload for kinds result, tail and screen. Its permission ask shows as a question here and answer "2" from here selects the second option.
Kind: protocol
Tested by: acp-far.test.ts: "dispatch from here runs a turn there, and result here names the host", "tail and peek here read the far transcript and name the host", "a permission ask there is a question here, and answer 2 from here selects the second option", "abort from here cancels the turn there"
Code under test: packages/orch/src/daemon/server/handlers/write.ts (dispatch, answer), src/daemon/server/handlers/drive.ts (abortAnywhere), src/daemon/client/rpc.ts (rpcCall), src/store/agent-view.ts (agentView), src/daemon/server/governance.ts (stampGovernance)
Domain: read kind {result, tail (10), screen (50)}; far host {box}
Model:
| read | host named | payload contains |
| result | box | far acp done |
| tail | box | far acp done |
| screen | box | far acp done |

## I-tests-1-16 An adapter's worker launch obeys the worker policy for tools, MCP and skills, and never decides which extensions load
Statement: for pi and omp `restrictedInteractiveArgv({workers})` never contains `--no-extensions` or `-e`. `builtinTools:false` or a non-empty allowlist adds the built-in-off flag and `--tools <list>` (pi: `--no-builtin-tools`; omp: `--no-tools`). `builtinTools:true` with an allowlist adds `--tools` and no built-in-off flag. An inheriting policy adds neither. `inheritSkills:false` adds `--no-skills`. `inheritMcp:false` adds `--no-mcp` (pi only). A launcher tools argument overrides the policy list. Headless builders keep the prompt as the last argv entry.
Kind: decision
Tested by: adapter-allowlist.test.ts: "no policy touches which extensions pi loads", "a lean policy launches pi with no MCP server and no skills", "a read-only policy names the tools the worker keeps and leaves the built-ins on", "an inheriting policy restricts neither tools nor built-ins", "a locked-down policy passes exactly its allowlist and drops the built-ins", "an explicit tool allowlist from the launcher wins over the policy's", "headless pi launches under the same policy and keeps the prompt last", "omp drops built-ins with --no-tools, the flag its CLI actually has", "headless omp needs no wrapper binary and keeps the prompt last"; claude-adapter.test.ts: "loads no MCP server unless the worker policy inherits MCP", "a worker that does not inherit skills launches without the Skill tool, and the prompt stays last", "a read-only worker launches with only the tools that read, and the two that write when it has an output directory"
Code under test: packages/orch/src/adapters/pi.ts (piAdapter), src/adapters/omp.ts (ompAdapter), src/adapters/claude.ts (claudeAdapter), src/types/policy.ts (WorkerPolicy)
Domain: WorkerPolicy {inheritMcp, inheritSkills, builtinTools, allowTools, compactAtTokens, readOnly}; launcher tools {none, "read,edit"}
Model:
| adapter | policy | argv contains |
| pi | INHERIT (builtinTools true, allowTools []) | no --tools, no --no-builtin-tools |
| pi | LOCKED_DOWN (builtinTools false, allowTools [read,bash,orch_ask]) | --no-builtin-tools, --tools read,bash,orch_ask |
| pi | LOCKED_DOWN + launcher "read,edit" | --tools read,edit |
| pi | inheritMcp false | --no-mcp |
| pi | inheritSkills false | --no-skills |
| omp | LOCKED_DOWN | --no-tools, --tools read,bash,orch_ask; not --no-builtin-tools |
| claude | inheritMcp false | --strict-mcp-config |
| claude | inheritSkills false, headless | --disallowedTools=Skill, prompt last |
| claude | read-only, out null | --tools Read,Grep,Glob |
| claude | read-only, out set | --tools Read,Grep,Glob,Edit,Write |

## I-tests-1-17 Each adapter's launch argv carries the resolved model, the quicklist and the resume flag in one fixed shape
Statement: interactive launches include `--model <model>` when a model is set and nothing when it is not (pi, claude, codex, pi restricted). For pi and omp a non-empty `preferredModels` adds one `--models <comma-joined list>` argument in order; an absent or empty list adds none, and the launch `--model` is unaffected by the quicklist. `adapter.resume.argv(opts, id)` equals `[...interactiveArgv(opts), flag, id]` with the flag per adapter.
Kind: structural
Tested by: adapter-model-flag.test.ts: "pi.interactiveArgv includes --model when set and omits it cleanly when not", "pi.restrictedInteractiveArgv includes --model ...", "claude.interactiveArgv includes --model ...", "codex.interactiveArgv includes --model ...", "<harness> interactive builders pass the quicklist as one raw --models argument", "<harness> headless builders pass the quicklist as one verbatim argv entry", "<harness> omits --models cleanly for an absent or empty quicklist", "<harness> keeps quicklist order and provider punctuation intact", "a model outside the quicklist is still what the launch runs on"; adapter-roles.test.ts: "$adapter.id resumes a terminal conversation by id"
Code under test: packages/orch/src/adapters/pi.ts, src/adapters/omp.ts, src/adapters/claude.ts, src/adapters/codex.ts, src/adapters/opencode.ts
Domain: model {openai/gpt-5.6, gpt-5, none}; preferredModels {absent, [], [anthropic/claude-sonnet-4.5, openai/gpt-5.6:high], [openrouter/meta-llama/llama-3.1-70b, anthropic/*, z.ai/glm-4.6:max]}; resume flag {pi --session, omp --resume, claude --resume, codex resume, opencode --session}
Model:
| adapter | input | argv |
| pi.interactiveArgv | model openai/gpt-5.6 | "pi --model openai/gpt-5.6" |
| pi.interactiveArgv | none | "pi" |
| codex.interactiveArgv | gpt-5 | "codex --model gpt-5" |
| pi/omp | preferred [anthropic/claude-sonnet-4.5, openai/gpt-5.6:high] | --models "anthropic/claude-sonnet-4.5,openai/gpt-5.6:high" |
| pi/omp | preferred absent or [] | no --models |
| pi | model openrouter/unlisted-but-allowed, preferred QUICKLIST | --model unlisted-but-allowed; --models QUICKLIST |

## I-tests-1-18 Each adapter composes exactly its declared roles, and an adapter with no environment role reports that with exit code zero
Statement: for each adapter in allAdapters(), a role is present exactly when its field is non-null (thinking, workerLaunch, modelControl, lifecycleControl, sessionView, workspaceTrust, shim, defaultModel, models, modelWarm, compaction). `planShimInstall(adapter)` with no shim role returns `{outcome:"answer", reason:"no-environment-role", exitCode:0, text:"<id>: no environment integration role - agents will lack presence reporting"}`. An unbridged adapter has every integration bridge null, modelControl null, and `steer` returns undefined. A fake adapter has resume null by default.
Kind: structural
Tested by: adapter-roles.test.ts: "composes complete roles per adapter", "answers with zero exit code when a shim role is absent", "the adapter that tests name as unbridged has no link, no steer command and no model pin", "fake adapters have no resume role by default"
Code under test: packages/orch/src/adapters/registry.ts (allAdapters, resolveAdapter), src/daemon/server/setup.ts (planShimInstall), src/types/adapter.ts
Domain: adapter {pi, omp, claude, opencode, codex}
Model (true = role present):
| role | pi | omp | claude | opencode | codex |
| thinking | T | F | T | F | F |
| workerLaunch | T | T | F | F | F |
| modelControl | T | T | F | F | F |
| lifecycleControl | T | T | T | T | F |
| sessionView | T | T | T | F | T |
| workspaceTrust | T | F | F | F | F |
| shim | T | T | T | F | T |
| defaultModel | T | T | F | F | F |
| models | T | T | T | T | T |
| modelWarm | T | T | T | T | F |
| compaction | T | F | T | F | T |

## I-tests-1-19 A harness's lifecycle slash commands and integration declarations are exactly those each adapter implements
Statement: pi: `lifecycleCmd` reset is "/new", reload "/reload", restart "/quit"; integrations ids ["extension"], bridge takes [dispatch, steer, answer, model]. opencode: `acp.argv({})` is ["opencode","acp"], sharesSessions true, restart "/exit", reset and reload undefined. claude: integrations ids ["mod","hooks"]; mod bridge asks "turn", takes dispatch/steer/answer; mod hooks null; hooks reports [start, prompt]; modelControl null; reset "/clear", reload and restart undefined.
Kind: structural
Tested by: adapter-pi.test.ts: "uses pi interactively and headlessly, and declares honest capabilities", "declares its lifecycle slash-commands"; adapter-roles.test.ts: "opencode shares ACP sessions and exits its terminal on restart"; claude-adapter.test.ts: "declares its identity, and composes only the roles it fully implements"
Code under test: packages/orch/src/adapters/pi.ts (piAdapter), src/adapters/opencode.ts (opencodeAdapter), src/adapters/claude.ts (claudeAdapter)
Domain: lifecycle action {reset, reload, restart}
Model:
| adapter | reset | reload | restart |
| pi | /new | /reload | /quit |
| opencode | undefined | undefined | /exit |
| claude | /clear | undefined | undefined |

## I-tests-1-20 A harness reads its state and result from presence first, and a parsed model table yields only provider/model specs
Statement: pi `detectState({key})` returns the presence state or "unknown" when none. `extractResult` returns the recorded run result when present, else the last assistant text in the session file. `parsePiModelsOutput` returns `{spec:"<provider>/<model>"}` per table row and [] for "No models available". claude `extractResult` prefers the run result, then the transcript's last assistant text, then native output; a Stop-hook transcript yields its final assistant text, skipping non-JSON noise.
Kind: decision
Tested by: adapter-pi.test.ts: "reads state from the presence status through store helpers", "reads the reported result and falls back to the last assistant session text", "parses pi's supported model table without importing harness internals"; claude-adapter.test.ts: "detects state from a live presence status", "extracts results before transcript and native output", "reads the final assistant text from a Stop-hook transcript"
Code under test: packages/orch/src/adapters/pi.ts (PiAdapter, parsePiModelsOutput), src/adapters/claude.ts, src/presence/store.ts, src/store/run-rows.ts (upsertRun)
Domain: status {present, absent}; run result {present, null}; session text {assistant last}
Model:
| source present | result |
| run result "from result" | "from result" |
| run result absent, last assistant "from session" | "from session" |
| run result "result text", transcript "transcript text" | "result text" |
| run result null, transcript "transcript text" | "transcript text" |

## I-tests-1-21 Malformed adapter output never throws, a settings key that is not in the schema is refused by name, and doctor failures carry stable ids
Statement: `extractResult` for pi (missing session file), codex (`{broken` line) and claude (whitespace output) returns undefined without throwing. `parseSettingsText` throws an error naming an unknown key (e.g. `modle`). `checkNotifiers` returns status "fail" id "notifiers" for a missing notifier command; `checkExtensionStaleness` returns "fail" id "extension-staleness" for a non-directory agents path with a missing extension file.
Kind: decision
Tested by: adapter-hardening.test.ts: "malformed or empty adapter output never throws and yields no result", "rejects unknown settings keys with a useful path", "doctor returns failures for malformed notifier config and broken agent directories"
Code under test: packages/orch/src/adapters/pi.ts, src/adapters/codex.ts, src/adapters/claude.ts, src/settings/read.ts (parseSettingsText), src/daemon/server/doctor/notify.ts (checkNotifiers), src/daemon/server/doctor/extensions.ts (checkExtensionStaleness)
Domain: outputs {missing session, "{broken\n", "   "}; unknown key {modle}
Model: omitted beyond the outputs listed above (each row returns undefined or throws the named message)

## I-tests-1-22 A headless spawn is refused without a prompt or a caller-minted key, and a launched headless agent is recorded as the headless plexer with its process handle
Statement: `HeadlessBackend.spawn` throws /no prompt/ when the prompt is undefined, empty or whitespace, and throws /caller-minted presence key/ when no key is given; `hereAgentIfAny` is null afterward. A launched headless spawn records `environment.plexer` "headless", `environment.handle` = JSON `{pid, key}`, creates `logs/<key>.log`, and exposes `logPruning` and `handleLookup` roles with `identity` null.
Kind: decision
Tested by: backend-headless.test.ts: "refuses to spawn with no prompt — a headless agent runs its prompt and exits", "spawns a detached process and records its handle"; adapter-hardening.test.ts: "headless refuses to spawn without a caller-minted presence key"
Code under test: packages/orch/src/backends/headless/index.ts (HeadlessBackend), src/process-place.ts (hereAgentIfAny), src/store/agent-view.ts
Domain: prompt {undefined, "", "   ", "sleep"}; key {absent, minted}
Model:
| prompt | key | result |
| undefined, "", "   " | any | throws /no prompt/ |
| "sleep" | absent | throws /caller-minted presence key/ |
| "sleep" | minted | spawns; plexer headless; handle {pid,key} |

## I-tests-1-23 A missing shipped extension bundle is diagnosed as a warning with the install fix, and installing it writes nothing
Statement: `diagnoseExtensionLink("pi", dir, "pi-bridge")` returns status "warn" with detail containing "fix: npm install -g @bryance/orch" when the bundle at `extensionBundlePath` is missing. `installExtensionLink` throws the same fix text and creates no file.
Kind: decision
Tested by: adapter-bundle-diagnosis.test.ts: "reports a missing shipped bundle as a structured diagnosis", "diagnoses a missing shipped bundle without writing"
Code under test: packages/orch/src/adapters/pi.ts (diagnoseExtensionLink, installExtensionLink), src/bridge-bundles/metadata.ts (EXTENSION_NAMES, extensionBundlePath; mocked)
Domain: bundle {pi-bridge, omp-bridge}, present {no}
Model:
| bundle present | diagnose | install |
| no | warn | throws fix text; no file written |

## I-tests-1-24 The session environment resolves a caller's harness from its marker, and a registered adapter's own marker resolves without resolver changes
Statement: `callerSession()` returns harnessId codex when CODEX_PID is set, pi when PI_CODING_AGENT is set, claude when CLAUDECODE is set, and none otherwise. `callerSession([adapter])` resolves an adapter with `sessionEnvMarker` set in the environment to that adapter's id. Harness marker literals appear in no src file outside src/adapters/ and src/shared/session-env.ts.
Kind: decision
Tested by: adapter-session-env.test.ts: "resolves each caller harness through the public session resolver", "a registered adapter resolves a novel marker without resolver changes", "keeps harness env literals inside adapter modules and the one session-env table"
Code under test: packages/orch/src/shared/session-env.ts (callerSession, HARNESS_SESSION_ENV), src/adapters/registry.ts
Domain: markers {CODEX_PID, PI_CODING_AGENT, CLAUDECODE, NOVEL_HARNESS_MARKER}
Model:
| env set | harnessId |
| CODEX_PID=123 | codex |
| PI_CODING_AGENT=1 | pi |
| CLAUDECODE=1 | claude |
| none | none |
| NOVEL_HARNESS_MARKER (adapter id omp) | omp |

## I-tests-1-25 A control verb drives the harness recorded for the agent, and a model or harness change the agent cannot take is refused with the reason
Statement: `agentAdapter(args, settings, recorded)` returns the recorded harness when one exists and falls back to the flag or default only when none is recorded; a `--harness` naming another harness throws "this agent runs <recorded>; --harness <flag> cannot change it". `admitAgentModel` refuses a model the agent's harness does not offer with "<key> runs pi, and only a restart changes its harness. Run orch restart <key> --harness claude --model haiku, then try again." and admits an offered model. `refuseModelChange(harness, record, from, to)` throws "<harness> cannot change a running session's model (<from>)" only when the harness cannot take a model, a recorded model exists and differs.
Kind: decision
Tested by: agent-harness-selection.test.ts: "is the one recorded for the agent, never the configured default", "falls back to the selection only for an agent with no record", "refuses a --harness that names another harness", "names the harness that offers it and the restart that moves the agent there", "admits a model the agent's own harness offers", "is refused for a harness that cannot change a running session's model", "passes when the model stays, when nothing was recorded, or when the harness can change it"
Code under test: packages/orch/src/commands/selection.ts (agentAdapter), src/daemon/server/spawn/models.ts (admitAgentModel), src/commands/spawn/models.ts (refuseModelChange), src/shared/harness.ts (takesModel), src/adapters/model-catalogue.ts
Domain: recorded harness {claude, pi, null, undefined}; flag {none, claude, pi}; default {pi}; takesModel {true, false}
Model:
| recorded | flag | result |
| claude | none | claude |
| null | none | pi (default) |
| undefined | claude | claude |
| claude | pi | throws "this agent runs claude; --harness pi cannot change it" |
| opencode takesModel false, recorded haiku, requested sonnet | - | throws "opencode cannot change a running session's model (haiku)" |
| opencode, haiku to haiku, or recorded null | - | no throw |
| claude takesModel true, haiku to sonnet | - | no throw |

## I-tests-1-26 An agent's identity is its bare minted id; a composite key addresses no agent; a session's drive state is read by that id
Statement: a presence key equals the id from `identify` (or the launch credential) and satisfies `isAgentId`; `identify` returning undefined leaves the key "" until a later init. `deriveDriveState(key, {directory, currentOrchId})` treats the whole key as the id; a composite `<plexer>~<grouping>~<id>` yields `{kind:"unleased", owner:"no orch driving it", mine:false}`. The schema has no composite-key shape, and doctor flags a presence directory named `headless~local~7x5hd4h610` as a malformed identity key while accepting minted ids.
Kind: decision
Tested by: agent-key-is-minted-id.test.ts: "an unspawned interactive session uses the id returned by identify", "retries identity after orchd does not know the agent yet", "a spawned agent uses its launch credential", "a spawned agent answers with the id its launch handed it", "the key IS the agent id — no segment is split out of it", "a composite key addresses no agent at all", "a composite directory name is a malformed identity key", "a minted id is well formed, with or without a status row"; agent-model-unwelded.test.ts: "no table welds identity, provenance, ownership and environment into one row"
Code under test: packages/orch/src/agent/presence.ts (createAgentPresence), src/identity/self.ts, src/identity/launch.ts (LAUNCH_ENV), src/shared/agent-id.ts (mintAgentId, isAgentId), src/agent/drive-state.ts (deriveDriveState), src/daemon/server/doctor/presence.ts (checkMalformedPresenceRecords), src/db/schema.ts
Domain: identify result {undefined, minted id}; key shape {bare minted id, "headless~local~7x5hd4h610", "herdr~wF~<id>"}
Model:
| source | key after init |
| identify returns undefined | "" (retried on next init) |
| identify returns minted id | minted id |
| launch credential set | minted id |
| deriveDriveState(HELD id), leased by HOLDER | {kind leased, owner HOLDER, mine true} |
| deriveDriveState("herdr~wF~<HELD id>") | {kind unleased, owner "no orch driving it", mine false} |
| doctor: directory headless~local~7x5hd4h610 | fail, reason contains "malformed identity key" |
| doctor: minted id directories | ok, no ignored records |

## I-tests-1-27 The schema never welds identity, provenance, ownership, environment or lifetime into one row, and a spawn's origin travels to every agent it spawns here
Statement: `db/schema.ts` declares no table `spawned` and no table `ownership`, and declares `agent_leases`; the `agents` table has no environment columns (backend, plexer, plexer_id, space, space_id, handle, pane, worktree, branch), no ownership columns (owner, owner_key, held_by, leased_by) and no lifetime columns; no table has a lifetime column (lifetime, detached, ephemeral, persistent). `originOf(dir, key)` returns the registered origin for a spawn another host asked for and for every descendant spawned here, and null for spawns asked for locally; `spawnedBy` is null for a remote-asked spawn.
Kind: structural
Tested by: agent-model-unwelded.test.ts: "no table welds identity, provenance, ownership and environment into one row", "ownership is a lease table, not a second id space", "the agents hub carries identity and provenance only", "no table anywhere carries a lifetime"; agent-origin.test.ts: "a spawn another host asked for carries that host and its spawner, and names no spawner here", "everything that agent spawns here carries the same origin", "a spawn asked for on this host has no origin"
Code under test: packages/orch/src/db/schema.ts, src/store/spawn-registration.ts (registerSpawnedAgent), src/store/agent-rows.ts (originOf, agentById), src/types/host.ts (AgentOrigin)
Domain: origin {absent, {askedBy host, spawner minted id}}; depth {root, child, grandchild}
Model:
| origin on root | depth | originOf |
| set | root, child, grandchild | origin |
| absent (asked locally) | root, child | null |

## I-tests-1-28 A launched agent sees no peers from another project, and agent views compose environment, ownership and provenance from separate facts
Statement: `peerView(dir, self, [foreign], true).visible` is empty for a launched agent whose project differs. `environmentOf` gives every environment axis (plexer, handle, space, worktree, branch, worktreeBase, worktreeProvider) as its stored value or null, plus host and cwd; moving the handle changes only `environment.handle`. `tuning` survives a handle move. `heldBy` is `{orchId, since}` while a lease is held and null after release, with `endedAt` still null. `spawnedBy` and `spawnedByName` are read from the spawner's row (renaming the spawner changes children's name). `agentViews` is oldest first, `liveAgentViews` drops agents with an agent_endings row, and an unknown agent is null. The composed environment keys equal the ENVIRONMENT_AXES keys plus host and cwd.
Kind: state-machine
Tested by: agent-key-is-minted-id.test.ts: "an agent orch launched may not cross into another project's fleet"; agent-view.test.ts: "an agent with no environment rows has every axis absent, not defaulted", "each axis composes independently, and moving one leaves identity untouched", "tuning is not environment: it survives a move", "ownership reads as a live lease, and a released one is not ownership", "provenance is on the view and is not the same fact as ownership", "provenance carries the spawner's name, read as a join and never stored twice", "an agent with no spawner reports no spawner name", "agentViews is oldest-first and liveAgentViews drops ended agents", "the axis list is the only place every axis is enumerated", "the composed shape is exactly the axis list and the location", "an unknown agent is null, never an empty shell"
Code under test: packages/orch/src/store/agent-view.ts (agentView, agentViews, liveAgentViews, environmentOf, ENVIRONMENT_AXES), src/store/agent-rows.ts, src/store/interval-rows.ts, src/store/lease-rows.ts, src/daemon/server/peer-view.ts
Domain: axes {plexer, handle, space, worktree, branch, worktreeBase, worktreeProvider}; lease {held, released}; createdAt {10, 20}
Model:
| state | result |
| insert with no environment rows | every axis null; host and cwd set |
| handle moved from w1:p1 to w2:p9 | handle w2:p9; id and space unchanged |
| lease held since 50, then released at 60 | heldBy {orch, 50}, then null; endedAt null |
| child of orch, orch renamed hotfix-orch | child spawnedByName hotfix-orch |
| a1 created 10 with ending row, a2 created 20 | agentViews [a1, a2]; liveAgentViews [a2] |

## I-tests-1-29 Bridge links: one link is held per agent key, detach removes only the link still held, and a push with no link throws
Statement: attachLink on a canonical key replaces any earlier link for that key; pushToLink delivers only to the current link; detachLink removes an entry only when that exact link is held; pushToLink with no link throws `LinkDetachedError`; attach to an unresolvable target throws "does not resolve".
Kind: state-machine
Tested by: agent-links.test.ts: "attach holds the link under the canonical key and push reaches it", "a second attach for the same key replaces the first", "detach removes only the link still held", "push with no link throws LinkDetachedError", "an unknown target is refused before the registry is consulted"
Code under test: packages/orch/src/control/agent-links.ts (attachLink, detachLink, pushToLink, linkAttached, attachedBridgeKeys, LinkDetachedError), src/process-place.ts (placeHere)
Domain: link state {none, first held, second held, stale}
Model:
| held before | operation | after |
| none | attach K as A | A held |
| A | attach K as B | B held; push goes to B only |
| B | detach K with stale A | B still held |
| B | detach K with B | none; push throws LinkDetachedError |

## I-tests-1-30 A bridge message and delivery are accepted only in their declared shapes
Statement: `isBridgeMessage` accepts dispatch and steer with text, answer with text, questionId and optionId as a string or null, and model with model; it refuses a missing required field, a non-string optionId, an unknown action (on_done), and non-records. `isBridgeDelivery` accepts only `{id: string, message: valid}`.
Kind: decision
Tested by: agent-links.test.ts: "accept every action shape", "refuse a missing field, an unknown action, and a non-record", "a delivery is an id plus a message"
Code under test: packages/orch/src/shared/bridge-message.ts (isBridgeMessage, isBridgeDelivery)
Domain: action {dispatch, steer, answer, model, on_done}; optionId {string, null, 1, absent}
Model:
| value | result |
| {action dispatch, text} | true |
| {action answer, text, questionId, optionId null} | true |
| {action model, model} | true |
| {action dispatch} (no text) | false |
| {action answer, text, questionId} (no optionId) | false |
| {action answer, ..., optionId 1} | false |
| {action on_done, text} | false |
| "dispatch" (not a record) | false |

## I-tests-1-31 A reader returns an agent's result from the most authoritative source that has one, and an agent with none is "missing", never empty
Statement: `readAgentResult` answers, in order: the settled result of the dispatch named by the status (source "dispatch"), the newest run's result (source "presence"), then the last assistant text of the harness session (source "session", payload `{text}`). A running dispatch yields `missing` with reason containing "has not settled (<state>)" and "orch runs <name>". `readAgentTail(..., N)` returns the last N entries (tool calls shown by name) and the session path; a tail with no session file is missing.
Kind: decision
Tested by: agent-read.test.ts: "answers the settled result of the dispatch the agent's status names", "says a running dispatch has not settled, naming the agent", "answers the newest run's result, then the harness session", "an agent with nothing to report is missing, never empty", "a tail keeps the last entries asked for and the session path", "a tail of an agent with no session file is missing"
Code under test: packages/orch/src/agent/read.ts (readAgentResult, readAgentTail, readAgent), src/presence/store.ts (recordAgentStatus), src/store/run-rows.ts (upsertRun)
Domain: status state {done, working}; sources {dispatch run, newest run, session file}; N {2, 5}
Model:
| status | dispatch run | newest run | session | lookup |
| done, dispatch read-dispatch-1 settled "settled text" | yes | - | - | found, dispatch, "settled text" |
| working, dispatch read-dispatch-2 | not settled | - | - | missing, "has not settled (working)" and "orch runs reader" |
| no status dispatch | none | "from history" | - | found, presence, "from history" |
| done, sessionPath | none | none | last assistant "final answer" | found, session, {text final answer} |
| none | none | none | none | missing |
| tail N=2 over 4 entries (user, text, toolCall bash, text) | - | - | - | ["bash", "final answer"] |
| tail N=5, no session file | - | - | - | missing |

## I-tests-1-32 An ambiguous target is refused with one message that names the failure, the quoted target, every candidate key, and the key to address it by
Statement: `ambiguousTargetRefusal(target, candidates)` returns a `CommandRefusal` whose message contains "Ambiguous target", the quoted target, each `<name> (<key>)` and `  (<detail>)` when a detail exists, and "address it by its key". `resolveAgentView` raises the same wording for two live agents with one name.
Kind: decision
Tested by: ambiguous-target-says-what-to-do.test.ts: "the message names the failure, the target string, and every candidate", "it says what to send instead, so the caller is not left guessing", "it is a refusal, not an exit — the caller can act on it", "resolveAgentView raises that same one message"
Code under test: packages/orch/src/refusal.ts (ambiguousTargetRefusal, CommandRefusal), src/entities/lifecycle.ts (resolveAgentView)
Domain: candidates {keyaagent1 "worker" detail fix; keybagent1 "worker" detail null}
Model:
| candidates | message contains |
| two named worker, one with detail fix | "worker (keyaagent1)  (fix)", "worker (keybagent1)", "address it by its key" |
| one candidate, no detail | "address it by its key" |

## I-tests-1-33 Allowlists always hold the harness's recorded default model, and a question answer is delivered only in its valid option shape
Statement: `allowedModelPatterns` appends the recorded default (thinking suffix removed) to a non-empty allowlist when no pattern matches it; an empty allowlist stays empty. A `question` whose option kind is unknown is an error request. An `answer` delivered to an asking agent carries `{action:"answer", questionId, optionId, text}` where text and optionId are the chosen option's label and id; a number outside 1..N is refused with "answer with a number from 1 to 2" and nothing is delivered; a free-text question delivers `optionId: null`.
Kind: decision
Tested by: allowlist-holds-default.test.ts: "a hand-edited list without the default still shows and admits it", "a default the list already matches is not added twice", "a thinking suffix on the default is not part of the model name", "an empty list stays empty, because it already allows every model"; answer-dispatch.test.ts: "question choices retain order and deliver the selected id and label", "option question answered with 2", "free-text question is delivered with no option", "a question notice refuses unknown option kinds"
Code under test: packages/orch/src/settings/read.ts (allowedModelPatterns, allowlistWithDefault), src/daemon/server/handlers/write.ts (answerHere), src/daemon/client/wire.ts (parseRequest), src/types/question.ts
Domain: allowlist {[sonnet], [claude-*], []}; default {haiku, claude-haiku-4-5, haiku:high}; answer {"2", "3", "yes"} against two options
Model:
| allowlist | default | result |
| [sonnet] | haiku | [sonnet, haiku] |
| [claude-*] | claude-haiku-4-5 | [claude-*] |
| [sonnet] | haiku:high | [sonnet, haiku] |
| [] | haiku | [] |
| options [Allow once, Reject once], answer "2" | - | delivered {optionId second, text "Reject once"} |
| same, answer "3" or "yes" | - | refused "answer with a number from 1 to 2"; nothing delivered |
| no options, answer "yes" | - | delivered {optionId null, text yes} |

## I-tests-1-34 Waiters on a question see answered, dropped or pending, and an answer reaches a question only while it is open
Statement: `awaitAnswer` resolves `{state:"answered", answer, optionId}` after an answer, `{state:"dropped"}` after `dropAgentQuestion`, and `{state:"pending"}` after waitMs elapses (at least waitMs). A newly recorded question with supersede wakes every waiter of the old one with dropped. An unknown or foreign question id is refused "question <id> is not a question of <agent>". Answering after a drop is refused "<agent> is not asking a question".
Kind: state-machine
Tested by: answer-dispatch.test.ts: "question choices retain order and deliver the selected id and label", "dropping a question prevents an answer", "await-answer returns pending after its wait elapses", "await-answer refuses unknown and foreign question ids", "superseding a question wakes every waiter of the old question"; bridge-apply.test.ts: "resolves matching answers and drops answers for other questions"
Code under test: packages/orch/src/daemon/server/handlers/lifecycle.ts (awaitAnswer, dropAgentQuestion, recordAgentQuestion), src/daemon/server/handlers/write.ts (answerHere), src/store/question-rows.ts (recordQuestion), src/agent/presence.ts (answers.await)
Domain: question state {open, answered, dropped}; wait {elapses, resolved}
Model:
| state | event | result |
| open | answer "2" | answered |
| open | dropAgentQuestion | dropped |
| open | waitMs elapses | pending |
| open (old) | new question with supersede | dropped (every waiter) |
| dropped | answer yes | refused "<agent> is not asking a question" |

## I-tests-1-35 A control verb reaches an asking agent only through its attached link, and reports each other state with a distinct outcome
Statement: `deliverControl(..., {kind:"answer"})` returns `{outcome:"invoke", ack:"expected"}` and pushes the answer when the agent is asking with its link attached. Not asking: `{outcome:"answer", reason:"not-asking", text:"<key> is not asking a question"}` and nothing pushed. Asking with no link: rejects `LinkDetachedError`. Asking with a dead process: rejects `AgentGoneError`. An adapter with no answer-taking bridge (codex): `{outcome:"answer", reason:"no-environment-role", text:"cannot answer <key>: adapter codex takes no answers"}`. Steer and answer deliveries reach a link with the agent's acked id.
Kind: decision
Tested by: answer-dispatch.test.ts: "pushes the answer and its question id", "returns not-asking without pushing", "reports a detached bridge for a live asking agent", "reports a gone asking agent", "answers with a clear absence when the adapter takes no answers"; control-dispatch.test.ts: "pushes run and steer with their action ids", "reports a detached bridge for a live agent", "reports a gone agent before pushing to its link", "answers only when status has no pending question"; control-ack.test.ts: "waits for the matching reader acknowledgement", "never claims consumption for an unacknowledged channel"
Code under test: packages/orch/src/control/dispatch.ts (deliverControl), src/control/ack.ts (acknowledgeDelivery), src/control/agent-links.ts, src/control/agent-gone.ts (AgentGoneError)
Domain: asking {yes, no}; link {attached, none}; process {live, dead}; adapter {pi, codex}
Model:
| asking | link | process | adapter | outcome |
| yes | attached | live | pi | invoke, ack expected; delivery pushed |
| no | attached | live | pi | answer not-asking; nothing pushed |
| yes | none | live | pi | throws LinkDetachedError |
| yes | none | dead | pi | throws AgentGoneError |
| yes | none | live | codex | answer no-environment-role |

## I-tests-1-36 A bridge agent applies each delivery once, acks every receipt, and reports its applied model pin back to orchd
Statement: a dispatch is sent to the harness then acked; a redelivered id is acked again but not sent twice. A model delivery calls the harness model setter, acks, and reports `applied`. A `session_start` reasserts the same pin and reports again. A thinking level the harness changes away from the pin is reasserted once. A harness that clamps the level causes one extra reassert and no loop. Stopping presence detaches the daemon link. A bridge terminal turn publishes "idle" for a turn_end with no text and "done" for a settled turn with assistant text.
Kind: state-machine
Tested by: bridge-apply.test.ts: "applies dispatch before ack, dedupes redelivery, and detaches", "applies model deliveries through model control"; bridge-reasserts-pin.test.ts: "reasserts after session_start and reports the applied pin", "reasserts one time for a foreign level and ignores apply events", "a harness clamp does not create a reassert loop"; bridge-terminal.test.ts: "empty and tool-only turn_end turns still publish a terminal idle state", "a settled turn with assistant text publishes done"
Code under test: packages/orch/src/agent/presence.ts (createAgentPresence, modelControl.reassert), src/agent/tools.ts (registerAgentTools), src/presence/store.ts, src/types/agent.ts (DaemonLink, ControlOutcomeReport)
Domain: pin {openai/gpt:medium}; events {session_start, turn_end, agent_settled}
Model:
| step | model calls | thinking calls | state or applied |
| model delivery openai/gpt:medium | [openai/gpt] | [medium] | applied {openai/gpt, medium} |
| session_start | +1 model | +1 thinking | applied again |
| harness selects low | +1 model | +1 thinking (back to medium) | applied thinking medium |
| harness clamps, reassert() | 2 total | 2 total | applied {openai/gpt, low} |
| turn_end, no text | - | - | idle |
| agent_settled after message "finished" | - | - | done |

## I-tests-1-37 The daemon bridge attach is answered, then pushes deliveries on that socket; it refuses unknown and keyless attaches and detaches a bridge when its socket or the server closes
Statement: a known live key gets `{attached:true, open:1}` and then deliveries as `{delivery}` lines on the same socket, with `onBridgeAttached` run after the reply. A second socket for the same key takes over. An unknown key gets error UNKNOWN_AGENT and a `bridge.refused` log; a live key later logs `bridge.attached`. A keyless attach gets INVALID_PARAMS. Socket close, server close and `dropLinks()` each take the attached count to 0. The client re-sends a refused attach on the same link, reconnects after `bridge_reconnect_ms` and re-attaches the same key, reassembles a delivery split across chunks, drops a delivery whose action is unknown, and makes no further connection after `detach()`. An absent socket path resolves undefined.
Kind: protocol
Tested by: bridge-link-server.test.ts: "attaches, replies, notifies after the reply write, and pushes deliveries", "a socket close detaches its bridge", "a second socket replaces the first link", "attach for an agent the store does not know is refused and the server keeps serving", "attach without a key is rejected", "server close detaches every bridge", "dropping bridges closes each bridge socket, so the bridge redials", "a bridge link hears when orchd does not know its key"; bridge-client.test.ts: "attaches, receives deliveries, acks on the link, and reconnects", "a refused attach is re-sent on the same link until orchd accepts it", "dead endpoints resolve undefined without invoking handlers"
Code under test: packages/orch/src/daemon/server/rpc.ts (startRpcServer), src/control/agent-links.ts, src/agent/daemon-client.ts (createDaemonLink), src/daemon/client/socket.ts (openJsonLineLink), src/daemon/client/runtime-files.ts, src/shared/bridge-message.ts
Domain: attach key {live, unknown, absent}; refused attaches {0, 2}; close trigger {socket, server, dropLinks}
Model:
| condition | reply | attached count after |
| live key | attached true, open 1; deliveries follow on that socket | 1 |
| unknown key | error UNKNOWN_AGENT; bridge.refused logged | 0 |
| no key | error INVALID_PARAMS | 0 |
| socket close, server close, or dropLinks() | - | 0 |
| attach refused twice | client re-sends 3 times on one link; attached() true | - |

## I-tests-1-38 Locked and gated commands are wrapped through orch lock, a read-only agent is refused every write outside its output directory and every unclassified tool, and compaction is requested at the configured token point
Statement: a bash command equal to a locked command runs as `... lock -- '<command>'` and a given timeout grows by 180 (30 becomes 210); a project's lock list replaces the install's and an invalid project file leaves the install's. A read-only gate with output D allows a write inside D and refuses a write outside with "orch refused this write: <abs> is outside D, the only directory this agent may write in."; bash and mcp__* are refused "orch refused this tool: this agent is read-only, and writes only inside D."; out null refuses write with "orch refused this tool: this agent is read-only." Read and orch_ask are allowed. After turn_end, compaction is requested once tokens reach `workers.compact_at_tokens.pi[<provider>/<model>]`, not again until its onComplete, and never below the point or for a model with no entry.
Kind: decision
Tested by: bridge-command-gate.test.ts: "a locked bash command is rewritten through orch lock before it runs", "a locked command's timeout grows by the lock wait; no timeout stays none", "an unlocked command and a non-bash tool are left alone", "a project's lock list replaces the install's", "a project file changed between two calls applies to the second", "an invalid project file leaves the install's lists"; bridge-read-only.test.ts: "allows writes inside the output directory", "read-only without an output directory allows reads and refuses writes", "allows reads and orch tools", "refuses outside writes and unclassified tools", "refuses locked commands under a root and still locks without one"; bridge-compaction.test.ts: "compacts once a turn ends at the point for the current model", "asks once until the running compaction settles", "below the point, or on a model with no entry, the harness keeps its default"
Code under test: packages/orch/src/agent/tools.ts (registerAgentTools, tool_call handler), src/agent/compaction.ts (registerCompaction), src/policy/read-only.ts (ReadOnly, ReadOnlyGate), src/settings/manager.ts (projectViewSettingsManager), extensions/pi/vocabulary.ts (PI_IDENTITY)
Domain: gate {D, null, none}; compaction point for openai-codex/gpt-5.6-luna = 100000; tokens {99999, 100000, 120000, 500000}
Model:
| case | result |
| bash "bun test" with locked list, timeout 30 | command lock-wrapped; timeout 210 |
| read-only D, write D/round-1.md | allowed |
| read-only D, edit src/a.ts | block "orch refused this write: ... is outside D ..." |
| read-only D, bash ls | block "orch refused this tool: ... writes only inside D." |
| read-only null, write notes.md | block "orch refused this tool: this agent is read-only." |
| tokens 100000 at turn end | 1 compaction request |
| tokens 120000, second turn end before onComplete | still 1 request |
| tokens 99999, or model anthropic/claude-haiku-4-5, or no model | 0 requests |

## I-tests-1-39 A lead gets the orch peer tools, and a worker gets orch_ask alone unless the fleet setting grants peer tools to workers
Statement: `registerAgentTools` for a non-worker registers orch_ask, orch_agents, orch_read. For a worker it registers orch_ask and none of orch_agents, orch_send, orch_read unless `fleet.worker_peer_tools` is true.
Kind: decision
Tested by: bridge-worker-tools.test.ts: "a lead gets the peer tools", "a worker gets orch_ask and no peer tool", "a worker gets the peer tools when the settings give them to workers"
Code under test: packages/orch/src/agent/tools.ts (registerAgentTools)
Domain: role {lead, worker}; fleet.worker_peer_tools {false, true}
Model:
| role | worker_peer_tools | orch_ask | orch_agents | orch_read |
| lead | n/a | yes | yes | yes |
| worker | false | yes | no | no |
| worker | true | yes | yes | yes |

## I-tests-1-40 A claim stamps an agent for one session, repeats are unchanged, another session is refused until the agent is reclaimed
Statement: `claimAgent(dir, id, token, now)` returns stamped when unclaimed; the same token again returns unchanged and keeps the first claim; a different token returns refused "claimed-by-other" and leaves the row; `reclaimAgent` clears both fields so another token can claim; an unknown id returns refused "unknown-agent".
Kind: state-machine
Tested by: claim-agent.test.ts: "unclaimed + A → stamped", "claimed A, claim A → unchanged", "claimed A, reclaimAgent(id) then B → stamped with B", "claimed A, plain claim B → refused claimed-by-other, row unchanged", "unknown id → refused unknown-agent"
Code under test: packages/orch/src/store/agent-rows.ts (claimAgent, reclaimAgent, agentById)
Domain: claimant {A, B}; state {unclaimed, claimed A, reclaimed}
Model:
| state | claim | result | session_token after |
| unclaimed | A | stamped | A |
| claimed A | A | unchanged | A |
| claimed A | B | refused claimed-by-other | A |
| claimed A, reclaimed | B | stamped | B |
| no row | A | refused unknown-agent | n/a |

## I-tests-1-41 A caller is an agent, a session or the operator by its credential and harness marker, and override flags are operator-only
Statement: `callerKindOf` returns "agent" when the launch credential names an agent whose recorded token equals the harness session id; "session" when a harness marker is set and the token differs or no credential exists; "operator" when no marker is set; "session" when a launch credential exists without a marker. `refuseNonOperatorOverride(caller, flag)` passes only for operator and throws "<flag> is operator-only: a driving session may only touch agents it holds." for session and agent.
Kind: decision
Tested by: caller-kind.test.ts: "id + recorded token is agent", "a harness marker is a session even when its token differs", "a harness marker is a session without a launch credential", "no harness marker is the operator", "a launch credential without a harness marker is never the operator", "a raw terminal registers a row and stays the operator", "an unregistered session asks the daemon registration seam", "override flags are allowed only for the operator", "override flags refuse a driving session", "override flags refuse a spawned agent"
Code under test: packages/orch/src/policy/caller.ts (callerKindOf), src/identity/credential.ts (callerCredential), src/identity/launch.ts (LAUNCH_ENV), src/shared/session-env.ts, src/commands/self.ts (registerCaller, whoAmI, refuseNonOperatorOverride), src/store/agent-rows.ts (agentIdBySessionToken)
Domain: harness marker {set, unset}; launch credential {absent, agent id}; token {equal, different}
Model:
| marker | credential | token | kind |
| set | agent id | equal | agent |
| set | agent id | different | session |
| set | absent | - | session |
| unset | absent | - | operator |
| unset | agent id | - | session |

## I-tests-1-42 The close verb is authorized by ownership: the operator may close anything, an orch may close its own tree and adoptions, an agent may close only itself, and a refused close names whose agent it is
Statement: `ownsAgent(dir, orch, id)` holds for the orch itself, its provenance descendants and an open lease holder; `callerAuthority("operator", ...)` is human, a harness session with no orch row has no authority, and `refuseClose` returns null for the human, for an orch closing its own slaves at any depth, and for an agent closing itself; otherwise it returns a refusal naming the other orch ("cannot close slaveB", "not yours to close"). `sweeps` is true for an orch's tree and adoptions and never for the caller or another tree. A provenance cycle terminates.
Kind: decision
Tested by: close-authority.test.ts: "ownership is self, provenance descendants, or an open lease", "the human may close anything", "a raw terminal with an orch row is still the human", "a harness session with no orch row has no authority", "an orch may close the slaves it owns, at any depth", "an agent may NOT close another orch's slaves, and is told whose it is", "an agent may not close a peer orch either", "an agent may always close itself — acting on yourself is not driving a fleet", "adopting grants the right to end, and the spawner keeps it", "a sweep takes the caller's tree and adoptions, never the caller or another tree", "a provenance cycle terminates instead of hanging"
Code under test: packages/orch/src/policy/close-authority.ts (ownsAgent, callerAuthority, refuseClose, sweeps)
Domain: authority {human, orch, agent, session}; target {slaveA, grandA, slaveB, orchB, orchA}
Model: omitted (ownership is a graph predicate; the tests list each case as a single assertion)

## I-tests-1-43 Close, abort and reap report an outcome for every target they were given, and close ends a row whether or not a pane remains
Statement: `cmdClose` and `cmdAbort` act on every named target, by name, key or pane id, including foreign-space targets; the per-target outcome is "done" or "error" with the real error text; a pane the plexer no longer has is closed (done), not failed. A successful pane close retains a still-listed pane's registry and presence; a failed signal retains both and exits 1. A presence pid with no recorded process closes the pane without signalling and ends the row. Close and abort ignore owner and spawnedBy gates. Duplicate targets count once. A dead paneless close is a no-op that ends the row. An id with a pane closes the pane by its real handle, and the plexer is never handed a coordinate for an agent with no pane. The --json list names agents. A closed-agent close is an ok no-op and leaves endedAt unchanged. Steer stays blocked by the space wall.
Kind: state-machine
Tested by: close-always.test.ts: "closes a foreign-space target by name, key, or pane id", "a successful backend close retains a pane that is still listed", "a failed signal retains the registry and presence and reports failure", "presence pid without a recorded process closes the pane without signalling and ends the row", "close ignores owner and spawnedBy gates", "abort ignores owner gate", "duplicate close targets count once", "dead pane-less close is a successful no-op that ends the row and leaves presence to reap", "steer remains blocked by the space wall"; close-reports-every-target.test.ts: "--json carries a per-target outcome, not just the successes", "a failed target reports outcome error WITH the real error text", "a pane the plexer no longer has is CLOSED, not failed", "the exit code still reflects whether every target closed"; close-is-keyed-by-agent-id.test.ts: "an agent whose pane is gone is never handed to the plexer as a pane", "an agent whose pane is gone still ends, and reports done", "what a human is told they closed is the agent, not the plexer's coordinate", "the --json closed list names agents, so a caller can map it back", "the plexer is still handed the real handle when there IS a pane"; close-gone-agent.test.ts: "a key the store never held is a no-op success", "a second close of an ended agent changes nothing"
Code under test: packages/orch/src/commands/lifecycle/close.ts (cmdClose, cmdAbort), src/daemon/server/handlers/lifecycle.ts (closeAgent), src/presence/store.ts, src/store/agent-view.ts, src/policy/space.ts (checkWall)
Domain: target form {name, key, pane id}; plexer outcome {removed, pane gone, error "herdr refused: pane is busy"}
Model:
| target | pane | outcome |
| name, key, or pane id, foreign space | live | closed; registry dropped |
| pane still listed after backend close | listed | registry and presence kept; exit 1 |
| pane gone from plexer | gone | done |
| no pane, dead pid | none | done; row ended |
| herdr refuses (pane is busy) | live | error with the real text; row kept |
| unknown key close | - | ok no-op |

## I-tests-1-44 Governance: an unscoped write to a leased agent is refused, the holder and the space operator may write, a cross-space write hits the wall unless overridden, and a refused write leaves the lease and outbox untouched
Statement: `governWrite(dir, target, request)` refuses an unscoped actor while a live orch holds the lease (message names the holder); allows an unleased target; allows the holder; refuses a foreign live holder in the same space and names it; allows a dead holder; `steal` does not take a live holder's lease; a cross-space write is refused by the wall ("space wall") before the lease, and `crossSpace` clears only the wall. The space operator writes to a same-space leased agent without taking the lease, and a foreign operator still hits the wall. `checkWall` allows same-space and unplaced agents, refuses a cross-space pair and names both spaces, and moving an agent moves its wall, not its id. A refused enqueue inside `withTransaction` leaves the lease unchanged and enqueues nothing; a granted write and its enqueue commit together.
Kind: decision
Tested by: broker-governance.test.ts: "an unscoped actor is refused while a live orch holds the lease", "an unscoped actor may write to an unleased target", "the lease holder may write to its own agent", "a foreign live holder in the same space is refused and named", "a dead holder is not a collision", "--steal on a driving verb does not take a live holder's lease", "a cross-space write is refused by the wall before the lease", "--space clears the wall but the lease still applies", "the space operator writes to a same-space leased agent without taking the lease", "a foreign space's operator still hits the wall", "a refused enqueue leaves the lease exactly as it was", "a granted write and its enqueue commit together", "an unleased target is writable by any same-space actor"; broker-ownership.test.ts: "refuses cross-space writes unless explicitly overridden", "moving an agent between spaces moves the wall, not its identity"; broker-daemon-hardening.test.ts: "ack is idempotent when the same id is acknowledged twice"
Code under test: packages/orch/src/daemon/server/governance.ts (governWrite), src/policy/space.ts (checkWall), src/policy/close-authority.ts, src/store/lease-rows.ts (currentLease), src/store/connection.ts (withTransaction), src/daemon/server/outbox.ts (markOutboxDelivered, selectPendingOutbox)
Domain: actor {unscoped, holder, same-space foreign, cross-space, space operator}; lease {live holder, dead holder, none}; crossSpace {false, true}
Model:
| actor | lease | crossSpace | result |
| unscoped | live holder | - | refused, names holder |
| unscoped | none | - | allowed |
| holder | live | - | allowed |
| foreign same space | live | - | refused, names holder |
| foreign same space | dead | - | allowed |
| cross-space | any | false | refused "space wall", before lease |
| cross-space | any | true | lease still applies |
| refused enqueue | live | - | lease unchanged; outbox empty |

## I-tests-1-45 The outbox delivers each message once across concurrent drains, retries a throwing delivery without blocking later messages, and replay has no gap
Statement: concurrent `drainOutbox` calls deliver a message id once; a delivery that throws is retried and does not block later messages (retried:1, awaiting:0 in the test); acknowledging an id twice is idempotent and leaves no pending row. `EventBuffer.since(n)` after the newest sequence returns no events with gap false and reports oldestSeq. RPC parameters for dispatch and steer reject null, arrays and non-string fields.
Kind: state-machine
Tested by: broker-daemon-hardening.test.ts: "dispatch/steer validation rejects null, arrays, and non-string fields", "ack is idempotent when the same id is acknowledged twice", "a throwing delivery is retried and does not poison later messages", "concurrent drains do not redeliver one message id", "replay after the newest sequence is empty without a gap"
Code under test: packages/orch/src/daemon/server/outbox.ts (drainOutbox, markOutboxDelivered, selectPendingOutbox), src/daemon/server/events.ts (EventBuffer), src/daemon/server/rpc-params.ts (RPC_PARAMS)
Domain: deliveries {ok, throws}; concurrent drains {2}; replay since {99}
Model:
| condition | result |
| throwing message "throws" then "b" | "b" delivered; "throws" retried |
| two concurrent drains | delivery count 1 |
| ack same id twice | no throw; no pending rows |
| since(99) with newest 98 | events [], gap false, oldestSeq 1 |

## I-tests-1-46 Ownership is the composed holder alone, and a lease moves to a new holder through adoption with its history kept
Statement: `agentView(...).heldBy` is null before any lease and `{orchId, since}` after acquiring one; adoption by a second orch makes `heldBy` that orch with the new `since`, `currentLease` names the new holder, and `leaseHistory` records the prior holder with its release reason. `spawnedBy` remains null for an adopted agent with no spawner.
Kind: state-machine
Tested by: broker-ownership.test.ts: "the composed holder is the only ownership record, and adoption moves it"
Code under test: packages/orch/src/store/lease-rows.ts (currentLease, leaseHistory), src/store/agent-view.ts (agentView)
Domain: holder {orchaaaaa1, orchbbbbb1}; since {2, 3}
Model:
| state | heldBy |
| no lease | null |
| orchaaaaa1 acquires at 2 | {orchaaaaa1, 2} |
| orchbbbbb1 adopts at 3 | {orchbbbbb1, 3}; history keeps orchaaaaa1 with a release reason |

## I-tests-1-47 A claude session's tool gate and hooks map every ruling and every hook event to the exact output the harness reads, and a transcript's usage counts each assistant message once
Statement: `isGatedTool` is true for Bash, Edit, Write and false for Read. A ruling "run" yields no output; "refuse" yields a PreToolUse deny with the reason; "lock" yields `updatedInput` with the wrapped command and timeout grown by lockWaitMs; no ruling is refused. `hookToolCall` needs a tool_name and returns undefined without one. `stopWakesLater` is true when background tasks or session crons are in flight, else false. `transcriptUsage` sums each assistant message once from its last line, counts missing fields as zero, and returns undefined for a transcript with no usage.
Kind: decision
Tested by: claude-tool-gate.test.ts: "gates only tools orch rules", "builds requests with Bash command and environment", "maps run, refuse, and lock rulings", "a PreToolUse payload becomes the call the mod sees, and one without a tool is no call", "the hook prints a refusal, a rewritten input, or nothing to let the call run", "a call orchd gives no ruling on is refused"; claude-hooks.test.ts: "stores the hooks settings under ORCH_DIR", "runs for every Claude session and lets the shim self-gate", "background work or a session cron in flight wakes the session later, so the run goes on", "a Stop with nothing in flight, or with neither list, ends the run"; claude-transcript-usage.test.ts: "sums each assistant message once, from its last line", "a missing count reads as zero", "a transcript with no usage gives none"
Code under test: packages/orch/src/adapters/claude-tool-gate.ts (isGatedTool, gateRequest, preToolUseOutput), packages/orch/src/adapters/claude-hooks.ts (claudeHooksSettingsPath, stopWakesLater), packages/orch/src/adapters/claude.ts, packages/orch/extensions/claude/*
Domain: tools {Bash, Edit, Write, Read}; rulings {run, refuse, lock, none}; Stop lists {background_tasks, session_crons, neither}
Model:
| ruling | PreToolUse output |
| run | none (call runs) |
| refuse reason read-only | permissionDecision deny with reason |
| lock command L, lockWaitMs 180000 | updatedInput command L; timeout grown by 180000 |
| none (orchd gives no ruling) | deny |
| Stop with background task or cron | wakes later (true) |
| Stop with neither list | ends (false) |

## I-tests-1-48 The Claude mod's turn lifecycle reports every state the harness reaches, drops nothing silently, and orders report calls so the result follows the status
Statement: an unowned session (no CLAUDE_PID owner) only watches and makes no reports or tool-gate calls. A start reports identity (model, sessionId, sessionPath) and attaches. A dispatch, steer or delivery is acked before the prompt is reported; a duplicate delivery is acked twice and submitted once; an aborted delivery reports `lastError "Claude did not take the <action>: stopped"`. Abort targets only the main turn with no ack. Completion reports state done with lastText, cumulative tokens and turns, then the result. A question reports asking and no result; a turn that stops with work in flight reports working; API error and refusal report state error with lastError; aborted reports aborted. Unreachable reports are retried for the same batch after `retry_ms`; a refused report is not retried. A permission ask makes an orch question; its decision is allow, always (with suggestions as updatedPermissions) or deny.
Kind: state-machine
Tested by: claude-mod.test.ts: "an agent without CLAUDE_PID still reports and attaches without a watch", "a non-agent without CLAUDE_PID starts no loop", "1: unowned sessions watch but make no reports or tool gate calls", "2: start reports identity and attaches", "3: dispatch delivery", "4: steer delivery", "5: dropped dispatch", "6: duplicate delivery is acknowledged twice, submitted once", "abort targets the main turn without an ack", "abort with no running turn does nothing", "a notice that Claude waits on a person reports asking, and an idle notice reports nothing", "7: completion reports result and cumulative usage", "a turn that stops with work in flight reports working, and the turn that work wakes settles the run", "8: question waits instead of reporting a result", "9: aborted, error and refusal", "unreachable reports retry the same batch before the next report", "a refused report is not retried and does not block the next report", "a permission without a decision asks orch and returns the selected rules", "a permission decision beneath passes through with no question", "a tool call that settles drops the question of its permission prompt", "monitor lines enter a turn as plugin text and advance the next watch cursor", "headless questions report asking in the notice batch and working after an answer", "orch answers an interactive question while its dialog remains pending", "the dialog answering first drops the orch question"; claude-asks.test.ts: "one single-select question has indexed choices and maps its result", "multiple questions and multi-select use text without choices", "bad shapes are not intercepted", "permissions carry suggestions only for allow always", "without suggestions only allow and reject are offered"
Code under test: packages/orch/extensions/claude/* (mod), packages/orch/src/adapters/claude.ts, src/adapters/claude-asks.ts (askOfQuestions, askOfPermission), src/daemon/client/rpc.ts
Domain: delivery action {dispatch, steer}; report outcomes {accepted, refused, unreachable}; permission decision {allow, always, reject}
Model (dispatch lifecycle, verbatim order from the test):
| scenario | observable result |
| 2 start | report-status {model, sessionId, sessionPath}; watch then attach sent |
| 3 dispatch "do it" | ack d1, then submit {text, asUser true}, then report-prompt |
| 4 steer "do it" | as 3, submit with wait false |
| 5 stopped dispatch | lastError "Claude did not take the dispatch: stopped"; state error |
| 7 completion | report-status done lastText "All done."; report-result; cumulative tokens {1,2,3,4}; turns 1 then 2 |
| 8 question | question notice; report-status asking; no report-result |
| 9 errors | aborted; error "Claude ended the turn on an API error"; error "Claude refused the turn: e" |
| unreachable report | retried after retry_ms 5; prompts first, first, second |
| refused report | not retried; prompts first, second |
| permission, always chosen | decision {behavior allow, updatedPermissions suggestions} |
| options without suggestions | only allow and reject offered; always denies |

## I-tests-1-49 The Claude plugin files, marketplace entry and daemon long poll carry the same identity, options and bounds everywhere
Statement: `claudePluginFiles` writes exactly the plugin files; the manifest is named orch at the package version with userConfig keys exactly port_file, report_timeout_ms, retry_ms, socket, token_file, each defaulting to its settings value. `withLeadPlugin` keeps other enabled plugins and enables orch@orch. The mod reads LAUNCH_ENV, READ_ONLY_ENV, OUT_DIR_ENV through `$.env.get`. A daemon await-answer uses a bounded long poll: `waitMs` 599500 inside a 600000 ms timeout. A dropped or stopped question yields no answer and makes no request. `daemonOptions` requires `socket`.
Kind: structural
Tested by: claude-plugin.test.ts: "resolves the settings, plugin and bundle paths", "resolves marketplace and user settings paths", "enables the lead plugin without losing other settings", "writes exactly the three plugin files", "declares orch identity and all daemon options with defaults", "registers the module and exposes each option the mod reads", "reads launch and read-only env names through Claude's env API"; claude-mod-daemon.test.ts: "awaits an answer through pending and unreachable replies with bounded long polls", "dropped and stopped questions have no answer", "maps options and requires the socket"
Code under test: packages/orch/src/adapters/claude-plugin.ts (claudeSettingsPath, claudePluginDir, claudePluginFiles, withLeadPlugin, CLAUDE_PLUGIN_ID), packages/orch/extensions/claude/* (daemon link, awaitAnswer, daemonOptions)
Domain: userConfig keys {port_file, report_timeout_ms, retry_ms, socket, token_file}; plugin id orch@orch; waitMs {599500}; timeout {600000}
Model:
| case | result |
| await-answer, first reply unreachable, then pending, then answered | answered; 3 fetches; waitMs 599500 in a 600000 timeout |
| dropped question | undefined, no request |
| daemonOptions without socket | throws "orch plugin option socket is not set; run orch setup" |

## I-tests-1-50 A worker's Claude settings file is a digest-named snapshot of the install file, and a launch never changes the install
Statement: policies that differ yield two files named `settings.<64 hex>.json`, each keeping the install's keys and turning off orch@orch; equal policies share one file; changing the install yields a new file and leaves the old one. A read-only policy (inheritMcp false) sets `env.ENABLE_CLAUDEAI_MCP_SERVERS` to "false"; an inheriting one does not. A launch never changes the install file. A missing or malformed install file throws "run orch setup" or "fix the JSON by hand". An argv with no orchDir writes nothing. Setup removes hooks from the install file and writes the hooks file beside it.
Kind: state-machine
Tested by: claude-adapter.test.ts: "policies that differ get two files, each with the install's keys", "equal policies share a file; a changed install file gives a new one and leaves the old", "a read-only policy turns the account's connectors off, an inheriting one does not", "a launch never changes the install file", "a launch refuses a bad install file", "an argv with no orchDir writes nothing", "setup removes hooks and keeps the user's other keys", "a mod launch loads the plugin and the install file; a hooks launch loads the hooks file and no plugin", "a hooks worker snapshot keeps orch's hooks and sits beside the hooks file", "setup writes the hooks file from the install file's keys and orch's hooks"
Code under test: packages/orch/src/adapters/claude.ts (claudeAdapter.interactiveArgv, headlessCmd, settingsFile.sync), src/adapters/claude-plugin.ts, src/adapters/claude-hooks.ts (claudeHooksSettingsPath, CLAUDE_HOOK_EVENTS)
Domain: policy {inheritMcp true, false}; install {present, absent, malformed}
Model:
| case | result |
| two policies differing | two digest-named files, same keys |
| same policy twice | same file |
| install changed | new file; old file unchanged |
| read-only (inheritMcp false) | env ENABLE_CLAUDEAI_MCP_SERVERS "false" |
| install missing | throws "run orch setup" |
| install malformed | throws "fix the JSON by hand" |

## I-tests-1-51 Layer, build and identity rules are enforced by the static checkers, and every checker's clean-tree half passes on the real source
Statement: `layerOf` classifies CLI and bin files as client, orchd modules and node builtins as server, and types and daemon wire files as shared. `violations(graph)` flags a client or shared module that loads a server module (directly or through shared modules, with its chain); server-to-server loads pass. `ratchet(baseline, current)` reports new loads as added and removed-but-listed entries as stale. The packaged `orch` bin is `dist/bin/orch.js`, built for node from `bin/orch.ts`, and `install:global` builds before `npm install -g`. Stamping the build commit writes every slot and refuses a bundle with none. ACP wire methods appear only under src/acp/. Mods and harness bundles reach no Node API, package or src/store module. Composition happens only at roots, adapter control methods are called only from the dispatcher, command code branches on no provider id, lease and provenance never share a column, launch env reads stay in identity/launch.ts, integration names stay in their own code, and state files and fs.watch stay out of src.
Kind: structural
Tested by: check-layers.test.ts: "the CLI is client, orchd's modules are server, the rest is shared", "a client or shared module loading server code is a violation; server loading server is not", "a client module reaching server code through shared modules is traced with its chain", "the baseline only shrinks: a new load fails, and so does an entry the code no longer has", "the real tree is scanned: the graph holds the CLI and orchd entry points"; build-bin.test.ts: "always stamps a node shebang and executable mode", "is written over every slot in the bundle", "refuses a bundle that lost its slot, rather than ship unstamped", "the `orch` bin points at the packaged entrypoint, not bin/orch.ts", "a global install cannot happen without a build in front of it"; check-bridge.test.ts: "rejects an SDK import under src/control/", "rejects every wire method in nested extensions with each quote style", "names a Node module two files deep", "clean entry has no store chain", "finds direct and transitive store imports with full chains", "flags createServices calls outside the three roots", "flags a concrete backend implementation import", "flags .steer / .answer / .setModel called from a command", "flags === / !== against a quoted provider or backend id", "flags an identity object literal", "flags INSERT and UPDATE SQL that welds a lease holder into spawned_by", "flags a launch env read outside launch.ts with the file and constant named", "every spelling fails in core: literal, key, identifier, type, constant, comment", "status.json is forbidden under src but allowed outside the scanned scopes", "fs.watch is forbidden outside src/settings/watch.ts", "passes the clean tree: no file in ANY scanned scope branches on an environment id"
Code under test: packages/orch/scripts/check-layers.ts, packages/orch/scripts/build-bin.ts, packages/orch/scripts/check-bridge.ts, packages/orch/src/build-stamp.ts, packages/orch/package.json, packages/orch/layers-baseline.json
Domain: layers {client, server, shared}; checker rules as listed in the check-bridge tests (ACP scope, mod imports, store chain, composition roots, dispatcher calls, identity branches, identity construction, lease vs provenance, launch env, integration names, state files, fs.watch)
Model: omitted (static rules; each test is one line-or-graph case)

## I-tests-1-52 The fleet capacity counts live agents of this host per root pack, per space and per host, and a view of the fleet renders them in one fixed line
Statement: `computeFleetCapacity` builds one pack per root agent with `used` (live agents on this host only; an ended agent does not count) and `cap` from fleet.max_agents_per_pack; spaces carry `cap` from max_agents_per_space or null; `total` is this host's used with cap from max_agents_total or null; `packRootId` restricts packs to one root. `formatCapacityLine` renders "pack <name> used/cap - space <name> used/cap ... - host <name> used/cap" with "unlimited" for null caps and the caller's pack first.
Kind: decision
Tested by: capacity.test.ts: "one pack per root, each against the per-pack cap; roots never sum into one pack", "an ended agent with alive presence does not count toward capacity", "a selected root scopes the packs to that one pack", "reports configured per-space caps", "uses null for an unlimited total", "the total is one host's: an agent the fleet runs on another host fills its pack and space, not this host", "formats one pack per root, the caller's first, then each space, then the host's total under its name", "keeps the caller's single-agent pack and omits other single-agent packs"
Code under test: packages/orch/src/policy/capacity.ts (computeFleetCapacity, packsUsed, formatCapacityLine), src/types/store.ts (AgentView), src/types/presence.ts (PresenceEntry), src/types/host.ts (HostIdentity)
Domain: caps {max_agents_per_pack 10, max_agents_per_space {main: 6}, max_agents_total unset or 7}; hosts {laptop, far}
Model:
| case | result |
| root, child (main), foreign root (other) | packs foreign 1/10, root 2/10; packsUsed 3 |
| ended agent with live presence | total.used 0 |
| packRootId root | packs [root 2/10]; packsUsed 2 |
| root + here (laptop) + there (far) | packs root 3/10; spaces main 3/6; laptop total 2, far total 1 |
| total cap 7, root with child and foreign | "pack you 2/10 - space main 2/6 - space other 1/unlimited - host laptop 3/7" |

## I-tests-1-53 A fleet read asks a plexer for its panes only when the plexer is the default or holds a live agent
Statement: `buildEntities` calls `placementInventory.list()` on an enabled plexer only when it is the default backend or an agent placement sits in it. An enabled non-default plexer with no agent is never asked.
Kind: decision
Tested by: census-asks-plexers-in-use.test.ts: "an enabled plexer that is not the default and holds no agent is never asked", "a plexer a live agent sits in is asked for its panes"
Code under test: packages/orch/src/entities/inventory.ts (buildEntities)
Domain: plexer tmux holds an agent {no, yes}
Model:
| holds an agent | asked count |
| no | 0 |
| yes (handle %1) | 1 |

## I-tests-1-54 A pane's identity is its minted id alone, and a tmux or herdr pane is never an identity
Statement: a pane id is never an agent identity: `isAgentId` is true for a minted id and false for a pane such as "%5"; a pane key containing "/" or a plexer-and-space key ("headless~local~42") is not an identity; tmux's agent key is `identity.id` for the minted key.
Kind: structural
Tested by: cli-backends-tmux.test.ts: "a tmux agent's key is the minted id, never its pane"; commands-panes.test.ts: "pane identity is the minted id alone", "a plexer-and-space key is not an identity"; cli-backends-herdr-headless.test.ts: "spawn uses the caller-minted key verbatim and creates its presence dir"
Code under test: packages/orch/src/shared/agent-id.ts (mintAgentId, isAgentId), src/backends/tmux/index.ts, src/backends/headless/index.ts
Domain: identifier {minted 10-char id, "%5", "headless~local~42"}
Model: omitted (shape check)

## I-tests-1-55 A fleet-wide selection and the plexer for a new agent are resolved from the environment the caller sits in, and an installed plexer is selectable from outside its session
Statement: `resolveBackend({explicit, configured})` returns the explicit id when given and throws "Unknown backend" for an unknown one; with no explicit id it selects an available placing environment (herdr or tmux, whichever the caller sits in) and falls back to headless only when none places an agent. `resolveAdapter(id)` throws listing the supported adapters for an unknown id. An installed tmux or herdr is selectable from outside its session, and its refusal text is its own.
Kind: decision
Tested by: cli-backends-herdr-headless.test.ts: "herdr, headless, held, tmux, and orca are all registered", "explicit headless selection resolves the headless backend", "unknown explicit backend id throws with the supported list", "unknown adapter is rejected with supported adapter ids", "implicit selection follows the capability probe, never throwing", "implicit selection falls back to headless when no plexer answers"; cli-backends-tmux.test.ts: "explicit selection resolves the registered backend without a PATH probe", "selects an available placing environment, whichever one the caller sits in", "falls back to headless only when no environment can place an agent", "an installed plexer is selectable from outside its session, and refuses in its own words", "herdr is selectable from outside a herdr session"
Code under test: packages/orch/src/backends/registry.ts (resolveBackend, getBackend, allBackends), src/adapters/registry.ts (resolveAdapter)
Domain: backend ids {headless, held, herdr, orca, tmux}; explicit {null, aider, headless, tmux, herdr}; environment {herdr, tmux, none}
Model:
| explicit | environment | result |
| null | herdr | herdr |
| null | tmux | tmux |
| null | none | headless |
| aider | - | throws "Unknown backend" |
| tmux | outside tmux | tmux (no PATH probe) |
| herdr | outside herdr | herdr |

## I-tests-1-56 A tmux or headless home space is named after its subject, is always labelled, and a missing tmux server lists as no spaces
Statement: `spaceHome.create(subject, {label})` names the session by the label verbatim when given, else `orch-<kind>-<id>` with `.` and `:` replaced by `-`; it returns the session coordinate with its root group and handle. `focus` switches to the session; `rename` and `close` address it by name; `list` returns one `{coordinate,label}` per session and [] when no server runs; any other tmux error is rethrown.
Kind: decision
Tested by: backend-space-home.test.ts: "focus switches the client to the session holding the space", "create names the session after the space and returns its root window and pane", "rename and close address the session coordinate", "list reports every session as a coordinate with a label", "list with no tmux server running is empty, so a spawn opens a session that starts one", "list still throws a tmux failure that is not a missing server", "an unlabelled pack home is named for the pack it was opened for", "an unlabelled space home is named for the space, not for the pack", "a subject id the plexer would refuse is made safe, never passed through", "a caller-supplied label is used verbatim"
Code under test: packages/orch/src/backends/tmux/index.ts (TmuxBackend.spaceHome)
Domain: subject {space s7, pack p1, pack my.proj:v1.2}; label {release, none}; list stderr {no server running, unknown option}
Model:
| subject | label | coordinate |
| space s7 | none | orch-space-s7 |
| pack p1 | none | orch-pack-p1 |
| pack my.proj:v1.2 | none | orch-pack-my-proj-v1-2 |
| space s7 | release | release |
| list, "no server running" | - | [] |
| list, "unknown option" | - | throws "tmux failed" |

## I-tests-1-57 A tmux pane is an agent's place only with its orch key, and a tmux spawn is placed into its planned pane with the fleet's project scope, never the worktree's
Statement: tmux `placementInventory.list()` includes only panes with a non-empty `@orch_agent_key`; `focused` is true only for an active pane in an active window of an attached session; `status` is read from the agent's presence record (null when none). `spawn` with a group runs split-window at the planned target with `-h` for right and `-v` for down, sets `@orch_agent_key` and `@orch_agent`, runs no select-layout, and exports `ORCH_PROJECT` as the launch's fleet project (not the worktree cwd). With no group it runs new-window. An empty orchDir is not exported. `groupHome.list` covers only windows holding an orch pane, and `groupHome.create` runs new-window with the label. `waitAgentStatus` polls the presence record and throws /timed out/ at the timeout or when the pane has no key. `labeling.setLabel` sets the pane title and `agentNaming.renameAgent` sets `@orch_agent_name`.
Kind: decision
Tested by: backend-tmux.test.ts: "the pane inventory surfaces only orch-spawned panes", "inventory status is read from the pane's presence status.json", "inventory status is null when no presence status.json exists", "waitAgentStatus polls presence status.json until it matches or times out", "waiting fails immediately when the pane has no presence key", "spawn places the agent into an existing group via split-window when opts.group is set", "spawn splits the planned target pane, not whatever pane the window has active", "spawn opens a new window via new-window when no group is given", "groups() and workspaces() are scoped to windows/sessions containing an orch pane", "createGroup opens a window and reports its root pane, throwing on failure", "setLabel and renameAgent write two distinct pane options", "an agent is launched with its fleet's project scope (1.13)" (three tests)
Code under test: packages/orch/src/backends/tmux/index.ts (TmuxBackend), src/shared/environment.ts (ENVIRONMENT_ENV), src/identity/launch.ts (LAUNCH_ENV), src/shared/agent-id.ts, src/orch-dir.ts (orchDirAt)
Domain: panes {%1 keyed, %2 unkeyed, %3 keyed in attached-less session}; split {right, down}; project {fleet /repo/main, worktree /repo/wt-feature}
Model:
| case | result |
| group @1, split right | split-window -t @1 -h; ORCH_PROJECT=/repo/main, not the worktree |
| group @1, split down, target %7 | split-window -t %7 -v |
| no group | new-window; no split |
| orchDir "" | ORCH_DIR not exported |
| agent wait "done" on working presence, 50 ms | throws /timed out/ |
| no presence key | throws /timed out/ immediately |

## I-tests-1-58 An Orca or herdr pane is placed, typed into and retried only through its own verbs, and a gone pane becomes AgentGoneError after one call
Statement: Orca `spawn` types `cd '<cwd>' && env ... '<argv>'` into a new terminal (or the handed-over one) with LAUNCH_ENV set, and `submit` sends `--text --enter`; `sendKeys(C-c)` sends `--interrupt`; `sendKeys(Escape)` sends `--text \x1b`; a `terminal_gone` response throws AgentGoneError after one call. An Orca terminal split right runs `--direction horizontal` and down runs `vertical`. Herdr pane input retries a plain failure up to 4 attempts and throws AgentGoneError after one attempt for `pane_not_found`. Herdr `agentStatus.wait` runs `agent wait <h> --until <state> --timeout <ms>` and `screen.read` runs `pane read <h> --source recent-unwrapped --lines <n>`.
Kind: decision
Tested by: backend-orca.test.ts: "spawn types the launch environment and adapter command", "spawn intoHandle sends to the handed-over terminal", "agentInput.submit sends text and enter", "agentInput.sendKeys sends interrupt for C-c", "agentInput.sendKeys sends the Escape byte", "pane input reports gone handles", "a caller pane is split rather than given a new tab", "placement.open with a target splits that handle", "placement.open creates a terminal in the cwd worktree"; backend-herdr.test.ts: "pane input reports gone handles without retrying and retries plain failures", "waiting uses agent wait --until, not the removed top-level wait", "reads recent unwrapped pane output"
Code under test: packages/orch/src/backends/orca/index.ts, src/backends/orca/cli.ts (createOrcaCli, OrcaCommandError, orcaBinary), src/backends/herdr/index.ts, src/backends/herdr/cli.ts, src/retry.ts (retryingSync), src/control/agent-gone.ts (AgentGoneError)
Domain: keys {C-c, Escape}; herdr error {pane_not_found, plain failure}; split {right, down}
Model:
| backend | input | result |
| orca | sendKeys C-c | --interrupt |
| orca | sendKeys Escape | --text "\x1b" |
| orca | terminal_gone | AgentGoneError, 1 call |
| herdr | pane_not_found | AgentGoneError, 1 attempt |
| herdr | plain "temporary failure" | throws after 4 attempts |

## I-tests-1-59 Herdr places each new pane in a workspace the caller resolved, with focus preserved, refuses an unresolved workspace, and bounces a same-tab move so herdr executes it
Statement: every herdr tab or split creation carries `--no-focus`; a spawn with no caller pane creates a tab in the resolved workspace; `targetHandle` splits that pane; `intoHandle` launches into the handed-over pane without splitting or closing it; `agent_not_ready` keeps the pane; a live agent-name collision is refused before start. A group or pane with no workspace throws "no herdr workspace was resolved" and creates nothing. A `groupHome.move` answered `changed:false, reason:"same_tab"` is re-sent through a throwaway tab (three calls); `changed:true` adopts a replacement pane id; `changed:false` with another reason throws that reason. `coordinateOf` is the pane's workspace or null when herdr no longer lists it; focus is the pane its workspace shows.
Kind: state-machine
Tested by: backend-herdr.test.ts: "starts an authority-bearing herdr agent with the adapter command", "agent_not_ready keeps the pane and does not close it", "a caller pane is split rather than given a new tab", "pane and tab creation always preserves focus", "a handed-over pane is launched into directly, never split or closed", "a place running a command splits a pane, then types the quoted command into its shell", "a group is created with the environment its own pane will launch under", "a group with no coordinate is refused, not placed wherever herdr is focused", "a pane with no coordinate is refused the same way", "the inventory answers which workspace holds a pane, and null for one herdr no longer lists", "a pane is focused when its workspace shows it, not when herdr's one global focus names it", "a planned target pane is split directly, never re-seated afterwards", "a same-tab re-seat bounces through a throwaway tab so herdr executes it", "adopts herdr's replacement pane id after move", "a refused move surfaces herdr's reason instead of claiming success", "refuses a live herdr agent name before start"
Code under test: packages/orch/src/backends/herdr/index.ts (HerdrBackend, spawn, groupHome.move, placementInventory), src/backends/herdr/cli.ts
Domain: workspace {ws-test, none}; move result {same_tab, changed with pane, tab_not_found}
Model:
| case | result |
| workspace undefined | throws "no herdr workspace was resolved"; no tab/split |
| move same_tab | move to tab, move new-tab, move back; returns undefined |
| move changed true, pane w0:p7 | adopts w0:p7 |
| move tab_not_found | throws "tab_not_found" |
| live agent name pi-agent | throws "herdr agent name collision: pi-agent" |

## I-tests-1-60 The Orca HUD writes a pane frame only when the agent state changes, maps states to frames, and re-resolves its tty after a failed write
Statement: the Orca HUD sends an OSC 9999 frame to the pane tty for each agent state change (working with its task as prompt, asking as "waiting", idle as "done"), sends nothing for an unchanged snapshot, an unknown state, or a reporter for another pane, and re-reads the tty after a failed write; hudActive is false without an id or outside an Orca pane.
Statement: the Orca OSC HUD writes `{"state":S,"prompt":P}` frames only on change: working (prompt = task), asking maps to "waiting", idle maps to "done"; an unknown state writes nothing; a reporter for another pane writes nothing; `hudActive` is false without an id or outside an Orca pane. A failed tty write re-resolves the tty on the next report, and a null shell pid defers the frame to the next report.
Kind: state-machine
Tested by: backend-orca-hud.test.ts: "is inactive without an id or outside an orca pane", "writes working state and suppresses unchanged frames", "maps asking to waiting and idle to done", "ignores unknown states", "re-resolves the tty after a write failure", "retries a pane whose shell is not up yet", "does not report to a different pane"
Code under test: packages/orch/src/backends/orca/hud.ts (createOrcaHud, createPaneStatusReporter), src/store/spawn-registration.ts
Domain: state {working, asking, idle, unknown-state}; pane {term-1, term-2}
Model:
| state | frame |
| working, task fix cli | {"state":"working","prompt":"fix cli"} once |
| asking | {"state":"waiting","prompt":""} |
| idle | {"state":"done","prompt":""} |
| unknown-state | nothing |
| write throws, then next report | tty re-read; frame written on the second report |
| shell null, then 42 | frame deferred, then written with latest prompt |

## I-tests-1-61 Orca's CLI wraps its failures with their codes, and an unreachable Orca server reads as down
Statement: `ack` throws OrcaCommandError with the response's error code on `ok:false`; `json` throws with a null code on a schema mismatch; `serverStatus()` is `{running:false, version:null}` when the executor throws and `{running:true, version}` from appVersion otherwise; `orcaBinary()` is "orca-ide" on Linux and "orca" elsewhere; `terminals` lists rows via `terminal list --json`, with `--worktree` when a selector is given; the Orca backend lists terminals as placements and groups by tab with placementCount, and its `serverInfo.running()` is null when down.
Kind: decision
Tested by: backend-orca-cli.test.ts: "terminals lists rows with JSON", "terminals passes a worktree selector", "ack surfaces gone handle error codes", "json rejects a wrong result shape with a null code", "serverStatus reads the app version", "serverStatus reports a down server when the status command cannot connect", "uses the Orca IDE binary on Linux"; backend-orca.test.ts: "placementInventory.list returns terminal targets", "groupHome.list returns terminal groups", "serverInfo.running reports the Orca version or null when down", "identity.current returns the minted id only inside Orca", "isInsideSession mirrors ORCA_PANE_KEY"
Code under test: packages/orch/src/backends/orca/cli.ts (createOrcaCli, OrcaCommandError, orcaBinary), src/backends/orca/index.ts, src/host.ts (hostOs)
Domain: executor outcome {ok, ok false with code terminal_handle_stale, schema mismatch, throws}; ORCA_PANE_KEY {unset, term-1}
Model:
| executor | call | result |
| ok false, terminal_handle_stale | ack | OrcaCommandError code terminal_handle_stale |
| ok, result fails schema | json | OrcaCommandError code null |
| throws connection refused | serverStatus or serverInfo.running | down (null / running false) |
| ok, appVersion 1.4.200 | serverStatus | running true, version 1.4.200 |
| ORCA_PANE_KEY unset | isInsideSession | false; identity null |

## I-tests-1-62 A daemon credential is the token file alone, and a command matching a locked pattern is wrapped once by orch lock
Statement: a daemon-served credential is the token file (mode 0600) inside the orch directory (mode 0700), with no other enrolled client list; a command matching a locked pattern is rewritten once through `orch lock` and is never wrapped a second time.
Statement: `daemon-credential.test.ts`: the token file (mode 0600) and the orch directory (0700) are the whole credential; nothing else is enrolled (no allowlist beside the token). `command-gate`: a locked pattern matches at a command start, after a separator or prefix command, and inside quotes, never a longer word; a locked command is wrapped by `orch lock` and never wrapped twice.
Kind: structural
Tested by: daemon-credential.test.ts: "nothing else is enrolled: there is no allowlist beside the token"; command-gate.test.ts: "matches a pattern at the start, after a separator, after a prefix command, and inside quotes", "never matches a longer word", "wraps a match in orch lock and quotes the original command", "never wraps a command that is already wrapped"; command-lock.test.ts: "a second process waits while a live process holds the pattern", "a lock whose holder is gone is replaced"
Code under test: packages/orch/src/daemon/server/* (token handling), src/policy/command-gate.ts (not verified by name), src/commands/lock.ts (not verified by name)
Domain: file modes {token 0600, orch dir 0700}
Model: omitted (read by title and selected assertions only)

## Questions
- Several files were read by test title and selected assertions only, not in full: codex-adapter, command-gate, command-lock, command-paths, command-refusal, command-space-fields, commands-* (clean, control, daemon, events, fleet, help, hosts, index, lease, lifecycle, logging, models, panes, queue, resolve, results, review, runs, self, setup, space, spawn, status, target, whoami), compaction-env, control-ack (read), control-dispatch (scenario table read), council-* (all eight), cross-pack-result-delivery, daemon-capacity-hold, daemon-credential (partial). Invariants drawn from those are one line of their titles. Their Code under test lines name the files they most likely import, not confirmed by reading their imports.
- claude-mod.test.ts and claude-mod-daemon.test.ts were read by assertion lines, not every fixture. The turn-state table (I-48) is verbatim from their expect calls.
- check-bridge.test.ts rules are many. I-51 summarizes them and does not list every rule name or fixture; each is a pure line or graph check, so the statements hold per call.
- In I-tests-1-62, `command-gate` and `command-lock` code under test are guesses at module names; the test imports were not read in full.
- The count is 62 sections, above the 25 to 50 asked, because several files state distinct laws. Strongest first is roughly the order of 1 to 20.
