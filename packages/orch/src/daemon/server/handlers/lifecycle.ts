import { prepareLaunch } from "../launch-policy.ts";
import { MS_PER_SECOND } from "../../../units.ts";
import { CommandRefusal } from "../../../refusal.ts";
import { agentSettings } from "../project-settings.ts";
import { workerText } from "../worker-header.ts";
import type { OrchDir } from "../../../types/core.ts";
import type { CallerCredential } from "../../../protocol/shapes/caller.ts";
import { selfIdentityOf, spaceOfAgent } from "../../../identity/self.ts";
import { callerKindOf } from "../../../policy/caller.ts";
import { holdsLease } from "../../../store/lease-rows.ts";
import { randomUUID } from "node:crypto";
import { FORM_SESSION_OWNER, FORM_STDIO, type FormId } from "../../../types/form.ts";
import { selectSpawnForm } from "../spawn/plan.ts";
import { hostedHere } from "../../../local-process.ts";
import { placeHere } from "../../../process-place.ts";
import { admitModel } from "../../../policy/model.ts";
import { resolveAdapter } from "../../../adapters/registry.ts";
import { headlessBackend, heldBackend, startHeldAgent } from "../../../backends/registry.ts";
import { startAttachedTerminal, startSessionAgent, terminalAttach } from "../session-agents.ts";
import { insertOutboxMessage } from "../../../store/outbox-rows.ts";
import type { AgentAdapter, ExtensionRole } from "../../../types/adapter.ts";
import { spawnExtension } from "../../../shared/harness.ts";
import type { OrchSettings } from "../../../types/settings.ts";
import type { BackendSpawnOpts } from "../../../types/backend.ts";
import { deliverControl } from "../../../control/dispatch.ts";
import { publishFromOrchd } from "../events.ts";
import { heldAgentHost } from "../status-events.ts";
import { agentView } from "../../../store/agent-view.ts";
import { setExtension } from "../../../store/extension-rows.ts";
import { agentById, endAgent, hostsRunningLiveAgents, reclaimAgent, setHarness } from "../../../store/agent-rows.ts";
import { linkedHosts } from "../../../store/host-rows.ts";
import { selectAgentStatus } from "../../../store/status-rows.ts";
import { setHandle, setTuning } from "../../../store/interval-rows.ts";
import { registerHostedAgent } from "../../../store/spawn-registration.ts";
import { presenceEntry } from "../../../presence/store.ts";
import { isAgentState } from "../../../agent-state.ts";
import { dropQuestion, pendingQuestions, questionById, questionOptionsOf, recordQuestion } from "../../../store/question-rows.ts";
import { agentWaiters, questionWaiters, statusWaiters, wakeOutbox } from "../waiters.ts";
import { governWrite } from "./write.ts";
import { openLaunchRun } from "../status-report.ts";
import { assertHostAdmits } from "../spawn/admission.ts";
import { atAgentHost, driveOnHost } from "./host.ts";
import type { LifecycleVerb } from "../../../types/adapter.ts";
import type { DaemonState } from "../state.ts";
import { errorMessage } from "../../../util.ts";
import type { ParamsOf, ResultOf } from "../../../protocol/methods.ts";
import type { NotifyEvent } from "../../../protocol/notify.ts";
import type { HostId } from "../../../types/host.ts";
import type { HereAgent } from "../../../types/agent-place.ts";
import type { PendingQuestionView } from "../../../protocol/shapes/fleet.ts";
import type { LinkedHost } from "../../../types/process.ts";
import { addTasks } from "../../../queue.ts";
import type { Here } from "../../../protocol/shapes/host.ts";

export function enqueue(state: DaemonState, params: ParamsOf<"enqueue">): ResultOf<"enqueue"> {
  const tasks = addTasks(state.directory, state.services.machine.now(), params.texts, params.opts, params.enqueuedBy, params.scope);
  state.wake.wake();
  return { tasks };
}

