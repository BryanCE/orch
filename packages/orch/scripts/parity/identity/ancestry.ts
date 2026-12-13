import { resolve } from "node:path";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { hostIdFrom } from "../../../src/host.ts";
import type { HostedProcess } from "../../../src/protocol/shapes/caller.ts";
import { enclosingAgent } from "../../../src/identity/ancestry.ts";
import { call, printCalls } from "../calls.ts";

const arg = process.argv[2];
if (arg === undefined) throw new Error("usage: ancestry.ts <orch-dir>");
const dir = orchDirAt(resolve(arg));
const hostedProcess: HostedProcess = { host: hostIdFrom("far-host"), pid: 1, startToken: "token" };
printCalls([call("enclosingAgent", () => enclosingAgent(dir, hostedProcess))]);
