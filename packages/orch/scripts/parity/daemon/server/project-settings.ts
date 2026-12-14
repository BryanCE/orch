#!/usr/bin/env bun
/** Records project-settings reads against the store seeded for this parity call. */
import { agentProjectDirectory, agentProjectSettings, agentSettings, globalSettings, lockRulingSettings } from "../../../../src/daemon/server/project-settings.ts";
import { call, printCalls } from "../../calls.ts";
import { seededState } from "./parity-state.ts";

const { state, orchDir } = seededState();
const cwd = process.cwd();
printCalls([
  call("agentProjectDirectory", (agentId: string) => agentProjectDirectory(orchDir, agentId), "worker-a"),
  call("agentProjectDirectory", (agentId: string) => agentProjectDirectory(orchDir, agentId), "nobody"),
  call("agentProjectSettings", (agentId: string) => agentProjectSettings(state, agentId), "worker-a"),
  call("agentProjectSettings", (agentId: string) => agentProjectSettings(state, agentId), "nobody"),
  call("agentSettings", (agentId: string) => agentSettings(state, agentId), "worker-a"),
  call("globalSettings", () => globalSettings(state)),
  call("lockRulingSettings", (agent: string | null, directory: string) => lockRulingSettings(state, agent, directory), "worker-a", cwd),
  call("lockRulingSettings", (agent: string | null, directory: string) => lockRulingSettings(state, agent, directory), null, cwd),
]);
