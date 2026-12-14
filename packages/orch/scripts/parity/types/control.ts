import { call, printCalls } from "../calls.ts";
import { DELIVERY_ACKS } from "../../../src/types/control.ts";

const calls = [
  call("DELIVERY_ACKS", () => DELIVERY_ACKS),
];

printCalls(calls);