/** `peer` is the host whose orchd asked for this spawn over its link: the agent runs here and
 *  carries that host and its spawner as its origin. Absent: asked for on this host. */
export async function spawnHeadless(state: DaemonState, params: ParamsOf<"spawn-headless">, peer?: HostId): Promise<ResultOf<"spawn-headless">> {
  const directory = state.directory;
  const settings = state.services.settingsFor(params.project).settings;
  const key = params.key;
  const adapterId = params.adapter;
  const adapter = resolveAdapter(adapterId);
  if (!adapter) throw new Error(`cannot spawn ${key}: unknown adapter ${adapterId}`);
  // Required AND ruled on: a launch with no model runs on whatever the harness
  // defaults to, and a shorthand one gets fuzzy-matched onto whatever registry
  // entry shares a prefix. Both end with the fleet on a model nobody asked for.
  const model = admitModel(settings, adapter, state.services.models, params.model, state.services.machine.getenv);
  const thinking = params.thinking;
  if (params.host !== undefined) {
    if (peer !== undefined) throw new Error(`cannot spawn ${key}: a host's orchd asks only for a spawn here, never on a third host`);
    return spawnOnHost(state, params.host, { ...params, model });
  }
  // The host that starts the process builds the launch's policy from its own project; the asking host sends only the read-only request and the role.
  const launch = await prepareLaunch(state, { adapter, project: params.project, model, name: params.name, readOnly: params.readOnly, worker: params.role === "worker" }, (message) => new CommandRefusal(message));
  const form = spawnForm(params, settings, adapter, peer);
  const prompt = firstPrompt(state, params, spawnExtension(adapter, launch.extension, settings.timeouts.adapter_command_ms, (message) => new CommandRefusal(message), state.services.machine.getenv));
  const opts: BackendSpawnOpts = {
    form,
    key,
    name: params.name,
    worktree: params.worktree,
    env: launch.env,
    orchDir: directory,
    project: params.project,
    cwd: params.cwd,
    ...(prompt === null ? {} : { prompt }),
    model,
    thinking,
    allowedModels: launch.allowedModels,
    tools: launch.tools,
    workers: launch.workers,
    extension: launch.extension,
    worker: launch.worker,
    ...(params.lane === null ? {} : { lane: params.lane }),
  };
  if (peer !== undefined) assertHostAdmits(state.services.here, directory, settings, 1);
  // A form that needs a process orchd holds runs in a held launch; a headless form runs detached.
  if (FORM_STDIO[form] !== "none") {
    return spawnHeldLaunch(state, adapter, { ...opts, key, firstPrompt: prompt, spawner: peer === undefined ? params.spawner : null, ...(peer === undefined ? {} : { origin: { askedBy: peer, spawner: params.spawner } }) });
  }
  if (prompt === null) throw new Error(`cannot spawn ${key}: a headless agent needs its prompt at launch`);
  return spawnDetached(state.services.here, directory, adapter, { ...opts, key, spawner: params.spawner }, prompt, state.services.machine.now());
}

/** The form an agent launches in. A local spawn's plan resolved it already; only a linked host's
 *  orchd resolves it here. */
function spawnForm(params: ParamsOf<"spawn-headless">, settings: OrchSettings, adapter: AgentAdapter, peer: HostId | undefined): FormId {
  if (peer !== undefined) return selectSpawnForm(params.form, settings.defaults.forms, adapter, heldBackend, heldBackend).form;
  if (params.form === null) throw new Error(`cannot spawn ${params.key}: no form resolved by the local plan`);
  return params.form;
}

/** The first prompt, its header composed here, where the agent runs, with its project's rules. */
function firstPrompt(state: DaemonState, params: ParamsOf<"spawn-headless">, extension: ExtensionRole): string | null {
  if (params.prompt === null || params.worker === undefined) return params.prompt;
  return workerText(state, params.key, state.services.settingsFor(params.project), params.prompt, params.worker, params.readOnly === null ? {} : { readOnly: params.readOnly }, extension);
}

