// `spawn` and `tile`, done by orchd. The caller's plexer runs on this machine, so orchd admits the
// launch, places it in that plexer (or launches headless, or on a linked host), makes each
// agent's worktree, and launches every agent. The CLI waits for them to come up and reports.
import { maySpawnBelow } from "../../../policy/spawner.ts";
import { heldBackend } from "../../../backends/registry.ts";
import { terminalAttach, terminalPreparer } from "../session-agents.ts";
import { FORM_SESSION_OWNER, FORM_STDIO, type FormId } from "../../../types/form.ts";
import { prepareLaunch } from "../launch-policy.ts";
import type { LaunchPolicy } from "../../../types/policy.ts";
import { mintAgentId } from "../../../shared/agent-id.ts";
import { takesModel } from "../../../shared/harness.ts";
import { planTilePlacement } from "../../../shared/tiling.ts";
import { nextTilePlacement, readGroupLayout } from "../../../backends/tiling.ts";
import { SpawnRefusalError } from "../../../refusal.ts";
import { errorMessage } from "../../../util.ts";
import { callerSelf } from "../handlers/self.ts";
import { spawnHeadless } from "../handlers/lifecycle.ts";
import { resolveTabFor } from "../tabs.ts";
import { admitLaunchModel, resolveAdapterOrDie } from "./models.ts";
import { localAgentPlan, planSpawn, plexerRequest, selectBackend, selectSpawnForm, worktreeIntent, type SpawnAgentPlan, type SpawnSettings } from "./plan.ts";
import { admitSpawnModels, admitSpawn, assertNewSpaceGranted, assertSpaceCapacity, assertSpawnCapacity, assertSpawnPolicy, assertTabCapacity, claimSpawnNames, liveFleet, type CallerSelf } from "./admission.ts";
import { projectDirectory } from "./project.ts";
import { discardUnusedWorkspace, findGroupInSpace, growFleetIntoGroup, openFleetHome, prepareWorkspace, resolveSpawnPlacement, spawnBackend, spawnEnv, spawnOneIntoTab, type SpawnNotes } from "./placement.ts";
import { freeTabLabel, liveTabLabels } from "./tab-label.ts";
import { needsViewer, openViewers, planViewers, viewerHost } from "./viewers.ts";
import type { AgentAdapter, ExtensionRole } from "../../../types/adapter.ts";
import { agentExtension } from "../../../store/extension-rows.ts";
import type { OrchDir } from "../../../types/core.ts";
import type { Backend, CreatedHome, GroupHomeRole, GroupLayoutRole, TileFirstSplit } from "../../../types/backend.ts";
import type { BackendGroup } from "../../../protocol/shapes/spawn.ts";
import type { CreatedAgent, PreparedAgent, SpawnPlacement, TabSpawnSpec } from "../../../types/command.ts";
import type { CallerCredential } from "../../../protocol/shapes/caller.ts";
import { validProjectSettings } from "../../../settings/project.ts";
import type { AgentEnvironment } from "../../../protocol/shapes/fleet.ts";
import type { ParamsOf, ResultOf } from "../../../protocol/methods.ts";
import type { HarnessTraits } from "../../../protocol/shapes/spawn.ts";
import type { OrchSettings } from "../../../types/settings.ts";
import type { DaemonState } from "../state.ts";
import { guardOf } from "../../../grants/registry.ts";
import { globalSettings } from "../project-settings.ts";
import type { Here } from "../../../protocol/shapes/host.ts";

type SpawnResult = ResultOf<"spawn">;
/** A launch that placed its agents. */
export type SpawnedFleet = Extract<SpawnResult, { outcome: "spawned" }>;
type SpawnedAgent = SpawnedFleet["agents"][number];

/** An environment without the role a launch needs cannot do it. That is an answer, never a throw. */
function noEnvironmentRole(text: string): { outcome: "answer"; reason: "no-environment-role"; text: string } {
  return { outcome: "answer", reason: "no-environment-role", text };
}

