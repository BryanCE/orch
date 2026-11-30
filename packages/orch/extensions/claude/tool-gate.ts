// What orchd's ruling on a tool call means in Claude's own terms. It lives apart from the mod so a
// test can call it: the mod asks orchd for the ruling and answers the call with what this returns.
import type { ParamsOf, ResultOf } from "orch/core/daemon/client/protocol.ts";
import type { ToolCallInput } from "./mod-api.ts";
import { CLAUDE_TOOLS } from "./vocabulary.ts";

/** Claude's shell tool. */
const BASH = "Bash";

/** Claude's Bash tool: its timeout is in ms, 2 minutes when unset, 10 minutes at most. */
const BASH_DEFAULT_TIMEOUT_MS = 120_000;
const BASH_MAX_TIMEOUT_MS = 600_000;

/** The tools orch rules on: the shell, and the tools that write. */
const GATED_TOOLS: ReadonlySet<string> = new Set([BASH, ...CLAUDE_TOOLS.writes]);

export function isGatedTool(tool: string): boolean {
  return GATED_TOOLS.has(tool);
}

/** The Bash timeout with the lock wait added, so waiting for the lock never eats the command's own time. */
function bashTimeoutWithWait(timeout: unknown, lockWaitMs: number): number {
  const own = typeof timeout === "number" ? timeout : BASH_DEFAULT_TIMEOUT_MS;
  return Math.min(BASH_MAX_TIMEOUT_MS, own + lockWaitMs);
}

/** What the mod asks orchd about one call. `cwd` is the session's, and `env` is the read-only env of its launch. */
export function gateRequest(key: string, cwd: string, env: Readonly<Record<string, string>>, call: ToolCallInput): ParamsOf<"tool-gate"> {
  const command = call.tool === BASH && typeof call.command === "string" ? call.command : null;
  return { key, cwd, tool: call.tool, input: call, command, env: { ...env } };
}

/** The call as orch lets it run, or the refusal the model reads in place of its result. */
export type RuledCall =
  | { readonly kind: "refused"; readonly reason: string }
  | { readonly kind: "runs"; readonly call: ToolCallInput };

export function ruledCall(call: ToolCallInput, ruling: ResultOf<"tool-gate">): RuledCall {
  switch (ruling.ruling) {
    case "refuse":
      return { kind: "refused", reason: ruling.reason };
    case "run":
      return { kind: "runs", call };
    case "lock":
      return { kind: "runs", call: { ...call, command: ruling.command, timeout: bashTimeoutWithWait(call.timeout, ruling.lockWaitMs) } };
    default: {
      const exhaustive: never = ruling;
      throw new Error(`unknown ruling ${String(exhaustive)}`);
    }
  }
}
