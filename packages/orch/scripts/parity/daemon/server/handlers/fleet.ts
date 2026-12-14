#!/usr/bin/env bun
/** Records fleet readers against the seeded store without opening a live plexer. */
import { agentStatusOf, capacityOf, fleetSnapshot, processLive, runOf, runsOf } from "../../../../../src/daemon/server/handlers/fleet.ts";
import type { ParamsOf } from "../../../../../src/protocol/methods.ts";
import { call, printCalls } from "../../../calls.ts";
import { launched, seededState } from "../parity-state.ts";

const { state, orchDir } = seededState();

printCalls([
  call("fleetSnapshot", (params: ParamsOf<"fleet">) => fleetSnapshot(state, params), { skipBackends: true }),
  call("capacityOf", (params: ParamsOf<"capacity">) => capacityOf(state, params), {}),
  call("runsOf", (params: ParamsOf<"runs">) => runsOf(state, params), { caller: launched("lead") }),
  call("runsOf", (params: ParamsOf<"runs">) => runsOf(state, params), { caller: launched("lead"), target: "worker-a" }),
  call("runOf", (params: ParamsOf<"run">) => runOf(orchDir, params), { dispatchId: "run-0" }),
  call("runOf", (params: ParamsOf<"run">) => runOf(orchDir, params), { dispatchId: "nope" }),
  call("agentStatusOf", (params: ParamsOf<"agent-status">) => agentStatusOf(orchDir, params), { target: "worker-a" }),
  call("agentStatusOf", (params: ParamsOf<"agent-status">) => agentStatusOf(orchDir, params), { target: "lead" }),
  call("processLive", (params: ParamsOf<"process-live">) => processLive(orchDir, params), { target: "worker-a" }),
]);