/** Who asked, from the credential the CLI sent. A launch from no caller is refused. */
function spawner(state: DaemonState, caller: CallerCredential | undefined): CallerSelf {
  if (caller === undefined) throw new SpawnRefusalError("a spawn names its caller; this request carried no credential");
  return callerSelf(state.services.here, state.directory, { caller });
}

/** The caller's recorded place: every spawn starts from where the caller is. */
function callerEnvironment(self: CallerSelf): AgentEnvironment {
  const environment = self.view?.environment;
  if (environment === undefined) throw new SpawnRefusalError(`spawner ${self.id} has no agent row`);
  return environment;
}

/** What the CLI needs to know of a harness after a launch in `form`. An agent whose session
 *  orchd holds, including one whose terminal program attaches to it, is up when that session's
 *  link attaches. */
export function harnessTraits(adapter: AgentAdapter, form: FormId | null, extension: ExtensionRole): HarnessTraits {
  const linked = extension.bridge !== null || (form !== null && (FORM_SESSION_OWNER[form] === "orchd" || (FORM_STDIO[form] === "terminal" && terminalAttach(adapter) !== null)));
  const startup = linked ? "bridge" : extension.hooks?.reports.includes("start") ? "start" : null;
  return { id: adapter.id, startup, takesModel: takesModel(adapter, extension) };
}

/** The plan an agent launched from. A claimed name is the planned name. */
function planFor(settings: SpawnSettings, name: string): SpawnAgentPlan {
  const plan = settings.agents.find((candidate) => candidate.name === name);
  if (plan === undefined) throw new Error(`missing spawn plan for ${name}`);
  return plan;
}

/** A created agent, with the tuning its plan launched it on. */
function spawned(settings: SpawnSettings, agent: CreatedAgent): SpawnedAgent {
  const plan = planFor(settings, agent.name);
  return { ...agent, harness: plan.adapter, model: plan.model, thinking: plan.thinking };
}

/** The spawn's answer: the agents that started and what the CLI needs to watch them come up. */
function spawnedResult(orchDir: OrchDir, settings: SpawnSettings, created: readonly CreatedAgent[], fields: { headless: boolean; tab: string | null; panes: ReadonlyMap<string, string>; notes: SpawnNotes }): SpawnResult {
  // One form and one extension per harness in a spawn: `--form` names one form for every agent,
  // else each harness's default, and one settings file names the extension.
  const launches = new Map(created.map((agent) => {
    const plan = planFor(settings, agent.name);
    return [plan.adapter, { form: plan.form ?? plan.requestedForm, key: agent.key }] as const;
  }));
  const harnesses = [...launches].map(([id, { form, key }]) => {
    const adapter = resolveAdapterOrDie(id);
    return harnessTraits(adapter, form, agentExtension(orchDir, key, adapter));
  });
  return {
    outcome: "spawned",
    backend: settings.backend,
    headless: fields.headless,
    host: settings.host?.name ?? null,
    tab: fields.tab,
    requested: settings.agents.length,
    agents: created.map((agent) => spawned(settings, agent)),
    panes: [...fields.panes].map(([key, handle]) => ({ key, handle })),
    harnesses,
    notes: fields.notes,
  };
}

/** A headless agent here has no TTY to idle on: it runs its prompt and exits, so work
 *  dispatched after launch would arrive at a dead process. An agent on a linked host runs in
 *  a PTY that host's orchd holds, and idles there waiting for a dispatch like any other. */
function assertWorkUpFront(settings: SpawnSettings): void {
  if (settings.host !== null) return;
  const idleDetached = settings.agents.some((agent) => agent.form !== null && FORM_STDIO[agent.form] === "none" && !agent.prompt?.trim());
  if (idleDetached) throw new SpawnRefusalError(`a ${settings.backend} spawn needs its work up front: pass --prompt "<text>" or --file <path> (a headless agent runs it and exits)`);
}

