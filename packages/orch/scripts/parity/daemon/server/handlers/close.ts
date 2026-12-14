#!/usr/bin/env bun
/** Records close-target resolution that does not need a live process. */
import { closeTargets } from "../../../../../src/daemon/server/handlers/close.ts";
import type { ParamsOf } from "../../../../../src/protocol/methods.ts";
import { call, printCalls } from "../../../calls.ts";
import { launched, seededState } from "../parity-state.ts";

const { state } = seededState();

printCalls([
  call("closeTargets", (params: ParamsOf<"close-targets">) => closeTargets(state, params), { caller: launched("lead"), targets: [], all: false }),
  call("closeTargets", (params: ParamsOf<"close-targets">) => closeTargets(state, params), { caller: launched("lead"), targets: ["nobody"], all: false }),
  call("closeTargets", (params: ParamsOf<"close-targets">) => closeTargets(state, params), { caller: launched("lead"), targets: [], all: true }),
]);
