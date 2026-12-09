import type { OrchDir } from "../types/core.ts";
import { execFile } from "node:child_process";
import { resolveAdapter } from "../adapters/registry.ts";
import { echoesPrompts, NO_EXTENSION, takesModel } from "../shared/harness.ts";
import { agentExtension } from "../store/extension-rows.ts";
import { getBackend } from "../backends/registry.ts";
import { AgentGoneError } from "./agent-gone.ts";
import { presenceEntry } from "../presence/store.ts";
import { pendingQuestion } from "../store/question-rows.ts";
import { agentView, paneOf } from "../store/agent-view.ts";
import { admitModel } from "../policy/model.ts";
import { splitThinkingSuffix } from "../policy/thinking.ts";
import { setTuning } from "../store/interval-rows.ts";
import { awaitControlOutcome } from "./outcome.ts";
import { attachedLink, pushToLink } from "./agent-links.ts";
import { paneBoundary } from "./pane-boundary.ts";
import { sleep } from "../util.ts";
import { echoAwaited, expectEcho, type TypedPrompt } from "./echo.ts";
import type { OrchSettings } from "../types/settings.ts";
import type { Backend, BackendHandle } from "../types/backend.ts";
import type { AdapterCommand, AgentAdapter, ExtensionRole, LifecycleVerb, ModelCatalogue } from "../types/adapter.ts";
import type { BridgeAction } from "../shared/bridge-message.ts";
import type { ControlAction, ControlBoundaryOutcome } from "../types/control.ts";
import { hereIsLive } from "../process-place.ts";
import type { AgentId, HereAgent } from "../types/agent-place.ts";

/**
 * Control-plane dispatcher (L5 facade). Runs inside the daemon only; the CLI
 * reaches it over the socket via the steer/set-model RPC handlers. This module
 * is the sole invoker of adapter control strategies — nothing else may call
 * adapter.steer/answer/setModel or execute a returned AdapterCommand.
 */

/** Prompt text bound for a live agent: new work to submit, or a mid-run interjection. */
type PromptAction = Extract<ControlAction, { kind: "run" | "steer" }>;

function isPromptAction(action: ControlAction): action is PromptAction {
  return action.kind === "run" || action.kind === "steer";
}

/** Resolve the adapter recorded for a target via presence status, then the spawn registry. */
export function resolveTargetAdapter(orchDir: OrchDir, agent: AgentId): AgentAdapter | undefined {
  const harness = agentView(orchDir, agent)?.harnessId;
  if (typeof harness !== "string" || !harness) return undefined;
  return resolveAdapter(harness);
}

/** Resolve the backend and native handle addressing an agent this orchd runs. */
export function resolveTargetRoute(orchDir: OrchDir, agent: HereAgent): { backend: Backend; handle: BackendHandle } | undefined {
  // Environment owns the live native handle; the identity carries no pane
  // information at all, so the composer is the only source for it.
  const pane = paneOf(orchDir, agent);
  if (pane.plexer && pane.handle !== null) {
    const backend = getBackend(pane.plexer);
    if (backend) return { backend, handle: pane.handle };
  }
  // Without a registry row there is no pane handle to deliver to: the identity
  // id names the agent, never its backend pane.
  return undefined;
}

/** Execute an adapter-built argv machine-locally, throwing on spawn failure or nonzero exit. */
function runAdapterCommand(command: AdapterCommand, timeoutMs: number): Promise<void> {
  const [bin, ...args] = command.argv;
  if (!bin) return Promise.reject(new Error("adapter returned an empty command"));
  return new Promise((resolve, reject) => {
    const child = execFile(bin, args, { timeout: timeoutMs }, (error) => {
      if (error) reject(new Error(`${bin} failed: ${error.message}`));
      else resolve();
    });
    if (command.stdin !== undefined) child.stdin?.write(command.stdin);
    child.stdin?.end();
  });
}

/**
 * Refuse bridge delivery unless the agent is still running. A presence dir and its
 * status file both outlive the process that wrote them, so an existence-only check
 * pushes work toward a dead session: the write is "accepted", the agent sits idle
 * with no task, and the only symptom is a generic RPC timeout further up. Orch owns
 * this ruling for every harness; the adapter is named in the message, never branched on.
 */
