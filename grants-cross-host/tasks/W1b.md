# W1b: src/commands/settings.ts on a SettingsSession, in four parts

One agent types these in order, in `packages/orch/src/commands/settings.ts`. The imports, `currentSettings(session)` and `rawSetting(install, ...keys)` are already done. Each part lists functions in file order; every one is a full replacement as described. They replace W1 T3 and the settings.ts half of W2 T8: where they differ, these win.

Shapes in place: `SettingsSession` (src/commands/settings-session.ts: `host`, `install`, `local`, `shown`, `save(write)`); protocol (src/daemon/client/protocol.ts) `harness-catalogues {harnesses, host}`, `catalogue-refresh {host}`, `notifier-probe {host}`, `skills-install {host, store, link} -> {host, placed: string[]}`, `prompt-entries {host, project, change: PromptChange} -> {host, file: {kind, path}, entries: string[]}`, `PromptChange` exported from protocol.ts. `setupProbes(services, host)` in src/commands/machine.ts takes the host (W2 T10). `SettingsLayers` (src/settings/shell/state.ts) has `save(write)` and `prompts(change)` (W2 T9).

## T3a Writes of one key, allow and defaults
- New after `currentSettings`: `/** Run one write against the session's files and have orchd write them, or exit with the refusal. */ async function save(session: SettingsSession, write: () => void): Promise<void> { try { await session.save(write); } catch (error: unknown) { die(errorMessage(error)); } }`
- New: `/** Where a write landed, for its message: the host, when it is not this machine. */ function onHost(session: SettingsSession): string { return session.host === null ? "" : ` on ${session.host}`; }`
- New above `settingsEditorMode`: `/** The args without a --host flag and its value: --host picks whose file the editor opens. */ function withoutHost(args: readonly string[]): string[]` dropping each `--host <value>` pair and each `--host=<value>` word. `settingsEditorMode` tests `withoutHost(args)` where it tested `args`, after its TTY check.
- Delete `refuseAgentWrite`, the local `projectDirectoryOf`, and `localManagerOf`.
- `projectFileOf(session: SettingsSession): ProjectSettings`: `const local = session.local; if (local?.scope.kind === "project") return managedProjectSettings(local, local.scope); return installOnlySettings(session.install);`
- `requiredLocalManager(session: SettingsSession): SettingsManager`: `if (session.local === null) die("This directory holds the global file, so it has no local file. Drop --local."); return session.local;` (no try).
- `settingsTarget(session: SettingsSession, spec: SettingSpec, local: boolean)`: `if (!local) return session.install;` then the global-only refusal as now, then `return requiredLocalManager(session);`
- `allowTarget(invocation: Invocation): string`: not async; delete the `await refuseAgentWrite(...)` line.
- `writeAgentWritable(session: SettingsSession, keys: readonly string[]): Promise<void>`: `await save(session, () => writeRegisteredSetting(session.install, WRITABLE_SETTINGS_KEY, keys));` then the same print.
- `settingsAllow(session, invocation)`: `const key = allowTarget(invocation); await writeAgentWritable(session, allowAgentSetting(currentSettings(session), key));` `settingsDisallow` the same with `disallowAgentSetting`.
- `writeScope(session: SettingsSession, key: string, local: boolean)`: not async; returns `{ spec, target, where: `${layerLabel(target)} ${target.file}${onHost(session)}` }` with `spec = writableSpec(key)`, `target = settingsTarget(session, spec, local)`.
- `setSingleSetting(session, key, input, local)`: `const { spec, target, where } = writeScope(session, key, local);` parse as now; `await save(session, () => writeRegisteredSetting(target, key, parsed.value));` then the print.
- `clearSingleSetting(session, key, local)`: `await save(session, () => clearRegisteredSetting(target, key));` then the print.
- `switchDefault(session: SettingsSession, key: "adapter" | "backend", value: string): Promise<void>`: `await save(session, () => { if (key === "adapter") writeRegisteredSetting(session.install, "defaults.adapter", validateSetupFlag(key, value, ADAPTER_IDS)); else writeRegisteredSetting(session.install, "defaults.backend", validateSetupFlag(key, value, BACKEND_IDS)); });` then the print.
Verify: src/commands/settings.ts (errors further down the file are T3b to T3d: report pending)
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T3b Models, skills and notify sinks on the session's host
- `settingsModels(services: Services, session: SettingsSession, { flags }: Invocation)`: `const settings = currentSettings(session);` `--refresh` sends `{ host: session.host }`; `resolveHarnessModels(settings, setupProbes(services, session.host).offers, ...)`; the record becomes `await save(session, () => recordHarnessModels(session.install, settings, chosen));`.
- `writeSkillsSettings(session: SettingsSession, install, storeFlag, link): Promise<{ wanted, roots }>`: `const current = currentSettings(session).skills;` the three writes go in one `await save(session, () => { ... })` against `session.install`.
- `printInstalledSkills(wanted: boolean, roots, placed: readonly string[])`: prints the three settings lines as now, then `for (const line of placed) process.stdout.write(`  ${line}\n`);` when `wanted`. Delete the `installSkills`/`describeSkillPlacement` import.
- `settingsSkills(services: DaemonClient, session: SettingsSession, invocation): Promise<void>`: after `writeSkillsSettings`, `const placed = wanted ? (await writeRpc(services, "skills-install", { host: session.host, store: roots.store, link: roots.link })).placed : [];` then `printInstalledSkills(wanted, roots, placed)`. Import `writeRpc` from ./daemon.ts.
- `printNotifyEntries(session: SettingsSession, json: boolean)`: `currentSettings(session).notify`; the file label is `${session.install.file}${onHost(session)}`.
- `addNotifyEntry(services: Services, session: SettingsSession, invocation)`: `notifier-probe` sends `{ host: session.host }`; both settings reads use `currentSettings(session)`; `writeNotifyEntries(services.settings, merged)` becomes `await save(session, () => writeNotifyEntries(session.install, merged));`; file labels as in `printNotifyEntries`.
- `removeNotifyEntry(session: SettingsSession, invocation): Promise<void>`: same pattern.
- `settingsNotify(services: Services, session: SettingsSession, invocation)` passes both on.
Verify: src/commands/settings.ts (errors in T3c and T3d functions: report pending)
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T3c Prompt entries and the editor through orchd
- New, replacing `changePromptEntries` and `listPromptEntries` (delete both):
  ```ts
  /** Ask orchd to list or change one level's prompt entries: the global file, or with --local this project's. */
  async function promptChange(services: DaemonClient, session: SettingsSession, local: boolean, change: PromptChange): Promise<ResultOf<"prompt-entries">> {
    const scope = local ? requiredLocalManager(session).scope : null;
    return await writeRpc(services, "prompt-entries", { host: session.host, project: scope?.kind === "project" ? scope.directory : null, change });
  }
  ```
  (`PromptChange`, `ResultOf` from ../daemon/client/protocol.ts.)
