import { call, printCalls } from "../calls.ts";
import { concreteModel, withLaunchPoints } from "../../../src/policy/compaction.ts";
const offered={pi:[{spec:"alias",resolved:"provider/model"},{spec:"provider/model"},{spec:"plain"}],claude:[{spec:"x",resolved:"y"}]};
const workers={inheritMcp:true,inheritSkills:false,builtinTools:true,allowTools:["x"],compactAtTokens:{pi:{alias:1,"provider/model":2,plain:3,orphan:4},claude:{y:5,x:6},empty:{}},readOnly:null};
const calls=[...offered.pi.map(model=>call("concreteModel",concreteModel,model)),call("withLaunchPoints",(policy,catalog)=>withLaunchPoints(policy,harness=>catalog[harness as keyof typeof catalog]??[]),workers,offered)];
printCalls(calls);
