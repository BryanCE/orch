// What orchd's ruling on a tool call means in Claude's own terms. It lives apart from the mod and the
// hook shim so a test can call it: each asks orchd for the ruling and answers the call with what this returns.
import { isRecord } from "orch/core/json.ts";
import type { ParamsOf, ResultOf } from "orch/core/daemon/client/protocol.ts";
import type { JsonRecord } from "orch/core/types/core.ts";
import type { ToolCallInput } from "./mod-api.ts";
import { CLAUDE_TOOLS } from "./vocabulary.ts";
import { NO_RULING } from "orch/core/policy/tool-gate-text.ts";

/** Claude's shell tools: a timeout in ms, 2 minutes when unset, 10 minutes at most. */
const SHELL_DEFAULT_TIMEOUT_MS = 120_000;
const SHELL_MAX_TIMEOUT_MS = 600_000;

/** The tools orch rules on: the shells, and the tools that write. */
const GATED_TOOLS: ReadonlySet<string> = new Set([...CLAUDE_TOOLS.shells, ...CLAUDE_TOOLS.writes]);

export function isGatedTool(tool: string): boolean {
  return GATED_TOOLS.has(tool);
}

/** The shell timeout with the lock wait added, so waiting for the lock never eats the command's own time. */
function shellTimeoutWithWait(timeout: unknown, lockWaitMs: number): number {
  const own = typeof timeout === "number" ? timeout : SHELL_DEFAULT_TIMEOUT_MS;
  return Math.min(SHELL_MAX_TIMEOUT_MS, own + lockWaitMs);
}

/** What the mod asks orchd about one call. `cwd` is the session's, and `env` is the read-only env of its launch. */
export function gateRequest(key: string, cwd: string, env: Readonly<Record<string, string>>, call: ToolCallInput): ParamsOf<"tool-gate"> {
  const command = CLAUDE_TOOLS.shells.includes(call.tool) && typeof call.command === "string" ? call.command : null;
  return { key, cwd, tool: call.tool, input: call, command, env: { ...env } };
}

/** A ruling built field by field, so a change of the protocol's shape fails here at compile time. */
export function gateRuling(value: unknown): ResultOf<"tool-gate"> | undefined {
  if (!isRecord(value)) return undefined;
  if (value.ruling === "run") return { ruling: "run" };
  if (value.ruling === "refuse" && typeof value.reason === "string") return { ruling: "refuse", reason: value.reason };
  if (value.ruling === "lock" && typeof value.command === "string" && typeof value.lockWaitMs === "number") return { ruling: "lock", command: value.command, lockWaitMs: value.lockWaitMs };
  return undefined;
}


/** The call a PreToolUse hook names: its tool, and its arguments beside it, as the mod sees a call. */
export function hookToolCall(input: JsonRecord): ToolCallInput | undefined {
  const tool = input.tool_name;
  const args = input.tool_input;
  return typeof tool === "string" && isRecord(args) ? { ...args, tool } : undefined;
}

function hookOutput(decision: JsonRecord): JsonRecord {
  return { hookSpecificOutput: { hookEventName: "PreToolUse", ...decision } };
}

/** What the PreToolUse hook prints for one call orchd ruled on, or undefined to let it run as it is.
 *  A rewrite carries no permission decision: the user's own rules still judge the new command. */
export function preToolUseOutput(call: ToolCallInput, ruling: ResultOf<"tool-gate"> | undefined): JsonRecord | undefined {
  const ruled: RuledCall = ruling === undefined ? { kind: "refused", reason: NO_RULING } : ruledCall(call, ruling);
  if (ruled.kind === "refused") return hookOutput({ permissionDecision: "deny", permissionDecisionReason: ruled.reason });
  if (ruled.call === call) return undefined;
  const { tool: _tool, ...updatedInput } = ruled.call;
  return hookOutput({ updatedInput });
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
      return { kind: "runs", call: { ...call, command: ruling.command, timeout: shellTimeoutWithWait(call.timeout, ruling.lockWaitMs) } };
    default: {
      const exhaustive: never = ruling;
      throw new Error(`unknown ruling ${String(exhaustive)}`);
    }
  }
}
