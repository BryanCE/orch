// What `orch setup` does to this machine: probe and install prerequisites, install each harness's
// integration, wire orch's bins onto PATH. orchd runs it; the CLI asks, prompts, and prints the lines.
import type { OrchDir } from "../../types/core.ts";
import { runCommand } from "../../command.ts";
import * as files from "node:fs";
import * as path from "node:path";
import { getBackend, getBackendOffering } from "../../backends/registry.ts";
import { resolveAdapter } from "../../adapters/registry.ts";
import { bindingPrerequisites, installCommand, PREREQUISITES } from "../../shared/prerequisites.ts";
import { hostOs, isNixOs } from "../../host.ts";
import { homeDir } from "../../shared/home.ts";
import { binaryStatus, checkBindingPrerequisites } from "./doctor/bins.ts";
import { shebangRuntime, writeShebangRuntime } from "./doctor/runtime.ts";
import { ORCH_DING_BIN } from "../../notify/ding.ts";
import { ARROW, binaryOnPath, binaryPath, errorMessage, linkOrCopy, orchRootAbove, packageRoot } from "../../util.ts";
import type { Logger } from "../../types/core.ts";
import type { OrchRuntime } from "../../runtime.ts";
import type { AdapterId, AgentAdapter, Prerequisite } from "../../types/adapter.ts";
import type { OrchSettings } from "../../types/settings.ts";
import type { BackendId } from "../../types/backend.ts";
import type { ShimBoundaryPlan } from "../../types/command.ts";
import type { ParamsOf, ResultOf } from "../../protocol/methods.ts";
import type { DaemonServices } from "../../types/services.ts";
import type { Machine } from "../../machine.ts";

/** One line of setup output, for the CLI to print. */
type Say = (line: string) => void;

/** A step's output, collected for its answer. */
function collector(): { lines: string[]; say: Say } {
  const lines: string[] = [];
  return { lines, say: (line) => { lines.push(line); } };
}


/** The shell an install command is written for: PowerShell on Windows, sh elsewhere. */
function installShell(cmd: string): [string, string[]] {
  return hostOs() === "windows"
    ? ["powershell.exe", ["-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", cmd]]
    : ["sh", ["-c", cmd]];
}

/** Install one prerequisite. A failure names the command to run by hand. */
async function runInstall(logger: Logger, bin: string, cmd: string, say: Say): Promise<void> {
  const [shell, args] = installShell(cmd);
  say(`  Installing ${bin}...`);
  try {
    await runCommand(shell, args, { maxBuffer: Number.POSITIVE_INFINITY });
  } catch {
    logger.warn("setup.install-failed", { bin, command: cmd });
    say(`  ${bin} install failed - run manually: ${cmd}`);
  }
}

function copyBin(src: string, dest: string): "copy" {
  files.cpSync(src, dest, { recursive: true });
  return "copy";
}

/** Point `dest` at `src`, replacing any existing entry (symlink, or a full copy under --copy). */
function linkBin(src: string, dest: string, copy: boolean, say: Say): void {
  files.mkdirSync(path.dirname(dest), { recursive: true });
  files.rmSync(dest, { recursive: true, force: true });
  const wired = copy ? copyBin(src, dest) : linkOrCopy(src, dest);
  say(`  ${dest} ${wired === "copy" ? "(copy)" : ARROW + " " + src}`);
}

interface MissingPrerequisite { bin: string; cmd: string }
interface ManualPrerequisite { id: string; url: string }

interface PrerequisiteProbe {
  readonly missing: MissingPrerequisite[];
  readonly manual: ManualPrerequisite[];
}

/** Format a provider's presence and include its binary path when known. */
function presenceLine(found: boolean, id: string, binPath: string): string {
  return `  ${found ? "ok      " : "MISSING "}${id}${binPath ? `  (${binPath})` : ""}`;
}

/** Queue missing dependencies before the provider that needs them. */
function queueNeeds(entry: Prerequisite | undefined, missing: MissingPrerequisite[], getenv: Machine["getenv"]): void {
  for (const need of entry?.needs ?? []) {
    if (binaryOnPath(need, getenv)) continue;
    const needCmd = installCommand(PREREQUISITES[need], isNixOs(), hostOs());
    if (needCmd && !missing.some((candidate) => candidate.bin === need)) missing.push({ bin: need, cmd: needCmd });
  }
}

