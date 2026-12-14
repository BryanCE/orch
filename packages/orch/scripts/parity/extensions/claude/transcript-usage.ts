import { call, printCalls } from "../../calls.ts";
import { transcriptUsage } from "../../../../extensions/claude/transcript-usage.ts";

function assistantLine(id: string, usage: Record<string, number>): string {
  return JSON.stringify({ type: "assistant", message: { id, role: "assistant", model: "claude-opus-5-5", content: [{ type: "text", text: "x" }], usage } });
}

const twoMessages = [
  JSON.stringify({ type: "user", message: { role: "user", content: "go" } }),
  assistantLine("msg-1", { input_tokens: 3, output_tokens: 1, cache_read_input_tokens: 100, cache_creation_input_tokens: 50 }),
  assistantLine("msg-1", { input_tokens: 3, output_tokens: 40, cache_read_input_tokens: 100, cache_creation_input_tokens: 50 }),
  "not json",
  assistantLine("msg-2", { input_tokens: 2, output_tokens: 10, cache_read_input_tokens: 150, cache_creation_input_tokens: 0 }),
].join("\n");

printCalls([
  call("transcriptUsage", transcriptUsage, twoMessages),
  call("transcriptUsage", transcriptUsage, assistantLine("msg-1", { output_tokens: 4 })),
  call("transcriptUsage", transcriptUsage, undefined),
  call("transcriptUsage", transcriptUsage, ""),
  call("transcriptUsage", transcriptUsage, JSON.stringify({ type: "user", message: { role: "user", content: "go" } })),
]);
