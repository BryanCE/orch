import { call, printCalls } from "../../calls.ts";
import { daemonDiscoveryFiles, daemonRuntimeFiles, daemonOwnershipFiles } from "../../../../src/daemon/client/runtime-files.ts";
import { orchDirAt } from "../../../../src/orch-dir.ts";
process.env.ORCH_DAEMON_DISCOVERY_DIR = "";
process.env.XDG_RUNTIME_DIR = "/tmp/parity-runtime";
const calls = [
  call("daemonDiscoveryFiles", daemonDiscoveryFiles),
  call("daemonRuntimeFiles", daemonRuntimeFiles, orchDirAt("/tmp/parity-orch")),
  call("daemonOwnershipFiles", daemonOwnershipFiles, orchDirAt("/tmp/parity-orch")),
];
printCalls(calls);
