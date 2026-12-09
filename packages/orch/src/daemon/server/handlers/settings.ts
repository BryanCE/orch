// orchd reads and writes settings for every client, here or on a linked host. A client sends the
// text it read and the text it made; orchd takes the keys that changed, rules on them, and applies
// them to the file as it is now. A write names a host: this orchd forwards it there, ruled on here.
import * as path from "node:path";
import { fileSettingsManager, projectSettingsManager } from "../../../settings/manager.ts";
import { addPromptEntry, clearPromptEntries, promptEntries, promptEntry, removePromptEntry, writeAppendSystemPromptFrom, APPEND_SYSTEM_KEY } from "../../../settings/append-system.ts";
import { installSkills, describeSkillPlacement } from "../../../setup/skills.ts";
import { projectFilePath } from "../../../settings/project.ts";
import { applySettingsRepairs } from "../../../settings/write.ts";
import { editedKeys, settingsEdits } from "../../../settings/edits.ts";
import { agentMayWriteSetting, agentSettingRefusal } from "../../../policy/agent-settings.ts";
import { agentProjectDirectory } from "../project-settings.ts";
import { syncHarnessFiles } from "./harness.ts";
import type { SettingsManager } from "../../../types/services.ts";
import type { Governance, ParamsOf, ResultOf } from "../../client/protocol.ts";
import type { RpcRequestContext } from "../../../types/daemon.ts";
import type { DaemonState } from "../state.ts";

/** A linked host's settings are the human's to read and write, from their own terminal. */
function requireOperatorForHost(params: Governance, host: string): void {
  if (params.actorIsOperator !== true) throw new Error(`only the human reads or writes ${host}'s settings: run orch settings --host ${host} in your own terminal.`);
}

/** A write forwarded from a linked host names no further host. */
export function refuseChained(context: RpcRequestContext, host: string): void {
  if (context.peer !== undefined) throw new Error(`a linked host's orchd cannot ask this one to reach ${host}`);
}

/** Whether the install file loads, so a project file's path can be read from it. */
function readable(install: SettingsManager): boolean {
  try {
    install.current();
    return true;
  } catch {
    return false;
  }
}

/** The project manager for `directory`, or null where that directory holds the install file. */
function projectManager(install: SettingsManager, directory: string): SettingsManager | null {
  return projectFilePath(directory, install) === null ? null : projectSettingsManager(directory, install);
}

export async function readSettings(state: DaemonState, params: ParamsOf<"settings-read">, context: RpcRequestContext): Promise<ResultOf<"settings-read">> {
  if (params.host !== null) {
    refuseChained(context, params.host);
    requireOperatorForHost(params, params.host);
    const answer = await state.hosts.link(params.host).call("settings-read", { host: null, project: params.project });
    return { ...answer, host: params.host };
  }
  const install = fileSettingsManager(state.directory);
  // A malformed install file names no project file: the client meets that file's error itself,
  // in the editor's repair screen or in the refusal a read gives.
  const project = params.project === null || !readable(install) ? null : projectManager(install, params.project);
  return {
    host: null,
    install: { file: install.file, text: install.text() },
    project: project === null || params.project === null ? null : { directory: params.project, file: project.file, text: project.text() },
  };
}

/** Refuse an agent a key it may not write, or the global file while it works in a project. */
function ruleOnAgent(state: DaemonState, params: Governance & { readonly project: string | null }, keys: readonly string[]): void {
  const actor = params.actor ?? null;
  const directory = actor === null ? null : agentProjectDirectory(state.directory, actor);
  const settings = state.services.settingsFor(directory ?? params.project).settings;
  for (const key of keys) if (!agentMayWriteSetting(settings, key)) throw new Error(agentSettingRefusal(settings, key));
  const inProject = directory !== null && projectFilePath(directory, fileSettingsManager(state.directory)) !== null;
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
    refuseChained(context, params.host);
    requireOperatorForHost(params, params.host);
    return { ...await state.hosts.link(params.host).call("skills-install", { host: null, store: params.store, link: params.link }), host: params.host };
  }
  return { host: null, placed: installSkills({ store: params.store, link: params.link }).map(describeSkillPlacement) };
}

export async function changePromptEntriesOn(state: DaemonState, params: ParamsOf<"prompt-entries">, context: RpcRequestContext): Promise<ResultOf<"prompt-entries">> {
  if (params.host !== null) {
    refuseChained(context, params.host);
    requireOperatorForHost(params, params.host);
    return { ...await state.hosts.link(params.host).call("prompt-entries", { host: null, project: params.project, change: params.change }), host: params.host };
  }
  const install = fileSettingsManager(state.directory);
  const target = params.project === null ? install : projectManager(install, params.project);
  if (target === null) throw new Error(`${params.project ?? ""} is the directory that holds ${install.file}, so it has no local file. Drop --local.`);
  const change = params.change;
  if (change.kind !== "list") ruleOnWrite(state, params, context, [APPEND_SYSTEM_KEY]);
  let listed;
  switch (change.kind) {
    case "list": listed = promptEntries(target); break;
    case "add": {
      const entry = promptEntry(change.entry);
      if (entry === null) throw new Error("add needs the text of an entry");
      listed = addPromptEntry(target, entry); break;
    }
    case "remove": listed = removePromptEntry(target, change.position); break;
    case "clear": listed = clearPromptEntries(target); break;
    case "set": writeAppendSystemPromptFrom(target, change.value, change.base ?? path.dirname(target.file)); listed = promptEntries(target); break;
  }
  if (change.kind !== "list") syncHarnessFiles(state);
  return { host: null, file: { kind: listed.file.kind, path: listed.file.path }, entries: [...listed.entries] };
}

export async function writeSettings(state: DaemonState, params: ParamsOf<"settings-write">, context: RpcRequestContext): Promise<ResultOf<"settings-write">> {
  if (params.host !== null) {
    refuseChained(context, params.host);
    requireOperatorForHost(params, params.host);
    const answer = await state.hosts.link(params.host).call("settings-write", { host: null, project: params.project, base: params.base, next: params.next });
    return { ...answer, host: params.host };
  }
  const install = fileSettingsManager(state.directory);
  const target = params.project === null ? install : projectManager(install, params.project);
  if (target === null) throw new Error(`${params.project ?? ""} is the directory that holds ${install.file}, so it has no local file. Drop --local.`);
  const edits = settingsEdits(target.file, params.base, params.next);
  ruleOnWrite(state, params, context, editedKeys(edits));
  applySettingsRepairs(target, edits);
  const { written } = syncHarnessFiles(state);
  return { host: null, file: target.file, text: target.text() ?? "", rewrote: written };
}
