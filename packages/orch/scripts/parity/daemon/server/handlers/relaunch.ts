#!/usr/bin/env bun
/** Records lifecycle refusals against the seeded store without starting an agent process. */
import { applyLifecycle } from "../../../../../src/daemon/server/handlers/relaunch.ts";
import type { ParamsOf } from "../../../../../src/protocol/methods.ts";
import { callAsync, printCalls } from "../../../calls.ts";
import { launched, seededState } from "../parity-state.ts";

const { state } = seededState();
const caller = launched("lead");
const params: ParamsOf<"lifecycle"> = {
  caller,
  target: "nobody",
  request: { verb: "restart", harness: null, model: null, thinking: null, form: null },
};

printCalls([await callAsync("applyLifecycle", (value: ParamsOf<"lifecycle">) => applyLifecycle(state, value), params)]);
