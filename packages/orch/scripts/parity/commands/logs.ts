import { parseLogOptions } from "../../../src/commands/logs.ts";
import { call, printCalls } from "../calls.ts";

const NOW = 1_700_000_000_000;

const cases: string[][] = [
  [],
  ["--json"],
  ["--since", "2h"],
  ["--level", "warn", "--json"],
  ["--agent", "worker-1", "--dispatch", "d-7"],
  ["--since", "90m", "--level", "error", "--agent", "worker-1", "--dispatch", "d-7", "--json"],
  ["--level", "loud"],
  ["--since", "soon"],
  ["extra"],
  ["--bogus"],
];

printCalls(cases.map((args) => call("parseLogOptions", parseLogOptions, args, NOW)));