/** The agent's first prompt and the worker header it goes out under. An agent spawned with no
 *  work idles until its first dispatch. */
function firstWork(plan: SpawnAgentPlan, context: NonNullable<ParamsOf<"spawn-headless">["worker"]>["context"]): Pick<ParamsOf<"spawn-headless">, "prompt" | "worker"> {
  if (!plan.prompt?.trim()) return { prompt: null };
  return { prompt: plan.prompt, worker: { harness: plan.adapter, context } };
}

/** A host's total is its own: agents bound for a linked host are counted and ruled on there. */
function assertHeadlessCapacity(here: Here, settingsFile: OrchSettings, settings: SpawnSettings, space: string | null, fleet: ReturnType<typeof liveFleet>): void {
  const count = settings.agents.length;
  if (settings.host === null) assertSpawnCapacity(here, settingsFile, space, count, fleet.views, fleet.presence);
  else assertSpaceCapacity(settingsFile, space, count, fleet.views, fleet.presence);
}

// Headless agents run their prompt and exit. An agent in a process orchd holds, on a linked host
// or here, is shown in a pane of the caller's own plexer.
async function executeHeadlessSpawn(state: DaemonState, params: ParamsOf<"spawn">, self: CallerSelf, settings: SpawnSettings, environment: AgentEnvironment, notes: SpawnNotes): Promise<SpawnResult> {
  const services = state.services;
  const settingsFile = services.settingsFor(projectDirectory(state.directory, self.id, settings.cwd)).settings;
  assertWorkUpFront(settings);
  // Headless agents have no placement environment; without an explicit space, use NULL
  // rather than inventing a space that the caller's environment does not belong to.
  const space = settings.space ?? null;
  const { views, presence } = liveFleet(state.services.here, state.directory);
  assertSpawnPolicy(state.services.here, settingsFile, space, settings.agents.length, views, presence, self.id);
  assertHeadlessCapacity(state.services.here, settingsFile, settings, space, { views, presence });
  const maySpawn = maySpawnBelow(self, settingsFile.fleet.max_depth);
  const viewers = await planViewers({ services, settings, environment, actor: self.id });
  const created: CreatedAgent[] = [];
  const names = claimSpawnNames(views, presence, settings.agents.map((agent) => agent.name), space);
  for (const name of names) {
    const plan = planFor(settings, name);
    const project = projectDirectory(state.directory, self.id, settings.cwd);
    // On another host, --dir names a directory there: nothing here is made or trusted for it.
    const { cwd, worktree } = plan.form === null
      ? { cwd: settings.cwd, worktree: undefined }
      : prepareWorkspace(settings.cwd, settings.worktree, name, resolveAdapterOrDie(plan.adapter), services.machine.getenv);
    try {
      // ONE key per agent, minted before launch and passed as the launch credential.
      const key = mintAgentId();
      await spawnHeadless(state, {
        form: settings.host === null ? plan.form : plan.requestedForm,
        key,
        name,
        // orchd launches the process, but the spawner is the caller.
        spawner: self.id,
        worktree,
        adapter: plan.adapter,
        cwd,
        project,
        model: plan.model,
        thinking: plan.thinking,
        ...firstWork(plan, { maySpawn, cwd, ...(worktree === undefined ? {} : { worktreeBranch: worktree.branch }), spawnerRepliable: self.id !== null }),
        readOnly: plan.readOnly,
        role: settings.worker ? "worker" : "lead",
        lane: settings.lane,
        ...(settings.host === null ? {} : { host: settings.host.name }),
        ...(params.actor === undefined ? {} : { actor: params.actor }),
      });
      // A headless agent is placed nowhere, so its key is the handle every display uses.
      created.push({ key, handle: key, name, cwd, branch: worktree?.branch ?? null });
    } catch (error: unknown) {
      // Stop asking for more, but report the agents already launched: a caller told
      // only "failed" retries the whole spawn and ends up with a duplicate fleet.
      const message = errorMessage(error);
      discardUnusedWorkspace(services.logger, settings.worktree, worktree);
      services.logger.error("spawn.failed", { backend: settings.backend, name, error: message });
      notes.push(`${settings.backend} spawn failed for ${name}: ${message}`);
      break;
    }
  }
  const panes = viewers === null
    ? new Map<string, string>()
    : await openViewers(viewers, { orchDir: state.directory, logger: services.logger, cwd: environment.cwd, notes }, viewerHost(state.services.here, settings), created.filter((agent) => needsViewer(planFor(settings, agent.name))));
  return spawnedResult(state.directory, settings, created, { headless: true, tab: null, panes, notes });
}

