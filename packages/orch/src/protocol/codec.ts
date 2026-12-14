import { z } from "zod";
import { RPC_PARAMS, type ParamsOf, type RpcMethod, isRpcMethod } from "./methods.ts";
import { REQUEST_LINE, SERVER_LINE, SOCKET_FRAMING } from "./lines.ts";
import type { RpcErrorCode } from "./enums.ts";
import type { RpcLine } from "./lines.ts";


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
  return parsed.success ? parsed.data : null;
}

export function encodeLine(line: RpcLine): string {
  return `${JSON.stringify(line)}${SOCKET_FRAMING.delimiter}`;
}


export function errorResponse(id: number | null, code: RpcErrorCode, message: string): Extract<RpcLine, { kind: "error" }> {
  return { kind: "error", id, error: { code, message } };
}


/** One request line, typed by its method: for the union of methods, the union of their requests. */
export type RpcRequest<M extends RpcMethod = RpcMethod> = { [P in M]: { id: number | null; method: P; params: ParamsOf<P>; once?: string } }[M];

const PARAMS_BY_METHOD: { [M in RpcMethod]: z.ZodType<ParamsOf<M>> } = RPC_PARAMS;

export function encodeRequest<M extends RpcMethod>(id: number, method: M, params: ParamsOf<M>, once?: string): string {
  return `${JSON.stringify(once === undefined ? { id, method, params } : { id, method, params, once })}${SOCKET_FRAMING.delimiter}`;
}

const ENVELOPE_MESSAGES: Record<string, string> = {
  id: "Request id must be a number or null",
  method: "Request method must be a non-empty string",
  once: "Request once must be a string",
};

function envelopeError(value: unknown, issues: readonly z.core.$ZodIssue[]): Extract<RpcLine, { kind: "error" }> {
  const path = issues[0]?.path ?? [];
  const id = typeof value === "object" && value !== null && "id" in value
    && (typeof value.id === "number" || value.id === null) ? value.id : null;
  const field = path[0];
  const message = typeof field === "string" ? ENVELOPE_MESSAGES[field] ?? "Request must be a JSON object" : "Request must be a JSON object";
  return errorResponse(field === "method" || field === "once" ? id : null, "INVALID_REQUEST", message);
}

export function parseRequest(line: string): RpcRequest | Extract<RpcLine, { kind: "error" }> {
  let value: unknown;
  try {
    value = JSON.parse(line);
  } catch {
    return errorResponse(null, "INVALID_REQUEST", "Malformed JSON request");
  }
  const envelope = REQUEST_LINE.safeParse(value);
  if (!envelope.success) return envelopeError(value, envelope.error.issues);
  const { id, method, params, once } = envelope.data;
  const requestId = id ?? null;
  if (!isRpcMethod(method)) return errorResponse(requestId, "METHOD_NOT_FOUND", `Unknown method: ${method}`);
  const typed = parseTyped(method, requestId, params);
  if (once === undefined || "kind" in typed) return typed;
  return { ...typed, once };
}

function parseTyped<M extends RpcMethod>(method: M, id: number | null, value: unknown): RpcRequest<M> | Extract<RpcLine, { kind: "error" }> {
  return parseOne(method, PARAMS_BY_METHOD[method], id, value);
}

function parseOne<M extends RpcMethod>(method: M, schema: z.ZodType<ParamsOf<M>>, id: number | null, value: unknown): RpcRequest<M> | Extract<RpcLine, { kind: "error" }> {
  const params = schema.safeParse(value);
  if (!params.success) return errorResponse(id, "INVALID_PARAMS", params.error.message);
  return makeRequest(method, id, params.data);
}

function makeRequest<M extends RpcMethod>(method: M, id: number | null, params: ParamsOf<M>): RpcRequest<M> {
  return { id, method, params };
}
