import { RPC_PARAMS } from "../../../src/protocol/methods.ts";
import { printCalls } from "../calls.ts";

const cases: [keyof typeof RPC_PARAMS, unknown[]][] = [
  ["host-check", [{ name: "work" }, {}, { name: 7 }, { name: "" }]],
  ["settings-write", [
    { host: null, project: null, base: null, next: "{}" },
    { host: null, project: null, base: null },
    { host: null, project: null, base: 7, next: "{}" },
    { host: null, project: 7, base: null, next: "{}" },
  ]],
  ["agent-worktree", [
    { target: "agent", key: "agent", action: "land" },
    {},
    { target: 7, key: "agent", action: "land" },
    { target: "agent", key: "agent", action: "invalid" },
  ]],
  ["queue-list", [{ history: true }, {}, { history: "yes" }, { history: false, extra: true }]],
  ["agent-wait", [
    { caller: { launch: null, session: null, pid: 1 }, target: "agent", until: { state: "done" }, timeoutMs: 1 },
    { caller: { launch: null, session: null, pid: 1 }, target: "agent", until: { state: "done" } },
    { caller: { launch: null, session: null, pid: 1 }, target: "agent", until: { state: "done" }, timeoutMs: "1" },
    { caller: { launch: null, session: null, pid: 1 }, target: "agent", until: { state: "done" }, timeoutMs: 0 },
  ]],
  ["grant-test", [
    { test: null },
    {},
    { test: 3 },
    { test: "bad"},
  ]],
  ["attach", [{ key: "agent" }, {}, { key: 2 }, { key: "  " }]],
  ["setup-install", [
    { adapters: [], backends: [], bins: ["node"] },
    { adapters: [], backends: [] },
    { adapters: [], backends: [], bins: "node" },
    { adapters: [], backends: [], bins: [] },
  ]],
  ["report-status", [
    { key: "agent", status: { state: "working" } },
    {},
    { key: "agent", status: 7 },
    { key: "agent", status: {} },
  ]],
  ["control-outcome", [
    { id: "id", key: "agent", command: "set-model", requested: { model: "m" } },
    {},
    { id: "id", key: "agent", command: "set-model", requested: 7 },
    { id: "id", key: "agent", command: "set-model", requested: { model: "m", extra: true } },
  ]],
];

const calls = cases.flatMap(([method, values]) => values.map((value) => {
  const parsed = RPC_PARAMS[method].safeParse(value);
  return { fn: "validate", args: [method, value], result: { ok: parsed.success } };
}));

printCalls(calls);
