import { call, printCalls } from "../calls.ts";
import { numberNoun, parseNumberSetting, parseSettingValue } from "../../../src/settings/parse.ts";
import type { SettingKind, SettingSpec } from "../../../src/types/settings.ts";

/** A complete setting spec around one declared kind: parseSettingValue reads only its `type`. */
function spec(type: SettingKind): SettingSpec {
  return { key: "test.key", group: "test", help: "test", type, scope: "project", read: () => undefined };
}

type NumberKind = Extract<SettingKind, { readonly kind: "number" }>;

const numberKinds: NumberKind[] = [
  { kind: "number", whole: true },
  { kind: "number", whole: false },
  { kind: "number", whole: true, min: 1, max: 10 },
  { kind: "number", whole: false, min: 0, max: 1 },
  { kind: "number", whole: true, none: true },
  { kind: "number", whole: false, none: true, min: 0 },
];
const numberInputs = [
  "", "3", "-3", "-0", "0", "007", "3.5", "-3.25", "1.", ".5", "1e3", "none", "abc", " 3", "3 ", "10", "11", "0", "1",
  "9007199254740991", "9007199254740993", "100000000000000000000", "3\n",
];

const kinds: SettingKind[] = [
  { kind: "boolean" },
  ...numberKinds,
  { kind: "choice", choices: ["alpha", "beta"] },
  { kind: "multi", choices: ["a", "b", "c"] },
  { kind: "sinks", choices: ["webhook", "bell"], fields: {}, states: [], defaultStates: [] },
  { kind: "models" },
  { kind: "compaction" },
  { kind: "lineup" },
  { kind: "prompt" },
  { kind: "signer" },
  { kind: "text" },
  { kind: "list" },
];
const inputs = [
  "", "true", "false", "TRUE", "alpha", "beta", "gamma", "a,b", " a , b ", "a,,b", ",", "a,z", "z", "a ,b",
  "﻿a,b", "a\u0085,b", "日本", "x",
  `[{"id":"webhook"}]`, `[]`, `{}`, `null`, `[1,]`, `[{"id":"bell"} // c\n]`, `[{"id":"a","id":"b"}]`,
  `[{"id":`, "not json", `{"a":1,}`, `[1 /* c */]`, `{"a":1,"a":2}`, `"x"`, `1`, `true`,
];

const calls = [
  ...kinds.flatMap((kind) => inputs.map((input) => call("parseSettingValue", parseSettingValue, spec(kind), input))),
  ...numberKinds.flatMap((kind) => numberInputs.map((input) => call("parseNumberSetting", parseNumberSetting, kind, input))),
  ...numberKinds.map((kind) => call("numberNoun", numberNoun, kind)),
];

printCalls(calls);
