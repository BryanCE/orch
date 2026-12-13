import { call, printCalls } from "../calls.ts";
import { assistantText, contentText, lastAssistantFromJsonl, trailingQuestion } from "../../../src/shared/transcript.ts";
const records = [
  { role: "assistant", content: " hello " },
  { type: "assistant_message", message: { content: [{ text: "nested" }, " world"] } },
  { payload: { role: "assistant", text: "nested wrapper" } },
  { role: "user", content: "ignored" },
  { type: "assistant", content: ["", null, "x"] },
];
printCalls([
  ...[" text ", "  ", 3, ["a", " ", { output_text: "b" }], { content: { text: "ok" } }, null].map((value) => call("ContentText", contentText, value)),
  ...records.map((record) => call("AssistantText", assistantText, record)),
  ...["{\"role\":\"assistant\",\"text\":\"one\"}\nnope\n[{\"role\":\"assistant\",\"content\":\"two\"}]", "", "{\"role\":\"user\",\"text\":\"x\"}"].map((raw) => call("LastAssistantFromJsonl", lastAssistantFromJsonl, raw)),
  ...["hello?", "hello?\n  really?**", "no", "?\n"].map((text) => call("TrailingQuestion", trailingQuestion, text)),
]);
