import { call, printCalls } from "./calls.ts";
import { die, ambiguousTargetRefusal } from "../../src/refusal.ts";
const calls = [
  call("die", die, "no"),
  call("ambiguousTargetRefusal", ambiguousTargetRefusal, "worker", []),
  call("ambiguousTargetRefusal", ambiguousTargetRefusal, "worker", [{key:"a",name:null,detail:null},{name:"B",key:"b",detail:"detail"}]),
];
printCalls(calls);
