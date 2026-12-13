import { call, printCalls } from "../calls.ts";
import { renderViewEntry } from "../../../src/shared/render-view-entry.ts";
import type { SessionViewEntry } from "../../../src/protocol/shapes/session.ts";
const calls = [];
for (const entry of [
  { role: "user", text: " hello   world ", timestamp: "2024-01-02T03:04:05Z" },
  { role: "assistant", text: "thinking", timestamp: "bad" },
  { role: "assistant", toolCalls: [{ name: "run", arg: "{x: 1}" }] },
  { role: "assistant" },
  { role: "tool", tool: "run", isError: true, text: " failed " },
] satisfies SessionViewEntry[]) calls.push(call("renderViewEntry", renderViewEntry, entry));
printCalls(calls);
