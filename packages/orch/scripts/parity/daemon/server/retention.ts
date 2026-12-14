#!/usr/bin/env bun
import { sweepExpiredRows } from "../../../../src/daemon/server/retention.ts";
import { selectOpenOutboxForTarget } from "../../../../src/store/outbox-rows.ts";
import { selectRuns } from "../../../../src/store/run-rows.ts";
import { call, printCalls } from "../../calls.ts";
import { scratchState } from "./parity-state.ts";

const { orchDir, state } = scratchState();
const current = state.services.settings.current();
const settings = { retention: { ...current.retention, queue_days: 0, outbox_days: 0, control_outcomes_days: 0, events_days: 0, runs_days: 0, ended_agents_days: null, logs_days: 0 } };
const now = new Date(1_000);
const counts = sweepExpiredRows(orchDir, settings, now);
printCalls([
  { fn: "sweepExpiredRows", args: [settings.retention, now.getTime()], result: counts },
  call("selectRuns", () => selectRuns(orchDir)),
  call("selectOpenOutboxForTarget", (target: string) => selectOpenOutboxForTarget(orchDir, target), "worker-a"),
]);
