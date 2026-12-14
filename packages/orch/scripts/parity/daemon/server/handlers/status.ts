#!/usr/bin/env bun
/** Records the status handler's local fleet answer over the seeded parity store. */
import { statusAnywhere } from "../../../../../src/daemon/server/handlers/status.ts";
import type { ParamsOf } from "../../../../../src/protocol/methods.ts";
import { callAsync, printCalls } from "../../../calls.ts";
import { launched, seededState } from "../parity-state.ts";

const { state } = seededState();

printCalls([
  await callAsync(
    "statusAnywhere",
    (params: ParamsOf<"status">) => statusAnywhere(state, params),
    { caller: launched("lead") },
  ),
]);
