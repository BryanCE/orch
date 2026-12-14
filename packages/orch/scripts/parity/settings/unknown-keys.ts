import { call, printCalls } from "../calls.ts";
import { checkSettingsKeys, withKeys, type UnknownKey } from "../../../src/settings/unknown-keys.ts";

const calls = [
  call("withKeys", withKeys, { queue: { max_retries: 2 } }, [
    { at: ["queue", "future"], value: 7 },
    { at: ["gone", "future"], value: 8 },
    { at: ["top"], value: "模型" },
  ] satisfies UnknownKey[]),
  call("withKeys", withKeys, { a: [{ b: 1 }] }, [
    { at: ["a", "0", "future"], value: true },
    { at: ["a", "1", "future"], value: "missing parent" },
  ] satisfies UnknownKey[]),
  call("withKeys", withKeys, null, [{ at: ["key"], value: null }] satisfies UnknownKey[]),
  call("withKeys", withKeys, { kept: "yes", dropped: "no" }, [{ at: ["dropped"], value: "restored" }] satisfies UnknownKey[]),
  call("checkSettingsKeys", checkSettingsKeys, {}),
  call("checkSettingsKeys", checkSettingsKeys, { retentoin: { queue_days: 3 }, zzzz_key_from_a_newer_build: 1 }),
  call("checkSettingsKeys", checkSettingsKeys, { fleet: { max_depth: 2, spawn_cap: 3 }, future_section: { on: true } }),
  call("checkSettingsKeys", checkSettingsKeys, { settings_file: { typo_max_edits: 0 }, future: "模型" }),
];

printCalls(calls);