- `printPromptEntries(listed: ResultOf<"prompt-entries">, layer: string)`: header `prompt entries  ${listed.file.path}${listed.host === null ? "" : ` on ${listed.host}`} (${layer})`; entries from `listed.entries`, numbered as now.
- `settingsPrompt(services: DaemonClient, session: SettingsSession, invocation)`: `const local = invocation.flags.has("--local");` then per subcommand: add `{ kind: "add", entry: readEntry(invocation, positional) }`, remove `{ kind: "remove", position: readEntryNumber(invocation, positional[0]) }` (keep its arity check), clear `{ kind: "clear" }` (keep its arity check), default `{ kind: "list" }` (keep its arity check); each `printPromptEntries(await promptChange(services, session, local, change), local ? "local" : "global")`. Drop append-system imports nothing uses now (`APPEND_SYSTEM_KEY` stays).
- `setSingleSetting(services, session, key, input, local)` and `clearSingleSetting(services, session, key, local)` take `services` first. When `key === APPEND_SYSTEM_KEY`: set sends `promptChange(services, session, local, { kind: "set", value: input, base: session.host === null ? process.cwd() : null })` and prints `${key} = ${listed.file.path}${onHost(session)}`; clear sends `{ kind: "clear" }` and prints `${key} cleared${onHost(session)}`; neither writes the session.
- `launchSettingsEditor(services: Services, session: SettingsSession, mode: SaveMode["kind"])`:
  ```ts
  const saveMode: SaveMode = mode === "local" ? { kind: "local", local: requiredLocalManager(session) } : { kind: "global" };
  const project = saveMode.kind === "local" && saveMode.local.scope.kind === "project" ? saveMode.local.scope.directory : null;
  const layers: SettingsLayers = {
    install: session.install,
    project: session.local,
    signer: session.host === null ? await signerRow(services) : null,
    save: (write) => session.save(write),
    prompts: async (change) => await callDaemon(services, "prompt-entries", { host: session.host, project, change: change.kind === "set" && session.host !== null ? { ...change, base: null } : change }),
  };
  ```
  then `await runSettingsEditor(layers, saveMode, setupProbes(services, session.host).offers);` in the existing try/die. Import `SettingsLayers` from ../settings/shell/state.ts and `callDaemon` from ./daemon.ts.
