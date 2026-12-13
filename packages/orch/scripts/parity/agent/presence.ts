import { call, printCalls } from "../calls.ts";
import { extractText, isAssistantMessageLike, LAST_TEXT_MAX } from "../../../src/agent/presence.ts";

const cases: unknown[] = [
  { role: "assistant", content: "hello" },
  { role: "user", content: "hello" },
  { role: "assistant" },
  { role: "assistant", content: "hello", usage: { input: 1, output: 2 } },
  { role: "assistant", content: "hello", usage: { input: "bad" } },
  { role: "assistant", content: "hello", usage: { cost: { total: "bad" } } },
  { role: "assistant", content: "hello", stopReason: 1 },
  { role: "assistant", content: "hello", errorMessage: "failure" },
  { role: "assistant", content: "hello", errorMessage: 1 },
  null,
];
const calls = cases.map((value) => call("isAssistantMessageLike", isAssistantMessageLike, value));
calls.push(call("LAST_TEXT_MAX", () => LAST_TEXT_MAX));
const contents: unknown[] = ["hello", [{ type: "text", text: "one" }, { type: "image" }, { type: "text", text: "two" }], [], null, "	8"];
for (const content of contents) {
  calls.push(call("extractText", extractText, content));
}
printCalls(calls);
