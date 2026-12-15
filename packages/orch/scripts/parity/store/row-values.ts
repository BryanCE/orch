import { nullableJsonText } from "../../../src/store/row-values.ts";
import { call, printCalls } from "../calls.ts";

const calls = [
  call("nullableJsonText", nullableJsonText, { text: "héllo" }),
  call("nullableJsonText", nullableJsonText, undefined),
];
printCalls(calls);
