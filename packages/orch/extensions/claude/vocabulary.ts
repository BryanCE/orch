// Claude's own names for its built-in tools. The hook and claude's adapter both read them
// here, so neither keeps a second list.
import type { ToolVocabulary } from "orch/core/policy/read-only.ts";
import type { ThinkingLevel } from "orch/core/types/policy.ts";
import type { TurnStepInput } from "./mod-api.ts";

export const CLAUDE_EFFORT_LEVELS: Readonly<Record<ThinkingLevel, Exclude<TurnStepInput["effort"], number | undefined>>> = {
  off: "low",
  minimal: "low",
  low: "low",
  medium: "medium",
  high: "high",
  xhigh: "xhigh",
  max: "max",
};

/** Claude's built-in tools: three that read, `Edit` and `Write`, which change the file at `file_path`,
 *  and `Bash` and `PowerShell`, which run a command. */
export const CLAUDE_TOOLS: ToolVocabulary = { reads: ["Read", "Grep", "Glob"], writes: ["Edit", "Write"], pathField: "file_path", shells: ["Bash", "PowerShell"] };
