import { basename } from "node:path";
import { assertNameFree } from "../../../policy/name.ts";
import { mintAgentId } from "../../../shared/agent-id.ts";
import { headlessBackend, resolveBackend } from "../../../backends/registry.ts";
import { nextTilePlacement } from "../../../backends/tiling.ts";
import { createAgentWorktree, discardFreshWorktree, type WorktreeIntent } from "../../../worktrees/agent.ts";
import { errorMessage } from "../../../util.ts";
import { SpawnRefusalError } from "../../../refusal.ts";
import { LAUNCH_ENV } from "../../../identity/launch.ts";
import { registerSpawnedAgent } from "../../../store/spawn-registration.ts";
import { agentWaiters } from "../waiters.ts";
import type { AgentAdapter } from "../../../types/adapter.ts";
import type { LaunchPolicy } from "../../../types/policy.ts";
import type { Backend, BackendHandle, BackendSpawnOpts, CreatedHome, GroupLayoutRole, TileFirstSplit } from "../../../types/backend.ts";
import type { BackendGroup } from "../../../protocol/shapes/spawn.ts";
import type { Logger, OrchDir } from "../../../types/core.ts";
import type { DaemonContext } from "../../../types/services.ts";
import { listedHomeHandle, openHome } from "../home.ts";
import { terminalClientEnv } from "../session-agents.ts";
import type { FormId } from "../../../types/form.ts";
import type { TerminalPreparer } from "../../../types/held-session.ts";
import { projectDirectory } from "./project.ts";
import type { CreatedAgent, OpenFleetHomeRequest, SpawnPlacement, SpawnPlacementRequest, TabSpawnSpec } from "../../../types/command.ts";
import { liveFleet, type CallerSelf } from "./admission.ts";
import { resolveAdapterOrDie } from "./models.ts";
import type { HomeSubject } from "../../../types/backend.ts";
import type { AgentWorktree } from "../../../types/worktree.ts";
import { localAgentPlan, type LocalSpawnAgentPlan, type SpawnSettings } from "./plan.ts";
import type { Here } from "../../../protocol/shapes/host.ts";
import type { Machine } from "../../../machine.ts";

/** Lines a spawn reports to whoever asked for it, in the order they happened: warnings about an
 *  agent that did not come up, and why a launch went headless. */
export type SpawnNotes = string[];


/**
 * The name a home orch opens for itself carries: the directory the fleet works
 * in. A workspace called `orch/orch` says which repo is inside it; the fleet's
 * first slice name, which this used to take, said only what the first agent was
 * doing at the time.
 */
function homeName(directory: string, subject: HomeSubject): string {
  return basename(directory) || subject.id;
}

/**
 * Where this fleet goes: orch's own space and the plexer's workspace, apart.
 *
 * The coordinate a plexer hands back is NOT an orch noun. This used to return it
 * as the space id, which both printed a plexer's
 * word as a name a human chose and produced a space `requireSpace` then refused.
 *
 * E8 — an orch spawning into a plexer it is not itself inside gets its own new
 * home so its pack is visibly separate from other orchs' work and from the
 * human's own agents. Allowable, but never unmarked, and never unasked. This
 * decides that a home is owed and asks for it; {@link openFleetHome} opens it.
 *
 * A7 — a space is user-created and OPTIONAL. Nothing here mints one; with none
 * set the reachability boundary is the repo root.
 */
export async function resolveSpawnPlacement(request: SpawnPlacementRequest): Promise<SpawnPlacement> {
  const { services, backend, space, packRootId, callerPlexer, callerHandle, grantNewHome } = request;
  // A space the user named is where the agents are FILED, whether or not this
  // plexer holds a home for it. A home recorded in another plexer is not this
  // one's to drive, so its absence here is simply no coordinate.
  if (space !== null) {
    const listed = await listedHomeHandle(services, { kind: "space", id: space }, backend.id, backend.spaceHome);
    return { space, workspace: listed ?? undefined, homeToOpen: null };
  }
  // Already inside this plexer: the fleet lands beside the caller, so there is no
  // window to open and nothing to ask the human for. WHERE the caller sits is an
  // environment fact orch RECORDED at spawn or registration (Rule 11). It arrives
  // as a fact; this function probes nothing. The plexer says which of its
  // coordinates holds that place.
  if (callerPlexer !== null && callerPlexer === backend.id) {
    return { space: null, workspace: await callerCoordinate(backend, callerHandle), homeToOpen: null };
  }
  // Whether this environment can hold a home at all is read from the COMPOSED
  // ROLE, never from whether a method happens to exist (E13). Its absence is the
  // answer, not a failure (E14): the plexer places the fleet on its own default.
  if (backend.spaceHome === null || packRootId === null) return { space: null, workspace: undefined, homeToOpen: null };
  const subject: HomeSubject = { kind: "pack", id: packRootId };
  const existing = await listedHomeHandle(services, subject, backend.id, backend.spaceHome);
  if (existing !== null) return { space: null, workspace: existing, homeToOpen: null };
  const grant = grantNewHome();
  return { space: null, workspace: undefined, homeToOpen: { subject, grant } };
}