/** A fleet with at least one agent: the first takes the group's root place. */
type PreparedFleet = readonly [PreparedAgent, ...PreparedAgent[]];

/** Prepare each agent's launch, identity, worktree and environment before any place opens. */
async function prepareAgents(state: DaemonState, settings: SpawnSettings, names: readonly string[], project: string): Promise<PreparedFleet> {
  const prepared: PreparedAgent[] = [];
  try {
    for (const name of names) {
      const plan = localAgentPlan(planFor(settings, name));
      const adapter = resolveAdapterOrDie(plan.adapter);
      const launch = await prepareLaunch(state, { adapter, project, model: plan.model, name, readOnly: plan.readOnly, worker: settings.worker }, (message) => new SpawnRefusalError(message));
      const { cwd, worktree } = prepareWorkspace(settings.cwd, settings.worktree, name, adapter, state.services.machine.getenv);
      const key = mintAgentId();
      const env = spawnEnv(state.directory, key, adapter, plan.form, launch);
      prepared.push({ name, cwd, key, launch, env, worktree, handle: undefined });
    }
  } catch (error: unknown) {
    // No tab exists yet, so a fleet that cannot get all its worktrees leaves none behind.
    for (const item of prepared) discardUnusedWorkspace(state.services.logger, settings.worktree, item.worktree);
    throw error;
  }
  const [first, ...rest] = prepared;
  if (first === undefined) throw new SpawnRefusalError("a spawn names no agents");
  return [first, ...rest];
}

/** Create the group and hand its root place to the first prepared agent. */
async function createSpawnGroup(groupHome: GroupHomeRole, workspace: string | undefined, label: string, prepared: PreparedFleet): Promise<BackendGroup> {
  const root = prepared[0];
  try {
    const created = await groupHome.create({ workspace, cwd: root.cwd, label, env: root.env });
    root.handle = created.rootHandle;
    return created.group;
  } catch (error: unknown) {
    throw new SpawnRefusalError(`group create failed: ${errorMessage(error)}`);
  }
}

/** Place every prepared agent after the first, which already holds the group's root. A place
 *  that fails to open costs that agent, never the group. Returns each failure. */
async function placeRemainingAgents(state: DaemonState, backend: Backend, prepared: readonly PreparedAgent[], place: { groupId: string; workspace: string | undefined; firstSplit: TileFirstSplit }, notes: SpawnNotes): Promise<string[]> {
  const failures: string[] = [];
  for (const item of prepared.slice(1)) {
    try {
      const role = backend.groupLayout;
      if (!role) continue;
      const tile = await nextTilePlacement(role, place.groupId, place.firstSplit);
      if (!backend.placement) throw new Error("environment cannot place an agent");
      item.handle = (await backend.placement.open({ cwd: item.cwd, workspace: place.workspace, group: place.groupId, split: tile.split, targetHandle: tile.targetHandle, env: item.env })).handle;
    } catch (error: unknown) {
      const message = errorMessage(error);
      state.services.logger.warn("spawn.place-failed", { name: item.name, error: message });
      notes.push(`warning: could not place ${item.name}: ${message}`);
      failures.push(`could not place ${item.name}: ${message}`);
      item.handle = undefined;
    }
  }
  return failures;
}

