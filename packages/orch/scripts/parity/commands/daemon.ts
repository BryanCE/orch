import { call, printCalls } from "../calls.ts";
import { governanceFlags } from "../../../src/commands/daemon.ts";
import type { ParsedFlags } from "../../../src/cli/spec.ts";

interface FlagInput {
  readonly present: readonly string[];
  readonly singleValues: Readonly<Record<string, string>>;
}

function flags(input: FlagInput): ParsedFlags & FlagInput {
  return {
    ...input,
    has: (name) => input.present.includes(name),
    value: (name) => input.singleValues[name],
    values: () => [],
  };
}

const cases: FlagInput[] = [
  { present: [], singleValues: {} },
  { present: ["--steal"], singleValues: {} },
  { present: [], singleValues: { "--space": "work" } },
  { present: ["--steal"], singleValues: { "--space": "工作" } },
];

printCalls(cases.map((input) => call("governanceFlags", governanceFlags, flags(input))));
