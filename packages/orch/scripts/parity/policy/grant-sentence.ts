import { call, printCalls } from "../calls.ts";
import { isGrantKind, renderGrantRequest } from "../../../src/policy/grant-sentence.ts";
import type { GrantRequest } from "../../../src/protocol/shapes/grants.ts";
const calls=[];
for(const kind of ["spawn.new-space","command.run","garm.signing","signer.test","unknown"]){calls.push(call("isGrantKind",isGrantKind,kind));}
for(const request of [
 {id:"r1",kind:"command.run",params:{z:"last",name:"value",a:"first"},requestedBy:"agent",requestedAt:1},
 {id:"r2",kind:"signer.test",params:{"模型":"é"},requestedBy:null,requestedAt:2},
] as GrantRequest[]) calls.push(call("renderGrantRequest",renderGrantRequest,request));
printCalls(calls);
