import { call, printCalls } from "../calls.ts";
import { dispatchFlags, pipedText } from "../../../src/commands/control.ts";
import type { Invocation, ParsedFlags } from "../../../src/cli/spec.ts";

interface DispatchInput {
  has: string[];
  single: Record<string, string>;
  many: Record<string, string[]>;
  positional: string[];
}

function invocationOf(input: DispatchInput): Invocation {
  const flags: ParsedFlags = {
    has: (name) => input.has.includes(name),
    value: (name) => input.single[name],
    values: (name) => input.many[name] ?? [],
  };
  return {
    command: { name: "dispatch", summary: "", flags: [] },
    path: ["dispatch"],
    flags,
    positional: input.positional,
    undeclared: new Map<string, string | true>(),
  };
}

const cases: DispatchInput[] = [
  { has: [], single: {}, many: {}, positional: [] },
  { has: ["--raw", "--json", "--keep-context"], single: {}, many: {}, positional: ["worker", "do", "this"] },
  { has: [], single: { "--harness": "pi", "--plexer": "tmux", "--model": "provider/model", "--thinking": "high" }, many: {}, positional: ["agent"] },
  { has: [], single: { "--file": "prompt.md", "--rename": "renamed" }, many: { "--with": ["notes.md", "参考.md"] }, positional: ["agent", "typed"] },
  { has: ["--json"], single: { "--file": "", "--rename": "東京" }, many: { "--with": [] }, positional: [""] },
];

const pipedCases: [string, string, string][] = [
  ["alpha", "", "done"],
  ["alpha", "review this", "done"],
  ["東京", "確認して", "完了"],
  ["", "", ""],
  ["worker", "line one\nline two", "result"],
];

printCalls([
  ...pipedCases.map(([source, instruction, result]) => call("pipedText", pipedText, source, instruction, result)),
  ...cases.map((input) => call("dispatchFlags", (value: DispatchInput) => dispatchFlags(invocationOf(value)), input)),
]);
