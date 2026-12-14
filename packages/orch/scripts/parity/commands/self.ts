import { call, printCalls } from "../calls.ts";
import { registeredId, refuseNonOperatorOverride } from "../../../src/commands/self.ts";
import type { CallerSelf } from "../../../src/commands/self.ts";

const refusals: { kind: CallerSelf["kind"]; flag: string }[] = [
    { kind: "operator", flag: "--steal" },
    { kind: "agent", flag: "--all" },
    { kind: "session", flag: "--steal" },
    { kind: "agent", flag: "--écraser" },
];

const calls = [
  ...[
    { id: "agent-1" },
    { id: null },
    { id: "" },
    { id: "模型-1" },
  ].map((self) => call("registeredId", registeredId, self)),
  ...refusals.map(({ kind, flag }) => call("refuseNonOperatorOverride", refuseNonOperatorOverride, { kind }, flag)),
];

printCalls(calls);
