#!/usr/bin/env bun
/** Calls workerText over the seeded store and records the composed header for Go to compare. */
import { workerText } from "../../../../src/daemon/server/worker-header.ts";
import { globalOnlySettings } from "../../../../src/settings/project.ts";
import { call, printCalls } from "../../calls.ts";
import { seededState } from "./state.ts";

const { state } = seededState();
const project = globalOnlySettings(state.services.settings);

printCalls([
  call("workerText", (agentId: string, text: string, worker: Parameters<typeof workerText>[4]) => workerText(state, agentId, project, text, worker), "worker-a", "do it", { harness: null, context: { maySpawn: false } }),
]);
