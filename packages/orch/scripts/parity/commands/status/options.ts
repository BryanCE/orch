import { call, printCalls } from "../../calls.ts";
import { callerNameLabel, callerScope, displaySpace, filterRowKeys, formatNoRowsMessage, formatSpace, ownsLiveWorker, parseStatusOptions, readNameList, scopeFleetRows } from "../../../../src/commands/status/options.ts";
import { parseCommand } from "../../../../src/commands/registry.ts";
import type { StatusRow } from "../../../../src/protocol/shapes/fleet.ts";
import type { CallerSelf } from "../../../../src/commands/self.ts";
import { hostIdFrom } from "../../../../src/host.ts";

const row = (key: string, alive: boolean, exited: boolean): StatusRow => ({
  key, agentId: key, paneId: null, managed: true, owned: true, name: key, tab: null, agent: null, focused: false,
  backendStatus: null, backend: null, host: { id: hostIdFrom("local"), name: "local", os: "linux" }, state: "working", task: null, dispatchId: null,
  lastText: null, model: "", stateFallback: false, exited, alive, cost: 0, ctxPercent: null, bridgeAttached: null,
  tokens: null, askedBy: null, endReason: null, lease: null, leaseKnown: false, kind: null, createdAt: null, pid: null,
  form: null, spawnedBy: null, worktree: null, branch: null, cwd: null,
});
const me = row("me", true, false);
const worker = row("worker", true, false);
const rows = [me, worker, row("gone", false, true)];
const self = (kind: CallerSelf["kind"], id: string | null, space: string | null): CallerSelf => ({ id, kind, space, view: null, depth: 0, stored: null });
const statusInvocation = parseCommand("status", []);
const statusAt = { command: statusInvocation.command, path: statusInvocation.path };
const calls = [
  ...[[null, null], ["s", null], ["s", "s"], ["s", "main"], ["", "main"], ["模型", "主空间"]].map(([id, name]) => call("formatSpace", formatSpace, id, name)),
  call("displaySpace", displaySpace, "s", { s: "main" }), call("displaySpace", displaySpace, null, {}),
  ...[self("operator", null, null), self("agent", "a", "s"), self("session", null, "s")].map((x) => call("callerScope", callerScope, x)),
  ...[false, true].map((all) => call("scopeFleetRows", scopeFleetRows, rows, { all, caller: { id: "me", ceiling: null, kind: "operator" } })),
  call("scopeFleetRows", scopeFleetRows, rows, { all: true, only: new Set(["exited"]), agentKey: "gone" }),
  call("ownsLiveWorker", ownsLiveWorker, rows, "me"), call("ownsLiveWorker", ownsLiveWorker, rows.slice(0, 1), "me"), call("ownsLiveWorker", ownsLiveWorker, [], null),
  call("callerNameLabel", callerNameLabel, "名前", me, "me", true), call("callerNameLabel", callerNameLabel, "worker", worker, "me", true),
  ...[{ otherLive: 0, roots: { terminals: { yours: false, others: 0 }, sessions: { yours: false, others: 0 } } }, { otherLive: 1, roots: { terminals: { yours: true, others: 1 }, sessions: { yours: false, others: 0 } } }].map((info) => call("formatNoRowsMessage", formatNoRowsMessage, info)),
  ...[undefined, " Owner, ENV ,,", " DONE ", " , ", "模型"].map((value) => call("readNameList", readNameList, statusAt, "--hide", value)),
  call("filterRowKeys", filterRowKeys, me, new Set()), call("filterRowKeys", filterRowKeys, me, new Set(["id", "state", "owner"])),
  ...[[], ["--json"], ["--only=Done,working", "--hide=owner,idle"], ["--agent= ctx ", "--space=s", "--all", "--live", "--capacity"], ["extra"], ["--agent="]].map((args) => call("parseStatusOptions", parseStatusOptions, args)),
];
printCalls(calls);
