import { resolve } from "node:path";
import { orchDirAt } from "../../../src/orch-dir.ts";
import type { CallerCredential } from "../../../src/protocol/shapes/caller.ts";
import { callerSpaceOf, selfIdentityOf, spaceOfAgent } from "../../../src/identity/self.ts";
import { call, printCalls } from "../calls.ts";

const arg = process.argv[2];
if (arg === undefined) throw new Error("usage: self.ts <orch-dir>");
const dir = orchDirAt(resolve(arg));
const credentials: CallerCredential[] = [
  { launch: "launched-agent", session: null, pid: 1 },
  { launch: null, session: { harnessId: "pi", sessionId: "missing-token", pid: 1 }, pid: 1 },
  { launch: null, session: { harnessId: "pi", sessionId: null, pid: 1 }, pid: 1 },
  { launch: null, session: null, pid: process.pid },
];
const calls = credentials.flatMap((credential, index) => [
  call("selfIdentityOf", (value: CallerCredential) => selfIdentityOf(dir, value), credential),
  call("callerSpaceOf", (value: CallerCredential) => callerSpaceOf(dir, value), credential),
  ...(index === 0 ? [call("spaceOfAgent", (id: string) => spaceOfAgent(dir, id), "missing-agent")] : []),
]);
printCalls(calls);
