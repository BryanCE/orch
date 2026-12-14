import { printCalls, type ParityCall } from "../calls.ts";
import { againstFake } from "./against-fake.ts";
import { cmdUpdate } from "../../../src/commands/update.ts";

const calls: ParityCall[] = [];
  const cases = [
    { args: [], answers: { "update-check": { newer: false, installed: "1.0.0", channel: "stable", latest: "1.0.0", name: "orch" } } },
    { args: ["--check"], answers: { "update-check": { newer: true, installed: "1.0.0", channel: "stable", latest: "2.0.0", name: "orch" } } },
    { args: [], answers: {} },
  ] as const;
  for (const [index, item] of cases.entries()) {
    const run = await againstFake(item.answers, async (services) => cmdUpdate(services, [...item.args]));
    const result = run.error === null
      ? { output: run.output, sent: run.sent }
      : { error: run.error, output: run.output, sent: run.sent };
    calls.push({ fn: "cmdUpdate", args: [item.args, index], result });
}
printCalls(calls);
