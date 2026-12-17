import * as path from "node:path";
import { OMP_TOOLS } from "../../extensions/omp/vocabulary.ts";
import { isRecord } from "../util.ts";
import { bridgeModelArgv, diagnoseExtensionLink, installExtensionLink, PiBridgeAdapter, settingsDefaultModel, toolPolicyArgv } from "./pi.ts";
import { HARNESS_SESSION_ENV } from "../shared/session-env.ts";
import { homeDir } from "../shared/home.ts";
import { everywhere } from "../shared/prerequisites.ts";
import type { AgentAdapter, ModelCatalogue, Prerequisite, ShimInstallOpts, SpawnOpts } from "../types/adapter.ts";
import type { HarnessModel } from "../protocol/shapes/spawn.ts";
import type { CheckResult } from "../types/doctor.ts";
import type { ExtensionName, Logger, OrchDir } from "../types/core.ts";
import type { OrchSettings } from "../types/settings.ts";
import type { ContextSwitches } from "../types/policy.ts";
import { contextArgv } from "../policy/workers.ts";
import type { Machine } from "../machine.ts";

// orch's omp (oh-my-pi) integration. omp is its OWN harness: its own binary, its
// own config root, its own extension bundle (extensions/omp/), and its own settle
// event. It shares orch's presence and session helpers with pi.
//
// Nothing here reads a pi path or runs a pi binary, and pi.ts names nothing of
// omp's. A machine with omp and no pi installed runs this whole file.

/** omp's own config root, and the directory under it orch links its bundle into. */
/** omp's config root, read at call time so a redirected HOME is honoured. */
function ompAgentDir(getenv: Machine["getenv"]): string {
  return path.join(homeDir(getenv), ".omp", "agent");
}
/** omp's shipped bundle, built from extensions/omp/. */
const OMP_EXTENSION: ExtensionName = "omp-bridge";

/** One row of `omp models --json`. */
function modelRow(entry: unknown): HarnessModel[] {
  if (!isRecord(entry) || typeof entry.provider !== "string" || typeof entry.id !== "string") return [];
  if (!entry.provider || !entry.id) return [];
  return [{
    spec: `${entry.provider}/${entry.id}`,
    ...(typeof entry.name === "string" && entry.name ? { label: entry.name } : {}),
  }];
}

/** Ask omp itself what it can run; its registry is a private SQLite database, so its CLI is
 *  the only supported reader. */
const OMP_MODELS_ARGV = ["models", "--json"] as const;

/** Map `omp models --json` onto orch's provider/id vocabulary; that shape lives only here. */
function parseOmpModelsOutput(stdout: string): readonly HarnessModel[] {
  let payload: unknown;
  try {
    payload = JSON.parse(stdout);
  } catch {
    return [];
  }
  if (!isRecord(payload) || !Array.isArray(payload.models)) return [];
  return payload.models.flatMap(modelRow);
}

/** omp's tool-gating tokens for one worker. omp's `--no-tools` drops built-in tools
 *  and keeps extension tools; it has no `--no-builtin-tools`. */
function ompToolArgv(opts: SpawnOpts): string[] {
  return toolPolicyArgv("--no-tools", opts.workers, opts.tools);
}

/** omp's flags that keep skills out of a worker. omp has no switch that turns off every MCP server. */
const OMP_CONTEXT_SWITCHES: ContextSwitches = { mcp: [], skills: ["--no-skills"], lead: [] };

/** Adapter for omp (@oh-my-pi/pi-coding-agent), driven through orch's omp-bridge extension. */
class OmpAdapter extends PiBridgeAdapter implements AgentAdapter {
  protected readonly resumeFlag = "--resume";
  readonly id = "omp" as const;
  readonly readOnly = { tools: OMP_TOOLS };
  readonly install: Prerequisite = { install: everywhere("bun add -g @oh-my-pi/pi-coding-agent"), needs: ["bun"], signIn: "omp setup" };
  readonly preferredForm = null;
  readonly skillsDir = null;

  /** omp exports its session id into subprocesses; it is both marker and identity. */
  readonly sessionEnvMarker = HARNESS_SESSION_ENV.omp.marker;
  readonly sessionIdEnv = HARNESS_SESSION_ENV.omp.sessionId;

  readonly thinking = null;
  readonly workspaceTrust = null;
  readonly shim = {
    installShim: (orchDir: OrchDir, _settings: OrchSettings, _logger: Logger, getenv: Machine["getenv"], opts?: ShimInstallOpts): void => this.installShim(orchDir, getenv, opts),
    diagnoseShim: (orchDir: OrchDir, _settings: OrchSettings, _logger: Logger, getenv: Machine["getenv"]): CheckResult => this.diagnoseShim(orchDir, getenv),
  };
  readonly defaultModel = { defaultModelString: (getenv: Machine["getenv"]): string | undefined => this.defaultModelString(getenv) };
  readonly models = { listModels: (catalogue: ModelCatalogue): readonly HarnessModel[] => parseOmpModelsOutput(catalogue.read("omp", OMP_MODELS_ARGV)) };
  readonly modelWarm = { warmModels: (catalogue: ModelCatalogue): Promise<void> => catalogue.warm("omp", OMP_MODELS_ARGV) };
  readonly compaction = null;

  /** Start omp directly in an interactive backend session. */
  interactiveArgv(opts: SpawnOpts): readonly string[] {
    return ["omp", ...bridgeModelArgv(opts)];
  }

  /** Start omp as an orch worker under the policy's tools and context. */
  restrictedInteractiveArgv(opts: SpawnOpts): readonly string[] {
    return ["omp", ...ompToolArgv(opts), ...contextArgv(OMP_CONTEXT_SWITCHES, opts), ...bridgeModelArgv(opts)];
  }

  /** omp's single binary serves headless runs too — no launcher wrapper. */
  headlessCmd(prompt: string, opts: SpawnOpts): string[] {
    return ["omp", ...bridgeModelArgv(opts), prompt];
  }

  /** Start omp headless under the same worker policy as an interactive omp worker. */
  restrictedHeadlessCmd(prompt: string, opts: SpawnOpts): string[] {
    return ["omp", ...ompToolArgv(opts), ...contextArgv(OMP_CONTEXT_SWITCHES, opts), ...bridgeModelArgv(opts), prompt];
  }

  /** Verify the extension link and bundle written by installShim. */
  diagnoseShim(_orchDir: OrchDir, getenv: Machine["getenv"]): CheckResult {
    return diagnoseExtensionLink(this.id, path.join(ompAgentDir(getenv), "extensions"), OMP_EXTENSION);
  }

  /** Read omp's persisted default model from ~/.omp/agent/settings.json. */
  defaultModelString(getenv: Machine["getenv"]): string | undefined {
    return settingsDefaultModel(ompAgentDir(getenv));
  }

  /** Link the prebuilt omp-bridge bundle into omp's extension directory. */
  installShim(_orchDir: OrchDir, getenv: Machine["getenv"], opts?: ShimInstallOpts): void {
    installExtensionLink(this.id, path.join(ompAgentDir(getenv), "extensions"), OMP_EXTENSION, opts);
  }
}

/** Shared omp adapter instance for command wiring. */
export const ompAdapter = new OmpAdapter();
