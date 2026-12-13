import type { RpcLine } from "../../../../src/protocol/lines.ts";
import { callAnswer } from "../../../../src/daemon/server/http-envelope.ts";
import { call, printCalls } from "../../calls.ts";

const replies: RpcLine[] = [
  { kind: "reply", id: 1, result: { ok: true, text: "é" } },
  { kind: "reply", id: 2, result: null },
  { kind: "error", id: 3, error: { code: "UNKNOWN_AGENT", message: "missing" } },
  { kind: "error", id: 4, error: { code: "HANDLER_ERROR", message: "failed" } },
];
printCalls(replies.flatMap((response) => response.kind === "reply" || response.kind === "error"
  ? [call("callAnswer", callAnswer, response)]
  : []));
