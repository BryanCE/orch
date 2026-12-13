import { call, printCalls } from "../calls.ts";
import { agentInMineScope, agentInScope, resolveCallerScopeOf } from "../../../src/policy/scope.ts";
const calls=[];
for(const input of [
 {mineAddress:undefined,leaseOwner:null,recordSpawnedBy:undefined},
 {mineAddress:"a",leaseOwner:null,recordSpawnedBy:"a"},
 {mineAddress:"a",leaseOwner:"b",recordSpawnedBy:"a"},
 {mineAddress:"a",leaseOwner:"a",recordSpawnedBy:"b"},
 {mineAddress:"",leaseOwner:null,recordSpawnedBy:""},
]) { calls.push(call("agentInMineScope",agentInMineScope,input)); calls.push(call("agentInScope",agentInScope,{...input,spaceWide:true})); }
for(const choice of ["auto","mine","any"] as const) for(const id of [null,"agent"]) calls.push(call("resolveCallerScopeOf",resolveCallerScopeOf,choice,{id}));
printCalls(calls);
