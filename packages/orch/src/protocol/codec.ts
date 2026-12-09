import { z } from "zod";
import { RPC_PARAMS, type ParamsOf, type RpcMethod, isRpcMethod } from "../daemon/client/protocol.ts";
import type { BridgeDelivery } from "./bridge.ts";
import type { NotifyEvent } from "./notify.ts";
import { SCREEN_CHUNK_KEYED, type ScreenChunk } from "./screen.ts";
import { SERVER_LINE } from "./lines.ts";
import type { RpcErrorCode } from "./lines.ts";

export type RpcLine =
  | { kind: "reply"; id: number | null; result: unknown }
  | { kind: "error"; id: number | null; error: { code: RpcErrorCode; message: string; data?: unknown } }
  | { kind: "event"; seq?: number; event: NotifyEvent }
  | { kind: "delivery"; delivery: BridgeDelivery }
  | { kind: "monitor"; seq: number; line: string }
  | { kind: "gap"; oldestSeq: number }
  /** To a linked host's orchd: the place it asked to resume from does not continue in this
   *  log, so it must reload the state of its agents here and follow from there. */
  | { kind: "snapshot-required" }
  /** A piece of an attached agent's screen, tagged with the agent so one connection, or one
   *  link, carries several screens at once. */
  | { kind: "screen"; key: string; chunk: ScreenChunk };


/** A screen line's chunk, without the key it is tagged with. */
export function screenChunkOf(screen: z.infer<typeof SCREEN_CHUNK_KEYED>): ScreenChunk {
  return screen.kind === "end" ? { kind: "end", reason: screen.reason } : { kind: screen.kind, data: screen.data };
}

export function decodeLine(text: string): RpcLine | null {
  const trimmed = text.trim();
  if (!trimmed) return null;
  let value: unknown;
  try {
    value = JSON.parse(trimmed);
  } catch {
    return null;
  }
  return parseRpcLine(value);
}

export function parseRpcLine(value: unknown): RpcLine | null {
  const parsed = SERVER_LINE.safeParse(value);
  if (!parsed.success) return null;
  const line = parsed.data;
  if ("id" in line) {
    if ("result" in line) return { kind: "reply", id: line.id, result: line.result };
    return { kind: "error", id: line.id, error: line.error };
  }
  if ("event" in line) return line.seq === undefined ? { kind: "event", event: line.event } : { kind: "event", seq: line.seq, event: line.event };
  if ("delivery" in line) return { kind: "delivery", delivery: line.delivery };
  if ("monitor" in line) return { kind: "monitor", ...line.monitor };
  if ("gap" in line) return { kind: "gap", oldestSeq: line.oldestSeq };
  if ("snapshotRequired" in line) return { kind: "snapshot-required" };
  return { kind: "screen", key: line.screen.key, chunk: screenChunkOf(line.screen) };
}

export function encodeLine(line: RpcLine): string {
  switch (line.kind) {
    case "reply":
      return `${JSON.stringify({ id: line.id, result: line.result })}\n`;
    case "error":
      return `${JSON.stringify({ id: line.id, error: line.error })}\n`;
    case "event":
      return `${JSON.stringify(line.seq === undefined ? { event: line.event } : { event: line.event, seq: line.seq })}\n`;
    case "delivery":
      return `${JSON.stringify({ delivery: line.delivery })}\n`;
    case "monitor":
      return `${JSON.stringify({ monitor: { seq: line.seq, line: line.line } })}\n`;
    case "gap":
      return `${JSON.stringify({ gap: true, oldestSeq: line.oldestSeq })}\n`;
    case "snapshot-required":
      return `${JSON.stringify({ snapshotRequired: true })}\n`;
    case "screen":
      return `${JSON.stringify({ screen: { key: line.key, ...line.chunk } })}\n`;
    default: {
      const exhaustive: never = line;
      throw new Error(`unknown RPC line kind: ${String(exhaustive)}`);
    }
  }
}


export function errorResponse(id: number | null, code: RpcErrorCode, message: string): Extract<RpcLine, { kind: "error" }> {
  return { kind: "error", id, error: { code, message } };
}


export type RpcRequest = { [M in RpcMethod]: { id: number | null; method: M; params: ParamsOf<M>; once?: string } }[RpcMethod];

