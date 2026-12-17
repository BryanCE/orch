// orchd reads and writes settings for every client, here or on a linked host. A client sends the
// text it read and the text it made; orchd takes the keys that changed, rules on them, and applies
// them to the file as it is now. A write names a host: this orchd forwards it there, ruled on here.
import * as path from "node:path";
import { addPromptEntry, clearPromptEntries, promptEntries, promptEntry, removePromptEntry, writeAppendSystemPromptFrom, APPEND_SYSTEM_KEY } from "../../../settings/append-system.ts";
import { installSkills, describeSkillPlacement } from "../../../setup/skills.ts";
import { applySettingsRepairs } from "../../../settings/write.ts";
import { editedKeys, settingsEdits } from "../../../settings/edits.ts";
import { agentMayWriteSetting, agentSettingRefusal } from "../../../policy/agent-settings.ts";
import { agentProjectDirectory } from "../project-settings.ts";
import { syncHarnessFiles } from "./harness.ts";
import { forwardTo } from "./chained.ts";
import type { SettingsManager } from "../../../types/services.ts";
import type { ParamsOf, ResultOf, RpcMethod } from "../../../protocol/methods.ts";
import type { Governance } from "../../../protocol/shapes/caller.ts";
import type { RpcRequestContext } from "../../../types/daemon.ts";
import type { DaemonState } from "../state.ts";

/** A linked host's settings are the human's to read and write, from their own terminal: method's
 *  answer from host's orchd, marked with that host. */
async function forwardForOperator<M extends RpcMethod>(state: DaemonState, context: RpcRequestContext, params: Governance, host: string, method: M, forwarded: ParamsOf<M>): Promise<ResultOf<M> & { host: string }> {
  if (params.actorIsOperator !== true) throw new Error(`only the human reads or writes ${host}'s settings: run orch settings --host ${host} in your own terminal.`);
  return { ...await forwardTo(state, context, host, method, forwarded), host };
}

/** Whether the global file loads, so a project file's path can be read from it. */
function readable(global: SettingsManager): boolean {
  try {
    global.current();
    return true;
  } catch {
    return false;
  }
}

/** The manager an edit goes through: the global file's for no project, else `project`'s file. */
function editTarget(state: DaemonState, project: string | null): SettingsManager {
  const handler = state.services.settingsHandler;
  if (project === null) return handler.editGlobal();
  const target = handler.editProject(project);
  if (target === null) throw new Error(`${project} is the directory that holds ${state.services.settings.file}, so it has no local file. Drop --local.`);
  return target;
}

export async function readSettings(state: DaemonState, params: ParamsOf<"settings-read">, context: RpcRequestContext): Promise<ResultOf<"settings-read">> {
  if (params.host !== undefined) {
    return forwardForOperator(state, context, params, params.host, "settings-read", params.project === undefined ? {} : { project: params.project });
  }
  const handler = state.services.settingsHandler;
  const global = handler.editGlobal();
  // A malformed global file names no project file: the client meets that file's error itself,
  // in the editor's repair screen or in the refusal a read gives.
  const project = params.project === undefined || !readable(global) ? null : handler.editProject(params.project);
  return {
    host: null,
    global: { file: global.file, text: global.text() },
    project: project === null || params.project === undefined ? null : { directory: params.project, file: project.file, text: project.text() },
  };
}

/** Refuse an agent a key it may not write, or the global file while it works in a project. */
function ruleOnAgent(state: DaemonState, params: Governance & { readonly project: string | null }, keys: readonly string[]): void {
  const actor = params.actor ?? null;
  const directory = actor === null ? null : agentProjectDirectory(state.directory, actor);
  const project = state.services.settingsFor(directory ?? params.project);
  const settings = project.settings;
  for (const key of keys) if (!agentMayWriteSetting(settings, key)) throw new Error(agentSettingRefusal(settings, key));
  const inProject = directory !== null && project.file !== null;
  if (params.project === null && inProject) {
    const key = keys[0] ?? "<key>";
    throw new Error(`Without --local, orch settings writes the global file every project inherits, and that file is the user's. An agent writes its own project's file: orch settings ${key} <value> --local. Or ask the user to run: orch settings ${key} <value>`);
  }
}

/** Who may make this write: the human here, a linked host's orchd that ruled on it there, or an
 *  agent within what `agents.writable_settings` allows. */
function ruleOnWrite(state: DaemonState, params: Governance & { readonly project: string | null }, context: RpcRequestContext, keys: readonly string[]): void {
  if (context.peer !== undefined) {
    const guarded = keys.filter((key) => key.startsWith("grants.") || key === "grants");
    if (guarded.length > 0) throw new Error(`${guarded.join(", ")} changes how this host approves grants, which takes its signer's signature here: run orch settings on this host itself.`);
    return;
  }
  if (params.actorIsOperator === true) return;
  ruleOnAgent(state, params, keys);
}

export async function installSkillsOn(state: DaemonState, params: ParamsOf<"skills-install">, context: RpcRequestContext): Promise<ResultOf<"skills-install">> {
  if (params.host !== null) {
    return forwardForOperator(state, context, params, params.host, "skills-install", { host: null, store: params.store, link: params.link });
  }
  return { host: null, placed: installSkills({ store: params.store, link: params.link }, state.services.machine.getenv).map(describeSkillPlacement) };
}

export async function changePromptEntriesOn(state: DaemonState, params: ParamsOf<"prompt-entries">, context: RpcRequestContext): Promise<ResultOf<"prompt-entries">> {
  if (params.host !== null) {
    return forwardForOperator(state, context, params, params.host, "prompt-entries", { host: null, project: params.project, change: params.change });
  }
  const target = editTarget(state, params.project);
  const change = params.change;
  if (change.kind !== "list") ruleOnWrite(state, params, context, [APPEND_SYSTEM_KEY]);
  let listed;
  switch (change.kind) {
    case "list": listed = promptEntries(target, state.services.machine.getenv); break;
    case "add": {
      const entry = promptEntry(change.entry);
      if (entry === null) throw new Error("add needs the text of an entry");
      listed = addPromptEntry(target, entry, state.services.machine.getenv); break;
    }
    case "remove": listed = removePromptEntry(target, change.position, state.services.machine.getenv); break;
    case "clear": listed = clearPromptEntries(target, state.services.machine.getenv); break;
    case "set": writeAppendSystemPromptFrom(target, change.value, change.base ?? path.dirname(target.file), state.services.machine.getenv); listed = promptEntries(target, state.services.machine.getenv); break;
  }
  if (change.kind !== "list") syncHarnessFiles(state);
  return { host: null, file: { kind: listed.file.kind, path: listed.file.path }, entries: [...listed.entries] };
}

export async function writeSettings(state: DaemonState, params: ParamsOf<"settings-write">, context: RpcRequestContext): Promise<ResultOf<"settings-write">> {
  if (params.host !== null) {
    return forwardForOperator(state, context, params, params.host, "settings-write", { host: null, project: params.project, base: params.base, next: params.next });
  }
  const target = editTarget(state, params.project);
  const edits = settingsEdits(target.file, params.base, params.next);
  ruleOnWrite(state, params, context, editedKeys(edits));
  applySettingsRepairs(target, edits);
  const { written } = syncHarnessFiles(state);
  return { host: null, file: target.file, text: target.text() ?? "", rewrote: written };
}
