import { call, printCalls } from "../calls.ts";
import { settingsDefectsIn } from "../../../src/settings/defects.ts";

const calls = [
  call("settingsDefectsIn", settingsDefectsIn, null),
  call("settingsDefectsIn", settingsDefectsIn, "{\"schemaVersion\":1,\"runtime\":\"node\"}"),
  call("settingsDefectsIn", settingsDefectsIn, "{}"),
  call("settingsDefectsIn", settingsDefectsIn, "{\"schemaVersion\":1,\"runtime\":\"bogus\"}"),
  call("settingsDefectsIn", settingsDefectsIn, "{\"schemaVersion\":1,\"runtime\":\"node\",\"defualts\":{}}"),
  call("settingsDefectsIn", settingsDefectsIn, "{\"schemaVersion\":1,\"runtime\":\"node\",\"futureKey\":\"模型\"}"),
];

printCalls(calls);