export function encodeRequest<M extends RpcMethod>(id: number, method: M, params: ParamsOf<M>, once?: string): string {
  return `${JSON.stringify(once === undefined ? { id, method, params } : { id, method, params, once })}\n`;
}

export function parseRequest(line: string): RpcRequest | Extract<RpcLine, { kind: "error" }> {
  let parsed: unknown;
  try {
    parsed = JSON.parse(line);
  } catch {
    return errorResponse(null, "INVALID_REQUEST", "Malformed JSON request");
  }
  if (!isRecord(parsed)) return errorResponse(null, "INVALID_REQUEST", "Request must be a JSON object");
  const id = parsed.id;
  if (id !== undefined && id !== null && typeof id !== "number") {
    return errorResponse(null, "INVALID_REQUEST", "Request id must be a number or null");
  }
  if (typeof parsed.method !== "string") {
    return errorResponse(id ?? null, "INVALID_REQUEST", "Request method must be a non-empty string");
  }
  const requestId = id ?? null;
  if (!isRpcMethod(parsed.method)) return errorResponse(requestId, "METHOD_NOT_FOUND", `Unknown method: ${parsed.method}`);
  const once = parsed.once;
  if (once !== undefined && typeof once !== "string") return errorResponse(requestId, "INVALID_REQUEST", "Request once must be a string");
  const typed = parseTypedRequest(parsed.method, requestId, parsed.params);
  if (once === undefined || "kind" in typed) return typed;
  return { ...typed, once };
}

