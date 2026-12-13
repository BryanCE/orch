import { call, printCalls } from "../calls.ts";
import type { EditorAction, EditorSetting, EditorState } from "../../../src/types/settings.ts";
import { createEditorState, editorReducer } from "../../../src/settings/editor.ts";

const setting = (key: string, group: string, type: EditorSetting["spec"]["type"], value: unknown): EditorSetting => ({
  spec: { key, group, help: "", type, scope: "project", read: (config) => config.project.file },
  value,
  source: { kind: "default" },
  agentWritable: false,
});
const alpha = setting("alpha", "fleet", { kind: "boolean" }, true);
const beta = setting("beta", "core", { kind: "text" }, "value");
const browsing = createEditorState([alpha, beta]);
const editingState: EditorState = { ...browsing, mode: "editing", focused: alpha, draft: true };
const cancelAction: EditorAction = { type: "cancel" };
const invalidCommit: EditorAction = { type: "commit", value: "bad" };
const calls = [
  call("createEditorState", createEditorState, []),
  call("createEditorState", createEditorState, [alpha, beta]),
  call("editorReducer", editorReducer, browsing, { type: "move", direction: "down" }),
  call("editorReducer", editorReducer, browsing, { type: "move", direction: "up" }),
  call("editorReducer", editorReducer, browsing, { type: "open" }),
  call("editorReducer", editorReducer, { ...browsing, focusedIndex: 3 }, { type: "open" }),
  call("editorReducer", editorReducer, editingState, cancelAction),
  call("editorReducer", editorReducer, editingState, invalidCommit),
];
printCalls(calls);
