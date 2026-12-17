import type { ProjectSettings } from "../../../settings/project.ts";
import type { OrchDir } from "../../../types/core.ts";

import { settingsDefects } from "../../../settings/defects.ts";
import { settingsPath } from "../../../settings/schema.ts";
import { errorMessage } from "../../../util.ts";
import { getBackend } from "../../../backends/registry.ts";
import { resolveAdapter } from "../../../adapters/registry.ts";
import { OPERATOR_HARNESS_ID } from "../../../identity/operator.ts";
import { binaryStatus, checkBins, checkBindingAnswers, checkServerAnswers, checkSingleInstall, orchInstalls } from "./bins.ts";
import { describeBackendEnvironments, checkBackendVersions } from "./backends.ts";
import { checkDeadAgents, checkMalformedPresenceRecords, checkUnscopedTasks } from "./presence.ts";
import { checkDeclaredVsReality } from "./declared-vs-reality.ts";
import { checkUnrunnableTasks } from "./unrunnable-tasks.ts";
import { checkExtensionStaleness } from "./extensions.ts";
import { checkSkillLinks } from "./skills.ts";
import { checkHelpDocs } from "./help-docs.ts";
import { checkProvenanceDepth } from "./provenance-depth.ts";
import { checkUnclaimedAgents } from "./unclaimed-agents.ts";
import { checkGrantSigning } from "./grant-signing.ts";
import { checkOrchRelease } from "./release.ts";
import type { Fetcher } from "../update.ts";
import { checkHarnessModels } from "./models.ts";
import { checkCommandLocks, checkProjectSettings, checkSettingsFile, checkOrchDirLocation, checkSpawnLimits, checkWorktreeGitignore, checkWorktreeProvider } from "./settings-file.ts";
import { checkStore } from "./store.ts";
import { checkNotifications, checkNotifiers, checkNotifySinks } from "./notify.ts";
import { checkDaemonLock, checkDaemonPresence, checkDaemonRegistration, checkDaemonSocket, checkDaemonStaleness, checkOsExecutors } from "./daemon.ts";
import { checkRuntime } from "./runtime.ts";
import { loadPresence } from "../../../presence/store.ts";
import { agentView } from "../../../store/agent-view.ts";
import type { Logger } from "../../../types/core.ts";
import type { PipesProvider } from "../../../types/pipes.ts";
import type { DaemonServices } from "../../../types/services.ts";

import type { AdapterId } from "../../../types/adapter.ts";
import type { OrchSettings } from "../../../types/settings.ts";
import type { CheckResult } from "../../../types/doctor.ts";
import type { Here } from "../../../protocol/shapes/host.ts";
import type { Machine } from "../../../machine.ts";

async function isolated(id: string, label: string, check: () => Promise<CheckResult> | CheckResult): Promise<CheckResult> {
  try {
    return await check();
  } catch (error: unknown) {
    return { id, label, status: "fail", detail: errorMessage(error) };
  }
}

async function settingsDependent(orchDir: OrchDir, settings: OrchSettings | null, id: string, label: string, check: (settings: OrchSettings | null) => Promise<CheckResult> | CheckResult): Promise<CheckResult> {
  const defects = settingsDefects(settingsPath(orchDir));
  if (defects.length > 0) {
    return { id, label, status: "skip", detail: `settings.json has ${defects.length} unreadable key(s); fix: orch settings` };
  }
  return isolated(id, label, () => check(settings));
}

