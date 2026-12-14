import type { RpcErrorCode } from "./enums.ts";
import type { RpcMethod } from "./methods.ts";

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

/** The error codes only some methods answer, each with those methods. Any method may answer every other code. */
export const METHOD_ERROR_CODES = { MONITOR_ARMED: ["subscribe-events"] } as const satisfies Partial<Record<RpcErrorCode, readonly RpcMethod[]>>;

/** The header a REST call carries its caller credential in, as JSON. */
export const CALLER_HEADER = "orch-caller";

/** Content types of a body: `lines` is one JSON message per line, `json` is one JSON value. */
export const CONTENT_TYPES = { lines: "application/x-ndjson", json: "application/json" } as const;
