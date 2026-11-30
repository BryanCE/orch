# Claude mod API review — W7 T3

Source: `/tmp/claude-1000/-mnt-c-dev-personal-orch/19d268e1-7298-40d2-8d4e-809c988538e7/scratchpad/mods-types/claude-code.d.ts` (line numbers below refer to this file).
Scope: `packages/orch/extensions/claude/{index,daemon,tool-gate,mod-api}.ts`; source review only, not a loaded-mod test. Local declarations are deliberately partial; omitted fields alone are not runtime incompatibilities.

- ok — All five installed hooks use `($, event, next)`; the ordinary-event contract is exactly that order, with a result or promise (L7317).
- ok — `on("session.start")` exists (L6587); the hook reads no event fields, awaits `next(event)`, and returns its result; core returns `{ cwd }` (L17948–17971).
- ok — `on("prompt.submit")` exists (L5984); `command?: { name: string; args: string }`, `origin`, and successful result `text: string`/alternative `{ drop: string }` support the reads and unchanged return (L13797–13932).
- ok — Outside-prompt origin checks use declared composer, bridge and SDK origins; plugin-origin submissions remain plugin-origin even with `asUser: true` (PromptOrigin L13513–13525, L13600–13618; L13712–13725).
- ok — `on("turn.complete")` exists (L6789); `answer: string`, optional `agentId`, optional usage, the four reason literals, and refusal category/explanation support the reads; returning `next(event)` preserves `{ text, usage?, by? }` (L21397–21500).
- ok — The four numeric usage counters read by `addUsage` are ModelUsage fields inherited by TurnUsage; extra model/cache-lifetime fields need not be read (L9326–9348, L21807–21831).
- ok — `on("session.end")` exists (L6742); `reason` includes `clear` and `resume`, `sessionId` is a string, and returning the awaited `next(event)` preserves `{ sessionId }` (L16874–16926).
- ok — `on("tool.call")` exists (L5668); `tool` is a string and built-in arguments sit beside it, not inside an `input` wrapper; the fallback permits arbitrary argument keys (L1504–1527, L20328–20341).
- ok — `tool.call` may return `{ deny: string }` without `next`, or call `next` with rewritten arguments; preserving the envelope and changing Bash `command` and numeric `timeout` uses this call-envelope contract (L5644–5650, L20328–20341). The declaration's loose fallback does not prove Bash's specific default/max timeout constants.
- wrong: `tool.call` acts as a guard but installs no registration `.catch`; its internal try/catch only covers the ruling request and mapping / a hook that throws elsewhere, exceeds budget or returns a wrong shape is skipped and the tool can run; the declaration explicitly prescribes a refusing `.catch` for this guard (L5635–5641, L5664–5666, L14133–14155).
- ok — `$.env.get(name)` returns `Promise<string | undefined>`; ORCH_AGENT_ID and launch-env reads fit (L5073–5084).
- ok — `$.fs.read(path)` without options returns `Promise<string>`; accepting it as unknown and narrowing to string is conservative, not an incompatible call (L7487–7490).
- ok — `$.clock.sleep(ms)` returns `Promise<void>`; omitting its optional signal is allowed (L4830–4842).
- ok — `$.http.fetch(url, init)` returns `Promise<HttpResponse>`; string method/body, string-valued headers, Unix `socketPath`, and numeric `timeoutMs` are accepted; response status/ok/text have the shapes used by daemon.ts (L4866–4909, L7801–7898).
- ok — `HTTP_MAX_TIMEOUT_MS = 600000` matches the documented ten-minute maximum; absent timeout means 30 seconds, so toolRuling's omitted timeout is bounded rather than unlimited (L7857–7864).
- ok — Socket POSTs and loopback POSTs are both within the HTTP API; a socket must be an absolute private Unix-socket path, near 100 bytes at most, with no NUL; this review cannot prove configured paths meet that runtime constraint (L7845–7856).
- ok — `$.prompt.submit({ text, asUser: true })` and the steer variant adding `wait: false` fit PromptSubmitArgs; false enters the running main turn after ongoing tools, absent/true waits for idle, and resolution means entered/queued, not turn finished (L13712–13736, L13889–13932; call signature L7218).
- ok — `$.session.id()`, `cwd()` and `model()` each return `Promise<string>`; `cwd()` from work outliving its hook reads the session directory (L3718–3747).
- ok — `$.session.info()` returns SessionInfo with `transcriptPath: string`; no optional transcriptPath is required in the local subset (L3820–3841, L17043).
- ok — `$.session.waitUntil(agent.reports, { label: "orch reports" })` accepts a PromiseLike and optional string label, returns void, and is called before the turn.complete hook returns (L3882–3914).
- ok — waitUntil holds headless exit only, for at most 30 seconds across all registered work; interactive quit/interrupt/signals need not wait, and conversation-dependent calls including prompt submission cannot start another turn during that exit phase (L3885–3899). The mod registers reports, not its infinite delivery loop.
- ok — A detached loop may call `$` after session.start returns: the declaration gives that exact pattern for a session-lifetime bridge loop (L4980–4989); calls after hook settlement lose the hook's agent/tool attribution (L9589–9600), not all permission to use `$`.
- ok — The delivery loop has no source-level stop flag, but module lifetime ends its environment; clock timers end when the old copy's in-flight hooks settle on reload (L4813–4819). The declaration does not promise a graceful resolution of the mod's infinite promise or a stop on every `session.end`: clear/resume keep the process with a new conversation (L16887–16917).
- ok — The clear/resume session.end hook queues a detached idle report; clear/resume continue the process, so the unload-only restriction cannot establish that this is forbidden. session.end still has a short shared wall-clock bound; on unload specifically, `$` answers only until the hook returns or that bound passes (L16874–16894). The declaration does not guarantee this detached report completes before a later shutdown.
- ok — `crypto.randomUUID(): string` is explicitly declared in the module globals (L23780–23790).
- ok — JSON.parse/stringify are used by the declaration's own module examples and storage contract (L3056, L3709, L4741–4743); the mod uses ordinary JSON operations.
- ok — Promise operations and Set are ordinary ECMAScript built-ins; PromiseLike/Promise are pervasive in API signatures and Set is explicitly discussed in the storage contract (L4741–4743). They are not Node/DOM APIs.
- ok — Date is acknowledged by the storage contract (L4741); Date.now is an ordinary ECMAScript method, not a Node API. This file does not separately redeclare Date.now, Promise.all/resolve or Set.add/has; it does explicitly offer the mediated epoch clock `$.clock.now()` (L4823–4828). No host runtime execution was used to strengthen that evidence.
- ok — `register(on, options)` is the entry and its return is ignored (a returned promise is awaited); PluginOptions matches the local string/number/boolean/readonly-string-array record (L11163–11174, L14103–14114).
- ok — A `.ts` source bundled as `hooks/register.js` can be an ES module: both suffixes are accepted, every accepted suffix is ESM, and static imports are permitted; `require` and any `import()` in a module are forbidden (L18–28). The four reviewed source files contain neither.
- ok — The loader reads the exported register function; each loaded file must be at most 1 MiB and the import closure at most 8 MiB (L7759–7768). Bundle emission format, emitted contents and size are not proven by these four source files, and no build was run.
- ok — The hooks environment has no DOM, Node, native timers or string code generation (L23656–23666); the four reviewed files use mediated env/fs/http/clock calls and no Node imports, require, eval, new Function or native timers. This is not a transitive audit of their imported core helpers.
- ok — The additional local declarations `turn.start`, session.state and `$.turn.abort({ turnId })` match the declared event fields and call shape, although the reviewed index.ts installs/calls none of those three (L21510–21546, L17979–18002, L4014–4028, L10018–10020).

## Wrong items only — most serious first

1. tool.call guard lacks a refusing registration `.catch`; engine-level hook failure can bypass the gate (L5635–5641, L5664–5666).
