import { call, printCalls } from "../../calls.ts";
import { logPathOf } from "../../../../src/backends/headless/index.ts";

const calls = [
  call("logPathOf", logPathOf, "/orch", "agent123456"),
  call("logPathOf", logPathOf, "/tmp/orch dir", "agent:one"),
  call("logPathOf", logPathOf, ".", "a/b\\c"),
  call("logPathOf", logPathOf, "/orch", "模型"),
  call("logPathOf", logPathOf, "", ""),
  call("logPathOf", logPathOf, "/tmp/日志", "agent_9.-:x"),
];

printCalls(calls);
