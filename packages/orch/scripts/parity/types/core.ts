import { call, printCalls } from "../calls.ts";
import { LOG_LEVELS } from "../../../src/types/core.ts";

const calls = [
  call("LOG_LEVELS", () => LOG_LEVELS),
];

printCalls(calls);
