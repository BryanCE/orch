import { ARROW, collapse, errorMessage } from "../util.ts";
import { EXIT_CODES } from "../protocol/cli.ts";
import { truncate } from "../text.ts";
import { writeDelivery, type Delivery } from "../shared/delivery.ts";
import { displayName } from "../shared/display-name.ts";
import { refuseForeignHolder, resolveEntity, resolveLifecycle, resolveOwnedTarget, targetName, type ResolvedTarget } from "./resolve.ts";
import { renameAgent, renamedLine } from "./lifecycle/rename.ts";
import type { ResultOf } from "../protocol/methods.ts";
import type { ChromeOutcome } from "../protocol/shapes/pane.ts";
import { modelSpec } from "../policy/thinking.ts";
import { workerHeaderContextOf } from "../policy/spawner.ts";
import { callDaemon, governanceFlags, readRpc, writeRpc } from "./daemon.ts";
import { parseCommand, twoWords } from "./registry.ts";
import type { Invocation } from "../cli/spec.ts";
import { usageError } from "../cli/usage.ts";
import { die } from "./target.ts";
import { humanResult } from "./results.ts";
import { readAgentThroughOrchd } from "./agent-read.ts";
import { readFleet } from "./fleet.ts";
import { matchOrchs, readOrchs } from "./orchs.ts";
import { registeredId, whoAmI, refuseNonOperatorOverride, type CallerSelf } from "./self.ts";
import { callerCredential } from "../identity/credential.ts";
import { adapterIdOrDie, agentAdapter, agentFlags } from "./selection.ts";
import { taskWithReferences } from "../worker-prompt.ts";
import { clearSession } from "./lifecycle/reset.ts";
import { admitModel, pinModels, refuseModelChange } from "./spawn/models.ts";
import { contextReference, readPromptFile } from "./prompt-file.ts";
import type { Services } from "../types/services.ts";
import type { AdapterId } from "../types/adapter.ts";
import type { ThinkingLevel } from "../types/policy.ts";
import type { AgentFlags, DispatchToAgentOptions, WriteGovernance } from "../types/command.ts";
import type { Entity } from "../protocol/shapes/fleet.ts";
import type { AgentView } from "../protocol/shapes/fleet.ts";
import type { DeliveryAck } from "../types/control.ts";
import { NO_TUNING, type Tuning } from "../policy/tuning.ts";
import { requestedModel, resolveTuningOrDie } from "../shared/tuning.ts";
import { z } from "zod";
import { DISPATCH_OUTPUT, MESSAGE_REFUSED_OUTPUT, MESSAGE_SENT_OUTPUT, MODEL_OUTPUT, PIPE_OUTPUT } from "../protocol/output/control.ts";

type DispatchFlags = AgentFlags & {
  raw: boolean;
  json: boolean;
  /** Path the prompt body is read from, or "-" for stdin. Unset means the positionals are the prompt. */
  promptFile?: string;
  /** Where the agent's context lives; each `--with` adds one. Orch checks each exists and never reads it. */
  withPaths: readonly string[];
  /** Send the work onto the session the agent already has, instead of a clean one. */
  keepContext: boolean;
  positional: readonly string[];
  rename?: string;
};

interface DispatchSettings {
  adapter: AdapterId;
  /** Set only when this dispatch named a model; null leaves the agent on the one it spawned with. */
  model: string | null;
  raw: boolean;
  json: boolean;
  ent: Entity;
  view: AgentView | null;
  /** What the caller called the agent back to itself: its handle, else its key. */
  handle: string;
  prompt: string;
  keepContext: boolean;
}

/** A target a drive verb may take from a live holder with --steal. */
function resolveDriveTarget(services: Services, self: CallerSelf, target: string, gov: WriteGovernance): Promise<ResolvedTarget> {
  return resolveOwnedTarget(services, self, target, { crossSpace: gov.crossSpace, override: gov.steal });
}

export function pipedText(sourceName: string, instruction: string, result: string): string {
  return `[piped from ${sourceName}] ${instruction ? instruction + "\n" : ""}${result}`;
}

function deliveryResult(result: ResultOf<"message"> | ResultOf<"dispatch">, identity: Pick<Delivery, "target" | "name" | "action">): Delivery {
  return { ...identity, id: result.id, ack: result.ack };
}

