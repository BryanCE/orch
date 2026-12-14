import { call, printCalls } from "../calls.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { setupRequiredMessage } from "../../../src/commands/setup.ts";
import { projectDirectoryOf } from "../../../src/commands/settings-session.ts";
import { inMemorySettingsManager, projectSettingsManager, projectViewSettingsManager } from "../../../src/settings/manager.ts";
import { settingsPath } from "../../../src/settings/schema.ts";
import type { SettingsManager } from "../../../src/types/services.ts";

function projectDirectoryCase(kind: string, directory: string): string | null {
  const global = inMemorySettingsManager('{"schemaVersion":1,"runtime":"bun","enabled":{"adapters":["pi"],"backends":[]},"defaults":{"adapter":"pi"}}', settingsPath(orchDirAt("/tmp/orch")));
  let settings: SettingsManager = global;
  if (kind === "project") settings = projectSettingsManager(directory, global);
  if (kind === "view") settings = projectViewSettingsManager(directory, global);
  return projectDirectoryOf(settings);
}

const scopes: [string, string][] = [
  ["global", ""],
  ["project", "/work/project"],
  ["project", ""],
  ["project", "/work/模型"],
  ["view", "/work/project"],
  ["view", ""],
];
const calls = [
  ...scopes.map(([kind, directory]) => call("projectDirectoryOf", projectDirectoryCase, kind, directory)),
  ...[
    "/tmp/orch",
    "/tmp/模型/.orch",
    "",
    "/tmp/path with spaces",
    "/",
  ].map((directory) => call("setupRequiredMessage", setupRequiredMessage, orchDirAt(directory))),
];

printCalls(calls);