/** What launching into a seated group needs. */
interface LaunchContext {
  readonly settings: SpawnSettings;
  readonly backend: Backend;
  readonly space: string | null;
  readonly workspace: string | undefined;
  readonly groupId: string;
  readonly self: CallerSelf;
}

/** Launch an agent into every place that opened. A launch failure costs that agent; the caller
 *  rules on what an empty result means. */
async function launchPrepared(state: DaemonState, prepared: readonly PreparedAgent[], context: LaunchContext, notes: SpawnNotes): Promise<{ created: CreatedAgent[]; failures: string[] }> {
  const { settings, backend, space, workspace, groupId, self } = context;
  const created: CreatedAgent[] = [];
  const failures: string[] = [];
  for (const item of prepared) {
    if (item.handle === undefined) continue;
    const plan = localAgentPlan(planFor(settings, item.name));
    try {
      created.push(await spawnOneIntoTab(state.services, {
        prepareTerminal: terminalPreparer(state),
        backend, adapter: resolveAdapterOrDie(plan.adapter), adapterId: plan.adapter, name: item.name, cwd: item.cwd, space, workspace, group: groupId,
        project: projectDirectory(state.directory, self.id, settings.cwd),
        form: plan.form, model: plan.model, thinking: plan.thinking, launch: item.launch,
        worktree: item.worktree, lane: settings.lane,
        spawner: self.id, owner: self.id ?? undefined,
        intoHandle: item.handle, key: item.key, env: item.env,
      }));
    } catch (error: unknown) {
      const message = errorMessage(error);
      state.services.logger.forAgent(item.key).error("spawn.launch-failed", { name: item.name, error: message });
      notes.push(`warning: could not launch agent ${item.name}: ${message}`);
      failures.push(`could not launch ${item.name}: ${message}`);
    }
  }
  return { created, failures };
}

/** Where this spawn lands, and whether it fits there. orch's own grouping and the plexer's
 *  coordinate are never interchanged: capacity, names and the agent record are orch's; the
 *  group and placement requests take the coordinate. */
async function placeSpawn(state: DaemonState, settings: SpawnSettings, backend: Backend, self: CallerSelf, environment: AgentEnvironment): Promise<SpawnPlacement> {
  const settingsFile = state.services.settingsFor(projectDirectory(state.directory, self.id, settings.cwd)).settings;
  const placement = await resolveSpawnPlacement({
    services: state.services, backend, space: settings.space ?? self.space,
    packRootId: self.view?.rootAgentId ?? null,
    callerPlexer: environment.plexer,
    callerHandle: environment.handle,
    grantNewHome: () => assertNewSpaceGranted(state.directory, self.id, settings, backend, guardOf(state.directory, globalSettings(state).grants, state.services.machine.getenv, state.services.machine.environ)),
  });
  const { views, presence } = liveFleet(state.services.here, state.directory);
  // No space is NULL, never "": a sentinel string is a space name nobody created.
  assertSpawnCapacity(state.services.here, settingsFile, placement.space, settings.agents.length, views, presence);
  return placement;
}

/** Seat the fleet in the home it was owed: the root group takes the fleet's label and the first
 *  agent takes the root place, so the home opens with the fleet in it and no empty group beside it. */
async function seatFleetInHome(backend: Backend, groupHome: GroupHomeRole, home: CreatedHome, label: string, prepared: PreparedFleet): Promise<BackendGroup> {
  await groupHome.rename(home.rootGroup, label);
  prepared[0].handle = home.rootHandle;
  const group = await findGroupInSpace(backend, home.coordinate, home.rootGroup);
  if (!group) throw new SpawnRefusalError(`${backend.id} opened home ${home.coordinate} but does not list its root group ${home.rootGroup}`);
  return group;
}