function reportDelivery(result: ResultOf<"message"> | ResultOf<"dispatch">, identity: Pick<Delivery, "target" | "name" | "action">, options: { json: boolean; suffix?: string }): void {
  const delivery = deliveryResult(result, identity);
  if (options.json && identity.action === "pipe") {
    const output: z.infer<typeof PIPE_OUTPUT> = { ...delivery, action: "pipe" };
    process.stdout.write(`${JSON.stringify(output)}\n`);
    return;
  }
  if (options.json && identity.action === "dispatch") {
    const output: z.infer<typeof DISPATCH_OUTPUT> = { ...delivery, action: "dispatch" };
    process.stdout.write(`${JSON.stringify(output)}\n`);
    return;
  }
  if (options.json && (identity.action === "message" || identity.action === "answer")) {
    const output: z.infer<typeof MESSAGE_SENT_OUTPUT> = { ...delivery, action: identity.action };
    process.stdout.write(`${JSON.stringify(output)}\n`);
    return;
  }
  writeDelivery(delivery, options);
}

export async function cmdPipe(services: Services, args: string[]) {
  const self = await whoAmI(services);
  const invocation = parseCommand("pipe", args);
  const { flags } = invocation;
  const json = flags.has("--json");
  const [src, dst] = twoWords(invocation);
  const instruction = invocation.positional.slice(2).join(" ");
  void self;
  const resolvedSource = await resolveEntity(services, src);
  const sourceKey = resolvedSource.entity.key;
  const { reading } = await readAgentThroughOrchd(services, sourceKey, { kind: "result" });
  const resultTextValue = reading.lookup.kind === "found" ? humanResult(reading.lookup.payload) : null;
  if (!resultTextValue) die(`No result text available for "${src}".`);
  const resolvedDestination = await resolveEntity(services, dst);
  const destinationKey = resolvedDestination.entity.key;
  const sourceName = targetName(resolvedSource);
  const text = pipedText(sourceName, instruction, resultTextValue);
  const result = await writeRpc(services, "message", { target: destinationKey, text });
  reportDelivery(result, { target: destinationKey, name: targetName(resolvedDestination), action: "pipe" }, { json, suffix: ` from ${sourceName}` });
}

async function readMessage(services: Services, invocation: Invocation): Promise<void> {
  const [code] = invocation.positional;
  if (code === undefined || invocation.positional.length > 1) throw usageError(invocation);
  const mail = await readRpc(services, "mail-text", { caller: callerCredential(), code });
  process.stdout.write(invocation.flags.has("--json") ? `${JSON.stringify(mail)}\n` : `${mail.text}\n`);
}

type MessageOutcome =
  | { readonly kind: "sent"; readonly key: string; readonly name: string; readonly result: ResultOf<"message"> }
  | { readonly kind: "refused"; readonly key: string; readonly name: string; readonly reason: string };

/** The one paired leading orch working in the project or directory a target names. */
async function pairedOrchIn(services: Services, target: string, unresolved: unknown): Promise<{ key: string; name: string }> {
  const orchs = await readOrchs(services).catch(() => []);
  const [orch, ...more] = matchOrchs(orchs, target);
  if (orch === undefined || more.length > 0) throw unresolved;
  return { key: orch.id, name: orch.name };
}

/** The agent a message target names: an agent by name, id or label, else the one paired leading
 *  orch working in that project or directory. A message to anyone but the caller's own lead obeys
 *  the drive gate as dispatch does: an agent a live foreign holder leases takes `--steal`. */
async function messageTarget(services: Services, self: CallerSelf, target: string, gov: WriteGovernance): Promise<{ key: string; name: string }> {
  if (gov.crossSpace === true) refuseNonOperatorOverride(self, "--space");
  let resolved: ResolvedTarget;
  try {
    resolved = await resolveEntity(services, target, gov.crossSpace === true ? { crossSpace: true } : {});
  } catch (error) {
    return pairedOrchIn(services, target, error);
  }
  if (resolved.entity.key !== self.view?.spawnedBy) refuseForeignHolder(self, target, resolved, gov.steal === true);
  return { key: resolved.entity.key, name: targetName(resolved) };
}

/** Every live agent the caller holds, for `--all`: operator-only. */
async function heldTargets(services: Services, self: CallerSelf): Promise<{ key: string; name: string }[]> {
  registeredId(self);
  refuseNonOperatorOverride(self, "--all");
  const fleet = await readFleet(services, true);
  const { keys } = await readRpc(services, "owned-agents", { caller: callerCredential(), live: true });
  return keys.map((key) => ({ key, name: displayName(fleet.views.find((view) => view.id === key)?.name, key) }));
}

