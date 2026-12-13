import { call, printCalls, type ParityCall } from "../calls.ts";
import { awaitControlOutcome, settleControlOutcome } from "../../../src/control/outcome.ts";
import type { ControlOutcomeReport } from "../../../src/types/agent.ts";

async function awaited(id: string, timeoutMs: number, report?: ControlOutcomeReport): Promise<ParityCall> {
  const pending = awaitControlOutcome(id, timeoutMs);
  if (report !== undefined) settleControlOutcome(report);
  try {
    return { fn: "awaitControlOutcome", args: [id, timeoutMs], result: await pending };
  } catch (error) {
    return { fn: "awaitControlOutcome", args: [id, timeoutMs], result: { error: error instanceof Error ? error.message : String(error) } };
  }
}

const report: ControlOutcomeReport = {
  id: "delivery",
  key: "agent",
  command: "model",
  requested: { model: "provider/model" },
  applied: { model: "provider/model" },
};
const settled = await awaited("delivery", 100, report);
const failed = await awaited("failed", 100, { ...report, id: "failed", error: "rejected" });
const timedOut = await awaited("timeout", 3);
printCalls([
  call("settleControlOutcome", settleControlOutcome, report),
  settled,
  failed,
  timedOut,
]);
