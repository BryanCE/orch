#!/usr/bin/env bun
import { applyFixes } from "../../../../../src/daemon/server/doctor/runner.ts";
import type { CheckResult } from "../../../../../src/types/doctor.ts";
import { call, printCalls } from "../../../calls.ts";
import { seededState } from "../parity-state.ts";

seededState();
const clear: CheckResult[] = [];
const one: CheckResult[] = [{ id: "one", label: "One", status: "fail", detail: "repair", fix: { description: "repair one", apply: () => undefined } }];
const several: CheckResult[] = [
  { id: "safe", label: "Safe", status: "warn", detail: "repair", fix: { description: "repair safe", apply: () => undefined } },
  { id: "destructive", label: "Destructive", status: "fail", detail: "remove", fix: { description: "remove data", destructive: true, apply: () => undefined } },
];

printCalls([
  call("applyFixes", (results: CheckResult[]) => applyFixes(results), clear),
  call("applyFixes", (results: CheckResult[]) => applyFixes(results), one),
  call("applyFixes", (results: CheckResult[]) => applyFixes(results), several),
]);
