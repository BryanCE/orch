#!/usr/bin/env bun
/** Records the names and unknown-method refusal of orchd's complete RPC handler table. */
import { rpcHandlers } from "../../../../../src/daemon/server/handlers/table.ts";
import type { RpcHandlers } from "../../../../../src/types/daemon.ts";
import { call, printCalls } from "../../../calls.ts";
import { seededState } from "../parity-state.ts";

const { state } = seededState();
const handlers = rpcHandlers(state);

function methodNames(table: RpcHandlers): string[] {
  return Object.keys(table).sort();
}

printCalls([
  call("methodNames", () => methodNames(handlers)),
  call("unknownMethod", (method: string) => {
    const handler: unknown = Reflect.get(handlers, method);
    if (typeof handler !== "function") throw new Error("handlers[method] is not a function");
    return handler;
  }, "unknown-method"),
]);