/** Validate every distinct live adapter/backend composition independently. */
async function checkLiveFleetPairs(here: Here, orchDir: OrchDir, settings: OrchSettings, logger: Logger, getenv: Machine["getenv"]): Promise<CheckResult[]> {
  const pairs = new Map<string, { readonly adapterId: string; readonly backendId: string }>();
  for (const entry of loadPresence(here, orchDir).values()) {
    if (entry.liveness !== "alive") continue;
    const view = agentView(orchDir, entry.key);
    const adapter = view?.harnessId;
    // An operator shell is an agent with no adapter behind it; there is no shim to check.
    if (adapter === OPERATOR_HARNESS_ID) continue;
    const backend = view?.environment.plexer;
    if (adapter && backend) pairs.set(`${adapter}\u0000${backend}`, { adapterId: adapter, backendId: backend });
  }
  return Promise.all([...pairs.values()].map(async ({ adapterId, backendId }) => {
    const id = `fleet-pair-${adapterId}-${backendId}`;
    try {
      const adapter = resolveAdapter(adapterId);
      const backend = getBackend(backendId);
      if (!backend) return { id, label: `${adapterId} + ${backendId} live pair`, status: "fail", detail: `unknown backend ${JSON.stringify(backendId)}` };
      const diagnosis = adapter.shim ? await adapter.shim.diagnoseShim(orchDir, settings, logger, getenv) : { id: `shim-${adapterId}`, label: `${adapterId} integration`, status: "skip" as const, detail: `${adapterId} declares no integration shim` };
      return { ...diagnosis, id, label: `${adapterId} + ${backendId} live pair`, detail: `${adapterId}/${backendId}: ${diagnosis.detail}` };
    } catch (error: unknown) {
      return { id, label: `${adapterId} + ${backendId} live pair`, status: "fail" as const, detail: errorMessage(error) };
    }
  }));
}

/** What orchd runs doctor with: its own services, and the transport its server answers on. */
export interface DoctorContext extends Pick<DaemonServices, "machine" | "orchDir" | "logger" | "models" | "settingsFor" | "host"> {
  /** The project directory doctor checks the project file of: the asking CLI's. */
  readonly project: string;
  readonly socket: string | null;
  /** Starts each installed ACP binding to ask who it is. */
  readonly pipes: PipesProvider;
  /** Asks the registry which orch release is out. */
  readonly fetcher: Fetcher;
}

/** The settings doctor derives its provider checks from: the ones orchd holds. An absent file reads
 *  as none, and so does a malformed one orchd never loaded: checkSettingsFile reports it, and doctor
 *  never refuses to run for want of configuration. */
interface DoctorSettings {
  readonly settings: OrchSettings | null;
  /** The asking CLI's project file over the global file's, for the checks project overrides apply to. */
  readonly projectFile: ProjectSettings | null;
  readonly enabledAdapters: AdapterId[];
  readonly enabledBackends: string[];
  readonly configuredBackend: string | null;
}

const NO_DOCTOR_SETTINGS: DoctorSettings = { settings: null, projectFile: null, enabledAdapters: [], enabledBackends: [], configuredBackend: null };

function readDoctorSettings(services: Pick<DoctorContext, "settingsFor" | "project">): DoctorSettings {
  let settings: OrchSettings;
  try {
    settings = services.settingsFor(null).settings;
  } catch {
    return NO_DOCTOR_SETTINGS;
  }
  return {
    settings,
    projectFile: services.settingsFor(services.project),
    enabledAdapters: settings.enabled.adapters,
    enabledBackends: settings.enabled.backends,
    configuredBackend: settings.defaults.backend ?? null,
  };
}