/** Collect install commands and manual instructions for missing prerequisites. */
function createInstallQueue(getenv: Machine["getenv"]): PrerequisiteProbe & { readonly queue: (id: string, entry: Prerequisite | undefined) => void } {
  const missing: MissingPrerequisite[] = [];
  const manual: ManualPrerequisite[] = [];
  /** Queue one missing prerequisite or record how to install it manually. */
  const queue = (id: string, entry: Prerequisite | undefined): void => {
    const cmd = installCommand(entry, isNixOs(), hostOs());
    if (cmd) {
      queueNeeds(entry, missing, getenv);
      if (!missing.some((candidate) => candidate.bin === id)) missing.push({ bin: id, cmd });
    } else if (entry?.docsUrl) {
      manual.push({ id, url: entry.docsUrl });
    } else {
      manual.push({ id, url: "(no installer known - install manually)" });
    }
  };
  return { missing, manual, queue };
}

type InstallQueue = ReturnType<typeof createInstallQueue>;

/** Report selected adapters and their bindings, queuing missing binaries. */
function probeAdapters(selected: readonly AgentAdapter[], bins: ReturnType<typeof binaryStatus>, say: Say, queue: InstallQueue["queue"], getenv: Machine["getenv"]): void {
  for (const { id, install } of selected) {
    const binPath = bins[id] ? binaryPath(id, getenv) ?? "" : "";
    say(presenceLine(Boolean(binPath), id, binPath));
    if (!bins[id]) queue(id, install);
  }
  for (const binding of checkBindingPrerequisites(selected, getenv)) {
    say(`  ${binding.status === "ok" ? "ok      " : "MISSING "}${binding.detail}`);
  }
  for (const { command, acp } of bindingPrerequisites(selected)) {
    if (!binaryOnPath(command, getenv)) queue(command, acp.install);
  }
}

/** Report selected backends and queue those that are unavailable. */
function probeBackends(backends: readonly BackendId[], bins: ReturnType<typeof binaryStatus>, say: Say, queue: InstallQueue["queue"], getenv: Machine["getenv"]): void {
  for (const id of backends) {
    const backend = getBackend(id);
    if (backend === undefined) throw new Error(`backend ${id} is selected but not registered`);
    const available = backend.isAvailable(getenv);
    const binPath = available && bins[id] ? binaryPath(id, getenv) ?? "" : "";
    say(presenceLine(available, id, binPath));
    if (!available) queue(id, backend.install);
  }
}

/** Probe each selected provider's prerequisite binaries, reporting each, and queue what is missing.
 *  Prerequisites are scoped to the selected providers only. Each selected provider id is probed
 *  under the id-is-binary invariant; install-only dependencies are resolved from the provider's
 *  declared needs and are never probed as an unconditional requirement. */
function probePrerequisites(adapters: readonly AdapterId[], backends: readonly BackendId[], say: Say, getenv: Machine["getenv"]): PrerequisiteProbe {
  const bins = binaryStatus([...adapters, ...backends], getenv);
  const selected = adapters.map((id) => resolveAdapter(id));
  const installs = createInstallQueue(getenv);
  probeAdapters(selected, bins, say, installs.queue, getenv);
  probeBackends(backends, bins, say, installs.queue, getenv);
  return { missing: installs.missing, manual: installs.manual };
}

/** `setup-prerequisites`: what is here, and what is missing with the command that installs it. */
export function setupPrerequisites(params: ParamsOf<"setup-prerequisites">, getenv: Machine["getenv"]): ResultOf<"setup-prerequisites"> {
  const { lines, say } = collector();
  const { missing, manual } = probePrerequisites(params.adapters, params.backends, say, getenv);
  for (const { id, url } of manual) say(`  install ${id} manually: ${url}`);
  const skillDirs = new Set<string>();
  for (const id of params.adapters) {
    const { skillsDir } = resolveAdapter(id);
    if (skillsDir !== null) skillDirs.add(skillsDir);
  }
  return { lines, missing, skillDirs: [...skillDirs] };
}