function parseTypedRequest(method: RpcMethod, id: number | null, value: unknown): RpcRequest | Extract<RpcLine, { kind: "error" }> {
  switch (method) {
    case "daemon-status": return parseOne(method, RPC_PARAMS[method], id, value);
    case "subscribe-events": return parseOne(method, RPC_PARAMS[method], id, value);
    case "watch": return parseOne(method, RPC_PARAMS[method], id, value);
    case "environment-labels": return parseOne(method, RPC_PARAMS[method], id, value);
    case "peer-view": return parseOne(method, RPC_PARAMS[method], id, value);
    case "notify": return parseOne(method, RPC_PARAMS[method], id, value);
    case "status": return parseOne(method, RPC_PARAMS[method], id, value);
    case "attach": return parseOne(method, RPC_PARAMS[method], id, value);
    case "dispatch": return parseOne(method, RPC_PARAMS[method], id, value);
    case "steer": return parseOne(method, RPC_PARAMS[method], id, value);
    case "message": return parseOne(method, RPC_PARAMS[method], id, value);
    case "answer": return parseOne(method, RPC_PARAMS[method], id, value);
    case "set-model": return parseOne(method, RPC_PARAMS[method], id, value);
    case "lifecycle": return parseOne(method, RPC_PARAMS[method], id, value);
    case "clear-session": return parseOne(method, RPC_PARAMS[method], id, value);
    case "abort": return parseOne(method, RPC_PARAMS[method], id, value);
    case "spawn-headless": return parseOne(method, RPC_PARAMS[method], id, value);
    case "spawn": return parseOne(method, RPC_PARAMS[method], id, value);
    case "tile": return parseOne(method, RPC_PARAMS[method], id, value);
    case "tab": return parseOne(method, RPC_PARAMS[method], id, value);
    case "agent-closed": return parseOne(method, RPC_PARAMS[method], id, value);
    case "detach": return parseOne(method, RPC_PARAMS[method], id, value);
    case "adopt": return parseOne(method, RPC_PARAMS[method], id, value);
    case "rename": return parseOne(method, RPC_PARAMS[method], id, value);
    case "reap": return parseOne(method, RPC_PARAMS[method], id, value);
    case "reap-candidates": return parseOne(method, RPC_PARAMS[method], id, value);
    case "reclaim": return parseOne(method, RPC_PARAMS[method], id, value);
    case "set-handle": return parseOne(method, RPC_PARAMS[method], id, value);
    case "spaces": return parseOne(method, RPC_PARAMS[method], id, value);
    case "space-focus": return parseOne(method, RPC_PARAMS[method], id, value);
    case "space-create": return parseOne(method, RPC_PARAMS[method], id, value);
    case "space-rename": return parseOne(method, RPC_PARAMS[method], id, value);
    case "space-delete": return parseOne(method, RPC_PARAMS[method], id, value);
    case "grants": return parseOne(method, RPC_PARAMS[method], id, value);
    case "hosts": return parseOne(method, RPC_PARAMS[method], id, value);
    case "host-check": return parseOne(method, RPC_PARAMS[method], id, value);
    case "host-forget": return parseOne(method, RPC_PARAMS[method], id, value);
    case "host-scan": return parseOne(method, RPC_PARAMS[method], id, value);
    case "host-trust": return parseOne(method, RPC_PARAMS[method], id, value);
    case "host-key": return parseOne(method, RPC_PARAMS[method], id, value);
    case "host-authorize": return parseOne(method, RPC_PARAMS[method], id, value);
    case "peer-alive": return parseOne(method, RPC_PARAMS[method], id, value);
    case "peer-drive": return parseOne(method, RPC_PARAMS[method], id, value);
    case "peer-read": return parseOne(method, RPC_PARAMS[method], id, value);
    case "peer-questions": return parseOne(method, RPC_PARAMS[method], id, value);
    case "peer-grants": return parseOne(method, RPC_PARAMS[method], id, value);
    case "peer-grant": return parseOne(method, RPC_PARAMS[method], id, value);
    case "peer-status": return parseOne(method, RPC_PARAMS[method], id, value);
    case "agent-read": return parseOne(method, RPC_PARAMS[method], id, value);
    case "agent-pane": return parseOne(method, RPC_PARAMS[method], id, value);
    case "agent-wait": return parseOne(method, RPC_PARAMS[method], id, value);
    case "end-streams": return parseOne(method, RPC_PARAMS[method], id, value);
    case "reviews": return parseOne(method, RPC_PARAMS[method], id, value);
    case "agent-worktree": return parseOne(method, RPC_PARAMS[method], id, value);
    case "peer-worktree": return parseOne(method, RPC_PARAMS[method], id, value);
    case "adopt-agent": return parseOne(method, RPC_PARAMS[method], id, value);
    case "settings-reload": return parseOne(method, RPC_PARAMS[method], id, value);
    case "settings-read": return parseOne(method, RPC_PARAMS[method], id, value);
    case "settings-write": return parseOne(method, RPC_PARAMS[method], id, value);
    case "skills-install": return parseOne(method, RPC_PARAMS[method], id, value);
    case "prompt-entries": return parseOne(method, RPC_PARAMS[method], id, value);
    case "harness-catalogues": return parseOne(method, RPC_PARAMS[method], id, value);
    case "catalogue-refresh": return parseOne(method, RPC_PARAMS[method], id, value);
    case "admit-model": return parseOne(method, RPC_PARAMS[method], id, value);
    case "harness-files-sync": return parseOne(method, RPC_PARAMS[method], id, value);
    case "doctor": return parseOne(method, RPC_PARAMS[method], id, value);
    case "setup-prerequisites": return parseOne(method, RPC_PARAMS[method], id, value);
    case "setup-install": return parseOne(method, RPC_PARAMS[method], id, value);
    case "setup-integrate": return parseOne(method, RPC_PARAMS[method], id, value);
    case "notifier-probe": return parseOne(method, RPC_PARAMS[method], id, value);
    case "plexers-available": return parseOne(method, RPC_PARAMS[method], id, value);
    case "notify-test": return parseOne(method, RPC_PARAMS[method], id, value);
    case "attach-screen": return parseOne(method, RPC_PARAMS[method], id, value);
    case "peer-attach-screen": return parseOne(method, RPC_PARAMS[method], id, value);
    case "screen-input": return parseOne(method, RPC_PARAMS[method], id, value);
    case "screen-resize": return parseOne(method, RPC_PARAMS[method], id, value);
    case "screen-detach": return parseOne(method, RPC_PARAMS[method], id, value);
    case "grant": return parseOne(method, RPC_PARAMS[method], id, value);
    case "grant-challenge": return parseOne(method, RPC_PARAMS[method], id, value);
    case "grant-signed": return parseOne(method, RPC_PARAMS[method], id, value);
    case "grant-test": return parseOne(method, RPC_PARAMS[method], id, value);
    case "grant-signer": return parseOne(method, RPC_PARAMS[method], id, value);
    case "grant-signer-set": return parseOne(method, RPC_PARAMS[method], id, value);
    case "queue-list": return parseOne(method, RPC_PARAMS[method], id, value);
    case "queue-cancel": return parseOne(method, RPC_PARAMS[method], id, value);
    case "queue-edit": return parseOne(method, RPC_PARAMS[method], id, value);
    case "queue-take-on": return parseOne(method, RPC_PARAMS[method], id, value);
    case "queue-reap": return parseOne(method, RPC_PARAMS[method], id, value);
    case "queue-intake": return parseOne(method, RPC_PARAMS[method], id, value);
    case "clean": return parseOne(method, RPC_PARAMS[method], id, value);
    case "fleet": return parseOne(method, RPC_PARAMS[method], id, value);
    case "capacity": return parseOne(method, RPC_PARAMS[method], id, value);
    case "runs": return parseOne(method, RPC_PARAMS[method], id, value);
    case "council-convene": return parseOne(method, RPC_PARAMS[method], id, value);
    case "council-round": return parseOne(method, RPC_PARAMS[method], id, value);
    case "council-steer": return parseOne(method, RPC_PARAMS[method], id, value);
    case "council-close": return parseOne(method, RPC_PARAMS[method], id, value);
    case "council-scores": return parseOne(method, RPC_PARAMS[method], id, value);
    case "run": return parseOne(method, RPC_PARAMS[method], id, value);
    case "agent-status": return parseOne(method, RPC_PARAMS[method], id, value);
    case "process-live": return parseOne(method, RPC_PARAMS[method], id, value);
    case "resolve-target": return parseOne(method, RPC_PARAMS[method], id, value);
    case "self": return parseOne(method, RPC_PARAMS[method], id, value);
    case "resolve-lifecycle": return parseOne(method, RPC_PARAMS[method], id, value);
    case "close-targets": return parseOne(method, RPC_PARAMS[method], id, value);
    case "owned-agents": return parseOne(method, RPC_PARAMS[method], id, value);
    case "orphans": return parseOne(method, RPC_PARAMS[method], id, value);
    case "orchs": return parseOne(method, RPC_PARAMS[method], id, value);
    case "mail-text": return parseOne(method, RPC_PARAMS[method], id, value);
    case "question": return parseOne(method, RPC_PARAMS[method], id, value);
    case "await-answer": return parseOne(method, RPC_PARAMS[method], id, value);
    case "drop-question": return parseOne(method, RPC_PARAMS[method], id, value);
    case "questions": return parseOne(method, RPC_PARAMS[method], id, value);
    case "ack": return parseOne(method, RPC_PARAMS[method], id, value);
    case "report-status": return parseOne(method, RPC_PARAMS[method], id, value);
    case "report-result": return parseOne(method, RPC_PARAMS[method], id, value);
    case "report-prompt": return parseOne(method, RPC_PARAMS[method], id, value);
    case "report-harness-event": return parseOne(method, RPC_PARAMS[method], id, value);
    case "tool-gate": return parseOne(method, RPC_PARAMS[method], id, value);
    case "command-lock": return parseOne(method, RPC_PARAMS[method], id, value);
    case "command-unlock": return parseOne(method, RPC_PARAMS[method], id, value);
    case "enqueue": return parseOne(method, RPC_PARAMS[method], id, value);
    case "control-outcome": return parseOne(method, RPC_PARAMS[method], id, value);
    case "reload": return parseOne(method, RPC_PARAMS[method], id, value);
    case "update-check": return parseOne(method, RPC_PARAMS[method], id, value);
    case "update": return parseOne(method, RPC_PARAMS[method], id, value);
    case "register-session": return parseOne(method, RPC_PARAMS[method], id, value);
    case "claim-identity": return parseOne(method, RPC_PARAMS[method], id, value);
    case "peer-hello": return parseOne(method, RPC_PARAMS[method], id, value);
    default: {
      const exhaustive: never = method;
      throw new Error(`unknown RPC method: ${String(exhaustive)}`);
    }
  }
}

interface RpcRequestFor<M extends RpcMethod> { id: number | null; method: M; params: ParamsOf<M> }

function parseOne<M extends RpcMethod>(method: M, schema: z.ZodType<ParamsOf<M>>, id: number | null, value: unknown): RpcRequestFor<M> | Extract<RpcLine, { kind: "error" }> {
  const params = schema.safeParse(value);
  if (!params.success) return errorResponse(id, "INVALID_PARAMS", params.error.message);
  return makeRequest(method, id, params.data);
}

function makeRequest<M extends RpcMethod>(method: M, id: number | null, params: ParamsOf<M>): RpcRequestFor<M> {
  return { id, method, params };
}


function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null;
}