/** The group this fleet fills and the coordinate it sits at. A fleet owed a home opens one and
 *  takes its root group; any other fleet opens a group where placement put it. */
async function seatFleet(state: DaemonState, seat: { backend: Backend; groupHome: GroupHomeRole; placement: SpawnPlacement; self: CallerSelf }, settings: SpawnSettings, label: string, prepared: PreparedFleet): Promise<{ group: BackendGroup; workspace: string | undefined }> {
  const { backend, groupHome, placement, self } = seat;
  if (placement.homeToOpen === null) {
    return { group: await createSpawnGroup(groupHome, placement.workspace, label, prepared), workspace: placement.workspace };
  }
  const home = await openFleetHome({ services: state.services, backend, home: placement.homeToOpen, cwd: prepared[0].cwd, labelDirectory: settings.cwd, env: prepared[0].env, actor: self.id });
  return { group: await seatFleetInHome(backend, groupHome, home, label, prepared), workspace: home.coordinate };
}

/** Open a tab under `label`, seat the fleet in it, and launch every agent that got a place. */
async function spawnIntoNewTab(state: DaemonState, context: { self: CallerSelf; settings: SpawnSettings; backend: Backend; groupHome: GroupHomeRole; placement: SpawnPlacement }, label: string, names: readonly string[], notes: SpawnNotes): Promise<SpawnResult> {
  const { self, settings, backend, groupHome, placement } = context;
  const logger = state.services.logger;
  assertTabCapacity(settings, label, 0, names.length);
  const prepared = await prepareAgents(state, settings, names, projectDirectory(state.directory, self.id, settings.cwd));
  const { group, workspace } = await seatFleet(state, { backend, groupHome, placement, self }, settings, label, prepared);
  const placeFailures = await placeRemainingAgents(state, backend, prepared, { groupId: group.id, workspace, firstSplit: settings.tiling.first_split }, notes);
  const { created, failures } = await launchPrepared(state, prepared, { settings, backend, space: placement.space, workspace, groupId: group.id, self }, notes);
  const launched = new Set(created.map((agent) => agent.key));
  for (const item of prepared) if (!launched.has(item.key)) discardUnusedWorkspace(logger, settings.worktree, item.worktree);
  if (created.length === 0) {
    try { await groupHome.close(group.id); } catch { /* best effort */ }
    throw new SpawnRefusalError(`all spawns failed: ${[...placeFailures, ...failures].join("; ")}`);
  }
  return spawnedResult(state.directory, settings, created, { headless: false, tab: group.label ?? label, panes: new Map(), notes });
}

/** `spawn`: admit, place and launch the caller's agents. */
export async function spawnAgents(state: DaemonState, params: ParamsOf<"spawn">): Promise<SpawnResult> {
  const services = state.services;
  const self = spawner(state, params.caller);
  const project = services.settingsFor(projectDirectory(state.directory, self.id, params.cwd));
  const settingsFile = params.agents.some((agent) => agent.prompt?.trim()) ? validProjectSettings(project) : project.settings;
  // Provenance depth and pack size refuse first: before a model is admitted, a backend is
  // resolved or any space is allocated.
  const { views, presence } = liveFleet(state.services.here, state.directory);
  assertSpawnPolicy(state.services.here, settingsFile, params.space ?? self.space, params.agents.length, views, presence, self.id);
  const environment = callerEnvironment(self);
  const notes: SpawnNotes = [];
  const requested = plexerRequest(params, settingsFile, services.machine.getenv);
  const chosen = params.host === null
    ? spawnBackend(services.logger, { backend: requested.backend.id, space: params.space, backendChosen: requested.backendChosen }, environment.plexer, notes, services.machine.getenv)
    : requested.backend;
  const settings = planSpawn(admitSpawnModels(params, settingsFile, services.models, services.machine.getenv), settingsFile, maySpawnBelow(self, settingsFile.fleet.max_depth), services.machine.getenv, chosen);
  admitSpawn(state.services.here, settings);
  const partitions = new Map<string, SpawnAgentPlan[]>();
  for (const agent of settings.agents) {
    const partition = partitions.get(agent.backend.id);
    if (partition === undefined) partitions.set(agent.backend.id, [agent]);
    else partition.push(agent);
  }
  const results: SpawnedFleet[] = [];
  for (const [backend, agents] of partitions) {
    const result = await spawnPartition(state, params, self, { ...settings, backend, agents }, environment, notes);
    if (result.outcome !== "spawned") return result;
    results.push(result);
  }
  return joinSpawned(results, notes);
}

