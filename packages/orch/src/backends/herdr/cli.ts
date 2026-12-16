import { z } from "zod";
import { isRecord } from "../../util.ts";
import { extractVersion } from "../../shared/versions.ts";
import { buildCommandFailure, cachedRead, parseCliJson, type CliCacheEntry } from "../shared-cli.ts";
import { DEFAULT_TOOL_RETRY, plexerExecOptions, runTool, toolErrorDetail, toolOutputText } from "../tool-exec.ts";
import { PLEXER_TIMEOUTS } from "../../config.ts";
import { agentListReplySchema, herdrReply, paneListReplySchema, shownPanesReplySchema, tabListReplySchema, type HerdrPane, type HerdrTab } from "./wire.ts";
import type { RetryPolicy } from "../../types/core.ts";
import type { ToolExecOptions } from "../../types/backend.ts";

export type HerdrExecutor = (
  command: string,
  args: string[],
  options?: ToolExecOptions,
  policy?: RetryPolicy,
) => Promise<string>;

/** herdr's own codes for "that handle no longer exists". They stay in this
 * adapter; what crosses the boundary is orch's AgentGoneError. */
export const GONE_HANDLE_CODES = new Set(["pane_not_found", "agent_not_found"]);
/** The default runner goes through orch's shared tool seam, so every herdr
 *  command - not just `agent start` - rides the same backoff. A test that
 *  injects its own executor replaces this wholesale and retries nothing. */
const defaultHerdrExecutor: HerdrExecutor = (command, args, options, policy) =>
  runTool(command, args, policy ?? DEFAULT_TOOL_RETRY, options ?? plexerExecOptions());

/** orch hands herdr the agent start budget and outwaits it by one command, so herdr always gives up first. */
const AGENT_START_EXEC_TIMEOUT_MS = PLEXER_TIMEOUTS.agentStartMs + PLEXER_TIMEOUTS.commandMs;

/** A failed herdr command, carrying the code herdr answered with. The code is
 *  herdr's wire format and stays inside this adapter; callers read `code` rather
 *  than matching on the message text. */
export class HerdrCommandError extends Error {
  constructor(public readonly code: string | null, message: string) {
    super(message);
    this.name = "HerdrCommandError";
  }
}

/** herdr reports why a start failed as a JSON error code on stderr. */
function herdrErrorCode(error: unknown): string | null {
  if (!isRecord(error) || error.stderr === undefined) return null;
  try {
    const parsed: unknown = JSON.parse(toolOutputText(error.stderr).trim());
    return isRecord(parsed) && isRecord(parsed.error) && typeof parsed.error.code === "string"
      ? parsed.error.code
      : null;
  } catch {
    return null;
  }
}

/** Input must surface a gone handle before retrying, while ordinary failures
 * still receive herdr's standard retry budget. */
export const HERDR_INPUT_RETRY: RetryPolicy = {
  ...DEFAULT_TOOL_RETRY,
  retryable: (error) => {
    const code = herdrErrorCode(error);
    return code === null || !GONE_HANDLE_CODES.has(code);
  },
};

/** A pane whose shell has not finished coming up answers `agent_pane_busy`.
 *  herdr retries that itself, but only for 2s (PANE_SHELL_READINESS_RETRY_TIMEOUT
 *  in its cli/agent.rs) - a loaded or slow machine takes longer than that to reach
 *  a prompt, and the spawn then fails for a reason that was never an error. */
const START_RETRY: RetryPolicy = {
  attempts: 5,
  delayMs: 500,
  backoff: 2,
  retryable: (error) => herdrErrorCode(error) === "agent_pane_busy",
};

export interface HerdrServerStatus {
  readonly running: boolean;
  readonly version: string | null;
  readonly socket: string | null;
  readonly endpointCompatible: boolean | null;
}

export interface HerdrCli {
  json<S extends z.ZodType>(args: string[], schema: S): Promise<z.output<S>>;
  ack(args: string[], timeoutMs?: number, policy?: RetryPolicy): Promise<void>;
  answer(args: string[], timeoutMs?: number): Promise<string>;
  startAgent(args: string[], agentArgs?: readonly string[]): Promise<void>;
  version(): Promise<string | null>;
  serverStatus(): Promise<HerdrServerStatus>;
  reachable(): Promise<boolean>;
  panes(): Promise<HerdrPane[]>;
  names(): Promise<Map<string, string>>;
  tabs(): Promise<Map<string, HerdrTab>>;
  /** The pane each workspace shows: its active tab's focused pane. Every attached window
   *  shows one of these, while herdr's own `focused` names only the last window to move. */
  shownPanes(): Promise<Set<string>>;
  exec(args: string[], options?: ToolExecOptions): Promise<string>;
}

