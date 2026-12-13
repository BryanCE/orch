import { isRecord } from "../../src/json.ts";
import { call, printCalls } from "./calls.ts";

const values: unknown[] = [null, {}, { a: 1 }, [], "text", 3, true];
printCalls(values.map((value) => call("isRecord", isRecord, value)));
