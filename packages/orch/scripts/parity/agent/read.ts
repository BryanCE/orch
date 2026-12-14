#!/usr/bin/env bun
/** Records store-backed agent result and tail reads from the seeded store. */
import { readAgentResult, readAgentTail } from "../../../src/agent/read.ts";
import { placeHere } from "../../../src/process-place.ts";
import { call, printCalls } from "../calls.ts";
import { seededState } from "../daemon/server/parity-state.ts";

const { state } = seededState();
const agent = placeHere(state.directory, "worker-a");
const logger = state.services.logger;

printCalls([
  call("readAgentResult", () => readAgentResult(state.directory, agent, logger)),
  call("readAgentTail", () => readAgentTail(state.directory, agent, 2, logger)),
]);