/** The plexer coordinate holding the caller's recorded place. A caller with no
 *  recorded place, or one the plexer no longer lists, resolves no coordinate;
 *  the plexer then refuses to place rather than pick a workspace of its own. */
async function callerCoordinate(backend: Backend, callerHandle: string | null): Promise<string | undefined> {
  if (callerHandle === null || backend.placementInventory === null) return undefined;
  return (await backend.placementInventory.coordinateOf(callerHandle)) ?? undefined;
}

/** Open the home {@link resolveSpawnPlacement} said this fleet is owed. The
 *  home's root place is opened under the first agent's environment, because
 *  that agent launches in it: a second group beside an empty root is the tab
 *  nobody asked for. */
export async function openFleetHome(request: OpenFleetHomeRequest): Promise<CreatedHome> {
  const { services, backend, home: { subject, grant }, cwd, labelDirectory, env, actor } = request;
  const role = backend.spaceHome;
  if (role === null) throw new SpawnRefusalError(`${backend.id} cannot open a home for this fleet`);
  try {
    return await openHome({ services, subject, plexerId: backend.id, home: role, cwd, label: homeName(labelDirectory, subject), env, grant, actor });
  } catch (error: unknown) {
    throw new SpawnRefusalError(`could not open a home for this fleet: ${errorMessage(error)}`);
  }
}

// The single spawn-into-a-group pipeline shared by `orch spawn` and `orch tile`.
// ONE key per agent: the identity is minted before launch and passed as the
// launch credential — the name and the backend handle are recorded
// beside it as plain fields, never folded into it. The caller owns error policy
// (warn-and-continue vs die); this throws on backend failure.
/** The env one agent launches into: its credential, the orch dir, and the env its launch policy sets. */
export function spawnEnv(orchDir: OrchDir, key: string, adapter: AgentAdapter, form: FormId | null, launch: LaunchPolicy): Record<string, string> {
  return { [LAUNCH_ENV]: key, ORCH_DIR: orchDir, ...launch.env, ...terminalClientEnv(adapter, form) };
}

async function resolveSpawnPlace(spec: TabSpawnSpec, env: Readonly<Record<string, string>>): Promise<BackendHandle | undefined> {
  if (!spec.placement) return spec.intoHandle;
  if (!spec.backend.placement) throw new Error("environment cannot place an agent");
  return (await spec.backend.placement.open({ cwd: spec.cwd, workspace: spec.workspace, group: spec.group, split: spec.placement.split, targetHandle: spec.placement.targetHandle, env })).handle;
}

function spawnOptsOf(orchDir: OrchDir, spec: TabSpawnSpec, key: string, env: Readonly<Record<string, string>>, thinking: NonNullable<TabSpawnSpec["thinking"]>): BackendSpawnOpts {
  return {
    form: spec.form, key, env, cwd: spec.cwd, name: spec.name, workspace: spec.workspace, group: spec.group,
    orchDir, project: spec.project, model: spec.model, thinking, allowedModels: spec.launch.allowedModels,
    tools: spec.launch.tools, workers: spec.launch.workers, worker: spec.launch.worker, extension: spec.launch.extension,
  };
}

async function launchSpawnBackend(here: Here, spec: TabSpawnSpec, opts: BackendSpawnOpts, place: BackendHandle | undefined): Promise<BackendHandle> {
  try {
    return await spec.backend.spawn(spec.adapter, { ...opts, intoHandle: place }, here);
  } catch (error: unknown) {
    if ((spec.placement !== undefined || spec.intoHandle !== undefined) && spec.backend.placement) {
      if (place !== undefined) {
        try { await spec.backend.placement.close(place); } catch { /* best effort */ }
      }
    }
    throw error;
  }
}

