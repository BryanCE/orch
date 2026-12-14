import { call, printCalls } from "../calls.ts";
import { createNotifierRegistry } from "../../../src/notify/router.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { settingsValues } from "../../../src/settings/read.ts";
import type { NotifyEntry } from "../../../src/settings/schema.ts";
import type { OrchSettings } from "../../../src/types/settings.ts";

const settings: OrchSettings = {
  ...settingsValues({}),
  runtime: "bun",
  enabled: { adapters: [], backends: [] },
};
const orchDir = orchDirAt("/unused");

/** The problems the registry finds in one configured entry. */
function validate(entry: NotifyEntry): string[] {
  return createNotifierRegistry(orchDir, settings, undefined, { warn: () => undefined }).validate(entry);
}

const entries: NotifyEntry[] = [
  { id: "desktop" },
  { id: "sound" },
  { id: "webhook", url: "https://example.test/hook" },
  { id: "webhook", url: "" },
  { id: "webhook", url: "   " },
  { id: "command", command: "echo done" },
  { id: "command", command: ["echo", "done"] },
  { id: "command", command: "" },
  { id: "command", command: "   " },
];
printCalls(entries.map((entry) => call("validate", validate, entry)));
