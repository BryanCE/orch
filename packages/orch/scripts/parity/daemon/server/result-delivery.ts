#!/usr/bin/env bun
import { deliverTaskResult } from "../../../../src/daemon/server/result-delivery.ts";
import { call, printCalls } from "../../calls.ts";
import { seededState } from "./parity-state.ts";

const { orchDir } = seededState();

printCalls([
  call("deliverTaskResult", (directory: typeof orchDir, settings: null, taskId: string) => deliverTaskResult(directory, settings, taskId), orchDir, null, "missing-task"),
]);
