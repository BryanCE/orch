#!/usr/bin/env bun
/** Records direct project lookups over the parity fixture store. */
import { projectDirectory, recordedProject } from "../../../../../src/daemon/server/spawn/project.ts";
import { call, printCalls } from "../../../calls.ts";
import { seededState } from "../parity-state.ts";

const { orchDir } = seededState();

printCalls([
  call("recordedProject", (agent: string) => recordedProject(orchDir, agent), "worker-a"),
  call("recordedProject", (agent: string) => recordedProject(orchDir, agent), "gone"),
  call("recordedProject", (agent: string) => recordedProject(orchDir, agent), "nobody"),
  call("projectDirectory", (agent: string | null, fallback: string) => projectDirectory(orchDir, agent, fallback), null, "/fallback"),
  call("projectDirectory", (agent: string | null, fallback: string) => projectDirectory(orchDir, agent, fallback), "worker-a", "/fallback"),
]);
