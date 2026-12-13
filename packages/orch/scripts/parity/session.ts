import { mkdtempSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { call, printCalls } from "./calls.ts";
import { blockText, isToolCallContentBlock, parseSession } from "../../src/session.ts";

const parent = process.argv[2];
if (!parent) throw new Error("session parity needs a temp directory");
const dir = mkdtempSync(join(parent, "orch-session-parity-"));
  const cases = [
    ["valid", '{"type":"message","message":{"role":"user","content":"task"}}\n{"type":"message","message":{"role":"assistant","content":[{"type":"text","text":"answer"}],"usage":{"input":2,"cost":{"total":0.5}}}}\n'],
    ["invalid", '{bad json}\n{"type":"message","message":{"role":2}}\n'],
    ["empty", ""],
  ] as const;
  const calls = cases.map(([name, text]) => { const path = join(dir, name); writeFileSync(path, text); return call("parseSession", parseSession, path); });
  calls.push(call("parseSession", parseSession, null));
  calls.push(call("blockText", blockText, [{ type: "text", text: "one" }, { type: "toolCall" }, { type: "text" }]));
  calls.push(call("isToolCallContentBlock", isToolCallContentBlock, { type: "toolCall" }));
  printCalls(calls);