/** The store decides liveness; a live agent whose bridge is not yet attached queues, it is not gone. */
function requireLiveAgent(orchDir: OrchDir, agent: HereAgent, adapter: AgentAdapter, action: string): void {
  if (!hereIsLive(orchDir, agent)) throw new AgentGoneError(agent.id, `${adapter.id} process is gone; ${action} needs a respawn`);
}

/**
 * A steer at an agent waiting on an answer is accepted by the bridge and then lost
 * inside the harness's blocked turn — and `Steered` printed for a dropped message
 * is worse than an error, because the orchestrator believes the question is
 * answered while the pane sits in `asking` with no transition to notice. A pending
 * question has its own primitive; refuse and name it.
 */
function refuseSteerWhileAsking(orchDir: OrchDir, target: AgentId, action: PromptAction): void {
  if (action.kind !== "steer") return;
  if (presenceEntry(orchDir, target)?.status?.state !== "asking") return;
  throw new Error(`cannot steer ${target}: it is awaiting an answer - use 'orch answer ${target} "<text>"'`);
}

function takesLinkAction(agent: HereAgent, extension: ExtensionRole, action: BridgeAction): boolean {
  return (attachedLink(agent)?.takes ?? extension.bridge?.takes)?.includes(action) === true;
}

/** The extension orch counts on in an agent's session: the one it launched. A session the human
 *  started holds a link only when its own extension opens one, so nothing waits for one there. */
function drivenExtension(orchDir: OrchDir, agent: HereAgent, adapter: AgentAdapter): ExtensionRole {
  return agentView(orchDir, agent.id)?.kind === "agent" ? agentExtension(orchDir, agent.id, adapter) : NO_EXTENSION;
}

/** The harness an agent runs and the extension its session reports through. */
interface Driven {
  readonly adapter: AgentAdapter;
  readonly extension: ExtensionRole;
}

async function deliverPrompt(orchDir: OrchDir, agent: HereAgent, driven: Driven, action: PromptAction, timeouts: OrchSettings["timeouts"]): Promise<ControlBoundaryOutcome> {
  const { adapter, extension } = driven;
  refuseSteerWhileAsking(orchDir, agent.id, action);
  const bridgeAction = action.kind === "run" ? "dispatch" : "steer";
  if (takesLinkAction(agent, extension, bridgeAction)) {
    requireLiveAgent(orchDir, agent, adapter, action.kind);
    pushToLink(agent, { id: action.id, message: { action: bridgeAction, text: action.text } });
    return { outcome: "invoke", ack: "expected" };
  }
  const command = adapter.steer({ key: agent.id, text: action.text, id: action.id });
  if (command) {
    await runAdapterCommand(command, timeouts.adapter_command_ms);
    return { outcome: "invoke", ack: "none" };
  }
  return typePrompt(orchDir, agent, extension, { id: action.id, kind: action.kind, text: action.text }, timeouts.dispatch_ack_ms);
}

/** Type the text into the agent's input. A session that reports each prompt it takes acks it that way. */
function typePrompt(orchDir: OrchDir, agent: HereAgent, extension: ExtensionRole, prompt: TypedPrompt, ackMs: number): ControlBoundaryOutcome {
  const route = resolveTargetRoute(orchDir, agent);
  // Input is the capability, not a pane: an environment that holds the agent's terminal
  // types into it as a pane would.
  const input = route?.backend.agentInput ?? null;
  if (route === undefined || (input === null && route.backend.placementInventory === null)) return { outcome: "answer", reason: "not-placed", text: `${agent.id} is placed nowhere; ${prompt.kind} does not apply.` };
  if (!input) return { outcome: "answer", reason: "no-environment-role", text: `this environment does not provide ${prompt.kind}` };
  input.submit(route.handle, prompt.text);
  if (!echoesPrompts(extension)) return { outcome: "invoke", ack: "none" };
  expectEcho(agent.id, prompt);
  setTimeout(() => { retypeIgnored(orchDir, agent, prompt); }, ackMs).unref();
  return { outcome: "invoke", ack: "echo" };
}

