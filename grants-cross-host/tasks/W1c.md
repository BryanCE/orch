# W1c: tests after the crash

All paths are under `packages/orch/`. Verify with `bun --filter @bryance/orch tc` and read only your own files' errors.

## T11b Tests: prompt entries through orchd, and no casts in the settings-write test
Edit test/settings-write-rpc.test.ts:
- Import `isRecord` from ../src/util.ts and `type RpcRequestContext` from ../src/types/daemon.ts.
- `nextText`: replace the two type checks and the `as Record<string, unknown>` with `if (!isRecord(parsed)) throw new Error("bad fixture"); const section = parsed[key]; if (!isRecord(section)) throw new Error("bad section"); return JSON.stringify({ ...parsed, [key]: { ...section, [leaf]: value } });`
- `contextFor(screens: ReturnType<typeof idleDaemonState>["held"]): RpcRequestContext { return { transport: "unix", screens }; }` (no `as const`). `peerContextFor` gets the return type `RpcRequestContext` too.
New test/settings-prompt-rpc.test.ts. Copy the imports, `dirs`/`afterEach`, `setup()`, `contextFor` and `peerContextFor` from test/settings-write-rpc.test.ts (drop `nextText`, `readFileSync` and `writeSettings`), and import `changePromptEntriesOn` from ../src/daemon/server/handlers/settings.ts. A helper `function params(change: PromptChange, extra: { actorIsOperator?: boolean; actor?: string; host?: string | null } = {}) { return { host: extra.host ?? null, project: null, actorIsOperator: extra.actorIsOperator ?? true, actor: extra.actor, change }; }` with `type PromptChange` from ../src/daemon/client/protocol.ts. One `describe("prompt-entries RPC", ...)` with these cases, each calling `await changePromptEntriesOn(state, params(...), contextFor(state.held))` unless a case says otherwise:
- "add then list": `{ kind: "add", entry: "Run the checks." }` answers `entries` equal to `["Run the checks."]`; a following `{ kind: "list" }` answers the same `entries`, and `file.kind` `"default"`.
- "remove keeps the other entry": add `"first"`, add `"second"`, then `{ kind: "remove", position: 1 }` answers `entries` equal to `["second"]`.
- "clear empties the level": add `"x"`, then `{ kind: "clear" }` answers `entries` equal to `[]`.
- "set names a file": `writeFileSync(join(orchDir, "notes.md"), "One rule.\n")` (imports from node:fs and node:path); `{ kind: "set", value: join(orchDir, "notes.md"), base: null }` answers `file.kind` `"named"` and `file.path` equal to `join(orchDir, "notes.md")`.
- "an agent may not write prompts": `params({ kind: "add", entry: "x" }, { actorIsOperator: false, actor: "agent-a" })` rejects with a message containing `operator-only for an agent`.
- "a linked host cannot chain": `params({ kind: "list" }, { host: "lab" })` with `peerContextFor(state.held)` rejects with a message containing `cannot ask this one to reach lab`.
Do not run the tests: the lead runs them.
Verify: test/settings-prompt-rpc.test.ts test/settings-write-rpc.test.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
