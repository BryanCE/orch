#!/usr/bin/env bun
/** Records the seeded agent's refusal to restart without a recorded form. */
import { restartPipes } from "../../../../../src/daemon/server/handlers/restart-form.ts";
import { getAdapter } from "../../../../../src/adapters/registry.ts";
import { placeHere } from "../../../../../src/process-place.ts";
import { callAsync, printCalls } from "../../../calls.ts";
import { seededState } from "../parity-state.ts";

const { state } = seededState();
const agent = placeHere(state.directory, "worker-a");
const adapter = getAdapter("pi");
if (adapter === undefined) throw new Error("pi adapter is not registered");

printCalls([await callAsync("restartPipes", () => restartPipes(state, agent, adapter))]);