/** Type a prompt once more when the agent sat idle and never took it: text typed while
 *  the harness was still starting is lost. A busy agent holds it for its next turn. */
function retypeIgnored(orchDir: OrchDir, agent: HereAgent, prompt: TypedPrompt): void {
  if (!echoAwaited(prompt.id) || presenceEntry(orchDir, agent.id)?.status?.state !== "idle") return;
  const route = resolveTargetRoute(orchDir, agent);
  route?.backend.agentInput?.submit(route.handle, prompt.text);
}

/** A link applies the answer to the blocked tool call. A session whose question ends its turn takes it as its next prompt. */
function deliverAnswer(orchDir: OrchDir, agent: HereAgent, driven: Driven, action: Extract<ControlAction, { kind: "answer" }>, ackMs: number): ControlBoundaryOutcome {
  const { adapter, extension } = driven;
  const bridged = takesLinkAction(agent, extension, "answer");
  if (!bridged && !echoesPrompts(extension)) {
    return { outcome: "answer", reason: "no-environment-role", text: `cannot answer ${agent.id}: adapter ${adapter.id} takes no answers` };
  }
  requireLiveAgent(orchDir, agent, adapter, "answer");
  const questionId = pendingQuestion(orchDir, agent.id)?.id;
  if (questionId === undefined) return { outcome: "answer", reason: "not-asking", text: `${agent.id} is not asking a question` };
  if (!bridged) return typePrompt(orchDir, agent, extension, { id: action.id, kind: "answer", text: action.text }, ackMs);
  pushToLink(agent, { id: action.id, message: { action: "answer", text: action.text, questionId, optionId: action.optionId } });
  return { outcome: "invoke", ack: "expected" };
}

/**
 * Retarget an agent's model, then confirm the agent actually took it. Orch rules
 * on the allowlist here — once, for every harness — and the agent reports back
 * through the presence control outcome, so a model the harness could not resolve
 * surfaces as an error instead of a false "accepted".
 */
async function deliverModel(orchDir: OrchDir, settings: OrchSettings, catalogue: ModelCatalogue, agent: HereAgent, driven: Driven, requested: string, id: string, timeoutMs: number): Promise<ControlBoundaryOutcome> {
  const { adapter, extension } = driven;
  if (!takesModel(adapter, extension) && !takesLinkAction(agent, extension, "model")) {
    return { outcome: "answer", reason: "no-environment-role", text: `cannot set the model on ${agent.id}: adapter ${adapter.id} has no running-session model control and no link that takes one` };
  }
  // The daemon admits every caller's spec itself, so a short name from any RPC
  // client expands here exactly as it does at the CLI.
  const model = admitModel(settings, adapter, catalogue, requested);
  requireLiveAgent(orchDir, agent, adapter, "set model on");
  const command = adapter.modelControl?.setModel({ key: agent.id, model, id });
  if (command) await runAdapterCommand(command, timeoutMs);
  if (takesLinkAction(agent, extension, "model")) {
    pushToLink(agent, { id, message: { action: "model", model } });
  }
  const outcome = await awaitControlOutcome(id, timeoutMs);
  const { bare, thinking } = splitThinkingSuffix(model);
  const applied = outcome.applied;
  const reported = applied === undefined
    ? "missing applied result"
    : `${applied.model}${applied.thinking === undefined ? "" : `:${applied.thinking}`}`;
  if (applied === undefined || applied.model !== bare || applied.thinking !== thinking) {
    throw new Error(`pinned ${model}, agent reports ${reported}`);
  }
  setTuning(orchDir, agent.id, Date.now(), { model: applied.model, thinking: applied.thinking });
  return { outcome: "invoke", ack: "none" };
}

/** The backend holding a target, and its current handle. Reads the registry pane
 *  handle first, then asks a handle-owning backend — a detached agent records no
 *  pane handle at all, so only the backend can name its live one. */
function resolveBackendHandle(orchDir: OrchDir, agent: HereAgent): { backend: Backend; handle: BackendHandle } | undefined {
  const route = resolveTargetRoute(orchDir, agent);
  if (route) return route;
  const backendId = paneOf(orchDir, agent).plexer;
  const backend = backendId ? getBackend(backendId) : undefined;
  const handle = backend?.handleLookup?.handleFor(agent, orchDir);
  return backend && handle !== undefined ? { backend, handle } : undefined;
}

