import { call, printCalls } from "../calls.ts";
import { decodeLine, encodeLine, encodeRequest, errorResponse, parseRequest, parseRpcLine } from "../../../src/protocol/codec.ts";

const cases = [
  call("decodeLine", decodeLine, ""),
  call("decodeLine", decodeLine, "not json"),
  call("decodeLine", decodeLine, '{"kind":"reply","id":1,"result":{}}'),
  call("parseRpcLine", parseRpcLine, { kind: "reply", id: 1, result: { ok: true } }),
  call("parseRpcLine", parseRpcLine, { kind: "nope" }),
  call("encodeLine", encodeLine, { kind: "reply", id: 7, result: { ok: true } }),
  call("errorResponse", errorResponse, 7, "INVALID_REQUEST", "bad"),
  call("encodeRequest", encodeRequest, 7, "daemon-status", undefined),
  call("encodeRequest", encodeRequest, 7, "daemon-status", undefined, "once-id"),
  call("parseRpcLine", parseRpcLine, { kind: "reply", id: null, result: {} }),
  call("parseRpcLine", parseRpcLine, { kind: "reply", id: 9007199254740992, result: {} }),
  call("parseRpcLine", parseRpcLine, { kind: "error", id: 9007199254740992, error: { code: "INVALID_REQUEST", message: "bad" } }),
  call("parseRpcLine", parseRpcLine, { kind: "error", error: { code: "INVALID_REQUEST", message: "bad" } }),
  call("parseRequest", parseRequest, '{"id":9007199254740992,"method":"daemon-status"}'),
  call("parseRequest", parseRequest, '{"id":1,"method":"daemon-status"}'),
  call("parseRequest", parseRequest, '{"id":1,"method":"daemon-status","params":null}'),
  call("parseRequest", parseRequest, "{"),
  call("parseRequest", parseRequest, '{"id":"x","method":"daemon-status"}'),
  call("parseRequest", parseRequest, '{"id":1,"method":""}'),
  call("parseRequest", parseRequest, '{"id":1,"method":"missing"}'),
  call("parseRequest", parseRequest, '{"id":2,"method":"process-live","params":{"target":"worker","extra":1}}'),
  call("parseRequest", parseRequest, '{"id":3,"method":"process-live","params":{"target":"  "}}'),
  call("parseRequest", parseRequest, '{"id":4,"method":"process-live"}'),
  call("parseRequest", parseRequest, '{"id":5,"method":"process-live","params":{"target":7},"once":"k"}'),
  call("parseRequest", parseRequest, '{"id":6,"method":"process-live","params":{"target":"worker"},"once":"k"}'),
];
printCalls(cases);
