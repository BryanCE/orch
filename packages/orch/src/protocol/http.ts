import type { RpcErrorCode } from "./enums.ts";

/** The HTTP status a REST call answers each error code with. */
export const STATUS_BY_CODE = {
  INVALID_REQUEST: 400,
  INVALID_PARAMS: 400,
  METHOD_NOT_FOUND: 404,
  UNKNOWN_AGENT: 404,
  IDENTITY_REQUIRED: 403,
  MONITOR_ARMED: 409,
  IDENTITY_UNAVAILABLE: 503,
  HANDLER_ERROR: 500,
  RPC_ERROR: 500,
} as const satisfies Record<RpcErrorCode, number>;

/** The header a REST call carries its caller credential in, as JSON. */
export const CALLER_HEADER = "orch-caller";

/** The HTTP envelope's paths: `rpc` ends once every request line is answered, `next` at the first push. */
export const HTTP_PATHS = { rpc: "/rpc", next: "/next" } as const;
export type HttpPath = (typeof HTTP_PATHS)[keyof typeof HTTP_PATHS];

/** Content types of a body: `lines` is one JSON message per line, `json` is one JSON value. */
export const CONTENT_TYPES = { lines: "application/x-ndjson", json: "application/json" } as const;
