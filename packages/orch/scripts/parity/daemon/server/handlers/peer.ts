#!/usr/bin/env bun
/** Records the refusal before peer operations need a linked host, process or agent reader. */
import { requireOriginPeer, requirePeer } from "../../../../../src/daemon/server/handlers/peer.ts";
import type { OrchDir } from "../../../../../src/types/core.ts";
import type { RpcRequestContext } from "../../../../../src/types/daemon.ts";
import { call, printCalls } from "../../../calls.ts";
import { localRequest, seededState } from "../parity-state.ts";

const { orchDir } = seededState();
const context = localRequest();

printCalls([
  call("requirePeer", () => requirePeer(context)),
  call("requireOriginPeer", (directory: OrchDir, request: RpcRequestContext, key: string) => requireOriginPeer(directory, request, key), orchDir, context, "nobody"),
]);