/** Launch a headless agent, detached. It takes its prompt at launch, not as a dispatch: its run
 *  opens here, before its first report. */
async function spawnDetached(here: Here, directory: OrchDir, adapter: AgentAdapter, opts: BackendSpawnOpts & { readonly key: string }, prompt: string, now: number): Promise<ResultOf<"spawn-headless">> {
  const handle = await headlessBackend.spawn(adapter, opts, here);
  openLaunchRun(here, directory, opts.key, prompt, now);
  const running = await headlessBackend.process.running(handle);
  return { form: opts.form, key: opts.key, backend: headlessBackend.id, handle: JSON.stringify(handle), process: hostedHere(here, running.pid, running.startToken) };
}

/** Start an agent in a form orchd holds: the form's session driver on pipes for one whose session
 *  is orchd's; a PTY for a terminal form, its terminal program attached to a session orchd holds
 *  when the harness's terminal program is a client of a server orchd drives. */
export async function spawnHeldLaunch(state: DaemonState, adapter: AgentAdapter, opts: BackendSpawnOpts & { readonly key: string; readonly firstPrompt: string | null }): Promise<ResultOf<"spawn-headless">> {
  const form = opts.form;
  const attach = terminalAttach(adapter);
  const launched = FORM_SESSION_OWNER[form] === "orchd"
    ? await startSessionAgent(state, adapter, opts, null, "new-agent")
    : FORM_STDIO[form] === "terminal" && attach !== null
      ? await startAttachedTerminal(state, adapter, attach, opts, null, "new-agent")
      : await startHeldAgent(state.services.here, state.held, adapter, opts, "new-agent");
  // A spawn with no work idles until its first dispatch.
  if (opts.firstPrompt !== null) {
    insertOutboxMessage(state.directory, { createdAt: state.services.machine.now(), id: randomUUID(), target: opts.key, payload: { action: "dispatch", text: opts.firstPrompt } });
    wakeOutbox();
    state.wake.wake();
  }
  return { form, key: opts.key, backend: heldBackend.id, ...launched };
}

/** Start an agent on a linked host: that host's orchd spawns it, runs it and records it. This
 *  orchd keeps the reference: the agent row, the host it runs on, and its spawner's lease, so
 *  the spawner holds it exactly as it holds an agent started here. Its process is that host's. */
async function spawnOnHost(state: DaemonState, hostName: string, params: ParamsOf<"spawn-headless">): Promise<ResultOf<"spawn-headless">> {
  if (params.worktree !== undefined) throw new Error(`a worktree on ${hostName} is not made yet; spawn there without --worktree`);
  if (params.cwd === undefined) throw new Error(`a spawn on ${hostName} must name the directory there to run in`);
  const link = state.hosts.link(hostName);
  const greeting = await link.requireUp();
  // Governed here already; the far orchd runs it for this host, as this host's peer.
  const { key, name, spawner, adapter, model, thinking, prompt, worker, cwd, readOnly, role, lane, form } = params;
  // The agent's project is on that host's disk: the directory there it runs in.
  const launched = await link.call("spawn-headless", { key, name, spawner, adapter, model, thinking, prompt, ...(worker === undefined ? {} : { worker }), cwd, project: params.cwd, readOnly, role, lane, form });
  registerHostedAgent(state.directory, { form: launched.form, key, harnessId: adapter, cwd: params.cwd, project: params.cwd, name, model, thinking, spawner, host: greeting.host, now: state.services.machine.now() });
  agentWaiters.changed(key);
  return launched;
}

// Throws when the agent refuses or never confirms; the RPC error carries that
// reason to the caller, so `orch model` can never print "accepted" for a model
// the agent did not take.
export async function setModel(state: DaemonState, params: ParamsOf<"set-model">): Promise<{ ok: true; applied: string }> {
  const { target, model } = params;
  governWrite(state, target, params);
  return atAgentHost(state, target, {
    here: (agent) => applyModel(state, agent, model),
    there: async (link) => {
      const { ok, applied } = await driveOnHost(state, link, { action: "model", key: target, model, actor: params.actor ?? null });
      return { ok, applied };
    },
  });
}

