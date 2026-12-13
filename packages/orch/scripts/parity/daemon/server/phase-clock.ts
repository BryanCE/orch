import { call, printCalls } from "../../calls.ts";
import { phaseClock } from "../../../../src/daemon/server/phase-clock.ts";
function run(times: number[], phases: string[]) {
  let index = 0;
  const clock = phaseClock(() => times[index++] ?? 0);
  for (const phase of phases) clock.lap(phase);
  return clock.phases();
}
printCalls([call("PhaseClock", run, [10, 13.6, 20, 18], ["read", "write", "read"]), call("PhaseClock", run, [5], [])]);
