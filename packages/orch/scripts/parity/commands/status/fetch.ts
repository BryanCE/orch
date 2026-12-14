import { call, printCalls } from "../../calls.ts";
import { normalizeStatusRow, rowCounts } from "../../../../src/commands/status/fetch.ts";
import { hostIdFrom } from "../../../../src/host.ts";
import type { StatusRow } from "../../../../src/protocol/shapes/fleet.ts";

const row = (key: string, state: string, alive: boolean, exited: boolean, kind: StatusRow["kind"], managed: boolean, owned: boolean, backend: string | null, hostId = "local"): StatusRow => ({
  key, paneId: null, managed, name: key, agent: null, focused: false, backendStatus: null, backend,
  host: { id: hostIdFrom(hostId), name: hostId, os: "linux" }, state, task: null, dispatchId: null, lastText: null,
  owned, kind, createdAt: null, pid: null, tab: null, form: null, spawnedBy: null,
  worktree: null, branch: null, cwd: null, model: "", stateFallback: false, exited, alive,
  cost: 0, ctxPercent: null, bridgeAttached: null, tokens: null, askedBy: null, endReason: null, lease: null, leaseKnown: true,
});

const operator = row("operator", "ready", true, false, "operator", false, true, null);
const session = row("session", "working", true, false, "session", false, true, null);
const otherAgent = row("other", "blocked", true, false, "agent", true, false, "tmux", "remote");
const ownAgent = row("own", "thinking", true, false, "agent", true, true, null);
const exitedAgent = row("ended", "working", true, true, "agent", true, false, null);

printCalls([
  ...[
    row("plain", "working", true, false, "agent", true, true, null),
    row("dead", "working", false, false, "agent", true, true, null),
    row("exited", "working", true, true, "agent", true, true, null),
    row("done", "已完成", true, false, "agent", true, true, null),
  ].map((value) => call("normalizeStatusRow", normalizeStatusRow, value)),
  call("rowCounts", rowCounts, [], null),
  call("rowCounts", rowCounts, [operator, session, otherAgent, ownAgent, exitedAgent], "operator"),
  call("rowCounts", rowCounts, [operator, session, otherAgent, ownAgent, exitedAgent], null),
  call("rowCounts", rowCounts, [row("backend", "ready", false, false, null, false, false, "tmux")], "missing"),
]);
