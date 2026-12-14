#!/usr/bin/env bun
import { joinSpawned, type SpawnedFleet } from "../../../../../src/daemon/server/spawn/index.ts";
import { call, printCalls } from "../../../calls.ts";
import { seededState } from "../parity-state.ts";

seededState();
const fleet = (backend: string, headless: boolean, requested: number): SpawnedFleet => ({
  outcome: "spawned",
  backend,
  headless,
  host: null,
  tab: null,
  requested,
  agents: [],
  panes: [],
  harnesses: [],
  notes: [],
});

printCalls([
  call("joinSpawned", (results: readonly SpawnedFleet[], notes: readonly string[]) => joinSpawned(results, notes), [], []),
  call("joinSpawned", (results: readonly SpawnedFleet[], notes: readonly string[]) => joinSpawned(results, notes), [fleet("tmux", true, 1)], ["single"]),
  call("joinSpawned", (results: readonly SpawnedFleet[], notes: readonly string[]) => joinSpawned(results, notes), [fleet("tmux", true, 1), fleet("zellij", false, 2)], ["joined"]),
]);
