import { call, printCalls } from "../../calls.ts";
import { isJsonValue } from "../../../../src/protocol/shapes/json.ts";

printCalls([null, true, 1, "text", [], [null, { ok: true }], { nested: [1] }, undefined, Number.NaN, new Date()].map((value) => call("isJsonValue", isJsonValue, value)));
