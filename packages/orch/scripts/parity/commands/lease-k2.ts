import { printCalls, type ParityCall } from "../calls.ts";
import { againstFake } from "./against-fake.ts";
import { cmdDetach, cmdReap } from "../../../src/commands/lease.ts";

const calls: ParityCall[] = [];
for (const [fn, run] of [
  ["cmdDetach", (services: Parameters<typeof cmdDetach>[0], args: string[]) => cmdDetach(services, args)],
  ["cmdReap", (services: Parameters<typeof cmdReap>[0], args: string[]) => cmdReap(services, args)],
] as const) {
  const result = await againstFake({}, async (services) => run(services, ["--unknown"]));
  calls.push({ fn, args: [["--unknown"]], result: { error: result.error, output: result.output, sent: result.sent } });
}
printCalls(calls);
