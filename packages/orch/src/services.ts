import { createLogger, logFile } from "./log.ts";
import { envOrchDir } from "./orch-dir.ts";
import { fileSettingsManager } from "./settings/manager.ts";
import { logLevelFor } from "./settings/read.ts";
import { detectHost } from "./host.ts";
import type { Logger, LogProc, OrchDir } from "./types/core.ts";
import type { Host } from "./types/host.ts";
import { SETTINGS_DEFAULTS, type TunedSettings } from "./settings/schema.ts";
import { createSettingsHandler } from "./settings/handler.ts";
import type { ModelCatalogue } from "./types/adapter.ts";
import type { DaemonServices, Services, SettingsManager } from "./types/services.ts";

export interface ServicesOptions {
  orchDir?: OrchDir;
  settings?: SettingsManager;
  logger?: Logger;
  proc?: LogProc;
  host?: Host;
}

/** The logger must exist even when settings are malformed, so the malformed file can be
 * reported; a parse failure here reads as "no settings" for the log level only. */
function settingsForLogLevel(settings: SettingsManager): TunedSettings {
  try {
    return settings.effective();
  } catch {
    return SETTINGS_DEFAULTS;
  }
}

/** Build a process's services once, at a root. Nothing below a root calls this. A client (the CLI,
 *  the web UI) runs on these; orchd adds what only it holds, its model catalogue, at its own root. */
export function createServices(options: ServicesOptions = {}): Services {
  const orchDir = options.orchDir ?? envOrchDir();
  const settings = options.settings ?? fileSettingsManager(orchDir);
  const logger = options.logger ?? createLogger({ file: logFile(orchDir), level: logLevelFor(settingsForLogLevel(settings)), proc: options.proc ?? "cli" });
  const host = options.host ?? detectHost();
  return { orchDir, settings, logger, host };
}

/** orchd's services over a client's: the settings handler composed first, as the base layer every
 *  setting is served from, and the model catalogue orchd's root builds. Nothing below a root calls
 *  this. */
export function daemonServicesOf(client: Services, models: ModelCatalogue): DaemonServices {
  const settingsHandler = createSettingsHandler(client.settings, (message) => client.logger.warn("config.warning", { message }));
  return { ...client, settingsHandler, settingsFor: settingsHandler.forProject, models };
}
