import { PassThrough, Readable, Writable } from "node:stream";
import { createInterface } from "node:readline";
import { callAsync, printCalls, type ParityCall } from "../calls.ts";
import { openAcpLink } from "../../../src/acp/link.ts";
import type { AcpStreams } from "../../../src/acp/session.ts";
import type { SessionAsk, SessionLinkEvents } from "../../../src/types/held-session.ts";

interface RpcRequest {
  id: string | number;
  method: string;
}

function isRpcRequest(value: unknown): value is RpcRequest {
  return typeof value === "object" && value !== null
    && "id" in value && (typeof value.id === "string" || typeof value.id === "number")
    && "method" in value && typeof value.method === "string";
}

const calls: ParityCall[] = [];
const toAgent = new PassThrough();
const toClient = new PassThrough();
const written: string[] = [];
const peer = createInterface({ input: toAgent });
peer.on("line", (line) => {
  const value: unknown = JSON.parse(line);
  if (!isRpcRequest(value)) throw new Error("invalid ACP request");
  const request = value;
  written.push(request.method);
  const result = request.method === "initialize"
    ? { protocolVersion: 1, agentCapabilities: { loadSession: true, sessionCapabilities: { resume: {}, close: {} } } }
    : request.method === "session/new"
      ? { sessionId: "s1", configOptions: [{ id: "model", name: "Model", category: "model", type: "select", currentValue: "first", options: [{ value: "first", name: "First" }] }] }
      : {};
  toClient.write(`${JSON.stringify({ jsonrpc: "2.0", id: request.id, result })}\n`);
});
const streams: AcpStreams = {
  input: Writable.toWeb(toAgent),
  output: Readable.toWeb(toClient),
};
const events: string[] = [];
const handlers: SessionLinkEvents = {
  onTurnStarted: () => undefined,
  onEntries: () => undefined,
  onTurnEnded: () => undefined,
  onAsk: (_ask: SessionAsk) => "question",
  onAsksSettled: () => undefined,
  onAskDropped: () => undefined,
  onApplied: () => undefined,
  onOutcome: () => undefined,
  onError: (error) => events.push(error.message),
  onReset: () => undefined,
};

const opened = await openAcpLink(streams, { kind: "new", cwd: "/work/project" }, { name: "orch", version: "1" }, handlers);
opened.link.push({ id: "d1", message: { action: "answer", text: "", questionId: "nope", optionId: "x" } });
opened.link.close();
await opened.session.ended;
peer.close();
toAgent.destroy();
toClient.destroy();
calls.push(await callAsync("openAcpLink", () => Promise.resolve({
  sessionId: opened.session.sessionId,
  takes: opened.link.takes,
  written,
  events,
})));
printCalls(calls);
