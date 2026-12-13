#!/usr/bin/env bun
import { resolve } from "node:path";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { closeAllStores } from "../../../src/store/connection.ts";
import { upsertRun, selectRuns, selectRun, latestResultTexts, settledDispatchIds } from "../../../src/store/run-rows.ts";
import type { RunRecord } from "../../../src/protocol/shapes/fleet.ts";
import { printCalls, type ParityCall } from "../calls.ts";
const arg = process.argv[2]; if (arg === undefined) { console.error("usage: run-rows.ts <orch-dir> [--read-only]"); process.exit(1); }
const dir=orchDirAt(resolve(arg)); const calls:ParityCall[]=[]; const rec=(fn:string,args:unknown[],result:unknown): void => { calls.push({fn,args,result:result===undefined?null:result}); };
if(!process.argv.includes("--read-only")){ const rows:RunRecord[]=[{dispatchId:"run-a",agentKey:"agent-a",state:"done",startedAt:10,result:"READY",cost:0.5},{dispatchId:"run-b",agentKey:"agent-a",state:"working",startedAt:20,task:"task"}]; for(const run of rows) upsertRun(dir,run); }
rec("selectRuns",[{}],selectRuns(dir)); rec("selectRuns",[{agentKey:"agent-a",limit:1}],selectRuns(dir,{agentKey:"agent-a",limit:1})); rec("selectRun",["run-a"],selectRun(dir,"run-a")); rec("selectRun",["missing"],selectRun(dir,"missing")); rec("latestResultTexts",[],latestResultTexts(dir)); rec("settledDispatchIds",[],settledDispatchIds(dir)); closeAllStores(); printCalls(calls);
