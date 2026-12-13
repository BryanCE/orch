import { call, printCalls } from "../calls.ts";
import { registeredSetting } from "../../../src/settings/registry.ts";

const keys = [
  "runtime",
  "notify",
  "defaults.adapter",
  "defaults.models",
  "workers.compact_at_tokens",
  "council.models",
  "orchs.append_system_prompt",
  "queue.max_retries",
  "skills.link",
  "nope",
  "",
];

printCalls(keys.map((key) => call("registeredSetting", registeredSetting, key)));
