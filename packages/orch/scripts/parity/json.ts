import { isRecord } from "../../src/json.ts";
import { call, printCalls } from "./calls.ts";

const values: unknown[] = [null, {}, { a: 1 }, [], "text", 3, true];
const calls = values.map((value) => call("isRecord", isRecord, value));
calls.push(call("stringify", (text: string) => JSON.stringify(text), "a b c<&>\\u2028"));
printCalls(calls);
