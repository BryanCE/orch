import { call, printCalls } from "../calls.ts";
import { STATUS_BY_CODE, METHOD_ERROR_CODES, CALLER_HEADER, CONTENT_TYPES } from "../../../src/protocol/http.ts";

printCalls([
  call("STATUS_BY_CODE", () => STATUS_BY_CODE),
  call("METHOD_ERROR_CODES", () => METHOD_ERROR_CODES),
  call("CALLER_HEADER", () => CALLER_HEADER),
  call("CONTENT_TYPES", () => CONTENT_TYPES),
]);
