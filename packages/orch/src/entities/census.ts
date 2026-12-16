import { allBackends } from "../backends/registry.ts";
import { onAgentRefreshed } from "../store/agent-view.ts";
import { registerMemoReset } from "../store/connection.ts";
import type { Backend, BackendTarget } from "../types/backend.ts";
import type { OrchSettings } from "../types/settings.ts";
import type { AgentView } from "../protocol/shapes/fleet.ts";
import { errorMessage, forgetFailedRead } from "../util.ts";

/** What each environment answers it still holds, by handle, keyed by backend id. */
export type Census = ReadonlyMap<string, ReadonlyMap<string, BackendTarget>>;

const held = new Map<string, Promise<ReadonlyMap<string, BackendTarget>>>();
registerMemoReset(() => held.clear());
onAgentRefreshed(() => held.clear());

/** The plexers the settings enable; setup and doctor settled whether they exist. */
export function enabledBackends(settings: OrchSettings): Backend[] {
  const enabled = new Set(settings.enabled.backends);
  return allBackends().filter((backend) => enabled.has(backend.id));
}

async function listPanes(backend: Backend, inventory: NonNullable<Backend["placementInventory"]>): Promise<ReadonlyMap<string, BackendTarget>> {
  try {
    return new Map((await inventory.list()).map((target) => [String(target.handle), target]));
  } catch (error) {
    throw new Error(`${backend.id} did not list its panes: ${errorMessage(error)}. Run: orch doctor`);
  }
}

/** The enabled plexers orch has a reason to ask: the default, and each one a live agent sits in. */
function plexersInUse(settings: OrchSettings, views: ReadonlyMap<string, AgentView>): Backend[] {
  const used = new Set<string>(settings.defaults.backend === undefined ? [] : [settings.defaults.backend]);
  for (const view of views.values()) {
    if (view.endedAt === null && view.environment.plexer !== null) used.add(view.environment.plexer);
  }
  return enabledBackends(settings).filter((backend) => used.has(backend.id));
}

/** The census as orch holds it: listed once per plexer in use, trusted until an agent record changes. */
export async function heldCensus(settings: OrchSettings, views: ReadonlyMap<string, AgentView>): Promise<Census> {
  const listed = plexersInUse(settings, views).flatMap((backend) => {
    const inventory = backend.placementInventory;
    return inventory ? [heldPanes(backend, inventory).then((panes): [string, ReadonlyMap<string, BackendTarget>] => [backend.id, panes])] : [];
  });
  return new Map(await Promise.all(listed));
}

/** One plexer's panes as orch holds them: one listing, shared by every caller that asks while it runs. */
function heldPanes(backend: Backend, inventory: NonNullable<Backend["placementInventory"]>): Promise<ReadonlyMap<string, BackendTarget>> {
  const known = held.get(backend.id);
  if (known !== undefined) return known;
  const panes = listPanes(backend, inventory);
  held.set(backend.id, panes);
  forgetFailedRead(held, backend.id, panes, panes);
  return panes;
}
