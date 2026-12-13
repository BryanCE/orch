import { call, printCalls } from "../calls.ts";
import { parseSetupOptions, validateSetupFlag } from "../../../src/setup/flags.ts";
import type { ParsedFlags } from "../../../src/cli/spec.ts";
function flags(values: string[]): ParsedFlags {
  return { has: (name) => values.includes(name), value: (name) => { const index = values.indexOf(name); return index < 0 ? undefined : values[index + 1]; }, values: (name) => values.flatMap((value, index) => value === name && values[index + 1] !== undefined ? [values[index + 1]!] : []) };
}
const input = ["--copy", "--install", "--yes", "--runtime", "bun", "--model", "m1", "--model", "m2", "--skills", "--smoke"];
printCalls([
  call("ParseSetupOptions", (values: string[]) => parseSetupOptions(flags(values)), input),
  call("ParseSetupOptions", (values: string[]) => parseSetupOptions(flags(values)), ["--no-install", "--no-skills", "--refresh"]),
  call("ValidateSetupFlag", validateSetupFlag, "harness", "pi", ["pi", "claude"]),
  call("ValidateSetupFlag", validateSetupFlag, "harness", "unknown", ["pi", "claude"]),
]);
