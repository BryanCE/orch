import { call, printCalls } from "../calls.ts";
import { RESULT_SOURCES } from "../../../src/types/agent-read.ts";

const calls = [
  call("RESULT_SOURCES", () => RESULT_SOURCES),
];

printCalls(calls);
