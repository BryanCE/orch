import { printCalls, type ParityCall } from "../calls.ts";
import { againstFake } from "./against-fake.ts";
import { cmdOrchs } from "../../../src/commands/orchs.ts";

const calls: ParityCall[] = [];
const cases = [
  { args: [], answers: { orchs: { orchs: [] } } },
  { args: ["--json"], answers: { orchs: { orchs: [{ id: "orch-a", name: "alpha", label: null, harness: "pi", space: null, host: "local", cwd: "/project", project: "/project" }] } } },
  { args: [], answers: {} },
  { args: ["--unknown"], answers: {} },
] as const;
for (const [index, item] of cases.entries()) {
  const run = await againstFake(item.answers, async (services) => cmdOrchs(services, [...item.args]));
  const result = run.error === null
    ? { output: run.output, sent: run.sent }
    : { error: run.error, output: run.output, sent: run.sent };
  calls.push({ fn: "cmdOrchs", args: [item.args, index], result });
}
printCalls(calls);
