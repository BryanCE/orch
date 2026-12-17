import type { LogProc, OrchDir } from "../../src/types/core.ts";
import { machineFromProcess } from "../../src/machine.ts";
import type { Machine } from "../../src/machine.ts";
import { createServices, daemonServicesOf } from "../../src/services.ts";
import { inMemorySettingsManager } from "../../src/settings/manager.ts";
import { settingsPath } from "../../src/settings/schema.ts";
import type { DaemonServices, Services } from "../../src/types/services.ts";
import type { ModelCatalogue } from "../../src/types/adapter.ts";
import { settingsFixtureText } from "./settings.ts";
import { TEST_HERE } from "./host.ts";

export interface TestServicesOptions {
  orchDir: OrchDir;
  /** Fixture body as `writeSettingsFixture` takes it; `null` means no settings file. */
  settings?: Record<string, unknown> | null;
  proc?: LogProc;
  machine?: Machine;
  /** The model listing every harness answers; the real catalogue runs the harness to ask. */
  models?: ModelCatalogue;
}

/** A Services whose settings never touch disk. `orchDir` still points at a real temp dir for
 * everything else (presence, store, logs). */
export function testServices(options: TestServicesOptions): Services {
  const file = settingsPath(options.orchDir);
  const text = options.settings === null ? null : settingsFixtureText(options.settings);
  return createServices({ machine: options.machine ?? machineFromProcess(), orchDir: options.orchDir, settings: inMemorySettingsManager(text, file), proc: options.proc });
}

/** A model listing no harness answers, so no test runs an installed harness. */
export const NO_MODELS: ModelCatalogue = {
  read: () => "",
  warm: () => Promise.resolve(),
  forget: () => undefined,
};

/** orchd's services over {@link testServices}: the given model listing, or {@link NO_MODELS}. */
export function testDaemonServices(options: TestServicesOptions): DaemonServices {
  return daemonServicesOf(testServices(options), options.models ?? NO_MODELS, TEST_HERE);
}
