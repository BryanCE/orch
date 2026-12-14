import { call, printCalls } from "../calls.ts";
import { TASK_STATES } from "../../../src/types/queue.ts";

const calls = [
  call("TASK_STATES", () => TASK_STATES),
];

printCalls(calls);
