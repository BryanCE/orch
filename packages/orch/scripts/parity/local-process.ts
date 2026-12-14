// parity: live
import { hostedHere, hostedPid, localProcessOf, observedHere } from "../../src/local-process.ts";
import { hostIdentity } from "../../src/hosts/identity.ts";
import { call, printCalls } from "./calls.ts";
import { testHost } from "../../test/helpers/host.ts";

printCalls([
  call("observedHere", observedHere, 42, null),
  call("observedHere", observedHere, 0, null),
  call("observedHere", observedHere, 43, "token"),
  call("localProcessOf", localProcessOf, { host: testHost("not-this-host").id, pid: 42, startToken: null }),
  call("localProcessOf", localProcessOf, { host: hostIdentity().id, pid: 42, startToken: null }),
  call("hostedHere", hostedHere, 42, null),
  call("hostedPid", hostedPid, 2147483647),
]);
