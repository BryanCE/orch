#!/usr/bin/env bun
/** Records the refusal before peer operations need a linked host, process or agent reader. */
import { requireOriginPeer, requirePeer } from "../../../../../src/daemon/server/handlers/peer.ts";
import type { OrchDir } from "../../../../../src/types/core.ts";
import type { RpcRequestContext } from "../../../../../src/types/daemon.ts";
import { call, printCalls } from "../../../calls.ts";
import { seededState } from "../state.ts";

const { orchDir } = seededState();
const context: RpcRequestContext = {
  transport: "unix",
  screens: {
    open: () => undefined,
    push: () => undefined,
    source: () => { throw new Error("unused screen source"); },
    attached: () => false,
    close: () => undefined,
    closeAll: () => undefined,
  },
  afterReply: () => undefined,
};

printCalls([
  call("requirePeer", () => requirePeer(context)),
  call("requireOriginPeer", (directory: OrchDir, request: RpcRequestContext, key: string) => requireOriginPeer(directory, request, key), orchDir, context, "nobody"),
]);