async function registerSpawnedTabAgent(services: DaemonContext, spec: TabSpawnSpec, key: string, handle: BackendHandle, thinking: NonNullable<TabSpawnSpec["thinking"]>): Promise<CreatedAgent> {
  // The pane opened on this machine, so its process runs on this host.
  const process = { ...await spec.backend.process.running(handle), host: services.here.host.id };
  // ONE writer for one record (2.1). This states every axis the agent has —
  // harness, plexer, handle, space, model, worktree, holder, process — because a
  // second writer filling in the rest is how the two came to disagree about
  // which record was authoritative.
  registerSpawnedAgent(services.here, services.orchDir, {
    form: spec.form,
    extension: spec.launch.extension,
    key, harnessId: spec.adapterId, backendId: spec.backend.id, placed: spec.backend.placementInventory !== null,
    handle: String(handle), cwd: spec.cwd, project: spec.project, name: spec.name, model: spec.model, thinking, space: spec.space ?? undefined,
    spawner: spec.spawner,
    owner: spec.owner,
    worktree: spec.worktree,
    readOnly: spec.launch.workers.readOnly ?? undefined,
    worker: spec.launch.worker,
    lane: spec.lane ?? undefined,
    process,
    now: services.machine.now(),
  });
  agentWaiters.changed(key);
  return { key, handle: String(handle), name: spec.name, cwd: spec.cwd, branch: spec.worktree?.branch ?? null };
}

export async function spawnOneIntoTab(services: DaemonContext, spec: TabSpawnSpec): Promise<CreatedAgent> {
  const orchDir = services.orchDir;
  const { views, presence } = liveFleet(services.here, orchDir);
  assertNameFree(views, presence, spec.name, spec.space);
  const key = spec.key ?? mintAgentId();
  const env = spec.env ?? spawnEnv(orchDir, key, spec.adapter, spec.form, spec.launch);
  const thinking = spec.thinking;
  if (thinking === undefined) throw new Error(`spawn requires a resolved thinking level for ${spec.name}`);
  const terminal = await spec.prepareTerminal(spec.adapter, spawnOptsOf(orchDir, spec, key, env, thinking));
  let handle: BackendHandle;
  try {
    const launchEnv = terminal === null ? env : { ...env, ...terminal.env };
    const place = await resolveSpawnPlace(spec, launchEnv);
    handle = await launchSpawnBackend(services.here, spec, { ...spawnOptsOf(orchDir, spec, key, launchEnv, thinking), ...(terminal === null ? {} : { program: terminal.program }) }, place);
  } catch (error: unknown) {
    terminal?.abandon();
    throw error;
  }
  const created = await registerSpawnedTabAgent(services, spec, key, handle, thinking);
  await terminal?.adopt();
  return created;
}

/** Add one agent to a group at the spot the planner picks for it against the
 *  group's live geometry. This is the whole of `orch tile`, and growing a fleet
 *  is tiling one agent at a time — the balance only holds while every agent is
 *  placed by the same planner reading the same layout. */
async function tileAgentIntoGroup(services: DaemonContext, spec: Omit<TabSpawnSpec, "placement">, firstSplit: TileFirstSplit, role: GroupLayoutRole): Promise<CreatedAgent> {
  return await spawnOneIntoTab(services, { ...spec, placement: await nextTilePlacement(role, spec.group, firstSplit) });
}

/** Where one agent works: its own worktree when the launch asked for one. */
export interface AgentWorkspace {
  readonly cwd: string;
  readonly worktree: AgentWorktree | undefined;
}

/** Make the agent's workspace and have its harness trust it. A worktree is a
 *  directory no harness has seen, so every launch path comes through here. */
export function prepareWorkspace(from: string, intent: WorktreeIntent | null, name: string, adapter: AgentAdapter, getenv: Machine["getenv"]): AgentWorkspace {
  const workspace = intent === null ? { cwd: from, worktree: undefined } : createAgentWorktree(intent, from, name);
  adapter.workspaceTrust?.preTrustWorkspace(workspace.cwd, getenv);
  return workspace;
}

/** Take back a worktree whose agent never came up, so a retry can use the name. */
export function discardUnusedWorkspace(logger: Logger, intent: WorktreeIntent | null, worktree: AgentWorktree | undefined): void {
  if (intent === null || worktree === undefined) return;
  discardFreshWorktree(worktree, intent.provider, (message) => { logger.warn("spawn.worktree-discard-failed", { message }); });
}

/** Tile one of this launch's named agents, in its own worktree when asked, on the policy its
 *  launch was prepared with. */
