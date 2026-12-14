import type { Readable, Writable } from "node:stream";
import type { SettingsManager } from "../../types/services.ts";
import { errorMessage, isRecord, valueAtPath } from "../../util.ts";
import { createEditorState, editorReducer } from "../editor.ts";
import { clearRegisteredSetting, SETTINGS_REGISTRY, writeRegisteredSetting } from "../registry.ts";
import { WRITABLE_SETTINGS_KEY, guardSettingRefusal, agentMayWriteSetting, allowAgentSetting, disallowAgentSetting } from "../../policy/agent-settings.ts";
import { visibleEntryIndices } from "../view.ts";
import { managedProjectSettings } from "../project.ts";
import { oneLine } from "../../notify/format.ts";
import { layerLabel } from "../display.ts";
import { APPEND_SYSTEM_KEY } from "../append-system.ts";
import type { ResultOf } from "../../protocol/methods.ts";
import type { PromptChange } from "../../protocol/shapes/reports.ts";
import type { SettingsScreen } from "../view.ts";
import { SIGNER_FIXED, withSignerRow, type SignerRow } from "./signer-row.ts";
import type { BrowsingState, EditingState, EditorSetting, EditorState, RowSource, SettingSpec } from "../../types/settings.ts";

/** A settings file's raw root, read through its manager. A project file that is absent or
 *  unreadable is empty: `fileProblem` shows its error, and a write to it is refused. An absent or
 *  unreadable global file is an error. */
function rawRoot(manager: Pick<SettingsManager, "file" | "text">, absentIsEmpty: boolean): Record<string, unknown> {
  try {
    const text = manager.text();
    if (text === null) throw new Error("it is not there");
    const parsed: unknown = JSON.parse(text);
    return isRecord(parsed) ? parsed : {};
  } catch (error: unknown) {
    if (absentIsEmpty) return {};
    throw new Error(`Could not read ${manager.file}: ${errorMessage(error)}`);
  }
}

/** Whether a settings file's raw root holds `key`. */
function holds(root: Record<string, unknown>, key: string): boolean {
  return valueAtPath(root, key.split(".")) !== undefined;
}

/** The two files the editor reads and writes: the global file every project inherits, and
 *  this directory's project file over it. `project` is null in the global file's own directory.
 *  `signer` is the grant signer's row, which orchd holds; null when orchd did not answer. */
export interface SettingsLayers {
  readonly global: SettingsManager;
  readonly project: SettingsManager | null;
  readonly signer: SignerRow | null;
  /** Make one write: run it against the files, then have orchd write them. Throws the refusal. */
  readonly save: (write: () => void) => Promise<void>;
  /** List or change this editor's level's prompt entries, through orchd. */
  readonly prompts: (change: PromptChange) => Promise<ResultOf<"prompt-entries">>;
}

/** The manager whose reads give the settings in force here: the project's merge, or the global file's. */
function shownManager(layers: SettingsLayers): SettingsManager {
  return layers.project ?? layers.global;
}

/** Which file every edit writes: the global file (`orch settings`), or the local file (`orch settings --local`). */
export type SaveMode = { readonly kind: "global" } | { readonly kind: "local"; readonly local: SettingsManager };

/** Rebuild every row from disk: the value in force, the file it comes from, and the global
 *  value a project value replaces. Both editors show the same rows. */
export function loadEntries(layers: SettingsLayers): EditorSetting[] {
  const project = layers.project === null ? {} : rawRoot(layers.project, true);
  const global = rawRoot(layers.global, false);
  const settings = shownManager(layers).current();
  const globalSettings = layers.global.current();
  const sourceOf = (spec: SettingSpec): RowSource => {
    if (holds(project, spec.key)) return { kind: "project", overrides: spec.read(globalSettings) };
    return holds(global, spec.key) ? { kind: "global" } : { kind: "default" };
  };
  const rows: EditorSetting[] = SETTINGS_REGISTRY.map((spec) => ({ spec, value: spec.read(settings), source: sourceOf(spec), agentWritable: agentMayWriteSetting(settings, spec.key) }));
  return layers.signer === null ? rows : withSignerRow(rows, layers.signer);
}

