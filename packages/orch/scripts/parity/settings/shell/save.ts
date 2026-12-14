import { callAsync, printCalls } from "../../calls.ts";
import { inMemorySettingsManager } from "../../../../src/settings/manager.ts";
import { createEditorState } from "../../../../src/settings/editor.ts";
import { SETTINGS_REGISTRY } from "../../../../src/settings/registry.ts";
import { projectSettingsPath } from "../../../../src/settings/schema.ts";
import { commitAndFlush, commitPick } from "../../../../src/settings/shell/save.ts";
import type { EditingState } from "../../../../src/types/settings.ts";
import { openSession, type SettingsLayers, type Session } from "../../../../src/settings/shell/state.ts";
import { scriptedTerminal } from "./driven.ts";

const FILE = projectSettingsPath("/orch/settings.json");
const KEY = "fleet.cross_space";
const BASE = '{"schemaVersion":1,"runtime":"node","fleet":{"cross_space":false}}';

async function run(which: "commitAndFlush" | "commitPick", picked: unknown): Promise<unknown> {
  const global = inMemorySettingsManager(BASE, FILE);
  const layers: SettingsLayers = { global, project: null, signer: null, save: (write) => { write(); return Promise.resolve(); }, prompts: () => Promise.resolve({ host: null, file: { kind: "default", path: FILE }, entries: [] }) };
  const rows = SETTINGS_REGISTRY.map((spec) => ({ spec, value: spec.read(global.current()), source: { kind: "global" as const }, agentWritable: false }));
  const index = rows.findIndex((row) => row.spec.key === KEY);
  const focused = rows[index];
  if (focused === undefined) throw new Error(`missing setting ${KEY}`);
  const session: Session = { ...openSession(layers, { kind: "global" }, scriptedTerminal([])), state: createEditorState(rows) };
  const editing: EditingState = { mode: "editing", settings: rows, focusedIndex: index, focused, draft: false, pendingWrites: [] };
  if (which === "commitAndFlush") await commitAndFlush(session, editing, picked);
  else await commitPick(session, editing, picked);
  return { settings: global.current(), status: session.status ?? null, lines: [] };
}

const calls = await Promise.all([
  callAsync("CommitAndFlush", (value: unknown) => run("commitAndFlush", value), true),
  callAsync("CommitAndFlush", (value: unknown) => run("commitAndFlush", value), "invalid"),
  callAsync("CommitPick", (value: unknown) => run("commitPick", value), true),
  callAsync("CommitPick", (value: unknown) => run("commitPick", value), null),
]);
printCalls(calls);
