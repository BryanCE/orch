#!/usr/bin/env bun
import { resolve } from "node:path";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { closeAllStores } from "../../../src/store/connection.ts";
import { mergeAgentStatus, selectAgentStatus, selectAgentStatuses, filesTouchedOf } from "../../../src/store/status-rows.ts";
import { ensureHarness, insertAgent } from "../../../src/store/agent-rows.ts";
import { hostIdFrom } from "../../../src/host.ts";
import { printCalls, type ParityCall } from "../calls.ts";
const arg = process.argv[2]; if (arg === undefined) { console.error("usage: status-rows.ts <orch-dir> [--read-only]"); process.exit(1); }
const dir = orchDirAt(resolve(arg)); const calls: ParityCall[] = []; const rec = (fn: string, args: unknown[], result: unknown): void => { calls.push({fn,args,result:result === undefined ? null : result}); };
if (!process.argv.includes("--read-only")) { ensureHarness(dir, "pi", "pi", 1); for (const id of ["agent-a", "agent-b"]) insertAgent(dir, { id, harnessId: "pi", host: { id: hostIdFrom("host-a"), name: "alpha", os: "linux" }, cwd: "/work", name: id, createdAt: 5 }); mergeAgentStatus(dir,"agent-a",undefined,{state:"working",task:"task",dispatchId:"run-a",tokens:{input:3,output:4,cacheRead:1,cacheWrite:2},filesTouched:["a.ts"]},10); mergeAgentStatus(dir,"agent-b",undefined,{state:"idle"},11); }
const agentStatus = selectAgentStatus(dir,"agent-a"); if (agentStatus === undefined) throw new Error("agent-a status missing"); rec("selectAgentStatus",["agent-a"],agentStatus); rec("selectAgentStatus",["missing"],selectAgentStatus(dir,"missing")); rec("selectAgentStatuses",[],selectAgentStatuses(dir)); rec("filesTouchedOf",[agentStatus],filesTouchedOf(agentStatus));
closeAllStores(); printCalls(calls);
