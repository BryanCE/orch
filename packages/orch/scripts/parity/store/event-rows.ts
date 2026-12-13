#!/usr/bin/env bun
import { resolve } from "node:path";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { closeAllStores } from "../../../src/store/connection.ts";
import { appendEvent, newestEventSeq, selectEventsSince, oldestEventSeq } from "../../../src/store/event-rows.ts";
import { printCalls, type ParityCall } from "../calls.ts";
const arg=process.argv[2]; if(arg===undefined){console.error("usage: event-rows.ts <orch-dir> [--read-only]");process.exit(1)}
const dir=orchDirAt(resolve(arg));const calls:ParityCall[]=[];const rec=(fn:string,args:unknown[],result:unknown): void => { calls.push({fn,args,result:result===undefined?null:result}); };
if(!process.argv.includes("--read-only")){appendEvent(dir,10,{key:"agent-a",kind:"created"});appendEvent(dir,20,{key:"agent-b",kind:"updated"})}
rec("newestEventSeq",[],newestEventSeq(dir));rec("selectEventsSince",[0,10,null],selectEventsSince(dir,0,10,null));rec("selectEventsSince",[1,10,null],selectEventsSince(dir,1,10,null));rec("oldestEventSeq",[],oldestEventSeq(dir));closeAllStores();printCalls(calls);
