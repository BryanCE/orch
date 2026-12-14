#!/usr/bin/env bun
/** Records an immediately satisfied wait for the live worker-a fixture. */
import { waitAnywhere } from "../../../../../src/daemon/server/handlers/wait.ts";
import type { ParamsOf } from "../../../../../src/protocol/methods.ts";
import { callAsync, printCalls } from "../../../calls.ts";
import { launched, seededState } from "../parity-state.ts";

const { state } = seededState();

printCalls([
  await callAsync(
    "waitAnywhere",
    (params: ParamsOf<"agent-wait">) => waitAnywhere(state, params),
    { caller: launched("lead"), target: "worker-a", until: { kind: "state", status: "working" }, timeoutMs: 100 },
  ),
]);
