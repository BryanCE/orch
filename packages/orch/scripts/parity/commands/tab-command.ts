import { printCalls, type ParityCall } from "../calls.ts";
import { againstFake } from "./against-fake.ts";
import { cmdTab } from "../../../src/commands/panes.ts";

const calls: ParityCall[] = [];
const cases = [
  { args: ["list"], answers: { tab: { kind: "list", tabs: [] } } },
  { args: ["list", "--json"], answers: { tab: { kind: "list", tabs: [] } } },
  { args: ["list"], answers: {} },
  { args: ["rename"], answers: {} },
] as const;
for (const [index, item] of cases.entries()) {
  const run = await againstFake(item.answers, async (services) => cmdTab(services, [...item.args]));
  const result = run.error === null
    ? { output: run.output, sent: run.sent }
    : { error: run.error, output: run.output, sent: run.sent };
  calls.push({ fn: "cmdTab", args: [item.args, index], result });
}
printCalls(calls);