export async function runDoctor(here: Here, services: DoctorContext): Promise<CheckResult[]> {
  const { orchDir, logger } = services;
  const { settings, projectFile, enabledAdapters, enabledBackends, configuredBackend } = readDoctorSettings(services);
  const bins = binaryStatus(enabledAdapters, services.machine.getenv);
  const merged = projectFile?.settings ?? settings;
  const providerChecks = enabledAdapters.map((id) => [
    isolated(`bin-${id}`, `${id} binary`, () => bins[id]
      ? { id: `bin-${id}`, label: `${id} binary`, status: "ok", detail: `${id} is on PATH` }
      : { id: `bin-${id}`, label: `${id} binary`, status: "fail", detail: `${id} is not on PATH` }),
    isolated(`shim-${id}`, `${id} integration`, async () => {
      const adapter = resolveAdapter(id);
      return adapter.shim && settings
        ? await adapter.shim.diagnoseShim(orchDir, settings, logger, services.machine.getenv)
        : { id: `shim-${id}`, label: `${id} integration`, status: "skip", detail: `${id} declares no integration shim` };
    }),
    isolated(`models-${id}`, `${id} models`, () => checkHarnessModels(settings, id, services.models, services.machine.getenv)),
  ]).flat();
  const bindingChecks = settings
    ? await checkBindingAnswers(enabledAdapters.map((id) => resolveAdapter(id)), { pipes: services.pipes, timeoutMs: settings.timeouts.acp_probe_ms, environ: services.machine.environ }, services.machine.getenv)
    : [];
  const serverChecks = settings ? await checkServerAnswers(enabledAdapters.map((id) => resolveAdapter(id)), { pipes: services.pipes, settings: () => settings, logger, environ: services.machine.environ }) : [];
  let livePairs: CheckResult[];
  try {
    livePairs = settings ? await checkLiveFleetPairs(here, orchDir, settings, logger, services.machine.getenv) : [];
  } catch {
    // Pair discovery is supplemental; a broken presence root must not prevent
    // the independent doctor checks from running and reporting their own result.
    livePairs = [];
  }
  return Promise.all([
    isolated("bins", "Required binaries", () => checkBins(bins, enabledAdapters)),
    isolated("orch-install", "One orch install", () => checkSingleInstall(orchInstalls(services.machine.getenv))),
    ...providerChecks,
    ...bindingChecks.map((check) => Promise.resolve(check)),
    ...serverChecks.map((check) => Promise.resolve(check)),
    ...livePairs.map((pair) => Promise.resolve(pair)),
    isolated("backend-environments", "Backend environments", () => describeBackendEnvironments(services.machine.getenv, enabledBackends, configuredBackend)),
    isolated("backend-versions", "Backend versions", () => checkBackendVersions(services.machine.getenv)),
    isolated("declared-vs-reality", "Declared vs reality", () => checkDeclaredVsReality(here, orchDir)),
    isolated("malformed-presence", "Malformed presence records", () => checkMalformedPresenceRecords(orchDir)),
    isolated("dead-agents", "Dead agent rows", () => checkDeadAgents(here, orchDir, services.machine.now)),
    isolated("store", "Store", () => checkStore(orchDir)),
    isolated("unscoped-tasks", "Unscoped queue tasks", () => checkUnscopedTasks(orchDir, services.machine.now)),
    isolated("unrunnable-tasks", "Unrunnable queue tasks", () => checkUnrunnableTasks(orchDir, services.machine.now)),
    isolated("extension-staleness", "Extension staleness", () => checkExtensionStaleness(here, orchDir)),
    isolated("help-docs", "Help docs", checkHelpDocs),
    isolated("settings", "Settings validity", () => checkSettingsFile(orchDir, services.machine.now)),
    isolated("project-settings", "Project settings", () => checkProjectSettings(projectFile)),
    isolated("runtime", "Declared runtime", () => settings
      ? checkRuntime(settings, services.machine.getenv)
      : { id: "runtime", label: "Declared runtime", status: "skip", detail: "settings unavailable" }),
    settingsDependent(orchDir, settings, "skill-links", "Skill links", (current) => checkSkillLinks(current, services.machine.getenv)),
    settingsDependent(orchDir, settings, "spawn-limits", "Spawn limits", (current) => checkSpawnLimits(current)),
    settingsDependent(orchDir, settings, "provenance-depth", "Provenance depth", (current) => checkProvenanceDepth(orchDir, current)),
    settingsDependent(orchDir, settings, "unclaimed-agents", "Unclaimed agents", (current) => checkUnclaimedAgents(orchDir, current, services.machine.now())),
    settingsDependent(orchDir, merged, "command-locks", "Command locks", (current) => checkCommandLocks(current, (id) => resolveAdapter(id).commandGate)),
    settingsDependent(orchDir, settings, "grant-signing", "Grant signing", (current) => checkGrantSigning(orchDir, current?.grants ?? null, services.machine.getenv, services.machine.environ)),
    settingsDependent(orchDir, settings, "orch-release", "orch release", (current) => checkOrchRelease(current?.update ?? null, services.fetcher)),
    isolated("notifications", "Desktop notifications", () => checkNotifications(bins, services.machine.getenv)),
    settingsDependent(orchDir, settings, "notify-sinks", "Notification sinks", (current) => checkNotifySinks(current, bins, services.machine.getenv)),
    isolated("notifiers", "Notifiers", () => checkNotifiers(orchDir, settings, services.machine.getenv, services.host.wsl, logger)),
    isolated("orchdir-location", "ORCH_DIR location", () => checkOrchDirLocation(orchDir, services.host.wsl)),
    isolated("orchd-registration", "orchd registration", () => checkDaemonRegistration(services.machine.getenv)),
    isolated("orchd", "orchd presence", () => checkDaemonPresence(orchDir, services.machine.getenv)),
    isolated("orchd-staleness", "orchd code", () => checkDaemonStaleness(orchDir)),
    isolated("orchd-lock", "orchd lock", () => checkDaemonLock(orchDir)),
    isolated("orchd-socket", "orchd socket", () => checkDaemonSocket(services.socket)),
    isolated("os-executors", "OS-side executors", () => checkOsExecutors(services.machine.getenv)),
    settingsDependent(orchDir, merged, "worktree-gitignore", "Worktree gitignore", (current) => checkWorktreeGitignore(current, services.project, services.machine.getenv)),
    settingsDependent(orchDir, settings, "worktree-provider", "Worktree provider", (current) => checkWorktreeProvider(current, services.machine.getenv)),
  ]);
}

