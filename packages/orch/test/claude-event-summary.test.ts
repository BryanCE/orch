import { describe, expect, test } from "bun:test";
import { eventSummary } from "../extensions/claude/event-summary.ts";

describe("a Claude event's summary", () => {
  test("names each text, number and boolean field, then the fields one level beneath", () => {
    const event = { tool_name: "Bash", tool_input: { command: "bun check", timeout: 5, env: { A: "1" } }, blocked: false, tags: ["a"] };
    expect(eventSummary(event, 200)).toBe("tool_name=Bash blocked=false tool_input.command=bun check tool_input.timeout=5");
  });
  test("leaves out what every hook payload of the session repeats", () => {
    const event = { session_id: "s", transcript_path: "/t", cwd: "/w", hook_event_name: "Stop", permission_mode: "default", stop_hook_active: true };
    expect(eventSummary(event, 200)).toBe("stop_hook_active=true");
  });
  test("is cut at the length asked for", () => {
    expect(eventSummary({ text: "abcdefghij" }, 8)).toHaveLength(8);
  });
  test("is empty for an event that is no object", () => {
    expect(eventSummary(undefined, 50)).toBe("");
    expect(eventSummary("text", 50)).toBe("");
  });
});
