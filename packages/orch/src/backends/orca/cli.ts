import { z } from "zod";
import { hostOs } from "../../host.ts";
import type { HostOs } from "../../types/host.ts";
import { isRecord } from "../../util.ts";
import { extractVersion } from "../../shared/versions.ts";
import { buildCommandFailure, cachedRead, parseCliJson, type CliCacheEntry } from "../shared-cli.ts";
import { DEFAULT_TOOL_RETRY, plexerExecOptions, runTool, toolErrorDetail, toolOutputText } from "../tool-exec.ts";
import { PLEXER_TIMEOUTS } from "../../config.ts";
import type { RetryPolicy } from "../../types/core.ts";
import type { ToolExecOptions } from "../../types/backend.ts";

/** One Orca terminal row from `terminal list --json`. A terminal is one pane
 *  leaf inside one tab inside one worktree. */
export interface OrcaTerminal {
  readonly handle: string;
  readonly ptyId: string | null;
  readonly worktreeId: string;
  readonly worktreePath: string;
  readonly branch: string;
  readonly tabId: string;
  readonly leafId: string;
  readonly title: string | null;
  readonly connected: boolean;
  readonly writable: boolean;
  readonly lastOutputAt: number | null;
}

/** Runs one Orca CLI command and returns its stdout. Injected by hermetic tests. */
export type OrcaExecutor = (command: string, args: string[], options?: ToolExecOptions, policy?: RetryPolicy) => Promise<string>;

/** Orca's terminal-handle errors mean the caller must refresh its inventory. */
export const GONE_HANDLE_CODES: ReadonlySet<string> = new Set([
  "terminal_handle_stale",
  "terminal_gone",
  "terminal_not_found",
]);

/** The default runner uses orch's shared retry seam for every Orca command. */
const defaultOrcaExecutor: OrcaExecutor = (command, args, options, policy) =>
  runTool(command, args, policy ?? DEFAULT_TOOL_RETRY, options ?? plexerExecOptions());

function envelopeErrorCode(value: unknown): string | null {
  if (!isRecord(value) || !isRecord(value.error) || typeof value.error.code !== "string") return null;
  return value.error.code;
}

function orcaErrorCode(error: unknown): string | null {
  if (error instanceof OrcaCommandError) return error.code;
  if (!isRecord(error)) return null;
  for (const field of ["stdout", "stderr"]) {
    const raw = error[field];
    if (raw === undefined) continue;
    try {
      const parsed: unknown = JSON.parse(toolOutputText(raw).trim());
      const code = envelopeErrorCode(parsed);
      if (code !== null) return code;
    } catch {}
  }
  return null;
}

/** A failed Orca command, retaining the stable wire-level error code. */
export class OrcaCommandError extends Error {
  constructor(public readonly code: string | null, message: string) {
    super(message);
    this.name = "OrcaCommandError";
  }
}

/** Input must surface a gone handle before retrying, while ordinary failures retry. */
export const ORCA_INPUT_RETRY: RetryPolicy = {
  ...DEFAULT_TOOL_RETRY,
  retryable: (error) => {
    const code = orcaErrorCode(error);
    return code === null || !GONE_HANDLE_CODES.has(code);
  },
};

function isOrcaTerminal(value: unknown): value is OrcaTerminal {
  return isRecord(value)
    && typeof value.handle === "string"
    && (typeof value.ptyId === "string" || value.ptyId === null)
    && typeof value.worktreeId === "string"
    && typeof value.worktreePath === "string"
    && typeof value.branch === "string"
    && typeof value.tabId === "string"
    && typeof value.leafId === "string"
    && (typeof value.title === "string" || value.title === null)
    && typeof value.connected === "boolean"
    && typeof value.writable === "boolean"
    && (typeof value.lastOutputAt === "number" || value.lastOutputAt === null);
}

function unwrapEnvelope(output: string): unknown {
  let parsed: unknown;
  try {
    parsed = JSON.parse(output);
  } catch {
    throw new OrcaCommandError(null, "orca returned an invalid JSON response");
  }
  if (!isRecord(parsed) || typeof parsed.ok !== "boolean" || !("id" in parsed)) {
    throw new OrcaCommandError(null, "orca returned a non-envelope response");
  }
  if (!parsed.ok) {
    const code = envelopeErrorCode(parsed);
    const message = isRecord(parsed.error) && typeof parsed.error.message === "string"
      ? parsed.error.message
      : "orca command failed";
    throw new OrcaCommandError(code, message);
  }
  if (!("result" in parsed)) throw new OrcaCommandError(null, "orca envelope has no result");
  return parsed.result;
}

