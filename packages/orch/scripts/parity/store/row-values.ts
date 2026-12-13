import { nullableJsonText, setNonNullField } from "../../../src/store/row-values.ts";
import { call, printCalls } from "../calls.ts";

const record: { present: string | null } = { present: "old" };
const calls = [
  call("nullableJsonText", nullableJsonText, { text: "héllo" }),
  call("nullableJsonText", nullableJsonText, undefined),
  call("setNonNullField", (value: string | null) => { setNonNullField(record, "present", value); return { ...record }; }, null),
  call("setNonNullField", (value: string | null) => { setNonNullField(record, "present", value); return { ...record }; }, "set"),
];
printCalls(calls);
