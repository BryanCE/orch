import { call, printCalls } from "../calls.ts";
import { STATUS_BY_CODE, CALLER_HEADER, CONTENT_TYPES } from "../../../src/protocol/http.ts";

printCalls([
  call("STATUS_BY_CODE", () => STATUS_BY_CODE),
  call("CALLER_HEADER", () => CALLER_HEADER),
  call("CONTENT_TYPES", () => CONTENT_TYPES),
]);
