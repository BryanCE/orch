import { call, printCalls } from "../calls.ts";
import { compositionUnrecorded, resolveModelAssignments } from "../../../src/setup/composition.ts";
import { settingsFixtureValue } from "../../../test/helpers/settings.ts";
import type { AdapterId } from "../../../src/types/adapter.ts";
import type { OrchSettings } from "../../../src/types/settings.ts";

const assignments: { flags: string[]; harnesses: AdapterId[] }[] = [
  { flags: [], harnesses: [] },
  { flags: ["model"], harnesses: ["pi"] },
  { flags: ["claude=model-a"], harnesses: ["pi", "claude"] },
  { flags: ["pi=模型-v2"], harnesses: ["pi"] },
  { flags: ["pi=one", "pi=two"], harnesses: ["pi"] },
  { flags: ["unknown=model"], harnesses: ["pi"] },
  { flags: ["pi="], harnesses: ["pi"] },
  { flags: ["model", "pi=other"], harnesses: ["pi", "claude"] },
];
const calls = assignments.map(({ flags, harnesses }) =>
  call(
    "resolveModelAssignments",
    (modelFlags: readonly string[], selected: readonly AdapterId[]) => resolveModelAssignments(modelFlags, selected),
    flags,
    harnesses,
  ),
);
const unselectedSettings: OrchSettings = settingsFixtureValue();
const selectedSettings: OrchSettings = settingsFixtureValue({ defaults: { adapter: "pi" } });
calls.push(
  call("compositionUnrecorded", compositionUnrecorded, null),
  call("compositionUnrecorded", compositionUnrecorded, unselectedSettings),
  call("compositionUnrecorded", compositionUnrecorded, selectedSettings),
);

printCalls(calls);
