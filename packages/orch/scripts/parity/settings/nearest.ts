import { call, printCalls } from "../calls.ts";
import { misspelledKey, nearestKeys } from "../../../src/settings/nearest.ts";

const keys = ["fleet.max_agents_per_pack", "fleet.max_depth", "mail.to_orch", "model", "thinking", "a_b", "a-b", "a.b", "A_B", "ab", "Ab", "a b", "a1", "b"];
const needles = ["", "model", "mdoel", "modle", "thinkin", "fleet.max_depht", "a", "A", "a_", "ab", "zzzz", "fleet.max_agnts"];
const limits = [0, 1, 3, keys.length, keys.length + 5, -1];
const maxEdits = [-1, 0, 1, 2, 5];

const calls = [
  ...needles.flatMap((needle) => limits.map((limit) => call("nearestKeys", nearestKeys, needle, keys, limit))),
  call("nearestKeys", nearestKeys, "x", [], 3),
  call("nearestKeys", nearestKeys, "x", ["x"], 0),
  call("nearestKeys", nearestKeys, "😀", ["x", "😀", "ab"], 3),
  call("nearestKeys", nearestKeys, "😀", ["x", "😀", "ab"], 1),
  call("nearestKeys", nearestKeys, "ab", ["ab", "ba", "a", "abc"], 4),
  ...needles.flatMap((needle) => maxEdits.map((edits) => call("misspelledKey", misspelledKey, needle, keys, edits))),
  call("misspelledKey", misspelledKey, "x", [], 2),
  call("misspelledKey", misspelledKey, "😀", ["x"], 1),
  call("misspelledKey", misspelledKey, "😀", ["😀x"], 1),
  call("misspelledKey", misspelledKey, "😀", ["x"], 2),
];

printCalls(calls);