const ASK_ONCE: RetryPolicy = { attempts: 1, delayMs: 0, backoff: 1 };

export function createHerdrCli(executor: HerdrExecutor = defaultHerdrExecutor): HerdrCli {
  const listCache = new Map<string, CliCacheEntry>();
  const herdr = (args: string[], policy?: RetryPolicy): Promise<unknown> => cachedRead(listCache, args, async () => {
    try {
      const output = await executor("herdr", args, plexerExecOptions(PLEXER_TIMEOUTS.listMs), policy);
      const value: unknown = JSON.parse(output);
      return value;
    } catch (error: unknown) {
      throw new Error(buildCommandFailure("herdr", args, toolErrorDetail(error)));
    }
  });
  const herdrOutput = async (args: string[], timeoutMs: number = PLEXER_TIMEOUTS.commandMs, policy?: RetryPolicy): Promise<string> => {
    listCache.clear();
    try {
      return await executor("herdr", args, plexerExecOptions(timeoutMs), policy);
    } catch (error: unknown) {
      throw new HerdrCommandError(herdrErrorCode(error), buildCommandFailure("herdr", args, toolErrorDetail(error)));
    }
  };
  const cli: HerdrCli = {
    async json<S extends z.ZodType>(args: string[], schema: S): Promise<z.output<S>> {
      const output = await herdrOutput(args);
      const value: unknown = JSON.parse(output);
      return parseCliJson(value, herdrReply(schema), `herdr ${args.join(" ")}`, (message) => new HerdrCommandError(null, message));
    },
    ack: async (args, timeoutMs, policy) => { await herdrOutput(args, timeoutMs, policy); },
    answer: (args, timeoutMs) => herdrOutput(args, timeoutMs),
    startAgent: async (args, agentArgs = []) => {
      const fullArgs = [...args, "--timeout", String(PLEXER_TIMEOUTS.agentStartMs), ...(agentArgs.length > 0 ? ["--", ...agentArgs] : [])];
      listCache.clear();
      try { await executor("herdr", fullArgs, plexerExecOptions(AGENT_START_EXEC_TIMEOUT_MS), START_RETRY); }
      catch (error: unknown) {
        if (herdrErrorCode(error) === "agent_not_ready") return;
        throw new Error(buildCommandFailure("herdr", fullArgs, toolErrorDetail(error)));
      }
    },
    version: async () => {
      try { return extractVersion(await cli.exec(["--version"])); } catch { return null; }
    },
    serverStatus: async () => {
      const result = await herdr(["status", "server", "--json"], ASK_ONCE);
      if (!isRecord(result)) throw new Error("herdr status server returned invalid response");
      return { running: result.running === true, version: typeof result.version === "string" ? result.version : null, socket: typeof result.socket === "string" ? result.socket : null, endpointCompatible: typeof result.endpoint_compatible === "boolean" ? result.endpoint_compatible : null };
    },
    reachable: async () => { await cli.panes(); return true; },
    panes: async () => parseCliJson(await herdr(["pane", "list"]), herdrReply(paneListReplySchema), "herdr pane list", (message) => new Error(message)).panes,
    names: async () => {
      const { agents } = parseCliJson(await herdr(["agent", "list"]), herdrReply(agentListReplySchema), "herdr agent list", (message) => new Error(message));
      const names = new Map<string, string>();
      for (const agent of agents) if (agent.pane_id && agent.name) names.set(agent.pane_id, agent.name);
      return names;
    },
    tabs: async () => {
      const { tabs: listedTabs } = parseCliJson(await herdr(["tab", "list"]), herdrReply(tabListReplySchema), "herdr tab list", (message) => new Error(message));
      const tabs = new Map<string, HerdrTab>();
      for (const tab of listedTabs) tabs.set(tab.tab_id, tab);
      return tabs;
    },
    shownPanes: async () => {
      const { snapshot } = parseCliJson(await herdr(["api", "snapshot"]), herdrReply(shownPanesReplySchema), "herdr api snapshot", (message) => new Error(message));
      const activeTabs = new Set(snapshot.workspaces.map((workspace) => workspace.active_tab_id));
      return new Set(snapshot.layouts.filter((layout) => activeTabs.has(layout.tab_id)).flatMap((layout) => layout.focused_pane_id ?? []));
    },
    exec: async (args, options = plexerExecOptions()) => {
      try { return await executor("herdr", args, options); }
      catch (error: unknown) { throw new Error(buildCommandFailure("herdr", args, toolErrorDetail(error))); }
    },
  };
  return cli;
}
