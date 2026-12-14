import { call, printCalls } from "../calls.ts";
import { displayName } from "../../../src/shared/display-name.ts";

const calls = [
  call("displayName", displayName, "Ada", "agent-key"),
  call("displayName", displayName, null, "agent-key"),
  call("displayName", displayName, null, "模型-key"),
  call("displayName", displayName, "", "fallback"),
];

printCalls(calls);