/** `setup-install`: install the named missing prerequisites, in the probe's order, so a
 *  provider's `needs` (a runtime before the harness that needs it) land first. */
export async function setupInstall(logger: Logger, params: ParamsOf<"setup-install">, getenv: (name: string) => string | undefined): Promise<ResultOf<"setup-install">> {
  const { lines, say } = collector();
  // The probe's own report was the `setup-prerequisites` answer; only what is missing counts here.
  const { missing } = probePrerequisites(params.adapters, params.backends, collector().say, getenv);
  for (const { bin, cmd } of missing.filter((candidate) => params.bins.includes(candidate.bin))) {
    await runInstall(logger, bin, cmd, say);
    // fresh installs land in ~/.bun/bin or ~/.local/bin before the shell rc picks them up
    process.env.PATH = [path.join(homeDir(getenv), ".bun", "bin"), path.join(homeDir(getenv), ".local", "bin"), getenv("PATH")].join(path.delimiter);
    const now = binaryPath(bin, getenv);
    say(now ? `  ok      ${bin}  (${now})` : `  ${bin} still not on PATH - open a new shell and re-run orch setup`);
  }
  return { lines };
}

export function planShimInstall(adapter: AgentAdapter): ShimBoundaryPlan {
  if (adapter.shim) return { outcome: "invoke", role: adapter.shim };
  return {
    outcome: "answer",
    reason: "no-environment-role",
    exitCode: 0,
    text: `${adapter.id}: no environment integration role - agents will lack presence reporting`,
  };
}

/** Install every selected adapter's integration through its own provider port (L4 Builder —
 * no identity branch). Returns the gaps: an adapter expected to install a shim but unable to. */
async function installAdapterShims(orchDir: OrchDir, settings: OrchSettings, logger: Logger, adapters: readonly AdapterId[], copy: boolean, say: Say, getenv: Machine["getenv"]): Promise<string[]> {
  // Every selected adapter, every run — installShim is idempotent and additive, and
  // an adapter skipped for being already-selected keeps whatever stale artifact the
  // last build left. An adapter with no installShim is a loud, recorded gap (D10):
  // its integration is expected but unbuildable, never silently skipped.
  const gaps: string[] = [];
  for (const id of adapters) {
    const adapter = resolveAdapter(id);
    const plan = planShimInstall(adapter);
    if (plan.outcome === "invoke") {
      try {
        await plan.role.installShim(orchDir, settings, logger, getenv, { copy });
      } catch (error: unknown) {
        const gap = `${id}: integration install failed - ${errorMessage(error)}`;
        logger.warn("setup.shim-install-failed", { adapter: id, error: errorMessage(error) });
        say(`  WARNING ${gap}`);
        gaps.push(gap);
      }
    } else {
      logger.warn("setup.shim-unavailable", { adapter: id, reason: plan.reason });
      say(`  ANSWER ${plan.text}`);
      gaps.push(plan.text);
    }
  }
  return gaps;
}

/** Point the installed entrypoint at the runtime just recorded. Without this a
 *  deno or bun install ends setup with a failing runtime check and a fix to run
 *  by hand, because the build that produced the entrypoint predates the choice. */
function alignEntrypointToRuntime(runtime: OrchRuntime, say: Say, getenv: Machine["getenv"]): void {
  const entrypoint = binaryPath("orch", getenv);
  if (!entrypoint) return;
  let target = entrypoint;
  try {
    target = files.realpathSync(entrypoint);
  } catch {
    // A dangling link is doctor's to report; leave it alone rather than write through it.
    return;
  }
  if (shebangRuntime(target) === runtime) return;
  try {
    writeShebangRuntime(target, runtime);
  } catch (error: unknown) {
    say(`  could not point ${target} at ${runtime}: ${errorMessage(error)}. Re-run setup as the owner of that file, or choose runtime node.`);
    return;
  }
  say(`  entrypoint ${target} now runs under ${runtime}`);
}

function realTarget(file: string): string | null {
  try {
    return files.realpathSync(file);
  } catch {
    return null;
  }
}

interface BinOnPath { readonly name: string; readonly resolved: string; readonly packageBin: string }

