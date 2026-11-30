# Daemon transport, bundles, install, ACP

## 1. Socket

- `daemonRuntimeFiles(orchDir)` names `orchd.sock`, `orchd.port`, and `orchd.token`: `packages/orch/src/daemon/client/runtime-files.ts:24-31`.
- `startDaemon()` invokes `startRpcServer(directory, rpcHandlers(state), ...)`: `packages/orch/src/daemon/server/orchd.ts:132-141`.
- `startRpcServer()` creates a Node `net` server and attempts the Unix socket first, then binds loopback TCP if needed: `packages/orch/src/daemon/server/rpc.ts:304-363`. The socket server opens endpoints through `server.listen(endpoint)`: `packages/orch/src/daemon/server/rpc.ts:268-281`.
- Messages are JSON objects separated by newline. The client serializes JSON plus `\n`: `packages/orch/src/daemon/client/socket.ts:92-97`; `requestJsonLine` does the same: `packages/orch/src/daemon/client/socket.ts:174-180`. The persistent client link splits received data at newlines: `packages/orch/src/daemon/client/socket.ts:111-119`.
- On orchd, `framedLineReader` gathers newline-delimited frames: `packages/orch/src/daemon/client/wire.ts:344-359`; each is passed through `handleLine`, which calls `parseRequest`: `packages/orch/src/daemon/server/rpc.ts:164-177,248-250`.
- `dispatchRequest` invokes the registered RPC handler for ordinary requests: `packages/orch/src/daemon/server/rpc.ts:139-161,225-226`. `peer-hello`, identity registration/claim, subscribe-events, and bridge attach have dedicated handling before ordinary dispatch: `packages/orch/src/daemon/server/rpc.ts:176-225`.

## 2. HTTP

- No HTTP or WebSocket server/upgrade found in `packages/orch/src/daemon/` or the rest of `packages/orch/src/`; daemon RPC uses `node:net`: `packages/orch/src/daemon/server/rpc.ts:2,304-363`.
- Web UI declares a GET `/api/events` route that returns `eventsResponse(request)`: `packages/web/src/routes/api/events.ts:5-10`. That creates a `Response` over the daemon event stream: `packages/web/src/server/daemon.ts:235-246`; browser uses `EventSource("/api/events")`: `packages/web/src/lib/daemon-events.ts:103-105`.
- Web server functions speak to orchd, including GET status/fleet/questions and POST agent/control/model requests: `packages/web/src/server/orch.ts:49,86-87,100,114-115,127-128,138-139,153`; queue uses GET and `queue-list`: `packages/web/src/server/queue.ts:31-33`. No WebSocket or upgrade handler found in `packages/web/src/` (searched `WebSocket`, `upgrade`, `node:http`, `createServer`, and event-stream routes).

## 3. Bundles

- `build:hooks` bundles `extensions/claude/index.ts` to `dist/scripts/claude-hooks.js`; `build:notify` bundles `extensions/codex/index.ts` to `dist/scripts/codex-notify.js`: `packages/orch/package.json:26-27`.
- `build:ext:pi` bundles `extensions/pi/index.ts` to `dist/extensions/pi-bridge.js`; `build:ext:omp` bundles `extensions/omp/index.ts` to `dist/extensions/omp-bridge.js`. `build:ext` includes those two; `build:dist` includes ext, bin, daemon, hooks, and notify: `packages/orch/package.json:24,28-30`.
- `src/bridge-bundles/metadata.ts` maps stable artifact IDs `pi-bridge` and `omp-bridge` to source dirs `pi` and `omp`, lists both names, and resolves output under `dist/extensions/<name>.js`: `packages/orch/src/bridge-bundles/metadata.ts:4-19`.
- `check-bridge.ts` enforces ACP SDK imports and ACP wire method literals only in `src/acp/`: `packages/orch/scripts/check-bridge.ts:30-50`; scans `src/` and `extensions/` for that rule: `packages/orch/scripts/check-bridge.ts:965-966`.
- It enforces integration-name boundaries (provider/backend names stay in their integration code) across `src`, `extensions`, `bin`, help, skills, and web: `packages/orch/scripts/check-bridge.ts:283-329`.
- It enforces launch env reads only in `src/identity/launch.ts`, forbids state-file literals/`fs.watch` in scoped trees, and forbids backend-owned env outside its backend/extensions: `packages/orch/scripts/check-bridge.ts:348-405,421-464,846-884,912-945`.
- It forbids concrete adapter/backend imports, provider identity branches, and harness wire literals in core; disallows strategy calls outside `src/control/dispatch.ts`/adapters: `packages/orch/scripts/check-bridge.ts:708-747,955-963`.
- It disallows extensions and bundle entries reaching the store: package script bundle entries are extracted at `packages/orch/scripts/check-bridge.ts:777-787`; extension entries are recursively checked for store/db import chains at `packages/orch/scripts/check-bridge.ts:829-846`.

## 4. Install

