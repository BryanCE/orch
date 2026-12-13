import { call, printCalls } from "../../../calls.ts";
import { checkBins, checkSingleInstall } from "../../../../../src/daemon/server/doctor/bins.ts";

printCalls([
  call("CheckBins", checkBins, {}, []),
  call("CheckBins", checkBins, { bun: true }, ["bun"]),
  call("CheckBins", checkBins, { bun: false, node: false }, ["bun", "node"]),
  call("CheckSingleInstall", checkSingleInstall, []),
  call("CheckSingleInstall", checkSingleInstall, ["/opt/orch"]),
  call("CheckSingleInstall", checkSingleInstall, ["/opt/a", "/opt/b"]),
]);
