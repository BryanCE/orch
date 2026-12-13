import { FOR_HOST_PARAM, ASKED_BY_PARAM, forHostAction, isLinkedRequest, originAction } from "../../../src/grants/origin.ts";
import { hostIdFrom } from "../../../src/host.ts";
import type { GrantAction } from "../../../src/types/store.ts";
import type { GrantRequest } from "../../../src/protocol/shapes/grants.ts";
import { call, printCalls } from "../calls.ts";

const action: GrantAction = { kind: "command.run", params: { command: "echo hi" } };
const request: GrantRequest = { id: "req", kind: "command.run", params: { command: "echo hi" }, requestedBy: null, requestedAt: 1 };
printCalls([
  call("constants", () => ({ askedBy: ASKED_BY_PARAM, forHost: FOR_HOST_PARAM })),
  call("originAction", originAction, action, hostIdFrom("host-a")),
  call("forHostAction", forHostAction, request, "host-b"),
  call("isLinkedRequest", isLinkedRequest, request),
  call("isLinkedRequest", isLinkedRequest, { ...request, params: { asked_by: "host-a" } }),
  call("isLinkedRequest", isLinkedRequest, { ...request, params: { for_host: "host-b" } }),
]);
