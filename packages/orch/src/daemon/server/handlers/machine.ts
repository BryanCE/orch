// What doctor, setup and `orch notify test` ask orchd to do on this machine: run doctor's checks
// and fixes, probe and install prerequisites, install integrations, probe and test notifiers.
import { applyFixes, applyFixesUntilSettled, runDoctor } from "../doctor/runner.ts";
import { probeNotifiers } from "../notifier-probe.ts";
import { setupInstall, setupIntegrate, setupPrerequisites } from "../setup.ts";
import { deliver } from "../../../notify/router.ts";
import { notifySinkLabel } from "../../../notify/format.ts";
import { allBackends } from "../../../backends/registry.ts";
import type { CheckResult } from "../../../types/doctor.ts";
import type { NotifyEvent } from "../../../protocol/notify.ts";
import type { ParamsOf, ResultOf } from "../../../protocol/methods.ts";
import type { DaemonState } from "../state.ts";
import type { RpcHandler, RpcRequestContext } from "../../../types/daemon.ts";
import { forwardTo } from "./chained.ts";

/** Doctor's checks, run by orchd on itself and this machine; with `fix`, its fixes too. */
export async function doctorRun(state: DaemonState, params: ParamsOf<"doctor">): Promise<ResultOf<"doctor">> {
  const { orchDir, logger, models, settingsFor, settingsHandler } = state.services;
  const run = (): Promise<CheckResult[]> => runDoctor(state.services.here, { project: params.project, orchDir, logger, models, settingsFor, machine: state.services.machine, host: state.services.host, socket: state.server?.transport ?? null, pipes: state.pipes, fetcher: fetch });
  // A fix may have written a settings file: load every one before checking again, as an edit would.
  const rerun = (): Promise<CheckResult[]> => {
    settingsHandler.reload();
    return run();
  };
  const initial = await run();
  if (!params.fix) return { results: initial, changes: [] };
  if (params.only === undefined) {
    const { results, applied } = await applyFixesUntilSettled(initial, rerun);
    return { results, changes: applied };
  }
  const named = new Set(params.only);
  const { applied } = applyFixes(initial.filter((result) => named.has(result.id)));
  return { results: await rerun(), changes: applied };
}

/** Send one test event in `state` to every configured sink; each answers whether it delivered. */
export async function notifyTest(state: DaemonState, params: ParamsOf<"notify-test">): Promise<ResultOf<"notify-test">> {
  const { orchDir, logger } = state.services;
  const settings = state.services.settings.current();
  const event: NotifyEvent = {
    type: "transition",
    key: "test:notify",
    // A test event about no agent, sent from this machine.
    host: state.services.here.host,
    agent: "notify-test",
    tab: "notify",
    model: "test:medium",
    oldState: "working",
    newState: params.state,
    task: "orch notify test",
    ts: new Date(state.services.machine.now()).toISOString(),
  };
  const results = await Promise.all(settings.notify.map(async (sink) => ({ sink: notifySinkLabel(sink), ok: await deliver(orchDir, settings, sink, event, state.services.machine.getenv, logger) })));
  return { results };
}

type MachineMethod = "doctor" | "setup-prerequisites" | "setup-install" | "setup-integrate" | "notifier-probe" | "plexers-available" | "notify-test";

export function machineHandlers(state: DaemonState): { readonly [M in MachineMethod]: RpcHandler<M> } {
  return {
    doctor: (params) => doctorRun(state, params),
    "setup-prerequisites": (params) => setupPrerequisites(params, state.services.machine.getenv),
    "setup-install": (params) => setupInstall(state.services.logger, params, state.services.machine.getenv),
    "setup-integrate": (params) => setupIntegrate(state.services, params, state.services.machine.getenv),
    "notifier-probe": async (params, _emit, context: RpcRequestContext) => {
      if (params.host !== null) {
        return await forwardTo(state, context, params.host, "notifier-probe", { host: null });
      }
      return { choices: await probeNotifiers(state.services.settings.currentOrNull(), state.services.machine.getenv, state.services.host.wsl) };
    },
    "plexers-available": () => ({
      plexers: allBackends().filter((backend) => backend.isAvailable(state.services.machine.getenv)).map((backend) => backend.id),
      recommended: allBackends().filter((backend) => backend.install.recommended === true).map((backend) => backend.id),
    }),
    "notify-test": (params) => notifyTest(state, params),
  };
}
