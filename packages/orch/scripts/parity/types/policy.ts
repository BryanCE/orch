import { call, printCalls } from "../calls.ts";
import { CALLER_KINDS, ROLES, THINKING_LEVELS } from "../../../src/types/policy.ts";

const calls = [
  call("THINKING_LEVELS", () => THINKING_LEVELS),
  call("ROLES", () => ROLES),
  call("CALLER_KINDS", () => CALLER_KINDS),
];

printCalls(calls);
