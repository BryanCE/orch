import { call, printCalls } from "../calls.ts";
import type { ScreenChunk } from "../../../src/protocol/screen.ts";
import { attachTitle, screenOutput } from "../../../src/commands/attach.ts";

const chunks: Exclude<ScreenChunk, { kind: "end" }>[] = [
  { kind: "snapshot", data: "screen" },
  { kind: "data", data: "" },
  { kind: "data", data: "héllo" },
];

printCalls([
  ...chunks.map((chunk) => call("screenOutput", screenOutput, chunk)),
  call("attachTitle", attachTitle, "agent", "host"),
  call("attachTitle", attachTitle, "", ""),
]);
