#!/usr/bin/env bun
import { daemonServicesOf } from "../../src/services.ts";
import { createLogger } from "../../src/log.ts";
import { fileSettingsManager } from "../../src/settings/manager.ts";
import { orchDirAt } from "../../src/orch-dir.ts";
import type { Host } from "../../src/types/host.ts";
import type { ModelCatalogue } from "../../src/types/adapter.ts";
import type { Services } from "../../src/types/services.ts";
import { call, printCalls } from "./calls.ts";

const orchDir = orchDirAt("/work/project");
const settings = fileSettingsManager(orchDir);
const logger = createLogger({ file: "/work/project/orch.log", level: "info", proc: "cli" });
const host: Host = { os: "linux", wsl: false };
const client: Services = { orchDir, settings, logger, host };
const models: ModelCatalogue = {
  read: (bin, argv, stdin) => JSON.stringify({ bin, argv, stdin: stdin ?? null }),
  warm: () => Promise.resolve(),
  forget: () => undefined,
};
const daemon = daemonServicesOf(client, models);

printCalls([
  call("daemonServicesOf", () => ({
    orchDir: daemon.orchDir,
    host: daemon.host,
    settingsFile: daemon.settings.file,
    settingsScope: daemon.settings.scope.kind,
    model: daemon.models.read("agent", ["models"], "fixed"),
  })),
]);
