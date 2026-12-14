#!/usr/bin/env bun
/** Records the repair screen, driven by a script of keys: a file that needs nothing, each choice
 *  for a defect, a save with nothing chosen, and leaving the file as it is. */
import { callAsync, printCalls } from "../../calls.ts";
import { repairSettingsFile } from "../../../../src/settings/shell/repair-screen.ts";
import { errorMessage } from "../../../../src/util.ts";
import { layersOver, scriptedTerminal } from "./driven.ts";

async function repair(text: string, keys: readonly string[]): Promise<unknown> {
  const layers = layersOver(text);
  const terminal = scriptedTerminal(keys);
  let returned: boolean | null = null;
  let error: string | null = null;
  try {
    returned = await repairSettingsFile(layers, terminal);
  } catch (thrown: unknown) {
    error = errorMessage(thrown);
  }
  return { returned, error, text: layers.global.text(), keysLeft: terminal.keysLeft() };
}

const SOUND = '{"schemaVersion":1,"runtime":"node","fleet":{"cross_space":false}}';
const ONE_DEFECT = '{"schemaVersion":1,"runtime":"node","fleet":{"cross_space":false,"cross_spaces":true}}';
const TWO_DEFECTS = '{"schemaVersion":1,"runtime":"node","fleet":{"cross_spaces":true},"nonsense":1}';

printCalls([
  await callAsync("RepairSettingsFile", repair, SOUND, []),
  await callAsync("RepairSettingsFile", repair, ONE_DEFECT, ["escape"]),
  await callAsync("RepairSettingsFile", repair, ONE_DEFECT, ["ctrl+c"]),
  await callAsync("RepairSettingsFile", repair, ONE_DEFECT, ["d", "return"]),
  await callAsync("RepairSettingsFile", repair, ONE_DEFECT, ["r", "return", "escape"]),
  await callAsync("RepairSettingsFile", repair, ONE_DEFECT, ["s", "return", "escape"]),
  await callAsync("RepairSettingsFile", repair, ONE_DEFECT, ["return", "escape"]),
  await callAsync("RepairSettingsFile", repair, ONE_DEFECT, ["l", "return", "escape"]),
  await callAsync("RepairSettingsFile", repair, ONE_DEFECT, ["x", "tab", "D", "return"]),
  await callAsync("RepairSettingsFile", repair, TWO_DEFECTS, ["d", "down", "d", "return"]),
  await callAsync("RepairSettingsFile", repair, TWO_DEFECTS, ["down", "up", "up", "d", "return", "escape"]),
]);
