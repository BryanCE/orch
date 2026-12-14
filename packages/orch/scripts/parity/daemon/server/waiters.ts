import { call, printCalls } from "../../calls.ts";
import { createWaiters } from "../../../../src/daemon/server/waiters.ts";

async function main() {
  const waiters = createWaiters();
  const settledAtOnce = await waiters.settledWithin(["agent-a"], 0, () => true);
  const notSettledInTime = await waiters.settledWithin(["agent-a"], 0, () => false);
  let ready = false;
  const waiting = waiters.settledWithin(["agent-a"], 1_000, () => ready);
  ready = true;
  waiters.changed("agent-a");
  const settledAfterChange = await waiting;
  printCalls([
    call("settledAtOnce", (result: boolean) => result, settledAtOnce),
    call("notSettledInTime", (result: boolean) => result, notSettledInTime),
    call("settledAfterChange", (result: boolean) => result, settledAfterChange),
  ]);
}
void main();
