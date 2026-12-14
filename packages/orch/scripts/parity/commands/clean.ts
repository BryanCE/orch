import { printCalls, type ParityCall } from "../calls.ts";
import { againstFake } from "./against-fake.ts";
import { cmdClean } from "../../../src/commands/clean.ts";

const calls: ParityCall[] = [];
for (const malformed of [["bad-dir"], []]) {
  const run = await againstFake({
    self: { id: "operator", kind: "operator", depth: 0, space: null, stored: null, view: null },
    clean: { malformed, closed: 0, reaped: [], removed: [], liveHolders: [], worktrees: null },
  }, async (services) => cmdClean(services, []));
  calls.push({ fn: "cmdClean", args: [malformed], result: run.output });
}
printCalls(calls);
