#!/usr/bin/env bun
/** Records store-decided tool-gate rulings without starting a process. */
import { gateToolCall } from "../../../../../src/daemon/server/handlers/tool-gate.ts";
import { lockRulingSettings } from "../../../../../src/daemon/server/project-settings.ts";
import type { ParamsOf } from "../../../../../src/protocol/methods.ts";
import { call, printCalls } from "../../../calls.ts";
import { seededState } from "../parity-state.ts";

const { state } = seededState();
const request: ParamsOf<"tool-gate"> = {
  key: "nobody",
  cwd: process.cwd(),
  tool: "bash",
  input: {},
  command: "true",
  env: {},
};

printCalls([
  call("gateToolCall", (params: ParamsOf<"tool-gate">) => gateToolCall(state.directory, lockRulingSettings(state, params.key, params.cwd), params), request),
  call("gateToolCall", (params: ParamsOf<"tool-gate">) => gateToolCall(state.directory, lockRulingSettings(state, params.key, params.cwd), params), { ...request, key: "worker-a", command: null }),
]);
