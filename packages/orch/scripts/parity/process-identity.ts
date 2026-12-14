import { call, printCalls } from "./calls.ts";
import { ancestorPids, freshStartToken, linuxTtyOf, pidStampedWith, processStartToken, recordedInstanceIsLive } from "../../src/process-identity.ts";
import { pidAlive } from "../../src/util.ts";
import type { LocalProcess } from "../../src/types/process.ts";

const pid = Number(process.argv[2]);
printCalls([
  call("pidAlive", pidAlive, pid),
  call("pidStampedWith", pidStampedWith, "ORCH_PARITY_NONEXISTENT", "value"),
  call("linuxTtyOf", linuxTtyOf, pid),
  call("processStartToken", processStartToken, pid),
  call("freshStartToken", freshStartToken, pid),
  call("ancestorPids", ancestorPids, pid),
  call("recordedInstanceIsLive", recordedInstanceIsLive, { pid, startToken: null, __brand: "LocalProcess" } satisfies LocalProcess),
]);
