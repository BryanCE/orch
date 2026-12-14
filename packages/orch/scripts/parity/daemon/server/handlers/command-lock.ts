#!/usr/bin/env bun
/** Records an unblocked command-lock ruling with a fixed process identity. */
import { lockCommand } from "../../../../../src/daemon/server/handlers/command-lock.ts";
import type { LockRequest } from "../../../../../src/daemon/server/handlers/command-lock.ts";
import { hostIdFrom } from "../../../../../src/host.ts";
import { callAsync, printCalls } from "../../../calls.ts";
import { seededState } from "../parity-state.ts";

const { orchDir } = seededState();
const settings = { locked_commands: { commands: ["bun test"], applies_to: ["slave"] }, timeouts: { lock_wait_ms: 1000 } };
const params: LockRequest = {
  command: "bun test",
  cwd: process.cwd(),
  agent: null,
  held: [],
  waitingSince: 0,
  process: { host: hostIdFrom("host-local"), pid: 12345, startToken: "fixed-token" },
};

printCalls([
  await callAsync("lockCommand", (request: LockRequest) => lockCommand(orchDir, settings, request, () => undefined), params),
  await callAsync("lockCommand", (request: LockRequest) => lockCommand(orchDir, settings, request, () => undefined), { ...params, agent: "worker-a" }),
]);