Verify: src/commands/settings.ts (errors in T3d functions: report pending)
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".

## T3d The table, the verb's entry, thinking
- `switchSettingsDefaults(session: SettingsSession, harness, plexer): Promise<boolean>`: awaits each `switchDefault(session, ...)`.
- `collectSettingsProvenance(session: SettingsSession, settings, project)`: `rawSetting(session.install, ...spec.key.split("."))`.
- `printSettingsFiles(session: SettingsSession, project)`: first line `${SOURCE_LABELS.install}  ${session.install.file}${onHost(session)}`. `printSettingsRows(session, provenance, project)` passes `session` on.
- `settingsRoot(services: DaemonClient, session: SettingsSession, invocation)`: same flow; `clearSingleSetting(services, session, key, local)`, `setSingleSetting(services, session, key, input, local)`; `project = projectFileOf(session)` inside the existing try/die; `if (await switchSettingsDefaults(session, flags.value("--harness"), flags.value("--plexer"))) return;`; `collectSettingsProvenance(session, ...)`, `printSettingsRows(session, ...)`.
- `cmdSettings(services, args)`: its body is only `await runSettingsVerb(services, args);`. Delete `syncHarnessFiles`: orchd rewrites the harness files on every write.
- `runSettingsVerb(services: Services, args: string[])`:
  ```ts
  const mode = settingsEditorMode(args);
  const invocation = parseCommand("settings", args);
  const host = invocation.flags.value("--host") ?? null;
  if (host !== null && (invocation.flags.has("--local") || mode === "local")) die("--local acts on this directory's project file, on this machine. Drop --local: orch settings --host reads and writes that host's global file.");
  let session: SettingsSession;
  try {
    session = await openSettingsSession(services, host, host === null ? projectDirectoryOf(services.settings) : null);
  } catch (error: unknown) {
    die(errorMessage(error));
  }
  if (mode !== null) return launchSettingsEditor(services, session, mode);
  switch (invocation.path[1]) {
    case "models": return settingsModels(services, session, invocation);
    case "thinking": return settingsThinking(session, invocation);
    case "skills": return settingsSkills(services, session, invocation);
    case "notify": return settingsNotify(services, session, invocation);
    case "prompt": return settingsPrompt(services, session, invocation);
    case "allow": return settingsAllow(session, invocation);
    case "disallow": return settingsDisallow(session, invocation);
    default: return settingsRoot(services, session, invocation);
  }
  ```
- `settingsThinking(session: SettingsSession, invocation): Promise<void>`: reads `currentSettings(session)`; each `writeRegisteredSetting(services.settings, ...)` becomes `await save(session, () => writeRegisteredSetting(session.install, ...))`.
- Delete every import left unused.
Verify: src/commands/settings.ts
Do only this. If something does not fit, report it in one line and stop.
Report: one line. "done: <files>, verify clean", "pending: <files>", or "blocked: <exact error>".
