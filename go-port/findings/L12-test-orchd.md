# L12 — How the tests stand up an orchd

## RPC servers, stubs, and daemon fixtures

### `stubRpcHandlers`
Signature: `stubRpcHandlers(overrides: Partial<RpcHandlers> = {}): RpcHandlers` (`packages/orch/test/helpers/rpc-handlers.ts:5`). It provides a complete handler table whose unoverridden methods throw, then applies overrides. Used by `daemon-rpc.test.ts`, `daemon-events.test.ts`, `commands-whoami.test.ts`, `commands-results.test.ts`, `far-orchd.ts`, and the test-local RPC server in `daemon-rpc.test.ts`.

```ts
export function stubRpcHandlers(overrides: Partial<RpcHandlers> = {}): RpcHandlers {
  const notStubbed = (): never => { throw new Error("rpc handler not stubbed"); };
  return {
    "daemon-status": notStubbed, "subscribe-events": notStubbed, "environment-labels": notStubbed,
    "peer-view": notStubbed, notify: notStubbed, status: notStubbed, attach: notStubbed,
    dispatch: notStubbed, message: notStubbed, "set-model": notStubbed, lifecycle: notStubbed,
    "clear-session": notStubbed, abort: notStubbed, "spawn-headless": notStubbed, spawn: notStubbed,
    tile: notStubbed, "council-convene": notStubbed, "council-round": notStubbed,
    "council-message": notStubbed, "council-close": notStubbed, "council-scores": notStubbed,
    tab: notStubbed, "agent-closed": notStubbed, detach: notStubbed, adopt: notStubbed,
    rename: notStubbed, reap: notStubbed, "reap-candidates": notStubbed, reclaim: notStubbed,
    "set-handle": notStubbed, spaces: notStubbed, "space-focus": notStubbed, "space-create": notStubbed,
    "space-rename": notStubbed, "space-delete": notStubbed, grants: notStubbed, hosts: notStubbed,
    "host-check": notStubbed, "host-forget": notStubbed, "host-scan": notStubbed,
    "host-trust": notStubbed, "host-key": notStubbed, "host-authorize": notStubbed,
    "peer-alive": notStubbed, "peer-drive": notStubbed, "peer-read": notStubbed,
    "peer-questions": notStubbed, "peer-grants": notStubbed, "peer-grant": notStubbed,
    "peer-status": notStubbed, "agent-read": notStubbed, "agent-pane": notStubbed,
    "agent-wait": notStubbed, "end-streams": notStubbed, reviews: notStubbed,
    "agent-worktree": notStubbed, "peer-worktree": notStubbed, "adopt-agent": notStubbed,
    "settings-read": notStubbed, "settings-write": notStubbed, "skills-install": notStubbed,
    "prompt-entries": notStubbed, "settings-reload": notStubbed, "harness-catalogues": notStubbed,
    "catalogue-refresh": notStubbed, "admit-model": notStubbed, "harness-files-sync": notStubbed,
    doctor: notStubbed, "setup-prerequisites": notStubbed, "setup-install": notStubbed,
    "setup-integrate": notStubbed, "notifier-probe": notStubbed, "plexers-available": notStubbed,
    "notify-test": notStubbed, "attach-screen": notStubbed, "peer-attach-screen": notStubbed,
    "screen-input": notStubbed, "screen-resize": notStubbed, "screen-detach": notStubbed,
    grant: notStubbed, "grant-challenge": notStubbed, "grant-signed": notStubbed,
    "grant-test": notStubbed, "grant-signer": notStubbed, "grant-signer-set": notStubbed,
    "queue-list": notStubbed, "queue-cancel": notStubbed, "queue-edit": notStubbed,
    "queue-take-on": notStubbed, "queue-reap": notStubbed, "queue-intake": notStubbed,
    clean: notStubbed, fleet: notStubbed, capacity: notStubbed, runs: notStubbed, run: notStubbed,
    "agent-status": notStubbed, "process-live": notStubbed, "resolve-target": notStubbed,
    self: notStubbed, "resolve-lifecycle": notStubbed, "close-targets": notStubbed,
    "owned-agents": notStubbed, orphans: notStubbed, orchs: notStubbed, "orch-pair": notStubbed,
    "orch-unpair": notStubbed, "mail-text": notStubbed, question: notStubbed,
    "await-answer": notStubbed, "drop-question": notStubbed, questions: notStubbed, ack: notStubbed,
    "report-status": notStubbed, "report-result": notStubbed, "report-prompt": notStubbed,
    "report-harness-event": notStubbed, "tool-gate": notStubbed, "command-lock": notStubbed,
    "command-unlock": notStubbed, enqueue: notStubbed, "control-outcome": notStubbed, reload: notStubbed,
    "update-check": notStubbed, update: notStubbed,
    ...overrides,
  };
}
```

