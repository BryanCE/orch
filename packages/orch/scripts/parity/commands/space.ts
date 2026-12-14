import { printCalls, type ParityCall } from "../calls.ts";
import { againstFake } from "./against-fake.ts";
import { runSpace } from "../../../src/commands/space.ts";

const calls: ParityCall[] = [];
  const scenarios = [
    { name: "rows", answer: { spaces: [{ id: "s1", name: "alpha", home: null }, { id: "s2", name: "beta", home: "home-b" }] } },
    { name: "empty", answer: { spaces: [] } },
    { name: "refusal", answer: null },
  ];
  for (const [index, scenario] of scenarios.entries()) {
    const run = await againstFake(scenario.answer === null ? {} : { spaces: scenario.answer }, async (services) => runSpace(services, []));
    const sent = run.sent.map((line) => {
      const request: unknown = JSON.parse(line);
      if (typeof request !== "object" || request === null || !("method" in request)) throw new Error("invalid fake request");
      return "params" in request ? { method: request.method, params: request.params } : { method: request.method };
    });
    calls.push({ fn: "runSpace", args: [scenario.name], result: { output: run.output, error: run.error, sent } });
}
printCalls(calls);
