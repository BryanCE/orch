import { dirname } from "node:path";
import type { OrchDir } from "../../src/types/core.ts";
import { runDoctor } from "../../src/daemon/server/doctor/runner.ts";
import { createServices, daemonServicesOf } from "../../src/services.ts";
import { machineFromProcess } from "../../src/machine.ts";
import { createModelCatalogue } from "../../src/adapters/model-catalogue.ts";
import type { CheckResult } from "../../src/types/doctor.ts";
import type { PipesProvider } from "../../src/types/pipes.ts";
import { fakePipes } from "./fake-pipes.ts";
import { offline } from "./registry.ts";

/** runDoctor with no socket bound, on the settings files the test wrote under `orchDir`: doctor
 *  tests exercise the runner, never the logger or a live orchd. Bindings start on fake pipes
 *  unless a test supplies its own. */
export function runTestDoctor(orchDir: OrchDir, pipes: PipesProvider = fakePipes().provider, project: string = dirname(orchDir)): Promise<CheckResult[]> {
  const services = createServices({ machine: machineFromProcess(), orchDir });
  const daemon = daemonServicesOf(services, createModelCatalogue(orchDir, services.logger));
  return runDoctor({ ...daemon, socket: null, pipes, project, fetcher: offline });
}