/** One message to each target. Per target, never Promise.all + die: one refusal must not hide
 *  which of the others got the text. */
function messageEach(services: Services, targets: readonly { key: string; name: string }[], text: string, gov: WriteGovernance): Promise<MessageOutcome[]> {
  return Promise.all(targets.map(async ({ key, name }): Promise<MessageOutcome> => {
    try {
      return { kind: "sent", key, name, result: await writeRpc(services, "message", { target: key, text }, gov) };
    } catch (error: unknown) {
      return { kind: "refused", key, name, reason: errorMessage(error) };
    }
  }));
}

export async function cmdMessage(services: Services, args: string[]): Promise<void> {
  const invocation = parseCommand("message", args);
  if (invocation.command.name === "read") return readMessage(services, invocation);
  const { flags, positional } = invocation;
  const json = flags.has("--json");
  const all = flags.has("--all");
  const [first = "", ...rest] = positional;
  const names = all ? [] : first.split(",").filter((name) => name.length > 0);
  const text = (all ? positional : rest).join(" ");
  if (text.length === 0 || (!all && names.length === 0)) throw usageError(invocation);
  const gov = governanceFlags(flags);
  const self = await whoAmI(services);
  const targets = all ? await heldTargets(services, self) : await Promise.all(names.map((name) => messageTarget(services, self, name, gov)));
  if (targets.length === 0) die("No live agent you hold to message.");
  const outcomes = await messageEach(services, targets, text, gov);
  const suffix = ` ${ARROW} ${truncate(collapse(text), 60)}`;
  for (const outcome of outcomes) {
    if (outcome.kind === "sent") {
      reportDelivery(outcome.result, { target: outcome.key, name: outcome.name, action: outcome.result.answered ? "answer" : "message" }, { json, suffix });
      continue;
    }
    services.logger.forAgent(outcome.key).warn("message.refused", { reason: outcome.reason, target: outcome.key });
    if (json) {
      const output: z.infer<typeof MESSAGE_REFUSED_OUTPUT> = { target: outcome.key, name: outcome.name, refused: outcome.reason };
      process.stdout.write(`${JSON.stringify(output)}\n`);
    } else process.stdout.write(`Refused ${outcome.name}: ${outcome.reason}\n`);
  }
  if (outcomes.every((outcome) => outcome.kind === "refused")) process.exitCode = EXIT_CODES.failure.code;
}

export async function cmdModel(services: Services, args: string[]): Promise<void> {
  const self = await whoAmI(services);
  const invocation = parseCommand("model", args);
  const { flags } = invocation;
  const json = flags.has("--json");
  const gov = governanceFlags(flags);
  const [target, modelArg] = twoWords(invocation);
  const resolved = await resolveDriveTarget(services, self, target, gov);
  const ent = resolved.entity;
  const handle = ent.paneId ?? ent.key;
  const harness = resolved.view?.harnessId;
  if (!harness) die(`Target "${target}" has no recorded harness - cannot determine its model mechanism.`);
  const adapter = adapterIdOrDie(harness);
  const tuning = resolveTuningOrDie({ modelFlag: modelArg }, services.settings.current(), adapter, null);
  // Admitted by orchd before the pin, so a short name is expanded once and the
  // spec this command reports back is the one the agent was actually pinned to.
  const label = targetName(resolved);
  const spec = modelSpec((await admitModel(services, adapter, tuning.model, label)).model, tuning.thinking);
  const result = await setAgentModel(services, ent.key, spec, gov);
  if (json) {
    const output: z.infer<typeof MODEL_OUTPUT> = { target: handle, name: label, requested: modelArg, ...result };
    process.stdout.write(`${JSON.stringify(output)}\n`);
  }
  else if (result.unchanged) process.stdout.write(`Kept ${label} on ${result.now}; no change.\n`);
  else process.stdout.write(`Changed ${label}'s model: ${result.old ?? "(unknown)"} ${ARROW} ${result.now}.\n`);
}

/** Retarget an agent's model. Throws with the agent's own reason when it refuses —
 *  the daemon does not return until the agent has confirmed the change. */
