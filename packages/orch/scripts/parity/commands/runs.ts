import { call, printCalls } from "../calls.ts";
import { formatCost, renderRuns } from "../../../src/commands/runs.ts";
const calls = [
  call("formatCost", formatCost, undefined),
  ...[0, 1.235, -2.5, 1_000_000].map((cost) => call("formatCost", formatCost, cost)),
  call("renderRuns", renderRuns, []),
  call("renderRuns", renderRuns, [{ dispatchId: "d1", agentKey: "worker", state: "done", startedAt: 0, finishedAt: 1_000 }]),
  call("renderRuns", renderRuns, [{ dispatchId: "d2", agentKey: "模型", model: "provider/model", task: "café 日本語", state: "running", startedAt: 1_000, tokensIn: 12, cost: 0.125 }]),
  call("renderRuns", renderRuns, [{ dispatchId: "d3", agentKey: "agent", task: "  many   spaces  ".repeat(8), state: "done", startedAt: 10_000, finishedAt: 75_500, tokensOut: 5, cost: 2 }]),
];

printCalls(calls);
