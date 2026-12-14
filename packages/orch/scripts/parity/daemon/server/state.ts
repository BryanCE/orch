#!/usr/bin/env bun
/** Records direct calls into the daemon state module over the parity store. */
import { fleetStatus } from "../../../../src/daemon/server/state.ts";
import { leaseHolderIsAlive } from "../../../../src/daemon/server/state.ts";
import { call, printCalls } from "../../calls.ts";
import { seededState } from "./state.ts";

const { orchDir, state } = seededState();

function normalize(value: unknown): unknown {
  if (Array.isArray(value)) return value.map(normalize);
  if (typeof value !== "object" || value === null) return value;
  return Object.fromEntries(Object.entries(value).map(([key, item]) => [key, key === "pid" && typeof item === "number" ? "<pid>" : normalize(item)]));
}

printCalls([
  call("leaseHolderIsAlive", leaseHolderIsAlive, orchDir, "worker-a"),
  call("leaseHolderIsAlive", leaseHolderIsAlive, orchDir, "worker-b"),
  call("fleetStatus", (caller: string | null) => normalize(fleetStatus(state, caller)), "lead"),
]);
