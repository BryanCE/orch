# Calls on `$`
Source: `/tmp/claude-1000/-mnt-c-dev-personal-orch/19d268e1-7298-40d2-8d4e-809c988538e7/scratchpad/mods-types/claude-code.d.ts`

Line numbers below are in that source. Types are copied verbatim where shown; signatures identify the full argument/result type aliases.

## 1. `$.http.fetch` and `$.http.stream`

**Signature** (4909, 4935):
```ts
fetch: (url: string, init?: HttpInit) => Promise<HttpResponse>;
stream: (url: string, init?: HttpInit, options?: HttpStreamOptions) => HookStream<HttpStreamChunk, HttpResponse>;
```

**HttpInit** (7804-7879):
```ts
export type HttpInit = {
    method?: string;
    headers?: Record<string, string>;
    body?: HttpBody;
    compress?: HttpCompress;
    auth?: string;
    socketPath?: string;
    timeoutMs?: number;
    redirect?: 'follow' | 'manual';
};
```
The `socketPath` documentation (7844-7854): “The absolute path of a Unix domain socket the request goes over instead of TCP (near 100 B at most): one per session, in a private directory. The URL still gives path, query and Host; redirects stay on it; no proxy; `https:` is TLS verified against the URL's host (always, once `auth` rides), so a credential reaches only its host. No relative path, no NUL.”
The `timeoutMs` documentation (7855-7862): “How long the whole call may take, redirects and body included, before the request is canceled and the call rejects, in milliseconds; 30 seconds when absent, ten minutes at most. A stream is held to it too. Read on a plugin's own fetch alone: an engine request ignores it.”

