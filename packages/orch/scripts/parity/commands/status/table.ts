import type { StatusRow, FleetStatus } from "../../../../src/protocol/shapes/fleet.ts";
import { ownerLabel, renderStatusTable, formatStatusTable, localStatusTable } from "../../../../src/commands/status/table.ts";
import { call, printCalls } from "../../calls.ts";
import { hostIdFrom } from "../../../../src/host.ts";

const row = (key: string, state: string, name: string | null, task: string | null, model: string): StatusRow => ({
  key, paneId: null, managed: true, name, agent: null, focused: false, backendStatus: null, backend: null,
  host: { id: hostIdFrom("local"), name: "local-host", os: "linux" }, state, task, dispatchId: null, lastText: null,
  owned: true, kind: "agent", createdAt: null, pid: null, tab: null, form: null, spawnedBy: null,
  worktree: null, branch: null, cwd: "/tmp", model, stateFallback: false, exited: state === "exited", alive: state !== "exited",
  cost: 0, ctxPercent: null, bridgeAttached: null, tokens: null, askedBy: null, endReason: null, lease: null, leaseKnown: true,
});
const fleet: FleetStatus = { names: { agents: {}, spaces: {} }, rows: [
  row("a", "working", "a very long agent name to test rendered truncation", "任务 é with unicode", ""),
  row("b", "ready", "beta", "second task", "anthropic/claude-sonnet-4"),
  row("c", "blocked", "gamma", null, "openai/gpt-4.1"),
  row("d", "done", "delta", "finished", "unknown/model"),
  row("e", "exited", "epsilon", "ended", ""),
] };
const names = fleet.names;
const flags = { showSpace: false, showOwner: false, showBranch: false };
const columns = new Set<string>();
const options = { all: false, host: false, columns };
printCalls([
  call("ownerLabel", ownerLabel, fleet.rows[0]!, names),
  call("renderStatusTable", renderStatusTable, fleet, flags, { host: false, columns }),
  call("formatStatusTable", formatStatusTable, fleet, options),
  call("localStatusTable", localStatusTable, fleet, false),
]);