/** Switch the model of an agent this orchd runs, ruled on already. */
export async function applyModel(state: DaemonState, agent: HereAgent, model: string): Promise<{ ok: true; applied: string }> {
  const outcome = await deliverControl(state.services.here, state.directory, state.services.machine.now(), agentSettings(state, agent.id), state.services.models, agent, { kind: "model", model, id: randomUUID() }, state.services.machine.getenv);
  // A boundary answer is the refusal itself: reporting the model applied would hide it.
  if (outcome.outcome === "answer") throw new Error(outcome.text);
  return { ok: true, applied: model };
}

/** Apply a lifecycle verb from inside the daemon. A console-less agent is relaunched
 *  to satisfy the verb, and a relaunch must happen here: the spawner holds the new
 *  process's stdin, and only orchd outlives the agent it starts. */
/** Close is the SECOND ending verb. The process is gone; an `agent_endings` row
 *  is written, row and history stay, and only `reap` deletes. An agent that had
 *  already ended, or whose row the reaper already deleted, is left as it is and
 *  nothing is published twice: closing what is gone is a no-op, never an error. */
export function closeAgent(state: DaemonState, params: ParamsOf<"agent-closed">): { ok: true } {
  const directory = state.directory;
  const key = params.key;
  const view = agentView(directory, key);
  // Closing ends its panes here too, even for an agent that had already stopped: a pane
  // following an agent on another host would otherwise wait on a screen that never comes.
  state.hosts.endScreen(key, `${view?.name ?? key} was closed`);
  if (view?.endedAt !== null) return { ok: true };
  // The status row is the boundary: a state it does not carry, or one orch
  // does not know, means the agent had already left.
  const reported = presenceEntry(state.services.here, directory, key)?.status?.state;
  const oldState = isAgentState(reported) ? reported : "exited";
  const closedBy = params.actor !== undefined && agentView(directory, params.actor) !== null ? params.actor : null;
  endAgent(directory, key, state.services.machine.now(), closedBy);
  const event: NotifyEvent = {
    type: "closed",
    key,
    host: view.environment.host,
    space: view.environment.space ?? undefined,
    agent: view.name,
    name: view.name,
    tab: null,
    model: null,
    oldState,
    newState: "closed",
    ts: new Date(state.services.machine.now()).toISOString(),
  };
  publishFromOrchd(state, event);
  return { ok: true };
}

/** `clear-session`: give an agent a clean session where it runs, and answer once it is back and
 *  idle. Ruled on here; an agent on a linked host is cleared by that host's orchd, which waits
 *  on its own agent. */
export async function clearSession(state: DaemonState, params: ParamsOf<"clear-session">): Promise<ResultOf<"clear-session">> {
  const { target } = params;
  governWrite(state, target, params);
  return atAgentHost(state, target, {
    here: (agent) => clearHere(state, agent),
    there: async (link) => {
      const { ok } = await driveOnHost(state, link, { action: "clear", key: target, actor: params.actor ?? null });
      return { ok };
    },
  });
}

/** The next step for an agent whose turn will not end on its own. */
function abortHint(name: string): string {
  return `Run orch abort ${name} to stop its turn, then try again, or orch close ${name} and spawn a fresh agent.`;
}

/** Clear the session of an agent this orchd runs, ruled on already: the harness that comes back
 *  claims the row afresh, so the old claim goes first. Answers once the agent reports idle from
 *  a status newer than the clear; a stale idle is the old session answering for the new one. */
