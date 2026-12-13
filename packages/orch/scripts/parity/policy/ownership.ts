import { resolve } from "node:path";
import { callerOwns } from "../../../src/policy/ownership.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import type { CallerCredential } from "../../../src/protocol/shapes/caller.ts";
import { closeAllStores } from "../../../src/store/connection.ts";
import { call, printCalls } from "../calls.ts";

const dir = process.argv[2];
if (dir === undefined) throw new Error("expected a temporary directory");
const root = orchDirAt(resolve(dir));
const credential: CallerCredential = { launch: "holder", session: null, pid: 1 };
const calls = [
  call("callerOwns", (caller: CallerCredential, agent: string, holder: string | null) => callerOwns(root, caller, agent, holder), credential, "agent", "holder"),
  call("callerOwns", (caller: CallerCredential, agent: string, holder: string | null) => callerOwns(root, caller, agent, holder), credential, "agent", "other"),
  call("callerOwns", (caller: CallerCredential, agent: string, holder: string | null) => callerOwns(root, caller, agent, holder), { launch: null, session: null, pid: 1 }, "agent", null),
];
closeAllStores();
printCalls(calls);
