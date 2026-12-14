#!/usr/bin/env bun
/** Records status-report writes together with store reads that expose each write. */
import { acceptPromptReport, acceptResultReport, acceptStatusReport, openLaunchRun, writeAgentState } from "../../../../src/daemon/server/status-report.ts";
import { selectAgentStatus } from "../../../../src/store/status-rows.ts";
import { selectRun } from "../../../../src/store/run-rows.ts";
import type { PlaceFreeStatusPatch } from "../../../../src/types/presence.ts";
import type { StatusPatch } from "../../../../src/protocol/shapes/reports.ts";
import type { ResultReport } from "../../../../src/protocol/shapes/reports.ts";
import { call, printCalls } from "../../calls.ts";
import { scratchState } from "./parity-state.ts";

const { orchDir } = scratchState();

function normalize(value: unknown): unknown {
  if (Array.isArray(value)) return value.map(normalize);
  if (typeof value !== "object" || value === null) return value;
  return Object.fromEntries(Object.entries(value).map(([key, item]) => [key, key === "dispatchId" && typeof item === "string" ? "<id>" : normalize(item)]));
}

function effects(key: string) {
  const status = selectAgentStatus(orchDir, key);
  return { status, run: status?.dispatchId == null ? undefined : selectRun(orchDir, status.dispatchId) };
}

// Stands in for the fleet publish callback, which this script does not record.
const publish = (): void => undefined;

printCalls([
  call("writeAgentState", (key: string, patch: PlaceFreeStatusPatch, now: number) => {
    const written = writeAgentState(orchDir, key, patch, now);
    return normalize({ written, read: selectAgentStatus(orchDir, key) });
  }, "worker-a", { state: "waiting", blockedMessage: "lock" }, 100),
  call("openLaunchRun", (key: string, prompt: string, now: number) => {
    openLaunchRun(orchDir, key, prompt, now);
    return normalize(effects(key));
  }, "worker-a", "launch task", 110),
  call("acceptPromptReport", (key: string, prompt: string, now: number) => {
    const accepted = acceptPromptReport(orchDir, key, prompt, null, publish, now);
    return normalize({ accepted, ...effects(key) });
  }, "worker-a", "launch task", 120),
  call("acceptStatusReport", (key: string, patch: StatusPatch, now: number) => {
    const accepted = acceptStatusReport(orchDir, key, patch, publish, now);
    return normalize({ accepted, ...effects(key) });
  }, "worker-a", { state: "done", finishedAt: 130, lastText: "finished" }, 130),
  call("acceptResultReport", (key: string, result: ResultReport, now: number) => {
    const accepted = acceptResultReport(orchDir, key, result, now);
    return normalize({ accepted, ...effects(key) });
  }, "worker-a", { text: "result text", finishedAt: 140 }, 140),
  call("writeAgentState", (key: string, patch: PlaceFreeStatusPatch, now: number) => {
    const written = writeAgentState(orchDir, key, patch, now);
    return normalize({ written, read: selectAgentStatus(orchDir, key) });
  }, "gone", { state: "exited", finishedAt: 50 }, 50),
  call("acceptStatusReport", (key: string, patch: StatusPatch, now: number) => {
    const accepted = acceptStatusReport(orchDir, key, patch, publish, now);
    return normalize({ accepted, ...effects(key) });
  }, "gone", { state: "done", finishedAt: 60 }, 60),
]);
