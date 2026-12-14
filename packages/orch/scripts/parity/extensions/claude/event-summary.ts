import { call, printCalls } from "../../calls.ts";
import { eventSummary } from "../../../../extensions/claude/event-summary.ts";

printCalls([
  call("eventSummary", eventSummary, { tool_name: "Bash", tool_input: { command: "bun check", timeout: 5, env: { A: "1" } }, blocked: false, tags: ["a"] }, 200),
  call("eventSummary", eventSummary, { session_id: "s", transcript_path: "/t", cwd: "/w", hook_event_name: "Stop", permission_mode: "default", stop_hook_active: true }, 200),
  call("eventSummary", eventSummary, { text: "abcdefghij" }, 8),
  call("eventSummary", eventSummary, undefined, 50),
  call("eventSummary", eventSummary, "text", 50),
]);
