import { resolve } from "node:path";
import { orchDirAt } from "../../../../../src/orch-dir.ts";
import type { CallerCredential } from "../../../../../src/protocol/shapes/caller.ts";
import type { ParamsOf } from "../../../../../src/protocol/methods.ts";
import { callerSelf } from "../../../../../src/daemon/server/handlers/self.ts";
import { call, printCalls } from "../../../calls.ts";

const path = process.argv[2];
if (path === undefined) throw new Error("usage: scripts/parity/daemon/server/handlers/self.ts <orch-dir>");
const dir = orchDirAt(resolve(path));
const credentials: CallerCredential[] = [
  { launch: null, session: null, pid: 1 },
  { launch: "missing-agent", session: null, pid: 1 },
  { launch: null, session: { harnessId: "pi", sessionId: "missing-token", pid: 1 }, pid: 1 },
  { launch: null, session: { harnessId: "pi", sessionId: null, pid: 1 }, pid: 1 },
];
printCalls(credentials.map((caller) => {
  const params: ParamsOf<"self"> = { caller };
  return call("callerSelf", (value: ParamsOf<"self">) => callerSelf(dir, value), params);
}));
