import { printCalls, type ParityCall } from "../../calls.ts";
import { againstFake } from "../against-fake.ts";
import { cmdStatus } from "../../../../src/commands/status/index.ts";
import type { StatusOptions } from "../../../../src/commands/status/options.ts";

const options: StatusOptions[] = [
  { json: true, human: false, all: false, only: null, hide: { columns: new Set(), states: new Set() }, live: false, capacity: false },
  { json: false, human: false, all: false, only: null, hide: { columns: new Set(), states: new Set() }, live: false, capacity: true },
];
const calls: ParityCall[] = [];
for (const [index, item] of options.entries()) {
  const run = await againstFake({}, async (services) => cmdStatus(services, item));
  const result = run.error === null
    ? { output: run.output, sent: run.sent }
    : { error: run.error, output: run.output, sent: run.sent };
  calls.push({ fn: "cmdStatus", args: [index], result });
}
printCalls(calls);
