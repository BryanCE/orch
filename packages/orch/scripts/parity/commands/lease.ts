import { printCalls, type ParityCall } from "../calls.ts";
import { againstFake } from "./against-fake.ts";
import { cmdAdopt } from "../../../src/commands/lease.ts";

const calls: ParityCall[] = [];
  const scenarios = [
    { name: "rows", answer: { agents: [{ id: "a1", name: "alpha" }, { id: "a2", name: "beta" }] } },
    { name: "empty", answer: { agents: [] } },
    { name: "refusal", answer: null },
  ];
  for (const [index, scenario] of scenarios.entries()) {
    const run = await againstFake(scenario.answer === null ? {} : { orphans: scenario.answer }, async (services) => cmdAdopt(services, []));
    const sent = run.sent.map((line) => {
      const request: unknown = JSON.parse(line);
      if (typeof request !== "object" || request === null || !("method" in request)) throw new Error("invalid fake request");
      return "params" in request ? { method: request.method, params: request.params } : { method: request.method };
    });
    calls.push({ fn: "cmdAdopt", args: [scenario.name], result: { output: run.output, error: run.error, sent } });
}
printCalls(calls);