async function placeAgent(services: DaemonContext, settings: SpawnSettings, plan: LocalSpawnAgentPlan, launch: LaunchPolicy, place: { space: string | null; workspace: string | undefined; group: string }, backend: Backend, self: CallerSelf, role: GroupLayoutRole, prepareTerminal: TerminalPreparer): Promise<CreatedAgent> {
  const { space, workspace, group } = place;
  const name = plan.name;
  const adapter = resolveAdapterOrDie(plan.adapter);
  const { cwd, worktree } = prepareWorkspace(settings.cwd, settings.worktree, name, adapter, services.machine.getenv);
  try {
    return await tileAgentIntoGroup(services, {
    prepareTerminal,
    backend,
    adapter,
    adapterId: plan.adapter,
    form: plan.form,
    name,
    cwd,
    project: projectDirectory(services.orchDir, self.id, settings.cwd),
    space,
    workspace,
    group,
    model: plan.model,
    thinking: plan.thinking,
    launch,
    worktree,
    lane: settings.lane,
    spawner: self.id,
    owner: self.id ?? undefined,
    }, settings.tiling.first_split, role);
  } catch (error: unknown) {
    discardUnusedWorkspace(services.logger, settings.worktree, worktree);
    throw error;
  }
}

/** Fill a group with named agents, each on the policy its launch was prepared with. An agent that
 *  fails to come up is named and the rest still launch — a fleet short one worker beats no fleet. */
export async function growFleetIntoGroup(services: DaemonContext, settings: SpawnSettings, place: { space: string | null; workspace: string | undefined; group: string }, launches: ReadonlyMap<string, LaunchPolicy>, backend: Backend, names: readonly string[], self: CallerSelf, role: GroupLayoutRole, notes: SpawnNotes, prepareTerminal: TerminalPreparer): Promise<CreatedAgent[]> {
  const logger = services.logger;
  const created: CreatedAgent[] = [];
  for (const name of names) {
    const plan = settings.agents.find((agent) => agent.name === name);
    const launch = launches.get(name);
    if (plan === undefined || launch === undefined) {
      logger.warn("spawn.plan-missing", { name });
      continue;
    }
    try {
      created.push(await placeAgent(services, settings, localAgentPlan(plan), launch, place, backend, self, role, prepareTerminal));
    } catch (error: unknown) {
      const message = errorMessage(error);
      logger.warn("spawn.place-failed", { backend: backend.id, name, error: message });
      notes.push(`warning: could not place agent ${name}: ${message}`);
    }
  }
  return created;
}

/** Find a tab by id or label in the target space, for `spawn --tab <existing>`. */
/** `group.workspace` is the PLEXER's coordinate, so the match is against the
 *  workspace this spawn resolved — never against orch's space id (E10). With no
 *  coordinate resolved, any group carrying the label is the one meant. */
export async function findGroupInSpace(backend: Backend, workspace: string | undefined, target: string): Promise<BackendGroup | undefined> {
  return [...((await backend.groupHome?.list()) ?? [])].find((group) =>
    (group.id === target || group.label === target)
    && (group.workspace === null || workspace === undefined || group.workspace === workspace));
}
/**
 * Where the fleet runs is placement, never identity (Rule 11). Inside a plexer the
 * fleet lands beside the caller. A plexer the human chose — `--plexer` or
 * `settings.json` — opens its own home, and that opening is
 * what the human grants. Outside every plexer, with none chosen, the default is
 * headless: a plexer orch only probed is a window nobody asked for.
 */
export function spawnBackend(logger: Logger, settings: Pick<SpawnSettings, "backend" | "space" | "backendChosen">, callerPlexer: string | null, notes: SpawnNotes, getenv: Machine["getenv"]): Backend {
  const backend = resolveBackend({ configured: settings.backend }, getenv);
  if (!backend.groupHome || settings.space !== null) return backend;
  if (callerPlexer === backend.id) return backend;
  if (settings.backendChosen && backend.spaceHome) return backend;
  const reason = settings.backendChosen
    ? `${backend.id} cannot open a space of its own`
    : `no backend was chosen`;
  logger.warn("spawn.headless-fallback", { backend: backend.id, chosen: settings.backendChosen });
  notes.push(
    `orch is not running inside ${backend.id} and ${reason} - spawning headless. `
    + `Pass --plexer ${backend.id} or set defaults.backend to open a ${backend.id} home for these agents (the user grants it),`
    + ` or --space <space> to place them in an open space.`,
  );
  return headlessBackend;
}
