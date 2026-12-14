import { printCalls, type ParityCall } from "../../calls.ts";
import { againstFake } from "../against-fake.ts";
import { cmdSpawn } from "../../../../src/commands/spawn/index.ts";

const cases = [
  { args: ["--dir", "/project", "--host", "host-a", "agent-a"], answers: { spawn: { outcome: "answer", reason: "no-environment-role", text: "No environment role." } } },
  { args: ["--json", "--dir", "/project", "--host", "host-a", "agent-a"], answers: { spawn: { outcome: "answer", reason: "no-environment-role", text: "No environment role." } } },
  { args: ["--dir", "/project", "--host", "host-a", "agent-a"], answers: {} },
  { args: ["--unknown"], answers: {} },
] as const;
const calls: ParityCall[] = [];
for (const [index, item] of cases.entries()) {
  const run = await againstFake(item.answers, async (services) => cmdSpawn(services, [...item.args]));
  const result = run.error === null
    ? { output: run.output, sent: run.sent }
    : { error: run.error, output: run.output, sent: run.sent };
  calls.push({ fn: "cmdSpawn", args: [item.args, index], result });
}
printCalls(calls);