export interface OrcaServerStatus {
  readonly running: boolean;
  readonly version: string | null;
}

export interface OrcaCli {
  json<S extends z.ZodType>(args: string[], schema: S): Promise<z.output<S>>;
  ack(args: string[], timeoutMs?: number, policy?: RetryPolicy): Promise<void>;
  version(): Promise<string | null>;
  serverStatus(): Promise<OrcaServerStatus>;
  reachable(): Promise<boolean>;
  terminals(worktree?: string): Promise<OrcaTerminal[]>;
  exec(args: string[], options?: ToolExecOptions): Promise<string>;
}

const ASK_ONCE: RetryPolicy = { attempts: 1, delayMs: 0, backoff: 1 };

function wrapOrcaFailure(error: unknown, args: readonly string[]): OrcaCommandError {
  if (error instanceof OrcaCommandError) return error;
  return new OrcaCommandError(orcaErrorCode(error), buildCommandFailure("orca", args, toolErrorDetail(error)));
}

function withJson(args: string[]): string[] {
  return [...args.filter((arg) => arg !== "--json"), "--json"];
}

export function orcaBinary(os: HostOs): string {
  return os === "linux" ? "orca-ide" : "orca";
}

export function createOrcaCli(executor: OrcaExecutor = defaultOrcaExecutor): OrcaCli {
  const listCache = new Map<string, CliCacheEntry>();
  const read = (args: string[], policy?: RetryPolicy): Promise<unknown> => cachedRead(listCache, args, async () => {
    try {
      const output = await executor(orcaBinary(hostOs()), withJson(args), plexerExecOptions(PLEXER_TIMEOUTS.listMs), policy);
      return unwrapEnvelope(output);
    } catch (error: unknown) {
      throw wrapOrcaFailure(error, args);
    }
  });
  const mutation = async (args: string[], timeoutMs: number = PLEXER_TIMEOUTS.commandMs, policy?: RetryPolicy): Promise<unknown> => {
    listCache.clear();
    try {
      const output = await executor(orcaBinary(hostOs()), withJson(args), plexerExecOptions(timeoutMs), policy);
      return unwrapEnvelope(output);
    } catch (error: unknown) {
      throw wrapOrcaFailure(error, args);
    }
  };
  const cli: OrcaCli = {
    async json<S extends z.ZodType>(args: string[], schema: S): Promise<z.output<S>> {
      return parseCliJson(await read(args), schema, `orca ${args.join(" ")}`, (message) => new OrcaCommandError(null, message));
    },
    ack: async (args, timeoutMs, policy) => { await mutation(args, timeoutMs, policy); },
    version: async () => {
      try { return extractVersion(await cli.exec(["--version"])); } catch { return null; }
    },
    serverStatus: async () => {
      try {
        const result = await read(["status"], ASK_ONCE);
        if (!isRecord(result)) throw new OrcaCommandError(null, "orca status returned invalid response");
        return { running: true, version: typeof result.appVersion === "string" ? result.appVersion : null };
      } catch (error: unknown) {
        if (error instanceof OrcaCommandError && error.code === null) return { running: false, version: null };
        throw error;
      }
    },
    reachable: async () => (await cli.serverStatus()).running,
    terminals: async (worktree) => {
      const args = worktree === undefined ? ["terminal", "list"] : ["terminal", "list", "--worktree", worktree];
      const result = await read(args);
      if (!isRecord(result) || !Array.isArray(result.terminals)) {
        throw new OrcaCommandError(null, "orca terminal list returned invalid response");
      }
      return result.terminals.filter(isOrcaTerminal);
    },
    exec: async (args, options = plexerExecOptions()) => {
      try { return await executor(orcaBinary(hostOs()), args, options); }
      catch (error: unknown) {
        throw wrapOrcaFailure(error, args);
      }
    },
  };
  return cli;
}