export function applyFixes(results: CheckResult[]): { applied: string[] } {
  const applied: string[] = [];
  for (const result of results) {
    if (!result.fix) continue;
    result.fix.apply();
    applied.push(result.fix.description);
  }
  return { applied };
}

/** Apply every safe fix, then each fix the last round uncovered: a repaired settings.json turns on
 *  the checks that need it. Stops at a round with no check it has not already fixed. */
export async function applyFixesUntilSettled(initial: CheckResult[], rerun: () => Promise<CheckResult[]>): Promise<{ results: CheckResult[]; applied: string[] }> {
  let results = initial;
  const fixed = new Set<string>();
  const applied: string[] = [];
  for (;;) {
    const fresh = results.filter((result) => result.fix && !result.fix.destructive && !fixed.has(result.id));
    if (!fresh.length) return { results, applied };
    for (const result of fresh) fixed.add(result.id);
    applied.push(...applyFixes(fresh).applied);
    results = await rerun();
  }
}

/** Redeploy the stale integration shim of the harnesses a command actually touches.
 *  Cheap when current (a live symlink resolves with two stats), so spawn and reload
 *  run it first — a freshly updated orch must never launch agents on the last
 *  version's bridge. `harnesses` is required and never widened to "every enabled
 *  adapter": reloading one harness's agent has no business rewriting another harness's hooks. */
export async function refreshStaleShims(orchDir: OrchDir, logger: Logger, harnesses: readonly string[], settings: OrchSettings | null, getenv: Machine["getenv"]): Promise<string[]> {
  const refreshed: string[] = [];
  const enabled = settings?.enabled.adapters ?? [];
  for (const id of enabled.filter((adapter) => harnesses.includes(adapter))) {
    try {
      const adapter = resolveAdapter(id);
      if (!adapter.shim) continue;
      if (!settings) continue;
      const diagnosis = await adapter.shim.diagnoseShim(orchDir, settings, logger, getenv);
      if (diagnosis.status === "ok" || diagnosis.status === "skip") continue;
      if (!diagnosis.fix) continue;
      // An undeclared `destructive` means a safe fix; only a declared one is left for the operator.
      if (diagnosis.fix.destructive) continue;
      diagnosis.fix.apply();
      refreshed.push(id);
    } catch (error: unknown) {
      // A broken shim diagnosis warns; it never blocks the command that asked.
      logger.warn("doctor.shim-refresh-failed", { adapter: id, error: errorMessage(error) });
      process.stdout.write(`warning: ${id} integration refresh failed: ${errorMessage(error)}\n`);
    }
  }
  return refreshed;
}
