#!/usr/bin/env bun
/** Records whole runs of the settings editor, each driven by a script of keys: leaving at once,
 *  toggling a row and leaving, searching to a row, and a file that needs a repair first. */
import { callAsync, printCalls } from "../../calls.ts";
import { runSettingsEditor } from "../../../../src/settings/shell/index.ts";
import { errorMessage } from "../../../../src/util.ts";
import { layersOver, scriptedTerminal } from "./driven.ts";

async function run(text: string, keys: readonly string[]): Promise<unknown> {
  const layers = layersOver(text);
  const terminal = scriptedTerminal(keys);
  let error: string | null = null;
  try {
    await runSettingsEditor(layers, { kind: "global" }, () => Promise.resolve([]), terminal);
  } catch (thrown: unknown) {
    error = errorMessage(thrown);
  }
  return { error, text: layers.global.text(), keysLeft: terminal.keysLeft() };
}

const BASE = '{"schemaVersion":1,"runtime":"node","fleet":{"cross_space":false}}';
const DEFECTIVE = '{"schemaVersion":1,"runtime":"node","fleet":{"cross_space":false,"cross_spaces":true}}';

printCalls([
  await callAsync("RunSettingsEditor", run, BASE, ["escape"]),
  await callAsync("RunSettingsEditor", run, BASE, ["ctrl+c"]),
  await callAsync("RunSettingsEditor", run, BASE, ["/", "c", "r", "o", "s", "s", "_", "s", "p", "return", "return", "escape", "escape"]),
  await callAsync("RunSettingsEditor", run, BASE, ["/", "c", "r", "o", "s", "s", "_", "s", "p", "return", "return", "return", "escape", "escape"]),
  await callAsync("RunSettingsEditor", run, BASE, ["/", "z", "z", "return", "return", "escape", "escape"]),
  await callAsync("RunSettingsEditor", run, DEFECTIVE, ["escape"]),
  await callAsync("RunSettingsEditor", run, DEFECTIVE, ["d", "return", "escape"]),
  await callAsync("RunSettingsEditor", run, DEFECTIVE, ["l", "return", "escape"]),
]);