/**
 * Apply a session-lifecycle verb through the mechanism the target actually has.
 * A link that starts a fresh conversation takes `reset` itself. Otherwise a
 * console-backed agent is sent the text its adapter declares for the verb. An
 * agent with no console has neither a console to type into nor a session to
 * carry over — it runs the prompt it launched on and exits — so the verb is
 * refused. The branch is on the link's and the backend's declared capabilities,
 * never an id.
 */
async function deliverLifecycle(orchDir: OrchDir, agent: HereAgent, adapter: AgentAdapter, verb: LifecycleVerb): Promise<ControlBoundaryOutcome> {
  const target = agent.id;
  const reset = verb === "reset" ? attachedLink(agent)?.reset ?? null : null;
  if (reset !== null) {
    await reset();
    return { outcome: "invoke", ack: "none" };
  }
  if (adapter.lifecycleControl === null) {
    return { outcome: "answer", reason: "no-environment-role", text: `this environment does not provide ${verb}` };
  }
  const route = resolveBackendHandle(orchDir, agent);
  if (!route) throw new Error(`cannot ${verb} ${target}: no live backend handle`);
  if (!route.backend.agentInput) {
    throw new Error(`cannot ${verb} ${target}: target environment cannot take input`);
  }
  const command = adapter.lifecycleControl.lifecycleCmd(verb);
  if (!command) throw new Error(`cannot ${verb} ${target}: adapter ${adapter.id} returned no ${verb} command`);
  route.backend.agentInput.submit(route.handle, command.text);
  return { outcome: "invoke", ack: "none" };
}

/** Cancel the current turn through the attached link's abort role, which reports the turn's end,
 *  otherwise through keys, which nothing reports. */
async function deliverAbort(orchDir: OrchDir, agent: HereAgent, timeouts: OrchSettings["timeouts"]): Promise<ControlBoundaryOutcome> {
  const link = attachedLink(agent);
  if (link !== null && link.abort !== null) {
    link.abort();
    return { outcome: "invoke", ack: "expected" };
  }
  const route = resolveTargetRoute(orchDir, agent);
  const input = route?.backend.agentInput ?? null;
  const pane = route === undefined || input === null ? null : { input, handle: route.handle };
  const plan = paneBoundary(agentView(orchDir, agent.id)?.name ?? agent.id, "abort", pane, route !== undefined);
  if (plan.outcome === "answer") return plan;
  const { input: keys, handle } = plan.role;
  keys.sendKeys(handle, ["Escape"]);
  await sleep(timeouts.abort_gap_ms);
  keys.sendKeys(handle, ["Escape"]);
  return { outcome: "invoke", ack: "none" };
}

/** Apply one control action to an agent this orchd runs through its recorded adapter, failing
 *  loudly on any gap. */
export async function deliverControl(orchDir: OrchDir, settings: OrchSettings, catalogue: ModelCatalogue, agent: HereAgent, action: ControlAction): Promise<ControlBoundaryOutcome> {
  if (action.kind === "abort") return deliverAbort(orchDir, agent, settings.timeouts);
  const timeoutMs = settings.timeouts.adapter_command_ms;
  const adapter = resolveTargetAdapter(orchDir, agent.id);
  if (!adapter) throw new Error(`target ${agent.id} has no recorded adapter (presence or spawn registry)`);
  const driven: Driven = { adapter, extension: drivenExtension(orchDir, agent, adapter) };
  if (isPromptAction(action)) return deliverPrompt(orchDir, agent, driven, action, settings.timeouts);
  // Return what deliverAnswer decided. Discarding it and reporting "invoke"
  // regardless turned every boundary answer into a silent success, which is the
  // one thing E14 says an absence must never become.
  if (action.kind === "answer") return deliverAnswer(orchDir, agent, driven, action, settings.timeouts.dispatch_ack_ms);
  if (action.kind === "lifecycle") return deliverLifecycle(orchDir, agent, adapter, action.verb);
  return deliverModel(orchDir, settings, catalogue, agent, driven, action.model, action.id, timeoutMs);
}
