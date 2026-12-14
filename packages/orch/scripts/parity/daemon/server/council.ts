#!/usr/bin/env bun
/** Records the no-op for a run that has not finished and has no council review. */
import { scoreFinishedRun } from "../../../../src/daemon/server/council.ts";
import type { RunRecord } from "../../../../src/protocol/shapes/fleet.ts";
import { call, printCalls } from "../../calls.ts";
import { seededState } from "./parity-state.ts";

const { state } = seededState();
const run: RunRecord = { dispatchId: "unreviewed-run", agentKey: "worker-b", state: "working", startedAt: 35 };

printCalls([
  call("scoreFinishedRun", (record: RunRecord, now: number) => scoreFinishedRun(state.directory, record, now), run, 100),
]);
