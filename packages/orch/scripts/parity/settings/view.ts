import { call, printCalls } from "../calls.ts";
import { stripAnsi, visibleEntryIndices, windowBounds, selectOverlay, multiOverlay, inputCursor, inputOverlay, repairActionLabel, repairFrame, settingsFrame } from "../../../src/settings/view.ts";
import type { EditorSetting, RepairChoice, SettingsDefect, SettingSpec } from "../../../src/types/settings.ts";
import type { SettingsScreen, RepairScreen } from "../../../src/settings/view.ts";

const spec: SettingSpec = { key: "fleet.depth", group: "fleet", help: "Maximum depth", type: { kind: "text" }, scope: "project", read: () => "", write: () => { throw new Error("not called"); } };
const entries: EditorSetting[] = [{ spec, value: "4", source: { kind: "default" }, agentWritable: true }];
const screen: SettingsScreen = { files: { local: null, global: "/orch/settings.json" }, editing: "global", entries, focusedIndex: 0, filter: "", searching: false, status: undefined };
const defect: SettingsDefect = { path: "fleet.depth", value: "bad", problem: "expected number", suggestion: "fleet.max_depth", expected: 3 };
const choices: RepairChoice[] = ["leave"];
const repair: RepairScreen = { file: "/orch/settings.json", defects: [defect], choices, focusedIndex: 0, status: undefined };
const error: string | undefined = undefined;
const example: string | undefined = "4";
printCalls([
 call("stripAnsi", stripAnsi, "\u001b[31mred\u001b[39m"),
 call("visibleEntryIndices", visibleEntryIndices, entries, "depth"),
 call("windowBounds", windowBounds, 12, 8, 4),
 call("selectOverlay", selectOverlay, ["one", "two"], 1),
 call("multiOverlay", multiOverlay, ["one", "two"], 0, ["two"]),
 call("inputCursor", inputCursor, "hello", 2),
 call("inputOverlay", inputOverlay, "fleet.depth", "4", error, example),
 call("repairActionLabel", repairActionLabel, defect, "rename"),
 call("repairFrame", repairFrame, repair, 80, 20),
 call("settingsFrame", settingsFrame, screen, 80, 20, undefined, "up/down move"),
]);
