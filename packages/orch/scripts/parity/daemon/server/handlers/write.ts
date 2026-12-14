#!/usr/bin/env bun
/** Records write-gate decisions over the seeded leases and spaces. */
import { governWrite } from "../../../../../src/daemon/server/handlers/write.ts";
import type { Governance } from "../../../../../src/protocol/shapes/caller.ts";
import { call, printCalls } from "../../../calls.ts";
import { seededState } from "../parity-state.ts";

const { state } = seededState();

printCalls([
  call("governWrite", (target: string, params: Governance) => governWrite(state, target, params), "worker-a", { actor: "lead" }),
  call("governWrite", (target: string, params: Governance) => governWrite(state, target, params), "worker-a", { actor: "worker-a" }),
]);