/** Several launches for one request as one result: the first one's place, and every launch's
 *  agents, panes and harnesses. `notes` are the lines the whole request reports. */
export function joinSpawned(results: readonly SpawnedFleet[], notes: readonly string[]): SpawnedFleet {
  const first = results[0];
  if (first === undefined) throw new SpawnRefusalError("spawn requires at least one agent");
  return {
    ...first,
    requested: results.reduce((sum, result) => sum + result.requested, 0),
    agents: results.flatMap((result) => result.agents),
    panes: results.flatMap((result) => result.panes),
    harnesses: results.flatMap((result) => result.harnesses),
    notes: [...notes],
    headless: results.every((result) => result.headless),
  };
}

async function spawnPartition(state: DaemonState, params: ParamsOf<"spawn">, self: CallerSelf, settings: SpawnSettings, environment: AgentEnvironment, notes: SpawnNotes): Promise<SpawnResult> {
  const services = state.services;
  const backend = settings.agents[0]?.backend;
  if (backend === undefined) throw new SpawnRefusalError("spawn requires at least one agent");
  // An environment that creates no group can place nothing: spawn headless.
  if (!backend.groupHome) return executeHeadlessSpawn(state, params, self, settings, environment, notes);
  const groupLayout = backend.groupLayout;
  if (!groupLayout) return noEnvironmentRole("this environment does not provide group layout");
  const placement = await placeSpawn(state, settings, backend, self, environment);
  const { space } = placement;
  const { views, presence } = liveFleet(state.services.here, state.directory);
  const names = claimSpawnNames(views, presence, settings.agents.map((agent) => agent.name), space);
  // `--tab <existing>` fills that tab, balancing as it fills. A home not yet open holds no tab
  // to fill. With no --tab the fleet opens a tab under a rolled label.
  const existing = settings.tab !== null && placement.homeToOpen === null ? await findGroupInSpace(backend, placement.workspace, settings.tab) : undefined;
  if (existing) {
    const project = projectDirectory(state.directory, self.id, settings.cwd);
    const launches = new Map<string, LaunchPolicy>();
    for (const name of names) {
      const plan = planFor(settings, name);
      const adapter = resolveAdapterOrDie(plan.adapter);
      launches.set(name, await prepareLaunch(state, { adapter, project, model: plan.model, name, readOnly: plan.readOnly, worker: settings.worker }, (message) => new SpawnRefusalError(message)));
    }
    assertTabCapacity(settings, existing.label ?? existing.id, (await readGroupLayout(groupLayout, existing.id)).placements.length, names.length);
    const created = await growFleetIntoGroup(services, settings, { space, workspace: placement.workspace, group: existing.id }, launches, backend, names, self, groupLayout, notes, terminalPreparer(state));
    return spawnedResult(state.directory, settings, created, { headless: false, tab: existing.label ?? existing.id, panes: new Map(), notes });
  }
  const label = settings.tab ?? freeTabLabel(await liveTabLabels(backend, views, presence));
  return await spawnIntoNewTab(state, { self, settings, backend, groupHome: backend.groupHome, placement }, label, names, notes);
}