- Claude's orch-owned settings path is `$ORCH_DIR/claude/settings.json`; worker settings sit beside it with a digest suffix: `packages/orch/src/adapters/claude-hooks.ts:28-39`. Hook shim path is `<package-root>/dist/scripts/claude-hooks.js`: `packages/orch/src/adapters/claude-hooks.ts:22-25`.
- `installClaudeHooks` writes expected settings and warns if the built shim is absent: `packages/orch/src/adapters/claude.ts:249-257`. The adapter's `installShim` calls it: `packages/orch/src/adapters/claude.ts:405-406`. The daemon setup integration calls selected adapters' `installShim` and then diagnoses them: `packages/orch/src/daemon/server/setup.ts:201-215,327-337`.
- Settings construction merges orch's hook entries and connector switch with the existing settings: `packages/orch/src/adapters/claude.ts:91-103,189-194`; write is whole-file via a temporary and rename: `packages/orch/src/adapters/claude.ts:196-214`. The settings live in `$ORCH_DIR/claude/`; worker files are generated when policy requires them: `packages/orch/src/adapters/claude.ts:230-245`.
- Doctor calls each enabled adapter's `diagnoseShim`: `packages/orch/src/daemon/server/doctor/runner.ts:111-121`; Claude implements it through `diagnoseClaudeShim`: `packages/orch/src/adapters/claude.ts:409-412`.
- Claude doctor checks: settings unreadable/malformed -> fail without rewrite (`claude.ts:269-271`); shim file existence -> warn (`claude.ts:273-276`); declared runtime resolution -> warn if unavailable (`claude.ts:278-281`); settings deep equality with expected settings -> ok if all current, otherwise warn for missing/stale hooks or connector/compaction settings (`claude.ts:278-287`). Launch settings must exist, parse, and contain every registered event or launch is refused (`claude.ts:146-153`).

## 5. ACP

- Forms are supported when the adapter's ACP role is non-null; the spawn planner checks the `acp` capability: `packages/orch/src/daemon/server/spawn/plan.ts:83-84`.
- `src/acp/entries.ts` normalizes ACP updates into transcript entries and maps stop reasons to outcomes: `packages/orch/src/acp/entries.ts:1-77`.
- `src/acp/link.ts` opens a session and exposes dispatch/steer/answer/model plus reset/abort/close on an agent link: `packages/orch/src/acp/link.ts:17-171`.
- `src/acp/session.ts` owns ACP protocol types, initialization, probes, session open/load/resume, prompt/cancel, config options, renew, close: `packages/orch/src/acp/session.ts:1-306`.
- `packages/orch/src/daemon/server/acp-driver.ts` spawns the harness binding on pipes and opens an ACP link: `packages/orch/src/daemon/server/acp-driver.ts:1-30`.
- `packages/orch/src/daemon/server/acp-probe.ts` starts the binding for ACP initialization probes: `packages/orch/src/daemon/server/acp-probe.ts:1-22`.
- In `session-agents.ts`, ACP form selects `acpDriver(adapter.acp)` when the role exists: `packages/orch/src/daemon/server/session-agents.ts:26-28`. Claude declares `acp = null` and `server = null`, so Claude does not run in ACP form: `packages/orch/src/adapters/claude.ts:327-330`.
- Therefore Claude-under-ACP dispatch, steer, answer, model change, and reset do not apply. Claude also declares `bridge = null`, `modelControl = null`, and launch-only thinking (`claude.ts:319-329`); its lifecycle role defines `/clear` as the fresh-session action (`claude.ts:327-332`).

## 6. Presence

- The harness presence protocol reports status, result, and control outcomes over the daemon socket; orchd appends status/results/outcomes history in `src/presence/`: `packages/orch/docs/rules/harness-plexer.md:8-10`.
- Status patch fields include state, errors, model/thinking, task/dispatch, text/files, usage, session/project, extension hash, timestamps, and blocked message: `packages/orch/src/types/presence.ts:47-75`. A result contains text, optional dispatch/task/model/thinking/usage/session path, and finishedAt: `packages/orch/src/types/presence.ts:83-94`.
- The schema constants define `status.jsonl`, `results.jsonl`, `outcomes.jsonl`, and `scores.jsonl`: `packages/orch/src/presence/schema.ts:8-27`. `history.ts` appends status, result, outcome, and score records: `packages/orch/src/presence/history.ts:77-95`.
- Daemon accepts status/result/prompt reports through RPC handlers: `packages/orch/src/daemon/server/handlers/table.ts:125-127`; schema requires `{key,status}`, `{key,result}`, and `{key,prompt}`: `packages/orch/src/daemon/client/protocol.ts:658-660`.
- Claude hook shim sends `report-status`, `report-result`, `report-prompt`, and `question` with one-shot socket requests: `packages/orch/extensions/claude/index.ts:80-85,123-156`. `SessionStart` retries status until accepted; `UserPromptSubmit` reports prompt; `Stop` reports done/result or question; `StopFailure` and `Notification` report status: `claude/index.ts:93-105,123-170`.
- Pi's shared harness bridge creates `createAgentPresence` and a daemon link: `packages/orch/src/agent/harness-bridge.ts:28-47`. Its daemon client reports `report-status` and `report-result`, and sends `control-outcome`: `packages/orch/src/agent/daemon-client.ts:258-270`; `HarnessApi` exposes status/result reporting: `packages/orch/src/types/agent.ts:301-305`. Unlike Claude's hook shim, the pi bridge has no `report-prompt` call found in `extensions/pi/`.
