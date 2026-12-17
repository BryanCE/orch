import { existsSync, mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { errnoCode, errorMessage, isRecord, packageRoot, reinstallCommand, toolDir } from "../util.ts";
import { declaredRuntime } from "../settings/read.ts";

import { codexNotifyArgv, codexNotifyShimPath, editCodexNotifyConfig } from "./codex-notify.ts";
import { detectCodexState, extractCodexResult, readCodexSessionView, type CodexResultExtractionInput } from "../../extensions/codex/events.ts";
import { buildHeadlessArgv, buildInteractiveArgv, launchCompaction, shimRole, type AgentState } from "../shared/harness.ts";
import { HARNESS_SESSION_ENV } from "../shared/session-env.ts";
import { resumeBy } from "./resume-argv.ts";
import { compactionArgs, contextArgv } from "../policy/workers.ts";
import type { ContextSwitches } from "../types/policy.ts";
import type { AdapterCommand, AgentAdapter, Extensions, Prerequisite, SessionViewInput, ShimInstallOpts, SpawnOpts, StateDetectionInput, MessageRequest, ModelCatalogue } from "../types/adapter.ts";
import type { SessionView } from "../protocol/shapes/session.ts";
import type { HarnessModel } from "../protocol/shapes/spawn.ts";
import type { CheckResult, FixDescriptor } from "../types/doctor.ts";
import type { Logger, OrchDir } from "../types/core.ts";
import type { OrchSettings } from "../types/settings.ts";
import type { Machine } from "../machine.ts";

const CODEX_ACP_INSTALL = "bun add -g @agentclientprotocol/codex-acp";

/** codex's config key for the token count at which a session compacts. */
const CODEX_COMPACT_KEY = "model_auto_compact_token_limit";
/** Codex's flags that keep the skill list out of a worker. Codex has no switch that turns off every MCP server. */
const CODEX_CONTEXT_SWITCHES: ContextSwitches = { mcp: [], skills: ["-c", "skills.include_instructions=false"], lead: [] };

/** codex's config folder; `CODEX_HOME` moves it. */
function codexHome(getenv: Machine["getenv"]): string {
  return toolDir(getenv, "CODEX_HOME", ".codex");
}

/** codex caches its model catalogue as `{ models: [{ slug, display_name }] }`; that
 *  shape is codex's and lives only here. */
function codexCachedModels(getenv: Machine["getenv"]): { slug?: unknown; display_name?: unknown }[] {
  try {
    const parsed: unknown = JSON.parse(readFileSync(join(codexHome(getenv), "models_cache.json"), "utf8"));
    return isRecord(parsed) && Array.isArray(parsed.models) ? parsed.models.filter(isRecord) : [];
  } catch {
    return [];
  }
}

/**
 * Wire the orch notify shim into `~/.codex/config.toml`'s top-level `notify`
 * key (D2a fallback). A cleaner per-spawn `-c notify=[...]` override exists on
 * current Codex CLI versions (`-c key=value` overlays ConfigToml) and needs no
 * global-config write at all, but wiring it requires changing every codex
 * spawn command (`interactiveArgv`/`headlessCmd`), which is out of scope here;
 * this fallback covers `orch setup` and any codex session not launched
 * through orch's own argv. Never overwrites a foreign value (law #5).
 */
function installCodexNotifyShim(orchDir: OrchDir, settings: OrchSettings, logger: Logger, root: string, getenv: Machine["getenv"]): void {
  const shim = codexNotifyShimPath(root);
  // The DECLARED runtime, never the first one that happens to be on PATH — PATH order
  // is exactly how an install silently ends up running under something it never chose.
  const runtime = declaredRuntime(settings);
  const argv = codexNotifyArgv(shim, runtime, { orchDir }, getenv);
  const codexDir = codexHome(getenv);
  const configPath = join(codexDir, "config.toml");

  let raw = "";
  if (existsSync(configPath)) {
    try {
      raw = readFileSync(configPath, "utf8");
    } catch (error: unknown) {
      logger.warn("codex.notify-config-read-failed", { path: configPath, error: errorMessage(error) });
      process.stdout.write(`  warning: could not read ${configPath}; Codex notify not changed (${errorMessage(error)})\n`);
      return;
    }
  }

  const edit = editCodexNotifyConfig(raw, argv);
  if (edit.status === "ambiguous") {
    logger.warn("codex.notify-config-ambiguous", { path: configPath });
    process.stdout.write(`  warning: could not read the top-level notify key in ${configPath}; Codex notify not changed\n`);
    return;
  }
  if (edit.status === "foreign") {
    logger.warn("codex.notify-foreign", { path: configPath, value: edit.foreignValue });
    process.stdout.write(
      `  warning: ${configPath} already has a non-orch notify program (${edit.foreignValue}); leaving it - `
      + "codex notify presence is disabled (headless session-tail parsing still works)\n",
    );
    return;
  }
  if (edit.status === "unchanged") {
    process.stdout.write(`Codex notify: already configured (${runtime}) in ${configPath}\n`);
    return;
  }
  mkdirSync(codexDir, { recursive: true });
  writeFileSync(configPath, edit.text);
  process.stdout.write(`Codex notify: ${edit.status === "inserted" ? "added" : "updated"} (${runtime}) in ${configPath}\n`);
  if (!existsSync(shim)) {
    logger.warn("codex.shim-missing", { path: shim });
    process.stdout.write(`  warning: ${shim} is missing from the install; fix: ${reinstallCommand()}\n`);
  }
}

/** Codex CLI adapter using notify completion events and resume-based messages. */
export class CodexAdapter implements AgentAdapter {
  readonly id = "codex" as const;
  readonly install: Prerequisite = { docsUrl: "https://github.com/openai/codex", signIn: "codex login" };
  readonly preferredForm = null;
  readonly skillsDir = null;

  /** Codex exports its session pid, which doubles as its session marker. */
  readonly sessionEnvMarker = HARNESS_SESSION_ENV.codex.marker;
  readonly sessionPidEnv = HARNESS_SESSION_ENV.codex.sessionPid;

  readonly thinking = null;
  readonly workerLaunch = null;
  readonly modelControl = null;
  readonly lifecycleControl = null;
  readonly sessionView = { readSessionView: (input: SessionViewInput): SessionView | undefined => this.readSessionView(input) };
  readonly workspaceTrust = null;
  readonly shim = shimRole(this);
  readonly settingsFile = null;
  readonly defaultModel = null;
  readonly models = { listModels: (_catalogue: ModelCatalogue, getenv: Machine["getenv"]): readonly HarnessModel[] => this.listModels(getenv) };
  readonly modelWarm = null;
  /** Codex takes the point as a config override; a running session cannot change its model. */
  readonly compaction = launchCompaction((tokens) => ({ env: {}, args: ["-c", `${CODEX_COMPACT_KEY}=${tokens}`] }), []);
  /** Codex's notify command reports each turn's end; nothing else runs in the session. */
  readonly extensions: Extensions = [{ id: "notify", bridge: null, hooks: null, supported: null }];
  readonly version = null;
  readonly acp = {
    argv: (_opts: SpawnOpts): readonly string[] => ["codex-acp"],
    env: (_opts: SpawnOpts): Readonly<Record<string, string>> => ({}),
    sharesSessions: false,
    install: { install: { linux: CODEX_ACP_INSTALL, darwin: CODEX_ACP_INSTALL, windows: CODEX_ACP_INSTALL }, needs: ["bun"] },
  };
  readonly server = null;
  readonly resume = resumeBy(this, "resume");
  readonly commandGate = false;
  readonly readOnly = null;

  /** Marker consumed by callers that render heuristic states with a dagger. */
  readonly stateFallback = true;

  interactiveArgv(opts: SpawnOpts): readonly string[] {
    return [...buildInteractiveArgv("codex", opts), ...compactionArgs(this, opts), ...contextArgv(CODEX_CONTEXT_SWITCHES, opts)];
  }

  /** Run Codex's documented JSON event stream in a detached process. */
  headlessCmd(prompt: string, opts: SpawnOpts): string[] {
    return buildHeadlessArgv("codex", ["exec", "--json", ...compactionArgs(this, opts), ...contextArgv(CODEX_CONTEXT_SWITCHES, opts)], opts, prompt);
  }

  detectState(input: StateDetectionInput): AgentState {
    return detectCodexState(input);
  }

  /** Resume a headless session; callers may set CODEX_INTERACTIVE=1 for a pane continuation. */
  message(request: MessageRequest): AdapterCommand {
    const sessionId = request.opts?.env?.CODEX_SESSION_ID ?? request.key;
    const interactive = request.opts?.env?.CODEX_INTERACTIVE === "1";
    return {
      argv: interactive
        ? ["codex", "resume", sessionId, request.text]
        : ["codex", "exec", "resume", sessionId, request.text],
    };
  }

  /** Read codex's own cached catalogue; codex names models by bare slug, never provider/id. */
  listModels(getenv: Machine["getenv"]): readonly HarnessModel[] {
    return codexCachedModels(getenv).flatMap((model) => typeof model.slug === "string" && model.slug
      ? [{ spec: model.slug, ...(typeof model.display_name === "string" ? { label: model.display_name } : {}) }]
      : []);
  }

  extractResult(input: CodexResultExtractionInput): string | undefined {
    return extractCodexResult(input);
  }

  readSessionView(input: SessionViewInput): SessionView | undefined {
    return readCodexSessionView(input.sessionPath);
  }

  /** Repairing codex's notify wiring IS reinstalling it — installShim is idempotent. */
  private reinstallFix(orchDir: OrchDir, settings: OrchSettings, logger: Logger, getenv: Machine["getenv"]): FixDescriptor {
    return { description: "register orch's codex notify shim", apply: () => { this.installShim(orchDir, settings, logger, getenv); } };
  }

  /** Verify the top-level notify artifact written by installShim. */
  // fallow-ignore-next-line unused-class-member -- reached through shimRole(this).
  diagnoseShim(orchDir: OrchDir, settings: OrchSettings, logger: Logger, getenv: Machine["getenv"]): CheckResult {
    const configPath = join(codexHome(getenv), "config.toml");
    const shim = codexNotifyShimPath(packageRoot());
    if (!existsSync(shim)) return { id: "codex-notify", label: "Codex notify shim", status: "warn", detail: `${shim} is missing from the install; fix: ${reinstallCommand()}` };
    let raw: string;
    try { raw = readFileSync(configPath, "utf8"); }
    catch (error: unknown) {
      if (errnoCode(error) === "ENOENT") return { id: "codex-notify", label: "Codex notify shim", status: "warn", detail: `missing ${configPath}`, fix: this.reinstallFix(orchDir, settings, logger, getenv) };
      return { id: "codex-notify", label: "Codex notify shim", status: "warn", detail: `could not read ${configPath}` };
    }
    const line = raw.split(/\r?\n/).find((entry) => /^\s*notify\s*=/.test(entry));
    if (!line) return { id: "codex-notify", label: "Codex notify shim", status: "warn", detail: `missing notify in ${configPath}`, fix: this.reinstallFix(orchDir, settings, logger, getenv) };
    if (!line.includes("codex-notify")) return { id: "codex-notify", label: "Codex notify shim", status: "warn", detail: `foreign notify in ${configPath}; orch notify is disabled` };
    return { id: "codex-notify", label: "Codex notify shim", status: "ok", detail: `Codex notify shim is current (${shim})` };
  }

  /** Register the orch notify shim as codex's completion writer (D2/D2a). */
  installShim(orchDir: OrchDir, settings: OrchSettings, logger: Logger, getenv: Machine["getenv"], _opts?: ShimInstallOpts): void {
    installCodexNotifyShim(orchDir, settings, logger, packageRoot(), getenv);
  }
}

/** Shared Codex adapter instance for command wiring. */
export const codexAdapter = new CodexAdapter();
