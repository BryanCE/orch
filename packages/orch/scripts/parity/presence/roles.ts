import { resolve } from "node:path";
import { createBackendCaptureRole, createCaptureRole } from "../../../src/presence/roles.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import type { CaptureRequest } from "../../../src/types/backend.ts";
import { closeAllStores } from "../../../src/store/connection.ts";
import { call, printCalls } from "../calls.ts";

const dir = process.argv[2];
if (dir === undefined) throw new Error("expected a temporary directory");
const root = orchDirAt(resolve(dir));
const request: CaptureRequest = {};
const calls = [
  call("createCaptureRole.read", (agentId: string, capture: CaptureRequest) => createCaptureRole(root).read(agentId, capture), "missing", request),
  call("createBackendCaptureRole.read", (agentId: string, capture: CaptureRequest) => createBackendCaptureRole("test", () => undefined).read(agentId, capture), "missing", request),
];
closeAllStores();
printCalls(calls);