async function setAgentModel(services: Pick<Services, "orchDir" | "settings" | "logger">, agentKey: string, modelArg: string, gov: WriteGovernance = {}): Promise<{ old: string | null; now: string; unchanged: boolean }> {
  const { status: old } = await readRpc(services, "agent-status", { target: agentKey });
  // A presence record stores the model structurally; render it in the same provider/id:thinking
  // form the caller passes, so the reported previous value and the no-op comparison both work.
  const previous = old?.modelId ? modelSpec(`${old.modelProvider ?? ""}/${old.modelId}`, old.thinking) : null;
  await writeRpc(services, "set-model", { target: agentKey, model: modelArg }, gov);
  return { old: previous, now: modelArg, unchanged: previous === modelArg };
}

/** Deliver a prompt through orchd's canonical dispatch path. */
export async function dispatchToAgent(services: Pick<Services, "orchDir" | "settings" | "logger">, logger: Services["logger"], key: string, text: string, options: DispatchToAgentOptions = {}): Promise<{ accepted: true; id: string; ack: DeliveryAck }> {
  const delivered = await writeRpc(
    services,
    "dispatch",
    { target: key, text, ...(options.raw === true ? {} : { worker: { harness: options.harness ?? null, context: { maySpawn: false, ...options.context } } }) },
    options.gov,
  );
  // The CLI end of the correlation chain. The id is minted by
  // the daemon, so this is the first moment the CLI can name the dispatch it just
  // made — without this record half the system writes nothing anywhere, ever.
  const log = logger.forCorrelation(delivered.id);
  log.forAgent(key).info("dispatch.cli-accepted", { target: key });
  return { accepted: true, id: delivered.id, ack: delivered.ack };
}

/**
 * Record the row for an agent this dispatch just adopted. A spawned agent already
 * has one; an adopted agent needs it under the SAME key we dispatched to, carrying
 * the dispatcher's owner token or it stays open to every other orchestrator. orchd
 * reads the process its pane runs.
 */
async function recordAdoptedAgent(services: Services, self: CallerSelf, key: string, dispatchSettings: DispatchSettings, tuning: { model: string; thinking: ThinkingLevel }): Promise<void> {
  const ent = dispatchSettings.ent;
  // An agent whose environment can address nothing has no process orch can watch, and
  // adopting it would register a row that reads as dead at once.
  if (ent.backend === null || ent.paneId === null) die(`cannot adopt ${displayName(ent.name, ent.key)}: it sits in no pane orch can read, so orch cannot watch it. Spawn it with orch instead.`);
  await callDaemon(services, "adopt-agent", {
    form: "tui",
    key,
    harnessId: dispatchSettings.adapter,
    backendId: ent.backend,
    handle: ent.paneId,
    ...(ent.space === null ? {} : { space: ent.space }),
    cwd: process.cwd(),
    name: ent.name ?? key,
    // The pair this dispatch just pinned, as resolved — never the raw flag, which
    // may still carry its `:effort` suffix.
    model: tuning.model,
    thinking: tuning.thinking,
    spawner: self.id,
    owner: self.id ?? undefined,
  });
}

/** `dispatch --rename`: the same rename `orch rename` does, before the task is sent. */
async function renameBeforeDispatch(services: Services, dispatchSettings: DispatchSettings, currentName: string, newName: string, gov: WriteGovernance): Promise<void> {
  let outcome: ChromeOutcome | null;
  try {
    const lifecycle = await resolveLifecycle(services, dispatchSettings.ent.key);
    outcome = await renameAgent(services, lifecycle, newName, gov);
  } catch (error: unknown) {
    die(`orch dispatch: ${errorMessage(error)}`);
  }
  if (!outcome) die(`Could not rename ${currentName}.`);
  if (!dispatchSettings.json) process.stdout.write(`${renamedLine(currentName, newName, outcome)}\n`);
}

/** The tuning this dispatch runs on: the one the agent holds unless the dispatch names
 *  another, and whether its harness takes a pin. Refuses before any side effect, so a
 *  refused model leaves no rename behind. */
async function admitDispatchTuning(services: Services, dispatchSettings: DispatchSettings, flags: DispatchFlags, name: string): Promise<{ tuning: Tuning; takesModel: boolean }> {
  const settings = services.settings.current();
  const adapter = dispatchSettings.adapter;
  const tuning = resolveTuningOrDie(flags, settings, adapter, dispatchSettings.view?.tuning ?? NO_TUNING);
  const admitted = await admitModel(services, adapter, tuning.model, name);
  refuseModelChange(adapter, admitted, dispatchSettings.view?.tuning.model, admitted.model);
  return { tuning: { model: admitted.model, thinking: tuning.thinking }, takesModel: admitted.takesModel };
}

