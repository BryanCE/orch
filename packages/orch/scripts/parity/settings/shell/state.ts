import { call, printCalls } from "../../calls.ts";
import { asBrowsing, stepFocus } from "../../../../src/settings/shell/state.ts";
import type { BrowsingState, EditorSetting, EditorState, SettingSpec } from "../../../../src/types/settings.ts";

function setting(key: string, group: string, help: string, value: unknown): EditorSetting {
  const spec: SettingSpec = { key, group, help, type: { kind: "text" }, scope: "project", read: () => undefined };
  return { spec, value, source: { kind: "default" }, agentWritable: false };
}

const alphaOne = setting("alpha.one", "alpha", "first row", "one");
const alphaTwo = setting("alpha.two", "alpha", "second row", "two");
const betaOne = setting("beta.one", "beta", "third row", "three");
const rows: readonly EditorSetting[] = [alphaOne, alphaTwo, betaOne];
const browsing: BrowsingState = { mode: "browsing", settings: rows, focusedIndex: 0, pendingWrites: [] };
const editing: EditorState = { mode: "editing", settings: rows, focusedIndex: 1, focused: alphaTwo, draft: "two", pendingWrites: [{ key: "alpha.one", value: "changed" }] };
const up: "up" = "up";
const down: "down" = "down";

const calls = [
  call("AsBrowsing", asBrowsing, browsing),
  call("AsBrowsing", asBrowsing, editing),
  call("AsBrowsing", asBrowsing, { ...editing, reason: "bad value" }),
  call("AsBrowsing", asBrowsing, { ...browsing, reason: "no settings" }),
  call("StepFocus", stepFocus, browsing, "", down),
  call("StepFocus", stepFocus, { ...browsing, focusedIndex: 1 }, "", up),
  call("StepFocus", stepFocus, browsing, "missing", down),
  call("StepFocus", stepFocus, { ...browsing, focusedIndex: 1 }, "beta.one", down),
];

printCalls(calls);
