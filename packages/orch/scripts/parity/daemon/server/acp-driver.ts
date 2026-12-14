import { execPath } from "node:process";
import { fileURLToPath } from "node:url";
import { acpDriver } from "../../../../src/daemon/server/acp-driver.ts";
import { probeBinding } from "../../../../src/daemon/server/acp-probe.ts";
import type { AcpRole } from "../../../../src/types/adapter.ts";
import { nodePipes } from "../../../../src/pty/node-pipes.ts";
import { call, callAsync, printCalls } from "../../calls.ts";

// parity: live
const fixture = fileURLToPath(new URL("./fake-acp-agent.ts", import.meta.url));
const command = [execPath, "run", fixture];
const role: AcpRole = {
  argv: () => command,
  env: () => ({}),
  sharesSessions: false,
  install: {},
};
printCalls([
  await callAsync("probeBinding", () => probeBinding(nodePipes, role, 5000)),
  call("driverShape", () => ({ sharesSessions: acpDriver(role).sharesSessions, terminal: acpDriver(role).terminal })),
]);