/** The project file's error when it is there but invalid. Its rows show the global file's values,
 *  and a save to it is refused until it is fixed. */
function fileProblem(layers: SettingsLayers): string | undefined {
  const project = layers.project;
  if (project?.scope.kind !== "project") return undefined;
  const state = managedProjectSettings(project, project.scope).state;
  return state.kind === "invalid" ? `${oneLine(state.message)} - fix the file to save to it` : undefined;
}

/** Everything one editor run carries between prompts. Mutated by key handlers mid-render. */
/** The keyboard and the screen the settings prompts run on. A prompt takes both: `...session.terminal`. */
export interface ShellTerminal {
  readonly input: Readable;
  readonly output: Writable;
}

export interface Session {
  state: BrowsingState;
  filter: string;
  /** `/` opened search: typed characters narrow the list until Enter keeps it or Escape clears it. */
  searching: boolean;
  status: string | undefined;
  quit: boolean;
  /** Enter or Escape was spent on the filter, so the submit or cancel it triggered opens nothing and quits nothing. */
  filterKeySpent: boolean;
  /** A write a key asked for while browsing: the browse prompt closes, and the loop runs it. */
  queued: "reset" | "agent" | null;
  readonly layers: SettingsLayers;
  readonly save: SaveMode;
  readonly terminal: ShellTerminal;
}

/** A session over `layers`: every row as it stands, the first one focused, nothing typed. */
export function openSession(layers: SettingsLayers, save: SaveMode, terminal: ShellTerminal): Session {
  return { state: createEditorState(loadEntries(layers)), filter: "", searching: false, status: undefined, quit: false, filterKeySpent: false, queued: null, layers, save, terminal };
}

/** The file every edit, clear and allow writes, and whose values an edit starts from. */
export function editTarget(session: Session): SettingsManager {
  return session.save.kind === "local" ? session.save.local : session.layers.global;
}

/** Why the local editor refuses to write `spec`: a global-only key has no place in a local file. */
export function localRefusal(session: Session, spec: SettingSpec): string | undefined {
  return session.save.kind === "local" && spec.scope === "global" ? `${spec.key} is global only. Edit it with orch settings, without --local` : undefined;
}

export function asBrowsing(state: EditorState): BrowsingState {
  if (state.mode === "browsing") return state;
  return {
    mode: "browsing",
    settings: state.settings,
    focusedIndex: state.focusedIndex,
    pendingWrites: state.pendingWrites,
  };
}

/** Walk the reducer to an absolute index; movement stays a reducer decision. */
function moveTo(state: BrowsingState, index: number): BrowsingState {
  let current: EditorState = state;
  while (current.mode === "browsing" && current.focusedIndex < index) {
    current = editorReducer(current, { type: "move", direction: "down" });
  }
  while (current.mode === "browsing" && current.focusedIndex > index) {
    current = editorReducer(current, { type: "move", direction: "up" });
  }
  return asBrowsing(current);
}

/** Step focus to the next/previous row that survives the filter. */
export function stepFocus(state: BrowsingState, filter: string, direction: "up" | "down"): BrowsingState {
  const visible = visibleEntryIndices(state.settings, filter);
  const first = visible[0];
  if (first === undefined) return state;
  const position = visible.indexOf(state.focusedIndex);
  if (position < 0) return moveTo(state, first);
  const target = visible[Math.max(0, Math.min(visible.length - 1, position + (direction === "down" ? 1 : -1)))];
  return target === undefined ? state : moveTo(state, target);
}

/** After the filter changes, snap focus onto a visible row if it fell off. */
export function refocusVisible(session: Session): void {
  const visible = visibleEntryIndices(session.state.settings, session.filter);
  const first = visible[0];
  if (first === undefined || visible.includes(session.state.focusedIndex)) return;
  session.state = moveTo(session.state, first);
}

export function screenOf(session: Session): SettingsScreen {
  const { global, project } = session.layers;
  return {
    files: { local: project?.file ?? null, global: global.file },
    editing: session.save.kind,
    entries: session.state.settings,
    focusedIndex: session.state.focusedIndex,
    filter: session.filter,
    searching: session.searching,
    status: session.status ?? fileProblem(session.layers),
  };
}

