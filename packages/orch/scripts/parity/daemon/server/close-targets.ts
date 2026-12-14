#!/usr/bin/env bun
/** Records close-target construction for a live fixture agent. */
import { closeTargetOfAgent } from "../../../../src/entities/close-targets.ts";
import { hereAgentIfAny } from "../../../../src/process-place.ts";
import { call, printCalls } from "../../calls.ts";
import { seededState } from "./parity-state.ts";

const { orchDir } = seededState();
const worker = hereAgentIfAny(orchDir, "worker-a");
if (worker === null) throw new Error("worker-a is not here");
const warn = (): void => undefined;

printCalls([
  call("closeTargetOfAgent", (agent: typeof worker) => closeTargetOfAgent(orchDir, agent, warn), worker),
]);
