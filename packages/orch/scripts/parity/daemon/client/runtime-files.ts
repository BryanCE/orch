import { call, printCalls } from "../../calls.ts";
import { daemonRuntimeFiles, daemonOwnershipFiles } from "../../../../src/daemon/client/runtime-files.ts";
import { orchDirAt } from "../../../../src/orch-dir.ts";
const calls = [
  call("daemonRuntimeFiles", daemonRuntimeFiles, orchDirAt("/tmp/parity-orch")),
  call("daemonOwnershipFiles", daemonOwnershipFiles, orchDirAt("/tmp/parity-orch")),
];
printCalls(calls);
