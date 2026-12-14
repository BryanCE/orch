#!/usr/bin/env bun
/** Records host-add authorization refusals before any SSH command runs.
 * SKIP: hostKey generates or reads this host's SSH key; authorizeHostHandler needs a PTY.
 */
import { scanHost, trustHost } from "../../../../../src/daemon/server/handlers/host-add.ts";
import type { ParamsOf } from "../../../../../src/protocol/methods.ts";
import { call, printCalls } from "../../../calls.ts";
import { launched, seededState } from "../parity-state.ts";

const { state } = seededState();
const caller = launched("worker-a");
const host = { dest: "example.invalid" };
printCalls([
  call("scanHost", (params: ParamsOf<"host-scan">) => scanHost(state, params), { caller, host }),
  call("trustHost", (params: ParamsOf<"host-trust">) => trustHost(state, params), { caller, host, keys: [] }),
]);
