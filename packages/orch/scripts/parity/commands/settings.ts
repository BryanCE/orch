import { call, printCalls } from "../calls.ts";
import { settingsEditorMode } from "../../../src/commands/settings.ts";

printCalls([
  call("settingsEditorMode", settingsEditorMode, [], true),
  call("settingsEditorMode", settingsEditorMode, ["--local"], true),
  call("settingsEditorMode", settingsEditorMode, ["--host", "peer"], true),
  call("settingsEditorMode", settingsEditorMode, ["--host=peer"], true),
  call("settingsEditorMode", settingsEditorMode, ["--local", "--host", "peer"], true),
  call("settingsEditorMode", settingsEditorMode, ["--json"], true),
  call("settingsEditorMode", settingsEditorMode, [], false),
  call("settingsEditorMode", settingsEditorMode, ["--local"], false),
  call("settingsEditorMode", settingsEditorMode, ["--höst"], true),
]);
