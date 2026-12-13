import { call, printCalls } from "../calls.ts";
import { OUT_DIR_ENV, readOnlyEnv, readOnlyGate, readOnlyRefusal, readOnlyTools } from "../../../src/policy/read-only.ts";
const calls = [];
const vocabulary = { reads: ["read", "shell"], writes: ["edit"], pathField: "path", shells: ["shell"] };
const none = { out: null };
const out = { out: "/tmp/orch-out" };
calls.push(call("OUT_DIR_ENV", () => OUT_DIR_ENV));
calls.push(call("readOnlyEnv", readOnlyEnv, none));
calls.push(call("readOnlyEnv", readOnlyEnv, out));
calls.push(call("readOnlyTools", readOnlyTools, vocabulary, none));
calls.push(call("readOnlyTools", readOnlyTools, vocabulary, out));
for (const env of [{}, { ORCH_READ_ONLY: "" }, { ORCH_READ_ONLY: "1" }, { ORCH_READ_ONLY: "true", ORCH_OUT_DIR: "/tmp/orch-out" }]) {
  calls.push(call("readOnlyGate", readOnlyGate, env, "/tmp", vocabulary));
}
const gate = { out: "/tmp/orch-out", cwd: "/tmp", tools: vocabulary };
for (const [name, input] of [["read", {}], ["edit", { path: "orch-out/file" }], ["edit", { path: "/tmp/orch-out/file" }], ["edit", { path: "../outside" }], ["unknown", {}], [7, {}], ["edit", null]] as const) {
  calls.push(call("readOnlyRefusal", readOnlyRefusal, gate, name, input));
}
printCalls(calls);