(The code above is the same table in `rpc-handlers.ts:5-115`; each comma-separated property is one line in the source.)

### Real handlers served in-process
`serveDaemon(services: Services | DaemonServices): Promise<RpcServer>` (`daemon-state.ts:23`), used by command tests through `servedServices` (calls from command test files include `commands-clean`, `commands-fleet`, `commands-lease`, `commands-lifecycle`, `commands-logging`, `commands-queue`, `commands-resolve`, `commands-results`, `commands-review`, `commands-runs`, `commands-self`, `commands-space`, `commands-spawn`, and `commands-status`). `servedServices(options: TestServicesOptions, servers: RpcServer[]): Promise<Services>` (`:32`) adds this server to the supplied cleanup list. `serveFileDaemon(orchDir: OrchDir, servers: RpcServer[]): Promise<void>` (`:41`) uses `createServices({ orchDir })` so the server reads disk settings. `idleDaemonState(services, directory, pty = FakePtyProvider, pipes = fakePipes.provider): DaemonState` (`:47`) creates daemon state without starting loops; default PTY/pipes are fakes.

Full sources of the server-start helpers:
```ts
export async function serveDaemon(services: Services | DaemonServices): Promise<RpcServer> {
  const state = idleDaemonState(services, services.orchDir);
  const server = await startRpcServer(services.orchDir, rpcHandlers(state), { logger: services.logger });
  state.server = server;
  return server;
}

export async function servedServices(options: TestServicesOptions, servers: RpcServer[]): Promise<Services> {
  const services = testServices(options);
  servers.push(await serveDaemon(options.models === undefined ? services : { ...services, settingsFor: settingsForProjects(services.settings), models: options.models }));
  return services;
}

export async function serveFileDaemon(orchDir: OrchDir, servers: RpcServer[]): Promise<void> {
  servers.push(await serveDaemon(createServices({ orchDir })));
}
```
(`daemon-state.ts:23-44`.)

The other reusable server fixtures are `startFarOrchd(greeting: HostGreeting, options: FarOrchdOptions = {}): Promise<FarOrchd>` (`far-orchd.ts:58`), a real socket with peer/status/report handlers and stubbed remaining handlers; used through far-host and held-far tests. Its source constructs `idleDaemonState`, binds held PTYs, merges `rpcHandlers(state)` for ack/control/status reports with peer and held-screen handlers, calls `startRpcServer`, assigns `state.server`, and returns `close()` which closes server and temp dir (`far-orchd.ts:58-101`). `startHeldFar(greeting, options)` (`held-far.ts:68-76`) wraps it with fake PTYs by default. `nearOrchd(far, key, options)` (`held-far.ts:193-244`) optionally starts the near side's real RPC server (`options.serve`); far/near fixture callers are in far-host tests. These test fixtures do not run the production orchd boot loops.

## Seeding state for handlers

- `seedAgent(key: string, facts: AgentFacts = {}, directory: OrchDir): void` (`helpers/agent.ts:108-129`) registers via `registerSpawnedAgent`, adding agent/host identity and environment facts; `seedAgentRow(directory, fixture)` (`:57-69`) directly inserts normalized agent records.
- `seedLiveProcess(directory: OrchDir, agentId: string, now = Date.now()): void` (`agent.ts:135-141`) records the test runner's live process. `seedStatus(root: OrchDir, key: string, status: Record<string, unknown>): string` (`helpers/presence.ts:96-102`) ensures an agent exists and records its validated status row.
- Leases use production store APIs: e.g. `acquireLease(directory, agentId, orchId, now)` and `releaseLease(...)` from `src/store/lease-rows.ts`; `daemon-rpc.test.ts` acquires/releases a lease at lines 341-346. `seedOrch(directory, id, harnessId = "pi", now = Date.now())` (`agent.ts:34-40`) creates a holder before lease setup.
- Questions are created with `recordQuestion(directory, { id, agentId, question, askedAt, options, supersede })` from `src/store/question-rows.ts`; `commands-results.test.ts:169-172` records two questions and `:173-180` serves the resulting pending-question store query. For some tests the daemon response is supplied directly in a stub handler instead (`withQuestionsServer(root, questions, run)` at `commands-results.test.ts:105-112`).

