import { call, printCalls } from "../calls.ts";
import { ancestorsOf, depthOf, isDescendantOf } from "../../../src/policy/provenance.ts";
const graphs=[{}, {a:{spawnedBy:"b"},b:{spawnedBy:"c"},c:{spawnedBy:null}}, {a:{spawnedBy:"b"},b:{spawnedBy:"a"}}, {模型:{spawnedBy:"父"},父:{spawnedBy:null}}];
const calls=[];
for(const graph of graphs) { const id=Object.keys(graph)[0]??"missing"; calls.push(call("ancestorsOf",(g,id)=>ancestorsOf((key)=>g[key as keyof typeof g],id),graph,id),call("depthOf",(g,id)=>depthOf((key)=>g[key as keyof typeof g],id),graph,id),call("isDescendantOf",(g,id,ancestor)=>isDescendantOf((key)=>g[key as keyof typeof g],id,ancestor),graph,id,"b")); }
printCalls(calls);