/** New work lands on a clean session unless the caller asked to keep the old one.
 *  The model is pinned AFTER the clear, because a clear drops it. */
async function prepareSession(services: Services, dispatchSettings: DispatchSettings, admitted: { tuning: Tuning; takesModel: boolean }, target: { key: string; name: string; steal: boolean }): Promise<Tuning> {
  const { tuning } = admitted;
  if (!dispatchSettings.keepContext) await clearSession(services, target.key, target.steal);
  if (!admitted.takesModel) return tuning;
  const pinWarnings = await pinModels(services, services.logger, [{ key: target.key, handle: dispatchSettings.handle, name: target.name, ...tuning }]);
  if (pinWarnings.length > 0) process.exitCode = EXIT_CODES.failure.code;
  return tuning;
}

export async function cmdDispatch(services: Services, args: string[]) {
  const self = await whoAmI(services);
  const invocation = parseCommand("dispatch", args);
  const gov = governanceFlags(invocation.flags);
  const flags = dispatchFlags(invocation);
  const dispatchSettings = await resolveDispatchSettings(services, self, invocation, flags, gov);
  const currentName = targetName({ view: dispatchSettings.view, entity: dispatchSettings.ent });
  const effectiveName = flags.rename ?? currentName;
  const admitted = await admitDispatchTuning(services, dispatchSettings, flags, currentName);
  if (flags.rename !== undefined) await renameBeforeDispatch(services, dispatchSettings, currentName, flags.rename, gov);
  // Address the daemon by the one canonical identity, never the handle: a second
  // registry row keyed by handle forks the agent and makes every later control
  // target ambiguous (dispatch/message/reset all fail post-first-run).
  const key = dispatchSettings.ent.key;
  const { model, thinking } = await prepareSession(services, dispatchSettings, admitted, { key, name: effectiveName, steal: gov.steal === true });
  const headerContext = workerHeaderContextOf(self, services.settings.current(), dispatchSettings.view ?? undefined);
  const result = await dispatchToAgent(services, services.logger, key, dispatchSettings.prompt, { raw: dispatchSettings.raw, harness: dispatchSettings.adapter, context: headerContext, gov });
  if (dispatchSettings.view === null) await recordAdoptedAgent(services, self, key, dispatchSettings, { model, thinking });
  // The id names this dispatch in `orch status` (.dispatchId): matching the two
  // proves the agent runs the prompt this command sent, not some other delivery.
  reportDelivery(result, { target: key, name: effectiveName, action: "dispatch" }, { json: dispatchSettings.json });
}

/** The dispatch spec's flags as the resolvers read them. Exported for tests. */
export function dispatchFlags({ flags, positional }: Invocation): DispatchFlags {
  const read: DispatchFlags = {
    ...agentFlags(flags),
    raw: flags.has("--raw"),
    json: flags.has("--json"),
    withPaths: flags.values("--with"),
    keepContext: flags.has("--keep-context"),
    positional,
  };
  const promptFile = flags.value("--file");
  if (promptFile !== undefined) read.promptFile = promptFile;
  const rename = flags.value("--rename");
  if (rename !== undefined) read.rename = rename;
  return read;
}

/** The prompt body a control verb sends: typed after the target, or read from `--file`. */
export function promptBody(flags: Pick<DispatchFlags, "promptFile" | "positional">): string {
  const typed = flags.positional.slice(1).join(" ");
  if (flags.promptFile === undefined) return typed;
  if (typed) die("Give the prompt as arguments or as --file, not both.");
  return readPromptFile(flags.promptFile);
}

async function resolveDispatchSettings(services: Services, self: CallerSelf, invocation: Invocation, flags: DispatchFlags, gov: WriteGovernance): Promise<DispatchSettings> {
  const settings = services.settings.current();
  const target = flags.positional[0];
  const prompt = promptBody(flags);
  if (!target || !prompt) throw usageError(invocation);
  const resolved = await resolveDriveTarget(services, self, target, gov);
  const ent = resolved.entity;
  const handle = ent.paneId ?? ent.key;
  return { adapter: agentAdapter(flags, settings, resolved.view?.harnessId ?? ent.agent), model: requestedModel(flags), raw: flags.raw, json: flags.json, ent, view: resolved.view, handle, prompt: taskWithReferences(prompt, flags.withPaths.map(contextReference)), keepContext: flags.keepContext };
}

