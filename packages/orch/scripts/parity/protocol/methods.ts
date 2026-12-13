import { call, printCalls } from "../calls.ts";
import { daemonResult, isRpcMethod } from "../../../src/protocol/methods.ts";

const cases = [
  call("daemonResult", daemonResult, "notify", { ok: true }),
  call("daemonResult", daemonResult, "notify", { ok: false }),
  call("daemonResult", daemonResult, "process-live", { live: true, extra: 1 }),
  call("daemonResult", daemonResult, "process-live", { live: "yes" }),
  call("isRpcMethod", isRpcMethod, "daemon-status"),
  call("isRpcMethod", isRpcMethod, "missing"),
  call("isRpcMethod", isRpcMethod, 42),
];
printCalls(cases);
