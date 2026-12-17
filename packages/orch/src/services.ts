import { createLogger, logFile } from "./log.ts";
import { envOrchDir } from "./orch-dir.ts";
import type { Machine } from "./machine.ts";
import { fileSettingsManager } from "./settings/manager.ts";
import { logLevelFor } from "./settings/read.ts";
import { detectHost } from "./host.ts";
import type { Logger, LogProc, OrchDir } from "./types/core.ts";
import type { Host } from "./types/host.ts";
import { createSettingsHandler } from "./settings/handler.ts";
import type { ModelCatalogue } from "./types/adapter.ts";
import type { DaemonServices, Services, SettingsManager } from "./types/services.ts";
import type { Here } from "./protocol/shapes/host.ts";

export interface ServicesOptions {
  machine: Machine;
  orchDir?: OrchDir;
  settings?: SettingsManager;
  logger?: Logger;
  proc?: LogProc;
  host?: Host;
}

/** Build a process's services once, at a root. Nothing below a root calls this. A client (the CLI,
 *  the web UI) runs on these; orchd adds what only it holds, its model catalogue, at its own root. */
export function createServices(options: ServicesOptions): Services {
  const orchDir = options.orchDir ?? envOrchDir(options.machine.getenv);
  const settings = options.settings ?? fileSettingsManager(orchDir, options.machine.now);
  const logger = options.logger ?? createLogger({ file: logFile(orchDir), level: logLevelFor(options.machine.getenv, settings.effective()), proc: options.proc ?? "cli" });
  const host = options.host ?? detectHost(options.machine.getenv);
  return { machine: options.machine, orchDir, settings, logger, host };
}

/** orchd's services over a client's: the settings handler composed first, as the base layer every
 *  setting is served from, the model catalogue orchd's root builds, and the host it read. Nothing below a root calls
 *  this. */
export function daemonServicesOf(client: Services, models: ModelCatalogue, here: Here): DaemonServices {
  const settingsHandler = createSettingsHandler(client.settings, (message) => client.logger.warn("config.warning", { message }), client.machine.now);
  return { ...client, settingsHandler, settingsFor: settingsHandler.forProject, models, here };
}
