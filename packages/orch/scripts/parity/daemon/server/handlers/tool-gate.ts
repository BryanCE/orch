#!/usr/bin/env bun
/** Records store-decided tool-gate rulings without starting a process. */
import { gateToolCall } from "../../../../../src/daemon/server/handlers/tool-gate.ts";
import type { ParamsOf } from "../../../../../src/protocol/methods.ts";
import { call, printCalls } from "../../../calls.ts";
import { seededState } from "../parity-state.ts";

const { state } = seededState();
const settings = state.services.settings.current();
const request: ParamsOf<"tool-gate"> = {
  key: "nobody",
  cwd: process.cwd(),
  tool: "bash",
  input: {},
  command: "true",
  env: {},
};

printCalls([
  call("gateToolCall", (params: ParamsOf<"tool-gate">) => gateToolCall(state.directory, SETTINGS_DEFAULTS, params), request),
  call("gateToolCall", (params: ParamsOf<"tool-gate">) => gateToolCall(state.directory, SETTINGS_DEFAULTS, params), { ...request, key: "worker-a", command: null }),
]);