export async function clearHere(state: DaemonState, agent: HereAgent): Promise<ResultOf<"clear-session">> {
  const directory = state.directory;
  const key = agent.id;
  const name = agentView(directory, key)?.name ?? key;
  const before = selectAgentStatus(directory, key);
  // A session mid-turn queues the clear behind its turn, so the wait below would only time out.
  if (before?.state === "working") throw new Error(`${name} is mid-turn (working), so its session cannot be cleared. ${abortHint(name)}`);
  const sentAt = state.services.machine.now();
  reclaimAgent(directory, key);
  await applyVerb(state, agent, "reset");
  const { reset_ready_ms: readyMs, reset_poll_ms: pollMs } = state.services.settings.current().timeouts;
  const idleAfterClear = (): boolean => {
    const status = selectAgentStatus(directory, key);
    return status !== undefined
      && (before === undefined || status.updatedAt > before.updatedAt)
      && status.updatedAt >= sentAt - pollMs
      && status.state === "idle";
  };
  const ready = await statusWaiters.settledWithin([key], readyMs, idleAfterClear);
  if (!ready) {
    const last = selectAgentStatus(directory, key)?.state ?? "unknown";
    throw new Error(`Reset ${name} failed: it did not become ready within ${Math.round(readyMs / MS_PER_SECOND)}s; its last state is ${last}. ${abortHint(name)}`);
  }
  return { ok: true };
}

/** Apply a lifecycle verb to an agent this orchd runs, ruled on already. */
export async function applyVerb(state: DaemonState, agent: HereAgent, verb: LifecycleVerb): Promise<{ ok: true; verb: LifecycleVerb }> {
  const outcome = await deliverControl(state.services.here, state.directory, state.services.machine.now(), agentSettings(state, agent.id), state.services.models, agent, { kind: "lifecycle", verb }, state.services.machine.getenv);
  // A boundary answer is the refusal itself: waiting on a verb never sent only times out.
  if (outcome.outcome === "answer") throw new Error(`cannot ${verb} ${agent.id}: ${outcome.text}`);
  return { ok: true, verb };
}


export function reclaim(directory: OrchDir, params: ParamsOf<"reclaim">, now: () => number): { ok: true } {
  reclaimAgent(directory, params.target);
  const { relaunch } = params;
  if (relaunch) {
    const at = now();
    setHarness(directory, params.target, relaunch.harnessId, at);
    setExtension(directory, params.target, at, relaunch.extension);
    setTuning(directory, params.target, at, { model: relaunch.model, thinking: relaunch.thinking });
  }
  return { ok: true };
}

/** The pane moved; the agent did not become a different agent. The handle is an
 *  interval on its own axis, so the old one closes and a new one opens. */
export function moveHandle(here: Here, directory: OrchDir, params: ParamsOf<"set-handle">, now: () => number): { ok: true } {
  if (agentView(directory, params.target) === null) throw new Error(`agent ${params.target} does not exist`);
  // A handle names a pane on this machine: only an agent here has one.
  setHandle(directory, placeHere(here, directory, params.target), now(), params.handle);
  return { ok: true };
}

function changeQuestion(directory: OrchDir, agentId: string, change: () => void): { ok: true } {
  if (agentById(directory, agentId) === null) throw new Error(`question agent ${agentId} does not exist`);
  change();
  questionWaiters.changed(agentId);
  return { ok: true };
}

export function recordAgentQuestion(directory: OrchDir, params: ParamsOf<"question">): { ok: true } {
  return changeQuestion(directory, params.agentId, () => {
    recordQuestion(directory, { id: params.questionId, agentId: params.agentId, question: params.question, askedAt: params.askedAt, options: params.options, supersede: true });
  });
}

export function dropAgentQuestion(directory: OrchDir, params: ParamsOf<"drop-question">, now: () => number): { ok: true } {
  return changeQuestion(directory, params.agentId, () => dropQuestion(directory, params.questionId, now()));
}

/** Hold one request open until its question settles or the caller's wait elapses. */
export async function awaitAnswer(directory: OrchDir, params: ParamsOf<"await-answer">): Promise<ResultOf<"await-answer">> {
  let last: ResultOf<"await-answer"> = { state: "pending" };
  const settled = await questionWaiters.settledWithin([params.agentId], params.waitMs, () => {
    const row = questionById(directory, params.questionId);
    if (row === undefined || row.agentId !== params.agentId) throw new Error(`question ${params.questionId} is not a question of ${params.agentId}`);
    if (row.answeredAt === null) return false;
    if (row.answer === null) {
      last = { state: "dropped" };
      return true;
    }
    const optionId = questionOptionsOf(directory, row.id).find((option) => option.label === row.answer)?.id ?? null;
    last = { state: "answered", answer: row.answer, optionId };
    return true;
  });
  return settled ? last : { state: "pending" };
}

