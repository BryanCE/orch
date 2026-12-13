import { call, printCalls } from "../calls.ts";
import { isHostId } from "../../../src/types/host.ts";

printCalls([
  call("isHostId", isHostId, "host-1"),
  call("isHostId", isHostId, ""),
  call("isHostId", isHostId, " host-1 "),
  call("isHostId", isHostId, null),
]);
