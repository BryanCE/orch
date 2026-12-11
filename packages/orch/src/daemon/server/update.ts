// orch's releases: which one the human's channel points at, and installing it. orchd does both;
// the CLI only asks. Only the operator installs: an agent never replaces the orch that governs it.
import { spawn } from "node:child_process";
import { z } from "zod";
import { compareVersions } from "../../shared/versions.ts";
import type { ParamsOf, ResultOf } from "../../protocol/methods.ts";
import type { UpdateChannel, UpdateSettings } from "../../types/settings.ts";
import type { PackageManifest } from "../../util.ts";

/** The registry's answer: only the dist-tags are read. */
const PACKUMENT = z.object({ "dist-tags": z.record(z.string(), z.string()) });

/** One HTTP GET, as `fetch` does it. Tests hand in their own. */
export type Fetcher = (url: string, init: { readonly headers: Record<string, string>; readonly signal: AbortSignal }) => Promise<{ readonly ok: boolean; readonly status: number; json(): Promise<unknown> }>;

/** Installs `spec` (`name@version`) and resolves once it is installed; rejects with why not. */
export type Installer = (spec: string) => Promise<void>;

export type UpdateCheck = ResultOf<"update-check">;

/** What the channel points at now, against the installed orch. */
export async function checkRelease(settings: UpdateSettings, installed: PackageManifest, fetcher: Fetcher): Promise<UpdateCheck> {
  const url = `${settings.registry_url.replace(/\/+$/, "")}/${encodeURIComponent(installed.name)}`;
  let response: Awaited<ReturnType<Fetcher>>;
  try {
    response = await fetcher(url, { headers: { accept: "application/vnd.npm.install-v1+json" }, signal: AbortSignal.timeout(settings.fetch_timeout_ms) });
  } catch (error) {
    throw new Error(`could not reach ${settings.registry_url} to check for a newer orch: ${error instanceof Error ? error.message : String(error)}`);
  }
  if (!response.ok) throw new Error(`${settings.registry_url} answered ${response.status} for ${installed.name}: it is not published there, or the registry is down`);
  const parsed = PACKUMENT.safeParse(await response.json());
  if (!parsed.success) throw new Error(`${settings.registry_url} sent no dist-tags for ${installed.name}`);
  const latest = newest(CHANNEL_TAGS[settings.channel].flatMap((tag) => parsed.data["dist-tags"][tag] ?? []));
  if (latest === null) throw new Error(`${installed.name} has no ${settings.channel} release yet${settings.channel === "stable" ? ": set update.channel to beta to follow the betas" : ""}`);
  return { name: installed.name, installed: installed.version, latest, channel: settings.channel, newer: compareVersions(latest, installed.version) > 0 };
}

/** The npm dist-tags each channel reads. Beta reads the stable tag too, so a stable release newer
 *  than the newest beta reaches it: beta never trails stable. */
const CHANNEL_TAGS: Record<UpdateChannel, readonly string[]> = { stable: ["latest"], beta: ["beta", "latest"] };

function newest(versions: readonly string[]): string | null {
  return versions.reduce<string | null>((best, version) => best === null || compareVersions(version, best) > 0 ? version : best, null);
}

/** The installer `install_command` names: it runs with `name@version` appended, and fails with
 *  the tail of what it printed. */
export function commandInstaller(settings: UpdateSettings): Installer {
  const [program, ...args] = settings.install_command;
  if (program === undefined) throw new Error("update.install_command is empty");
  return (spec) => new Promise((resolve, reject) => {
    const child = spawn(program, [...args, spec], { stdio: ["ignore", "pipe", "pipe"], timeout: settings.install_timeout_ms });
    let output = "";
    const collect = (chunk: Buffer): void => { output = (output + chunk.toString()).slice(-4000); };
    child.stdout.on("data", collect);
    child.stderr.on("data", collect);
    child.on("error", (error) => { reject(new Error(`could not run ${program}: ${error.message}`)); });
    child.on("close", (code, signal) => {
      if (code === 0) return resolve();
      const why = signal === null ? `exited ${code}` : `was stopped by ${signal}, after update.install_timeout_ms`;
      reject(new Error(`${settings.install_command.join(" ")} ${spec} ${why}:\n${output.trim()}`));
    });
  });
}

export interface UpdateDeps {
  readonly settings: UpdateSettings;
  readonly installed: PackageManifest;
  readonly fetcher: Fetcher;
  readonly install: Installer;
  /** Hand orchd over to the code just installed. */
  readonly restart: () => void;
}

/** Install the release the human confirmed, then restart orchd on it. The operator only; a
 *  release the channel no longer points at is refused, so what installs is what the human saw. */
export async function updateOrch(deps: UpdateDeps, params: ParamsOf<"update">): Promise<ResultOf<"update">> {
  if (params.actorIsOperator !== true) throw new Error("only the human updates orch: run orch update in your own terminal.");
  const release = await checkRelease(deps.settings, deps.installed, deps.fetcher);
  if (!release.newer) return { installed: release.installed, updated: false };
  if (release.latest !== params.version) {
    throw new Error(`the ${release.channel} release is now ${release.latest}, not ${params.version}: run orch update again.`);
  }
  await deps.install(`${release.name}@${release.latest}`);
  deps.restart();
  return { installed: release.latest, updated: true };
}
