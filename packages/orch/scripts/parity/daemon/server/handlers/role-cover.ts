#!/usr/bin/env bun
/** Records role coverage for the agents seeded by the parity store fixture. */
import { coversAgent } from "../../../../../src/daemon/server/handlers/role-cover.ts";
import type { Role } from "../../../../../src/types/policy.ts";
import { call, printCalls } from "../../../calls.ts";
import { seededState } from "../parity-state.ts";

const { orchDir } = seededState();

printCalls([
  call("coversAgent", (appliesTo: readonly Role[], agent: string) => coversAgent(orchDir, appliesTo, agent), ["orch"], "lead"),
  call("coversAgent", (appliesTo: readonly Role[], agent: string) => coversAgent(orchDir, appliesTo, agent), ["slave"], "worker-a"),
  call("coversAgent", (appliesTo: readonly Role[], agent: string) => coversAgent(orchDir, appliesTo, agent), ["orch", "slave"], "nobody"),
]);
