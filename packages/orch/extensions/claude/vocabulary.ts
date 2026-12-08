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

/** The events of a session orch reports to orchd's event log: what the session takes, runs and ends.
 *  Every other event is the engine's own bookkeeping, or a call the mod itself makes. */
export const REPORTED_EVENTS: ReadonlySet<string> = new Set([
  "session.start", "session.end", "session.compact", "prompt.submit", "turn.start", "turn.complete", "turn.abort",
  "tool.call", "agent.spawn", "mcp.call", "command.run", "skill.prompt",
  "classic.PostToolUse", "classic.PermissionRequest", "classic.Notification", "classic.Stop", "classic.StopFailure",
  "classic.SubagentStop", "classic.PreCompact",
]);

/** The namespace a settings hook's event has as a mod sees it: `classic.Stop` is the `Stop` hook. */
export const CLASSIC_EVENT_PREFIX = "classic.";

/** The fields every hook payload of one session repeats, which say nothing about the event. */
export const EVENT_ENVELOPE_FIELDS: ReadonlySet<string> = new Set(["session_id", "transcript_path", "cwd", "hook_event_name", "permission_mode", "scratchpad_dir", "prompt_id", "tool_use_id"]);

/** The Claude Code versions the mod runs on. It calls `$.session.waitUntil`, which Claude Code's
 *  changelog first names at 2.1.333, and `$.process.hookEnv` and `$.session.info`, which no release
 *  note dates. 2.1.339 is the version the mod was run on. */
export const CLAUDE_MOD_SUPPORTED = ">=2.1.339";

/** The Claude Code versions the hook shim runs on. Its Stop hook reads `background_tasks` and
 *  `session_crons`, which the Stop input carries from 2.1.145; every other hook it uses is older. */
export const CLAUDE_HOOKS_SUPPORTED = ">=2.1.145";
