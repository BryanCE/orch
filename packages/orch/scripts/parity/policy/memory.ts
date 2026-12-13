import { call, printCalls } from "../calls.ts";
import { SETTINGS_DEFAULTS } from "../../../src/settings/schema.ts";
import { formatMemoryLine, memoryRefusal } from "../../../src/policy/memory.ts";
import type { OrchSettings } from "../../../src/types/settings.ts";
const calls = [];
const settings: Pick<OrchSettings, "fleet"> = {
  fleet: { ...SETTINGS_DEFAULTS.fleet, max_agents_per_space: {}, min_free_memory_mb: 64 },
};
for (const available of [0, 64, 128]) {
  calls.push(call("memoryRefusal", memoryRefusal, settings, available));
  calls.push(call("formatMemoryLine", formatMemoryLine, settings, available));
}
printCalls(calls);
