import { call, printCalls } from "../calls.ts";
import { editedKey, editedKeys, settingsEdits } from "../../../src/settings/edits.ts";

const calls = [
  call("settingsEdits", settingsEdits, "settings.json", null, "{\"alpha\":{\"beta\":1},\"label\":\"模型\"}"),
  call("settingsEdits", settingsEdits, "settings.json", "{\"alpha\":1,\"remove\":true}", "{\"alpha\":{\"beta\":2}}"),
  call("settingsEdits", settingsEdits, "settings.json", "{\"schemaVersion\":1,\"defaults\":{\"thinking\":\"low\"}}", "{\"schemaVersion\":2,\"defaults\":{\"thinking\":\"high\"}}"),
  call("settingsEdits", settingsEdits, "settings.json", "{\"kept\":null}", "{\"kept\":null}"),
  call("settingsEdits", settingsEdits, "settings.json", "{}", "{\"empty\":{}}"),
  ...[
    "defaults.thinking",
    "defaults.models.provider",
    "unknown.nested",
    "defaults",
    "模型",
  ].map((path) => call("editedKey", editedKey, path)),
  call("editedKeys", editedKeys, [
    { kind: "set", path: "defaults.thinking", value: "high" },
    { kind: "drop", path: "defaults.models.provider" },
    { kind: "drop", path: "defaults.thinking" },
    { kind: "set", path: "unknown.nested", value: "模型" },
  ]),
  call("editedKeys", editedKeys, []),
];

printCalls(calls);