**HttpResponse** (7881-7918):
```ts
export type HttpResponse = {
    status: number;
    ok: boolean;
    headers: Record<string, string>;
    text: string;
    isStreaming?: true;
    sendIndex?: number;
};
```
**HttpStreamChunk** (7922-7930):
```ts
export type HttpStreamChunk = {
    text: string;
    base64?: undefined;
} | {
    base64: string;
    text?: undefined;
};
```
**HttpStreamOptions** (7933-7944):
```ts
export type HttpStreamOptions = {
    as?: FsReadAs;
    signal?: AbortSignal;
};
```
The fetch doc says (4873-4884): “Fetches `url` through the host (never the plugin's own network) and resolves `{ status, ok, headers, text }` once the body is read. http or https, to whatever the host reaches, unless the organization's web-fetch policy refuses it. `CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC` refuses a built-in's request, and any plugin's that carries `auth`; a model request a hook edits keeps the session's credential under it, at its own URL and method.”
The stream doc says (4911-4934): “Runs `fetch`'s request as a stream: the final response's body piece by piece, whatever its status, then `{ status, ok, headers }`, `text` empty. The request goes at the first pull, under every rule and limit `fetch` is under, its 4 MiB and its timeout too. The loop is the call's life: leaving it, `return()`, the signal or the module unloading cancels it. It is no event of its own: hooks hear it once, as `http.fetch` (`*` and `http.*` too), and refuse, rewrite or answer it there. Where any hook hears the call the body arrives as one piece once they are done. The piece is the `text` they answer: as bytes, the response's own where they are UTF-8 and still read as that text, else the text's UTF-8.”

## 2. `$.prompt.submit`

**Signature** (4047, and EventCalls at 7218):
```ts
submit: EventCalls['prompt']['submit'];
submit: (input: PromptSubmitArgs) => Promise<PromptSubmitResult>;
```
**PromptSubmitArgs** (13712-13761):
```ts
export type PromptSubmitArgs = Omit<PromptSubmitInput, 'origin' | 'turnId' | 'wait' | 'context' | 'command' | 'isMeta'> & {
    asUser?: true;
    wait?: boolean;
    consent?: string;
};
```
Its `asUser` doc: “Submit the text as the person's own words, read bare without the \"The <plugin> plugin sent a message\" frame; absent means framed.” Its `wait` doc: “`false` lets the prompt enter the running turn of the main conversation, after the tool calls under way; absent or `true`, it waits for idle. Hooks read it once; the call resolves as it enters. It interrupts nothing, may wait to start the next turn, and speaks for no person, `asUser` or not.” Its `consent` doc says it is once per act at the person's own machine; the text is 1-4096 characters and not blank; it is never stored, and no hook or model gets it; and “Not with `wait: false`.” (13716-13761).

**PromptSubmitInput** (13819-13895):
```ts
export type PromptSubmitInput = {
    text: string;
    command?: PromptSubmitCommand;
    isMeta?: true;
    attachments?: readonly PromptSubmitAttachment[];
    context?: readonly string[];
    turnId?: string;
    wait: boolean;
    origin: PromptOrigin;
};
```
Nested types (13772-13817):
```ts
export type PromptSubmitAttachment = {
    type: 'image' | 'audio' | 'document';
    mediaType?: string;
    filename?: string;
    id?: string;
};
export type PromptSubmitCommand = {
    name: string;
    args: string;
};
```
**PromptSubmitResult** (13897-13945):
```ts
export type PromptSubmitResult = {
    text: string;
    context?: readonly string[];
    origin?: PromptOrigin;
    drop?: undefined;
} | {
    drop: string;
    text?: undefined;
    context?: undefined;
    origin?: undefined;
};
```
Doc sentences (13897-13910): “What a `prompt.submit` hook returns and what `next(e)` resolves to: the prompt that entered, `{ text, context?, origin? }`, or `{ drop: reason }`. `next(e)` resolves once the prompt entered the session and its turn started, or it was queued behind the running one; not when the turn ends, which is `turn.complete`. A hook answering without `next` enters nothing.” A drop means the prompt did not enter; the hook's text is shown to the user as the reason, engine text is logged. After `next(e)` was answered, a drop fails the hook; its `.catch` is asked, or it is skipped by name, its last `next` kept (13927-13944).

## 3. Session calls

**Signatures** (3675 onward):
```ts
append: (args: SessionAppendArgs) => Promise<SessionAppendResult>;
id: () => Promise<string>;
cwd: () => Promise<string>;
model: () => Promise<string>;
usage: (args?: SessionUsageArgs) => Promise<SessionUsage>;
compact: EventCalls['session']['compact'];
```
`id` returns the session id (the transcript file's name) (3747-3750). `cwd` returns the absolute directory the session runs in; a timer that outlives its hook reads the session's directory, so keep the value read inside the hook if you need that hook's (a subagent's own) (3726-3732). `model` returns the main loop's model, as `/model` shows it (3738-3740).

**SessionAppendArgs** (16223-16299):
```ts
type SessionAppendArgs = {
    message: {
        type: 'user' | 'system';
        content: ApiContentBlock[];
        name?: `${string}.${string}`;
        data?: JsonValue;
    };
    agentId?: string;
};
```
Content must be text blocks alone; any other block or row type is refused with the reason. A user row waits for the next request of its loop and is stored where that request sends it. A named row joins at once. (16223-16292)
**SessionAppendResult** (16452-16490):
```ts
type SessionAppendResult = {
    message: SessionAppendMessage;
    uuid: string;
    deny?: undefined;
} | {
    deny: string;
    message?: undefined;
    uuid?: undefined;
};
```
The append documentation states: “`{ deny: reason }` when a plugin above refused it.” (3964-3966). A user row resolves once accepted; the request that carries it stores it, as a `plugin_note` attachment, and raises the event no second time (16475-16490).

**SessionUsageArgs** and **SessionUsage** (18033, 18071; signature above):
```ts
export type SessionUsageArgs = {
    breakdown?: 'full' | 'summary';
    columns?: number;
};
```
The usage call's documented result is `{ startedAt, context, rateLimits, cost }` as the status line has them; its plain call costs nothing; `full` counts each category with the token-count API as `/context` does, `summary` estimates locally (3782-3813). `SessionUsage` is a named type in the source (18033); its full fields and nested types are not reproduced here.

**Session compact** (3926, EventCalls 7255):
```ts
compact: EventCalls['session']['compact'];
compact: (input?: SessionCompactArgs) => Promise<SessionCompactResult>;
```
```ts
export type SessionCompactArgs = { instructions?: string };
export type SessionCompactResult = SessionCompacted | SessionCompactSkipped;
export type SessionCompacted = {
    messages: readonly SessionMessage[];
    tokensBefore?: number;
    tokensAfter?: number;
    usage?: ModelUsage;
    skip?: undefined;
};
export type SessionCompactSkipped = { skip: string; messages?: undefined };
```
Types at 16526-16637. Compacts between turns, through hooks then core. Resolves `{ skip }` when vetoed; rejects while a turn runs (3920-3925).

## 4. Turn calls

`$.turn` has only `abort` (4012-4028):
```ts
abort: (input: OpEventOf['turn.abort']) => Promise<void>;
```
The call cancels the main loop's running model turn (the id its `turn.start` handed this plugin); its running tools stop, with no interruption marker. It raises `turn.abort`. Rejects, naming both ids, when `turnId` is not the running turn's; a hook may end its own turn. Input is `OpEventOf['turn.abort']`; the alias's full shape was not read in this lookup.

## 5. Environment, filesystem, clock

**Environment signatures** (5073-5105):
```ts
get: (name: string) => Promise<string | undefined>;
set: (name: string, value: string | undefined) => Promise<EnvSetResult>;
```
A get name must be a string literal; validator lists names. Background untrusted session folders leave out most values settings set. Set unsets when value is undefined; some names are launch-only, more so off the person's machine. Set resolves `{}` or `{ deny }` (5082-5105).

**Filesystem** (the full member signatures, 4515-4718):
```ts
read: FsReadCall;
write: {
    (path: string, data: string | FsBytes): Promise<void>;
    (path: string, data: string | FsBytes, options: StoreCondition): Promise<StoreSetResult>;
};
remove: {
    (path: string): Promise<void>;
    (path: string, options: StoreCondition): Promise<StoreDeleteResult>;
};
rename: (from: string, to: string) => Promise<void>;
copy: (from: string, to: string) => Promise<void>;
list: (path?: string) => Promise<FsEntry[]>;
exists: (path: string) => Promise<boolean>;
stat: (path: string, options?: FsStatOptions) => Promise<FsStat>;
ancestors: (request: FsAncestorsRequest) => Promise<readonly FsAncestor[]>;
```
`FsReadCall` (7486-7490):
```ts
export type FsReadCall = {
    (path: string, options?: FsReadOptions): Promise<string | FsBytes>;
    (path: string, options: FsReadRangeOptions): Promise<string | FsBytes>;
};
```
The filesystem doc says: “A read's answer or a write over 4 MiB rejects, the implementation beneath the hooks rejects a network location untouched, an OS refusal with its errno.” In an untrusted background session, none but `stat` follows a link out of the folder; a file there with a second name is not opened, Windows writes none, and `ancestors` finds none (4500-4512).

**Clock** (4821-4865):
```ts
now: () => Promise<number>;
sleep: (ms: number, options?: SleepOptions) => Promise<void>;
after: TimerCall;
every: TimerCall;
```
`$.clock.sleep` wait is the hook's own time and its budget runs through it, as through no other `$` call; a `turn.step` generator pays every sleep out of its one budget (`next.budget.remainingMs`) (4830-4838). `after` calls `fn` once after ms; `cancel()` stops it; it never runs when a hook refuses it (4847-4851). `every` calls `fn` every ms (at least 1) until canceled; refused period ends interval (4853-4860).

## 6. Tool, command, UI

**`$.tool.register`** (4227; signature at 4227-4232):
```ts
register: (tool: ToolSpec) => Promise<{ tool: string; dispose: () => Promise<void> }>;
```
A registered tool's full name is `mcp__<plugin>__<name>`; reject until session binds at `session.start` (4220-4232).

**`$.command.run`, `$.command.register`** (4257, 4276-4287):
```ts
run: EventCalls['command']['run'];
run: (input: CommandRunArgs) => Promise<CommandRunResult>;
register: (command: CommandSpec) => Promise<{ command: string; dispose: () => Promise<void> }>;
```
`CommandRunArgs` (2355-2363): `Omit<CommandRunInput, 'origin' | 'args' | 'presentation'> & { args?: string }`. `CommandRunInput` has `command: string`, `args: string`, `origin: PromptOrigin`, `presentation: CommandPresentation` (2368-2400). `CommandRunResult` (2412 onward) has optional `text`, `context`, `ref`; full alias spans beyond the portion read. Run is queued until idle; rejects unknown name, inside hook turn/session-start wait, past Stop or host limit; organization's mod cannot run a person's mod command (4248-4255). Registration refuses a built-in name (4270-4287).

**UI** (3065 onward):
```ts
toast: (text: string | undefined, options?: ToastOptions) => void;
status: (text: string | undefined) => void;
```
Toast shows text briefly under plugin name; `timeoutMs` default 4000, `place`, `key`, `priority`; while pane opened with `holdToasts`, it waits undrawn, timer not started; past 50 waiting, an older leaves (3190-3206). Status pins/replaces this plugin's line; undefined removes it (3242-3251).

## 7. Process

**Signatures** (4958-5013):
```ts
run: (argv: readonly string[], init?: ProcessRunInit) => Promise<ProcessRunResult>;
spawn: (request: ProcessSpawnRequest) => HookStream<ProcessSpawnChunk, ProcessSpawnResult>;
hookEnv: () => Promise<Record<string, string>>;
```
`ProcessRunInit` (12343-12384):
```ts
export type ProcessRunInit = {
    cwd?: string;
    env?: Record<string, string>;
    stdin?: string;
    timeoutMs?: number;
    terminal?: true;
    sandbox?: true;
};
```
Timeout default is 30 seconds, ten minutes maximum; a background process left writing holds `run` until timeout; command cannot start or is still running at timeout => reject (4958-4971). `ProcessRunResult` (12389-12424): `{ exitCode: number; stdout: string; stderr: string; isStdoutTruncated: boolean; isStderrTruncated: boolean }`.
`ProcessSpawnRequest` (12453-12494):
```ts
export type ProcessSpawnRequest = {
    argv: readonly string[];
    cwd?: string;
    env?: Record<string, string>;
    input?: string;
    sandbox?: true;
};
```
`ProcessSpawnChunk` (12436-12451): `{ stream: 'stdout' | 'stderr'; text: string }`; `ProcessSpawnResult` (12498-12509): `{ code: number | null; signal: string | null }`. Spawn loop ends/kills child when the loop is left, `return()` is called, `next.signal` aborts, or module unloads; hook return alone does not kill it (4975-4994). `hookEnv` returns session/plugin variables for a child; `run` and `spawn` set none of them (5000-5013).

## 8. Unawaited work from `session.start`

The `session.start` `next` result can be awaited, then work launched with `void` and left running; example starts `$.process.spawn` and consumes the stream after the hook returns (4982-4995). The documentation says the child loop “runs on after the hook” and “ends with the child or with the module.” More generally, `$.session.waitUntil(work)` registers a promise for headless exit, max 30 seconds total for all plugins and `asyncRewake`; engine stops waiting when plugin unloads, reloads, crashes or is turned off (3851-3875). Without `waitUntil`, `session.start`-launched background work is not awaited by the hook; module unload ends it. `$.process.spawn` specifically is killed on module unloading or when its stream loop ends (4975-4994).
