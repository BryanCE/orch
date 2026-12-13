import { call, printCalls } from "../../calls.ts";
import { createWakeSignal } from "../../../../src/daemon/server/wake.ts";

async function main() {
  const signal = createWakeSignal();
  const next = call("Next", (timeoutMs: number) => signal.next(timeoutMs), 0);
  await next.result;
  printCalls([call("CreateWakeSignal", createWakeSignal), next]);
}
void main();