/** Rebuild rows from disk and restore focus to `focusKey`. */
export function reloadRows(session: Session, focusKey: string): void {
  const state = createEditorState(loadEntries(session.layers));
  const index = state.settings.findIndex((entry) => entry.spec.key === focusKey);
  session.state = index < 0 ? state : moveTo(state, index);
}

/** The focused row when this editor may write it. Otherwise the status says why, and it gives undefined. */
function writableFocus(session: Session, readOnly: string): EditorSetting | undefined {
  const entry = session.state.settings[session.state.focusedIndex];
  if (entry === undefined) return undefined;
  if (entry.spec.type.kind === "signer") {
    session.status = SIGNER_FIXED;
    return undefined;
  }
  const refusal = entry.spec.write === undefined ? `${entry.spec.key} ${readOnly}` : localRefusal(session, entry.spec);
  if (refusal === undefined) return entry;
  session.status = refusal;
  return undefined;
}

/** Clear the focused setting from this editor's file: a local value gives way to the global one,
 *  a global value to the default. */
export async function resetFocused(session: Session): Promise<void> {
  const entry = writableFocus(session, "is read-only");
  if (entry === undefined) return;
  const target = editTarget(session);
  const cleared = target.scope.kind === "project" ? "local value cleared, the global value applies" : "global value cleared, the default applies";
  await applyWrite(session, entry.spec.key, () => clearRegisteredSetting(target, entry.spec.key), `${entry.spec.key}: ${cleared}${shadowNote(session)}`);
}

/** What a global write to the focused row leaves in force: a local value still wins in this project. */
function shadowNote(session: Session): string {
  const row = session.state.settings[session.state.focusedIndex];
  return session.save.kind === "global" && row?.source.kind === "project" ? ". The local value still applies here: orch settings --local, then ctrl+d, clears it" : "";
}

/** Run one write, show `status` or the write's error, and re-read the files with focus on `key`. */
export async function applyWrite(session: Session, key: string, write: () => void, status: string): Promise<void> {
  try {
    await session.layers.save(write);
    session.status = status;
  } catch (error: unknown) {
    session.status = errorMessage(error);
  }
  reloadRows(session, key);
}

/** Run one prompt change, show `status` or its refusal, and re-read the rows. */
export async function applyPrompts(session: Session, change: PromptChange, status: (listed: ResultOf<"prompt-entries">) => string): Promise<void> {
  try {
    session.status = status(await session.layers.prompts(change));
  } catch (error: unknown) {
    session.status = errorMessage(error);
  }
  reloadRows(session, APPEND_SYSTEM_KEY);
}

/** Flip whether an agent may write the focused setting, in the file the allow list comes from,
 *  or say why that is refused. */
export async function toggleAgentWritable(session: Session): Promise<void> {
  const entry = writableFocus(session, "is read-only; nobody writes it");
  if (entry === undefined) return;
  const key = entry.spec.key;
  const refusal = guardSettingRefusal(key);
  if (refusal !== null) {
    session.status = refusal;
    return;
  }
  const holder = editTarget(session);
  const keys = entry.agentWritable ? disallowAgentSetting(holder.current(), key) : allowAgentSetting(holder.current(), key);
  const where = `(${layerLabel(holder)} ${holder.file})`;
  await applyWrite(session, key, () => writeRegisteredSetting(holder, WRITABLE_SETTINGS_KEY, keys), entry.agentWritable ? `${key}: the human alone writes it ${where}` : `${key}: an agent may write it ${where}`);
}

/** Close the edit with the value unchanged; `status` says why, when there is a reason to show. */
export function cancelEdit(session: Session, editing: EditingState, status?: string): void {
  if (status !== undefined) session.status = status;
  session.state = asBrowsing(editorReducer(editing, { type: "cancel" }));
}

/** Write a committed edit's values to this editor's file, say which file took them, and re-read the files. */
export async function writeCommitted(session: Session, committed: BrowsingState, key: string): Promise<void> {
  const target = editTarget(session);
  const write = (): void => { for (const pending of committed.pendingWrites) writeRegisteredSetting(target, pending.key, pending.value); };
  await applyWrite(session, key, write, `${key} saved to ${layerLabel(target)} ${target.file}${shadowNote(session)}`);
}
