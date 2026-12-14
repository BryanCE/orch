// parity: live
import { call, printCalls } from "../calls.ts";
import { boxHostIds, hostIdentity } from "../../../src/hosts/identity.ts";

printCalls([
  call("hostIdentity", () => hostIdentity()),
  call("boxHostIds", () => boxHostIds()),
]);
