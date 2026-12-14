#!/usr/bin/env bun
/** Records an unblocked command-lock ruling with a fixed process identity. */
import { lockCommand } from "../../../../../src/daemon/server/handlers/command-lock.ts";
import type { LockRequest } from "../../../../../src/daemon/server/handlers/command-lock.ts";
import { hostIdFrom } from "../../../../../src/host.ts";
import type { Role } from "../../../../../src/types/policy.ts";
import { callAsync, printCalls } from "../../../calls.ts";
import { seededState } from "../parity-state.ts";

const { orchDir } = seededState();
const appliesTo: Role[] = ["slave"];
const settings = { locked_commands: { commands: ["bun test"], applies_to: appliesTo }, timeouts: { lock_wait_ms: 1000 } };
const params: LockRequest = {
  command: "bun test",
  cwd: "/parity/orch",
  agent: null,
  held: [],
  waitingSince: 0,
  hold: false,
  process: { host: hostIdFrom("host-local"), pid: 12345, startToken: "fixed-token" },
};

printCalls([
  await callAsync("lockCommand", (request: LockRequest) => lockCommand(orchDir, settings, request, () => undefined), params),
  await callAsync("lockCommand", (request: LockRequest) => lockCommand(orchDir, settings, request, () => undefined), { ...params, agent: "worker-a" }),
]);
