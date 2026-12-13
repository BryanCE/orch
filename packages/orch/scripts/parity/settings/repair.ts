import { call, printCalls } from "../calls.ts";
import {
  automaticRepairState,
  createRepairState,
  plannedRepairs,
  repairChoicesFor,
  repairReducer,
} from "../../../src/settings/repair.ts";
import type { RepairAction, RepairChoice, RepairState, SettingsDefect } from "../../../src/types/settings.ts";

/** A complete defect around one path: the fields a defect may carry are given in `extra`. */
function defect(path: string, extra: Partial<SettingsDefect> = {}): SettingsDefect {
  return { path, value: 1, problem: "not in the schema", ...extra };
}

const defects: SettingsDefect[][] = [
  [],
  [defect("fleet.max_agnts", { value: 3, suggestion: "fleet.max_agents_per_pack" })],
  [defect("fleet.cross_space", { value: "yes", expected: false })],
  [defect("x.y", { value: 1, expected: null })],
  [defect("", { value: "{", problem: "not JSON" })],
  [defect("unknown.key")],
  [defect("a.b", { value: 1, suggestion: "a.c", expected: 2 })],
  [defect("a", { suggestion: "" })],
  [defect("", { expected: 1 })],
  [
    defect("fleet.max_agnts", { value: 3, suggestion: "fleet.max_agents_per_pack" }),
    defect("fleet.cross_space", { value: "yes", expected: false }),
    defect("unknown.key"),
  ],
  [defect("unknown.key"), defect("", { value: "{", problem: "not JSON" })],
];

const choiceLists: RepairChoice[][] = [
  ["leave"], ["rename"], ["set"], ["drop"], ["leave", "rename", "set", "drop"], ["drop", "leave"],
];

const states: RepairState[] = defects.flatMap((list) => {
  const base = createRepairState(list);
  const focused = [0, 1, 2].map((focusedIndex) => ({ ...base, focusedIndex }));
  const chosen = choiceLists.map((choices) => ({ defects: list, choices, focusedIndex: 0 }));
  return [base, ...focused, ...chosen, { defects: list, choices: [], focusedIndex: 0 }, { defects: list, choices: ["set"], focusedIndex: 9 }];
});

const actions: RepairAction[] = [
  { type: "move", direction: "down" },
  { type: "move", direction: "up" },
  { type: "choose", choice: "leave" },
  { type: "choose", choice: "rename" },
  { type: "choose", choice: "set" },
  { type: "choose", choice: "drop" },
];

const calls = [
  ...defects.flatMap((list) => list.map((item) => call("repairChoicesFor", repairChoicesFor, item))),
  ...defects.map((list) => call("createRepairState", createRepairState, list)),
  ...defects.map((list) => call("automaticRepairState", automaticRepairState, list)),
  ...states.flatMap((state) => actions.map((action) => call("repairReducer", repairReducer, state, action))),
  ...states.map((state) => call("plannedRepairs", plannedRepairs, state)),
];

printCalls(calls);
