import * as util from "../../src/util.ts";
import { call, printCalls } from "./calls.ts";

const record = { nested: [1, "λ"] };
printCalls([
  call("stringify", (text: string) => JSON.stringify(text), "a b c<&>\\u2028"),
  call("valueAtPath", util.valueAtPath, record, ["nested", 1]),
]);