## Running a verb and capturing output/exit status

The command tests import and invoke command functions (`cmdWhoami`, `cmdQuestions`, etc.) in the test process, passing `testServices({ orchDir, ... })`. They do not generally invoke the installed CLI entrypoint. `captureStdout(run)` (`helpers/stdout.ts:5-16`) replaces `process.stdout.write`, awaits `withExitCodeAsync(run)`, restores stdout in `finally`, and returns text. `withExitCodeAsync` saves/restores `process.exitCode` (`helpers/exit-code.ts:2-11`). `captureCommand` parses the final JSON line (`stdout.ts:29-32`). Some tests use the same stdout-replacement pattern locally; `commands-index.test.ts:39-68` directly runs `runCommand([...])`, stubs stdout/stderr and `process.exit`, and asserts unknown command sets `process.exitCode` to 1.

Full example (`commands-whoami.test.ts:19-25, 35-40`):
```ts
async function whoami(self: ResultOf<"self">, args: string[] = []): Promise<string> {
  const root = orchDirAt(process.env.ORCH_DIR!);
  const server = await startRpcServer(root, stubRpcHandlers({ self: () => self }), { logger: recordingLogger().logger });
  try {
    return await captureStdout(() => cmdWhoami(testServices({ orchDir: root, settings: {} }), args));
  } finally {
    await server.close();
  }
}

test.serial("a plain shell is the human, with no row and no harness marker", async () => {
  const text = await whoami({ id: null, kind: "operator", space: null, view: null, depth: 0, stored: null });
  expect(text).toContain("You are the human (operator). orch has no row for this caller.");
  expect(text).toContain(`  sent process ${process.ppid}`);
  expect(text).toContain("  sent no harness marker");
});
```

## Child process, REST, and Bryan-only tests

No `commands-*.test.ts` test spawns the CLI process to run a verb against its daemon. `daemon-rpc.test.ts` does start a real orchd child indirectly: `startRealDaemon` sets `ORCHD_ENTRYPOINT` to `src/daemon/server/orchd.ts`, then calls `rpcRegisterSession`, and cleanup gets the proven PID and terminates it (`daemon-rpc.test.ts:142-161`). This tests RPC/client autostart, not a CLI child process. The test also has an absent-daemon case with a generated entrypoint that immediately exits (`:180-195`).

There is no REST-over-HTTP socket test in the requested set. The only `rest-*` file is `rest-request.test.ts`; it tests request construction/reconstruction in-process, not a socket. Its representative builder call is `const request = restRequest("message", params); expect(request.target).toBe("/agents/a%20b%2Fc/messages");` (`rest-request.test.ts:21-24`). No HTTP request is built or sent by these tests.

No test in the requested `commands-*`/`rest-*` set is shown to open a real pane, window, terminal, or real plexer. `commands-spawn.test.ts` explicitly uses `FakePanedBackend` (`:52-72`); other pane/terminal references are fixtures or text. Thus no Bryan-only test is identified in this requested set.

## Orch-dir selection and propagation

`tempOrchDir(prefix)` (`helpers/tempdir.ts:15-17`) makes a temporary directory and brands it with `orchDirAt(...)`. Command tests pass the same `OrchDir` into `testServices({ orchDir })`; `serveDaemon` passes `services.orchDir` to `startRpcServer`, and RPC client calls receive that same directory through services. `servedServices(options, servers)` thus aligns client and server on `options.orchDir`. Tests using `process.env.ORCH_DIR` set it to that temp dir where identity/CLI resolution requires environment lookup; `isolateOrchEnv()` (`helpers/env.ts:19-25`) removes inherited orch/harness identity variables and sets `ORCH_DIR` to a fresh isolated temp dir.
