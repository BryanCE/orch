import { call, printCalls } from "../calls.ts";
import { restRequestFor } from "../../../src/protocol/rest-request.ts";
import { ROUTES } from "../../../src/protocol/route-table.ts";
import type { RpcMethod } from "../../../src/protocol/methods.ts";

const request = (method: RpcMethod, params: unknown, _route: unknown) => restRequestFor(method, params);
printCalls([
  call("RestRequestFor", request, "status", { caller: { kind: "worker", id: "caller" }, history: true }, ROUTES.status),
  call("RestRequestFor", request, "agent-status", { target: "agent one" }, ROUTES["agent-status"]),
  call("RestRequestFor", request, "spawn", { agents: [] }, ROUTES.spawn),
  call("RestRequestFor", request, "agent-status", "invalid", ROUTES["agent-status"]),
  call("RestRequestFor", request, "agent-status", {}, ROUTES["agent-status"]),
]);
