import { formatCapacityLine } from "../../policy/capacity.ts";
import { availableMemoryMb, formatMemoryLine } from "../../policy/memory.ts";
import { registerCaller, whoAmI, refuseNonOperatorOverride } from "../self.ts";
import { ensureDaemonOrWarn } from "../../daemon/client/reach.ts";
import { readRpc } from "../daemon.ts";
import { filterRowKeys, formatNoRowsMessage, callerScope, ownsLiveWorker } from "./options.ts";
import type { CallerScope, StatusOptions } from "./options.ts";
import { readStatusResult, resolveStatusAgent } from "./fetch.ts";
import { formatStatusTable } from "./table.ts";
import type { FleetCapacity } from "../../protocol/shapes/fleet.ts";
import type { OrchSettings } from "../../types/settings.ts";
import type { Services } from "../../types/services.ts";
import type { z } from "zod";
import { STATUS_CAPACITY_OUTPUT, STATUS_OUTPUT } from "../../protocol/output/lifecycle.ts";

/** The capacity line, from orchd's held capacity. */
async function capacityLine(services: Services, orchId: string | null, settings: OrchSettings): Promise<{ capacity: FleetCapacity; memory: { availableMb: number; floorMb: number }; line: string }> {
  const capacity = await readRpc(services, "capacity", {});
  const availableMb = availableMemoryMb();
  return {
    capacity,
    memory: { availableMb, floorMb: settings.fleet.min_free_memory_mb },
    line: `${formatCapacityLine(capacity, orchId ?? undefined)} - ${formatMemoryLine(settings, availableMb)}`,
  };
}

async function resolveCaller(services: Services): Promise<{ caller: CallerScope; orchId: string | null }> {
  await ensureDaemonOrWarn(services.orchDir, services.logger, services.machine.getenv, services.machine.environ);
  await registerCaller(services);
  const self = await whoAmI(services);
  return { caller: callerScope(self), orchId: self.id };
}

async function writeCapacityStatus(services: Services, options: StatusOptions, orchId: string | null): Promise<void> {
  const settings = services.settings.currentOrNull();
  if (settings === null) throw new Error("capacity unavailable: settings.json does not exist");
  const output = await capacityLine(services, orchId, settings);
  if (options.json) {
    const payload: z.infer<typeof STATUS_CAPACITY_OUTPUT> = { capacity: output.capacity, memory: output.memory };
    process.stdout.write(JSON.stringify(payload, null, 2) + "\n");
  } else process.stdout.write(output.line + "\n");
}

async function writeStatusRows(services: Services, options: StatusOptions, caller: CallerScope, orchId: string | null): Promise<void> {
  const result = await readStatusResult(services, options, caller, await resolveStatusAgent(services, options));
  if (options.json) {
    const rows = result.rows.map((row) => filterRowKeys(row, options.hide.columns));
    const payload: z.infer<typeof STATUS_OUTPUT> = { names: result.names, rows };
    process.stdout.write(JSON.stringify(payload, null, 2) + "\n");
    return;
  }
  const settings = services.settings.currentOrNull();
  const footer = settings === null ? null : (await capacityLine(services, orchId, settings)).line;
  if (shouldShowNoRows(options, result.rows, caller.id)) {
    process.stdout.write(formatNoRowsMessage({ otherLive: result.otherLive, roots: result.roots }));
  } else {
    process.stdout.write(formatStatusTable(result, { all: options.all, host: result.host, callerId: caller.id, human: options.human, columns: options.hide.columns, now: services.machine.now() }) + "\n");
  }
  if (footer !== null) process.stdout.write(footer + "\n");
}

function shouldShowNoRows(options: StatusOptions, rows: Parameters<typeof ownsLiveWorker>[0], callerId: string | null): boolean {
  return (options.agent === undefined && !options.all && !ownsLiveWorker(rows, callerId)) || rows.length === 0;
}

export async function cmdStatus(services: Services, options: StatusOptions): Promise<void> {
  const { caller, orchId } = await resolveCaller(services);
  if (options.all) refuseNonOperatorOverride(caller, "--all");
  if (options.capacity) return writeCapacityStatus(services, options, orchId);
  return writeStatusRows(services, options, caller, orchId);
}
