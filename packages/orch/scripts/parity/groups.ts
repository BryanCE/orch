import { groupsNamed } from "../../src/groups.ts";
import { call, printCalls } from "./calls.ts";

const groups = [
  { id: "one", label: "First", workspace: null, focused: true, number: 1, placementCount: 2, status: null },
  { id: "two", label: "Second", workspace: "work", focused: false, number: 2, placementCount: null, status: "ready" },
  { id: "three", label: null, workspace: null, focused: false, number: null, placementCount: null, status: null },
];
printCalls(["one", "First", "FIRST", "second", "missing", ""].map((target) => call("groupsNamed", groupsNamed, groups, target)));
