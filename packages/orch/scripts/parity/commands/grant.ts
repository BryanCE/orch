import { printCalls, type ParityCall } from "../calls.ts";
import { againstFake } from "./against-fake.ts";
import { cmdGrant } from "../../../src/commands/grant.ts";

const calls: ParityCall[] = [];
  const cases = [
    { args: ["list"], answers: { grants: { requests: [], unreachable: [] } } },
    { args: ["list"], answers: { grants: { requests: [{ host: null, id: "request-a", kind: "command.run", params: { command: "echo hi" }, requestedAt: 1, requestedBy: "agent-a" }], unreachable: [] } } },
    { args: ["list"], answers: {} },
  ] as const;
  for (const [index, item] of cases.entries()) {
    const run = await againstFake(item.answers, async (services) => cmdGrant(services, [...item.args]));
    const result = run.error === null
      ? { output: run.output, sent: run.sent }
      : { error: run.error, output: run.output, sent: run.sent };
    calls.push({ fn: "cmdGrant", args: [item.args, index], result });
}
printCalls(calls);
