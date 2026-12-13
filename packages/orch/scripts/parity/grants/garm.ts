import { executableName, garmDir } from "../../../src/grants/garm/binary.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { call, printCalls } from "../calls.ts";

printCalls([
  call("executableName", executableName, "garm"),
  call("executableName", executableName, "agent-tool"),
  call("garmDir", garmDir, orchDirAt("/tmp/orch")),
]);
