import { subscriberBehind } from "../../../../src/daemon/server/rpc.ts";
import { call, printCalls } from "../../calls.ts";

const calls = [
  call("subscriberBehind", subscriberBehind, 0, undefined),
  call("subscriberBehind", subscriberBehind, 0, 0),
  call("subscriberBehind", subscriberBehind, 1, 0),
  call("subscriberBehind", subscriberBehind, 4, 4),
  call("subscriberBehind", subscriberBehind, 5, 4),
  call("subscriberBehind", subscriberBehind, 8_388_608, 8_388_608),
  call("subscriberBehind", subscriberBehind, 8_388_609, 8_388_608),
  call("subscriberBehind", subscriberBehind, 10, undefined),
];

printCalls(calls);
