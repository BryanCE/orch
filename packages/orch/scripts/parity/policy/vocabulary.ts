import { call, printCalls } from "../calls.ts";
import { roleOf, term } from "../../../src/policy/vocabulary.ts";
const calls=[];
for(const key of ["orch","slave","pack","space"] as const) calls.push(call("term",term,key));
for(const agent of [{id:"a",rootAgentId:"a"},{id:"a",rootAgentId:"b"},{id:"模型",rootAgentId:"模型"}]) calls.push(call("roleOf",roleOf,agent));
printCalls(calls);