/** The tab's tiling as it reads now: each place, the name the plexer shows for it, and its size. */
async function tabLayout(backend: Backend, role: GroupLayoutRole, group: string): Promise<Extract<ResultOf<"tile">, { outcome: "tiled" }>["layout"]> {
  const names = new Map(((await backend.placementInventory?.list()) ?? []).map((target) => [String(target.handle), target.name ?? "-"]));
  return (await readGroupLayout(role, group)).placements.map((place) => ({
    handle: String(place.handle),
    name: names.get(String(place.handle)) ?? "-",
    size: `${place.rect.width}x${place.rect.height} @${place.rect.x},${place.rect.y}`,
  }));
}

/** `tile`: add one agent to an open tab, at the spot the planner picks against the tab's live
 *  geometry. Growing a fleet is tiling one agent at a time, so `spawn` places by the same planner. */
export async function tileAgent(state: DaemonState, params: ParamsOf<"tile">): Promise<ResultOf<"tile">> {
  const services = state.services;
  const settingsFile = services.settingsFor(projectDirectory(state.directory, spawner(state, params.caller).id, params.cwd)).settings;
  const backend = selectBackend(params.plexer, settingsFile, services.machine.getenv);
  if (!backend.placementInventory) throw new SpawnRefusalError(`orch tile requires an environment that places agents; ${backend.id} places none.`);
  if (!backend.groupHome || !backend.groupLayout) return noEnvironmentRole("this environment does not provide groups");
  const { agent } = params;
  const adapter = resolveAdapterOrDie(agent.harness);
  const model = admitLaunchModel(settingsFile, agent.harness, services.models, agent.model, services.machine.getenv);
  const self = spawner(state, params.caller);
  const { views, presence } = liveFleet(state.services.here, state.directory);
  const tab = await resolveTabFor(state, backend, backend.groupHome, params.caller, params.tab);
  const layout = await readGroupLayout(backend.groupLayout, tab.id);
  // `tab.workspace` is the plexer's coordinate; orch's space is the caller's own, and the two
  // are never interchanged.
  const space = self.space;
  assertSpawnCapacity(state.services.here, settingsFile, space, 1, views, presence);
  assertTabCapacity(settingsFile, tab.label ?? tab.id, layout.placements.length, 1);
  const intent = worktreeIntent(params.worktree, settingsFile, state.services.machine.getenv);
  const project = projectDirectory(state.directory, self.id, params.cwd);
  const launch = await prepareLaunch(state, { adapter, project, model, name: agent.name, readOnly: null, worker: !maySpawnBelow(self, settingsFile.fleet.max_depth) }, (message) => new SpawnRefusalError(message));
  const { cwd, worktree } = prepareWorkspace(params.cwd, intent, agent.name, adapter, services.machine.getenv);
  const spec: TabSpawnSpec = {
    prepareTerminal: terminalPreparer(state),
    backend, adapter, adapterId: agent.harness, name: agent.name, cwd, worktree, space,
    project,
    form: selectSpawnForm(null, settingsFile.defaults.forms, adapter, backend, heldBackend).form,
    workspace: tab.workspace ?? undefined,
    group: tab.id,
    // Same planner `spawn` uses, off the same tab-wide geometry.
    placement: planTilePlacement(layout, settingsFile.tiling.first_split),
    model,
    thinking: agent.thinking,
    launch,
    lane: null,
    spawner: self.id,
    owner: self.id ?? undefined,
  };
  let created: CreatedAgent;
  try {
    created = await spawnOneIntoTab(services, spec);
  } catch (error: unknown) {
    discardUnusedWorkspace(services.logger, intent, worktree);
    throw new SpawnRefusalError(`tile failed: ${errorMessage(error)}`);
  }
  return {
    outcome: "tiled",
    tab: layout.group,
    agent: { ...created, harness: agent.harness, model, thinking: agent.thinking },
    harness: harnessTraits(adapter, spec.form, agentExtension(state.directory, created.key, adapter)),
    layout: await tabLayout(backend, backend.groupLayout, tab.id),
  };
}