/** Repoint a bin already on PATH. Leave it when it is this package's, or another tool's. */
function repointBin(bin: BinOnPath, pkgRoot: string, copy: boolean, say: Say): void {
  const target = realTarget(bin.resolved);
  const owner = target === null ? null : orchRootAbove(target);
  if (owner === pkgRoot) {
    say(`  ok      ${bin.name}  (${bin.resolved})`);
    return;
  }
  if (target !== null && owner === null) {
    say(`  skipped ${bin.name}: ${bin.resolved} is not orch's; put ${path.dirname(bin.packageBin)} ahead of it on PATH`);
    return;
  }
  try {
    linkBin(bin.packageBin, bin.resolved, copy, say);
  } catch (error: unknown) {
    say(`  could not replace stale ${bin.name} at ${bin.resolved}: ${errorMessage(error)}`);
    return;
  }
  say(`  replaced stale bin ${bin.name}  (${bin.resolved})`);
}

/** Wire the `orch`/`orch-ding` bins onto PATH (repo-clone case; `bun add -g` already links bins). */
export function wireBinaries(pkgRoot: string, copy: boolean, say: Say, getenv: Machine["getenv"]): void {
  say("bins:");
  const binDir = path.join(homeDir(getenv), ".local", "bin");
  for (const [name, rel] of [
    ["orch", path.join("dist", "bin", "orch.js")],
    [ORCH_DING_BIN, path.join("dist", "bin", `${ORCH_DING_BIN}.js`)],
  ] as const) {
    const resolved = binaryPath(name, getenv);
    const packageBin = path.join(pkgRoot, rel);
    if (resolved) repointBin({ name, resolved, packageBin }, pkgRoot, copy, say);
    else linkBin(packageBin, path.join(binDir, name), copy, say);
  }
}

/** Validate each selected (installed) adapter through its own provider port. */
async function diagnoseAdapters(orchDir: OrchDir, settings: OrchSettings, logger: Logger, adapters: readonly AdapterId[], say: Say, getenv: Machine["getenv"]): Promise<void> {
  for (const id of adapters) {
    const adapter = resolveAdapter(id);
    if (!adapter.shim) continue;
    const result = await adapter.shim.diagnoseShim(orchDir, settings, logger, getenv);
    say(`  ${result.status.toUpperCase()} ${result.label}: ${result.detail}`);
  }
}

/**
 * Why a headless smoke round-trip cannot run here, or null when it can.
 *
 * The smoke launches the DEFAULT ADAPTER's binary, so a missing harness is as
 * disqualifying as a missing backend — setup used to report a harness MISSING
 * and then try to spawn it anyway, turning a known-absent prerequisite into a
 * spawn failure that read like a broken install.
 */
function smokeBlocker(settings: OrchSettings, getenv: Machine["getenv"]): string | null {
  try {
    if (!getBackendOffering("none")?.isAvailable(getenv)) return "headless backend is unavailable here";
  } catch {
    return "headless backend is unavailable here";
  }
  const adapter = settings.defaults.adapter;
  if (!adapter) return "no default harness is recorded";
  if (!binaryOnPath(adapter, getenv)) return `${adapter} is not on PATH`;
  return null;
}

/** `setup-integrate`: each harness's integration, orch's bins, the entrypoint's runtime, then
 *  each integration's own diagnosis. Reads settings.json as setup just recorded it. */
export async function setupIntegrate(services: Pick<DaemonServices, "orchDir" | "settings" | "settingsFor" | "logger">, params: ParamsOf<"setup-integrate">, getenv: Machine["getenv"]): Promise<ResultOf<"setup-integrate">> {
  const { lines, say } = collector();
  if (services.settings.reload() === null) throw new Error(`setup recorded no settings in ${services.settings.file}`);
  const settings = services.settingsFor(null).settings;
  const gaps = await installAdapterShims(services.orchDir, settings, services.logger, params.adapters, params.copy, say, getenv);
  wireBinaries(packageRoot(), params.copy, say, getenv);
  alignEntrypointToRuntime(params.runtime, say, getenv);
  await diagnoseAdapters(services.orchDir, settings, services.logger, params.adapters, say, getenv);
  return { lines, gaps, smokeBlocker: smokeBlocker(settings, getenv) };
}
