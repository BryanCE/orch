import { refuseChained } from "../../../../../src/daemon/server/handlers/chained.ts";
import type { RpcRequestContext } from "../../../../../src/types/daemon.ts";
import { call, printCalls } from "../../../calls.ts";
import { hostIdFrom } from "../../../../../src/host.ts";

const screens: RpcRequestContext["screens"] = {
  open: () => undefined,
  push: () => undefined,
  source: () => ({ input: () => undefined, resize: () => undefined, refresh: () => undefined, release: () => undefined }),
  attached: () => false,
  close: () => undefined,
  closeAll: () => undefined,
};
const afterReply = (): void => undefined;
const local: RpcRequestContext = { transport: "unix", screens, afterReply };
const linked: RpcRequestContext = { transport: "unix", peer: hostIdFrom("host-a"), screens, afterReply };
printCalls([
  call("refuseChained", refuseChained, local, "host-b"),
  call("refuseChained", refuseChained, linked, "host-b"),
]);
