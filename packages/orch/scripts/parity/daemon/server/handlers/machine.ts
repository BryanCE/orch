#!/usr/bin/env bun
/** Records the chained-host refusal from the machine handler without probing integrations. */
import { machineHandlers } from "../../../../../src/daemon/server/handlers/machine.ts";
import type { ParamsOf } from "../../../../../src/protocol/methods.ts";
import type { RpcRequestContext } from "../../../../../src/types/daemon.ts";
import { callAsync, printCalls } from "../../../calls.ts";
import { linkedRequest, seededState } from "../parity-state.ts";

const { state } = seededState();
const handlers = machineHandlers(state);

printCalls([
  await callAsync("notifierProbe", async (params: ParamsOf<"notifier-probe">, context: RpcRequestContext) => await handlers["notifier-probe"](params, () => undefined, context), { host: "host-b" }, linkedRequest("host-a")),

]);
