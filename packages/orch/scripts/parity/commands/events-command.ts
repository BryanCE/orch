import { printCalls, type ParityCall } from "../calls.ts";
import { againstFake } from "./against-fake.ts";
import { cmdEvents, cmdMonitor } from "../../../src/commands/events.ts";

const calls: ParityCall[] = [];
for (const [fn, run] of [["cmdEvents", cmdEvents], ["cmdMonitor", cmdMonitor]] as const) {
  for (const [index, args] of [ ["--since-seq", "invalid"], ["--agent", "   "] ].entries()) {
    const result = await againstFake({}, (services) => run(services, [...args]));
    calls.push({ fn, args: [index, [...args]], result: { error: result.error, output: result.output, sent: result.sent } });
  }
}
printCalls(calls);