/** An operator sees every question; anyone else sees only the agents it holds. */
function questionVisibleTo(here: Here, directory: OrchDir, credential: CallerCredential): (row: { agentId: string }) => boolean {
  if (callerKindOf(here, directory, credential) === "operator") return () => true;
  const caller = selfIdentityOf(here, directory, credential)?.id;
  if (caller === undefined) return () => false;
  return (row) => holdsLease(directory, row.agentId, caller);
}

/** One pending question as every reader sees it, from the store of the host its agent runs on. */
export function questionView(directory: OrchDir, row: ReturnType<typeof pendingQuestions>[number]): PendingQuestionView {
  const agent = agentById(directory, row.agentId);
  return {
    questionId: row.id,
    agentId: row.agentId,
    key: row.agentId,
    name: agent?.name ?? null,
    host: heldAgentHost(directory, row.agentId),
    space: spaceOfAgent(directory, row.agentId),
    question: row.question,
    options: row.options,
    askedAt: row.askedAt,
  };
}

/** The linked hosts that run an agent this host holds a live row for: where its agents' questions and grant requests wait. */
function linkedHostsRunningAgents(state: DaemonState): LinkedHost[] {
  const names = linkedHosts(state.directory);
  return [...hostsRunningLiveAgents(state.directory, state.services.here.host.id)].flatMap((id) => {
    const host = names.get(id);
    return host === undefined ? [] : [host];
  });
}

/** What each linked host answered, and why each other host gave no answer. */
export interface LinkedAnswers<T> {
  readonly answers: readonly { readonly host: string; readonly answer: T }[];
  readonly unreachable: readonly { readonly host: string; readonly reason: string }[];
}

/** Ask each linked host running this host's agents with `ask`, all at once. A host whose ask fails is unreachable. */
export async function askLinkedHosts<T>(state: DaemonState, ask: (host: LinkedHost) => Promise<T>): Promise<LinkedAnswers<T>> {
  const asked = await Promise.all(linkedHostsRunningAgents(state).map(async (host): Promise<{ readonly host: string; readonly answer: T } | { readonly host: string; readonly reason: string }> => {
    try {
      return { host: host.name, answer: await ask(host) };
    } catch (error: unknown) {
      return { host: host.name, reason: errorMessage(error) };
    }
  }));
  return { answers: asked.flatMap((each) => "answer" in each ? [each] : []), unreachable: asked.flatMap((each) => "reason" in each ? [each] : []) };
}

/** The questions the agents on each linked host are asking, asked of that host's orchd: a
 *  question stays in the store of the host its agent runs on. A host that does not answer
 *  costs its questions only; the miss is logged. */
async function linkedQuestions(state: DaemonState): Promise<PendingQuestionView[]> {
  const { answers, unreachable } = await askLinkedHosts(state, async (host) => (await state.hosts.link(host.name).call("peer-questions", {})).questions);
  for (const missed of unreachable) state.services.logger.warn("questions.host-unanswered", { host: missed.host, error: missed.reason });
  return answers.flatMap(({ answer }) => answer);
}

export async function listPendingQuestions(state: DaemonState, params: ParamsOf<"questions">): Promise<{ questions: PendingQuestionView[] }> {
  const directory = state.directory;
  const visible = questionVisibleTo(state.services.here, directory, params.caller);
  const here = pendingQuestions(directory).filter(visible).map((row) => questionView(directory, row));
  const there = (await linkedQuestions(state)).filter(visible);
  return { questions: [...here, ...there].sort((left, right) => right.askedAt - left.askedAt) };
}
