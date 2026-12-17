/**
 * orch's Claude Code mod: the hooks module of the plugin orch loads into each Claude session it
 * launches on the `mod` extension. It reports the session to orchd and applies what orchd delivers, and it holds only
 * Claude's vocabulary: orchd rules on every tool call and binds every prompt to its run.
 *
 * Bundled by `bun run build:mod` into dist/extensions/claude-mod.js. A mod has no Node API, so
 * nothing this file imports may reach a `node:` module (`scripts/check-bridge.ts` enforces it).
 */
import { trailingQuestion } from "orch/core/shared/transcript.ts";
import { nonEmpty, truncate } from "orch/core/text.ts";
import { splitThinkingSuffix } from "orch/core/policy/thinking.ts";
import { CLAUDE_EFFORT_LEVELS, REPORTED_EVENTS } from "./vocabulary.ts";
import { eventSummary } from "./event-summary.ts";
import type { BridgeDelivery, BridgeMessage } from "orch/core/protocol/bridge.ts";
import type { ParamsOf } from "../../src/protocol/methods.ts";
import type { EventLogPlace } from "orch/core/protocol/event-log-place.ts";
import { callerAgent, daemonOptions, nextPushes, report, toolRuling, awaitAnswer, type Answer, type DaemonOptions, type Request } from "./daemon.ts";
import { gateRequest, isGatedTool, ruledCall, type RuledCall } from "./tool-gate.ts";
import { NO_RULING } from "orch/core/policy/tool-gate-text.ts";
import { askOfQuestions, askOfPermission, type Ask } from "./asks.ts";
import { stopWakesLater } from "./stop.ts";
import type { QuestionOption } from "orch/core/protocol/bridge.ts";
import { HTTP_MAX_TIMEOUT_MS, type Hook, type ToolCallInput, type ToolCallResult } from "./mod-api.ts";
import type { Engine, On, PluginOptions, PromptSubmitInput, PromptSubmitResult, TurnCompleteInput, TurnUsage, TurnStepInput } from "./mod-api.ts";

/** Where a prompt comes from when no delivery of orch's carried it: a person, or the session's launch. */
const OUTSIDE_ORIGINS: ReadonlySet<string> = new Set(["composer", "bridge", "sdk"]);

/** The notices that mean Claude waits on a person. `idle_prompt` only says the turn ended a while ago. */
const WAITING_NOTICES: ReadonlySet<string> = new Set(["permission_prompt", "elicitation_dialog", "elicitation_url_dialog"]);

/** How a session ends when the process goes on under a fresh conversation. */
const FRESH_SESSION_REASONS: ReadonlySet<string> = new Set(["clear", "resume"]);

type Status = ParamsOf<"report-status">["status"];
type Tokens = NonNullable<Status["tokens"]>;
type PromptDelivery = Extract<BridgeMessage, { text: string }>;
type ReportedEvent = ParamsOf<"report-harness-event">["events"][number];

/** The events after which a headless session may exit, so what waits goes out with them. */
const LAST_EVENTS: ReadonlySet<string> = new Set(["turn.complete", "session.end"]);

/** One Claude session that is an orch agent. */
interface AgentSession {
  readonly key: string;
  readonly now: () => number;
  readonly isInteractive: boolean;
  readonly asks: Map<string, string>;
  readonly daemon: DaemonOptions;
  /** The read-only env of the session's launch, which orchd reads at each tool call. */
  readonly launchEnv: Readonly<Record<string, string>>;
  /** The deliveries this session took, so one that orchd sends twice is applied once. */
  readonly taken: Set<string>;
  /** The reports on their way to orchd. Each goes out after the one before it. */
  reports: Promise<unknown>;
  /** The session's events that wait for the next report. */
  readonly events: ReportedEvent[];
  /** The tokens of every turn since the conversation started, absent until a turn reports some. */
  tokens: Tokens | undefined;
  turns: number;
  turnId: string | undefined;
  /** The main loop stopped with work in flight that wakes it later, so the turn that ends now does not end the run. */
  wakesLater: boolean;
  pin?: { model: string; effort: TurnStepInput["effort"] };
}

type WatchCaller = ParamsOf<"watch">["caller"];

/** What one long poll follows: the watch, the agent's delivery link, or both. Never neither. */
type PushSource =
  | { readonly caller: WatchCaller; readonly agent: AgentSession | undefined }
  | { readonly caller: undefined; readonly agent: AgentSession };

function pushSource(caller: WatchCaller | undefined, agent: AgentSession | undefined): PushSource | undefined {
  if (caller !== undefined) return { caller, agent };
  return agent === undefined ? undefined : { caller, agent };
}

interface WatchSession {
  readonly daemon: DaemonOptions;
  readonly source: PushSource;
  place?: EventLogPlace;
}

/** Run one exchange with orchd. While `retry` says the exchange failed for a reason a later try can clear, it runs again after the retry delay. */
async function untilReached<T>($: Engine, daemon: DaemonOptions, exchange: () => Promise<T>, retry: (outcome: T) => boolean): Promise<T> {
  for (;;) {
    const outcome = await exchange();
    if (!retry(outcome)) return outcome;
    // Nothing at orchd's end can wake the mod while orchd is unreachable, so the delay is the only wait.
    await $.clock.sleep(daemon.retryMs);
  }
}

/** Send reports after the ones already on their way. The same batch is retried only when orchd could not be reached. */
function sendAfter($: Engine, session: AgentSession, requests: () => Promise<readonly Request[]>): void {
  session.reports = session.reports.catch(() => undefined).then(async () => {
    const batch = await requests();
    await untilReached($, session.daemon, () => report($, session.daemon, batch), (outcome) => outcome === "unreachable");
  });
}

/** Send the events that wait, in one report. */
function sendEvents($: Engine, session: AgentSession): void {
  const events = session.events.splice(0);
  if (events.length > 0) sendAfter($, session, () => Promise.resolve([{ method: "report-harness-event", params: { key: session.key, events } }]));
}

/** Keep one event of the session for the next report. The first one that waits starts the delay the rest gather in. */
function reportEvent($: Engine, session: AgentSession, name: string, event: unknown): void {
  session.events.push({ event: name, at: session.now(), summary: eventSummary(event, session.daemon.eventChars) });
  if (LAST_EVENTS.has(name)) {
    sendEvents($, session);
    $.session.waitUntil(session.reports, { label: "orch events" });
  } else if (session.events.length === 1) {
    void $.clock.sleep(session.daemon.eventBatchMs).then(() => { sendEvents($, session); });
  }
}

async function statusReport($: Engine, session: AgentSession, status: Status): Promise<Request> {
  const [sessionId, info] = await Promise.all([$.session.id(), $.session.info()]);
  const sessionPath = nonEmpty(info.transcriptPath);
  return { method: "report-status", params: { key: session.key, status: { sessionId, sessionPath, ...status } } };
}

/** A session waits for its first prompt. It can start before its spawn registers it, so this repeats until orchd takes it. */
async function reportStart($: Engine, session: AgentSession): Promise<void> {
  const model = { provider: "anthropic", id: await $.session.model() };
  await untilReached($, session.daemon, async () => report($, session.daemon, [await statusReport($, session, { state: "idle", finishedAt: null, blockedMessage: null, model })]), (outcome) => outcome !== "accepted");
}

/** The env names of a read-only launch that are set, with their values. */
async function readOnlyLaunchEnv($: Engine): Promise<Record<string, string>> {
  const env = { ORCH_READ_ONLY: await $.env.get("ORCH_READ_ONLY"), ORCH_OUT_DIR: await $.env.get("ORCH_OUT_DIR") };
  return Object.fromEntries(Object.entries(env).flatMap(([name, text]) => (text === undefined ? [] : [[name, text]])));
}

/** Give Claude the text. A message enters the running turn; a dispatch or an answer starts the next one.
 *  A call Claude rejects is a prompt it did not take. */
function submitDelivery($: Engine, message: PromptDelivery): Promise<PromptSubmitResult> {
  const input: Parameters<Engine["prompt"]["submit"]>[0] = message.action === "message" ? { text: message.text, asUser: true, wait: false } : { text: message.text, asUser: true };
  return $.prompt.submit(input).catch((error: unknown) => ({ drop: String(error) }));
}

/** What orchd reads when Claude did not take a delivery. Only a dispatch that never started ends its run. */
function droppedStatus(message: PromptDelivery, reason: string, now: () => number): Status {
  const lastError = `Claude did not take the ${message.action}: ${reason}`;
  return message.action === "dispatch" ? { state: "error", lastError, finishedAt: now() } : { lastError };
}

/** Give Claude a delivery's text, then tell orchd the prompt it became, or that Claude did not take it. */
async function applyDelivery($: Engine, session: AgentSession, id: string, message: PromptDelivery): Promise<void> {
  const entered = await submitDelivery($, message);
  sendAfter($, session, async () => entered.drop === undefined
    ? [{ method: "report-prompt", params: { key: session.key, prompt: message.text, delivery: { id, action: message.action } } }]
    : [await statusReport($, session, droppedStatus(message, entered.drop, session.now))]);
}

/** Pin the main loop's next steps and confirm the exact model and thinking level to orchd. */
function pinModel($: Engine, session: AgentSession, id: string, model: string): void {
  const { bare, thinking } = splitThinkingSuffix(model);
  session.pin = { model: bare, effort: thinking === undefined ? undefined : CLAUDE_EFFORT_LEVELS[thinking] };
  const applied = thinking === undefined ? { model: bare } : { model: bare, thinking };
  sendAfter($, session, () => Promise.resolve([{ method: "control-outcome", params: { id, key: session.key, command: "model", requested: { model }, applied } }]));
}

/** Ack a prompt delivery before the next attach, so orchd does not send it again, and apply it once. */
async function takePrompt($: Engine, session: AgentSession, id: string, message: PromptDelivery): Promise<void> {
  const acked = await untilReached($, session.daemon, () => report($, session.daemon, [{ method: "ack", params: { id } }]), (outcome) => outcome === "unreachable");
  if (acked !== "accepted") return;
  // The hook that waits on this question reads the answer from orchd itself.
  if (message.action === "answer" && session.asks.has(message.questionId)) return;
  if (session.taken.has(id)) return;
  session.taken.add(id);
  void applyDelivery($, session, id, message);
}

/** Apply one delivery. An abort and a model change are no outbox rows, so neither gets an ack. */
async function takeDelivery($: Engine, session: AgentSession, delivery: BridgeDelivery): Promise<void> {
  const { id, message } = delivery;
  switch (message.action) {
    case "abort":
      if (session.turnId !== undefined) await $.turn.abort({ turnId: session.turnId }).catch(() => undefined);
      return;
    case "model": pinModel($, session, id, message.model); return;
    case "dispatch":
    case "message":
    case "answer": return takePrompt($, session, id, message);
    default: return message satisfies never;
  }
}

/** One long poll carries both the watch and, for an orch agent, its delivery link. */
/** One long poll and what it delivers. Resolves true when the poll or a delivery threw, so the next poll waits the retry delay. */
async function pollPushes($: Engine, session: WatchSession): Promise<boolean> {
  try {
    const { caller, agent } = session.source;
    const params: ParamsOf<"await-pushes"> = {
      ...(caller === undefined ? {} : { watch: { caller, ...(session.place === undefined ? {} : { place: session.place }) } }),
      ...(agent === undefined ? {} : { attach: { key: agent.key } }),
      waitMs: HTTP_MAX_TIMEOUT_MS - session.daemon.reportTimeoutMs,
    };
    const pushes = await nextPushes($, session.daemon, params);
    session.place ??= pushes.place;
    for (const monitor of pushes.monitor) {
      if (session.place !== undefined) session.place = { ...session.place, seq: monitor.seq };
      await $.prompt.submit({ text: monitor.line, wait: false });
    }
    if (agent !== undefined) for (const delivery of pushes.deliveries) await takeDelivery($, agent, delivery);
    return false;
  } catch {
    return true;
  }
}

async function followPushes($: Engine, session: WatchSession): Promise<void> {
  for (;;) await untilReached($, session.daemon, () => pollPushes($, session), (failed) => failed);
}

async function watchCaller($: Engine, launch: string | undefined): Promise<WatchCaller> {
  const env = await $.process.hookEnv();
  const pid = Number(env.CLAUDE_PID);
  if (!Number.isInteger(pid) || pid <= 0) throw new Error("Claude hookEnv has no valid CLAUDE_PID");
  return { launch: launch === undefined || launch === "" ? null : launch, session: { harnessId: "claude", sessionId: await $.session.id(), pid }, pid };
}

function dropQuestions($: Engine, session: AgentSession, ids: Iterable<string>): void {
  const requests: Request[] = [...ids].map((questionId) => ({ method: "drop-question", params: { agentId: session.key, questionId } }));
  if (requests.length > 0) sendAfter($, session, () => Promise.resolve(requests));
}

/** Drop the questions of the permission prompts for one tool: its call settled, so a person answered at the pane. */
function settleToolAsks($: Engine, session: AgentSession, tool: string): void {
  dropQuestions($, session, [...session.asks].flatMap(([questionId, asked]) => (asked === tool ? [questionId] : [])));
}

/** Put one question to orch and wait until orchd settles it: answered, or dropped. `tool` is the tool the question is about. */
async function askOrch($: Engine, session: AgentSession, tool: string, question: string, options: readonly QuestionOption[], stopped: () => boolean, questionId = crypto.randomUUID()): Promise<Answer | undefined> {
  session.asks.set(questionId, tool);
  sendAfter($, session, async () => [
    { method: "question", params: { notice: "question", agentId: session.key, questionId, question, options, askedAt: session.now() } },
    await statusReport($, session, { state: "asking", blockedMessage: question }),
  ]);
  try {
    await session.reports;
    return await awaitAnswer($, session.daemon, { agentId: session.key, questionId }, stopped);
  } finally {
    session.asks.delete(questionId);
    sendAfter($, session, async () => [await statusReport($, session, { state: "working", blockedMessage: null })]);
  }
}

function answerTool($: Engine, session: AgentSession, ask: Ask, event: ToolCallInput, next: Parameters<Hook<ToolCallInput, ToolCallResult>>[2]): Promise<ToolCallResult> {
  const questionId = crypto.randomUUID();
  let dialogDone = false;
  const stopped = () => dialogDone || next.signal.aborted;
  const dialog = session.isInteractive ? next(event).then((result) => {
    dialogDone = true;
    dropQuestions($, session, [questionId]);
    return result;
  }) : undefined;
  const orch = askOrch($, session, event.tool, ask.question, ask.options, stopped, questionId).then((answer): ToolCallResult => answer === undefined ? { deny: "orch dropped the question" } : { result: ask.resultOf(answer.answer) });
  return dialog === undefined ? orch : Promise.race([dialog, orch]);
}

/** The agent orchd rules a call for: its id, the daemon that rules, and the read-only env of its launch. */
type GatedAgent = Pick<AgentSession, "key" | "daemon" | "launchEnv" | "now">;

/** orchd's ruling on one gated call. With no ruling the call is refused: a gate that cannot rule lets nothing through. */
async function ruledByOrch($: Engine, agent: GatedAgent, call: ToolCallInput): Promise<RuledCall> {
  const deadline = performance.now() + agent.daemon.requestTimeoutMs;
  try {
    const params = gateRequest(agent.key, await $.session.cwd(), agent.launchEnv, call);
    const answer = await untilReached($, agent.daemon, () => toolRuling($, agent.daemon, params), (outcome) => outcome.kind === "unreached" && performance.now() < deadline);
    switch (answer.kind) {
      case "ruled": return ruledCall(call, answer.ruling);
      case "refused":
      case "unreached": return { kind: "refused", reason: NO_RULING };
      default: return answer satisfies never;
    }
  } catch {
    return { kind: "refused", reason: NO_RULING };
  }
}

/** A session orch did not launch, as its gate sees it: how orchd knows the caller, and the id once orchd has one. */
interface CallerGate {
  readonly daemon: DaemonOptions;
  readonly now: () => number;
  caller: WatchCaller | undefined;
  key: string | undefined;
}

/** The agent orchd registered this session as, looked up until it has one: a session joins orch with its first orch command. */
async function registeredAgent($: Engine, gate: CallerGate): Promise<GatedAgent | undefined> {
  if (gate.key === undefined && gate.caller !== undefined) gate.key = await callerAgent($, gate.daemon, gate.caller).catch(() => null) ?? undefined;
  return gate.key === undefined ? undefined : { key: gate.key, daemon: gate.daemon, launchEnv: {}, now: gate.now };
}

/** Rule a call of a session orch did not launch: one orchd knows asks the gate; one it never registered runs as it is. */
async function gateCaller($: Engine, gate: CallerGate, event: ToolCallInput, next: Parameters<Hook<ToolCallInput, ToolCallResult>>[2]): Promise<ToolCallResult> {
  const agent = isGatedTool(event.tool) ? await registeredAgent($, gate) : undefined;
  if (agent === undefined) return next(event);
  const ruled = await ruledByOrch($, agent, event);
  return ruled.kind === "refused" ? { deny: ruled.reason } : next(ruled.call);
}

function addUsage(session: AgentSession, usage: TurnUsage | undefined): void {
  session.turns += 1;
  if (usage === undefined) return;
  const before = session.tokens ?? { input: 0, output: 0, cacheRead: 0, cacheWrite: 0 };
  session.tokens = {
    input: before.input + usage.input_tokens,
    output: before.output + usage.output_tokens,
    cacheRead: before.cacheRead + usage.cache_read_input_tokens,
    cacheWrite: before.cacheWrite + usage.cache_creation_input_tokens,
  };
}

/** Why a turn that gave no answer ended, as orchd shows it. */
function failureOf(turn: TurnCompleteInput): string {
  if (turn.reason !== "refusal") return "Claude ended the turn on an API error";
  return `Claude refused the turn: ${turn.refusal?.explanation ?? turn.refusal?.category ?? "no reason given"}`;
}

/** A turn that ends on a question waits for its answer as the next prompt. A turn with work in flight waits for that work
 *  to wake it. Every other answer settles the run, with its text as the result. */
async function answerReports($: Engine, session: AgentSession, text: string | undefined, usage: Pick<Status, "tokens" | "turns">, wakesLater: boolean): Promise<Request[]> {
  const finishedAt = session.now();
  const lastText = text === undefined ? null : truncate(text, session.daemon.reportTextChars);
  const question = text === undefined ? undefined : trailingQuestion(text);
  if (question !== undefined) {
    const notice: ParamsOf<"question"> = { notice: "question", agentId: session.key, questionId: crypto.randomUUID(), question: truncate(question, session.daemon.reportTextChars), options: [], askedAt: finishedAt };
    return [{ method: "question", params: notice }, await statusReport($, session, { state: "asking", blockedMessage: notice.question, lastText, ...usage })];
  }
  if (wakesLater) return [await statusReport($, session, { state: "working", lastText, ...usage })];
  const done = await statusReport($, session, { state: "done", finishedAt, blockedMessage: null, lastText, ...usage });
  if (text === undefined || done.method !== "report-status") return [done];
  const sessionPath = done.params.status.sessionPath ?? null;
  return [{ method: "report-result", params: { key: session.key, result: { text, sessionPath, finishedAt, ...usage } } }, done];
}

/** What orchd reads when a turn of the main conversation ends. */
async function turnEndReports($: Engine, session: AgentSession, turn: TurnCompleteInput, wakesLater: boolean): Promise<Request[]> {
  addUsage(session, turn.usage);
  const usage = { tokens: session.tokens, turns: session.turns };
  const text = turn.answer.trim() === "" ? undefined : turn.answer;
  const lastText = text === undefined ? null : truncate(text, session.daemon.reportTextChars);
  switch (turn.reason) {
    case "answer": return answerReports($, session, text, usage, wakesLater);
    case "aborted": return [await statusReport($, session, { state: "aborted", finishedAt: session.now(), lastText, ...usage })];
    case "refusal":
    case "error": return [await statusReport($, session, { state: "error", lastError: failureOf(turn), finishedAt: session.now(), lastText, ...usage })];
    default: return turn.reason satisfies never;
  }
}

/** True for a prompt that entered the session and that no delivery of orch's carried. */
function enteredFromOutside(prompt: PromptSubmitInput, entered: PromptSubmitResult): entered is PromptSubmitResult & { text: string } {
  return entered.drop === undefined && prompt.command === undefined && OUTSIDE_ORIGINS.has(prompt.origin.kind) && entered.text.trim() !== "";
}

export function register(on: On, options: PluginOptions): void {
  const now = (): number => Date.now();
  const daemon = daemonOptions(options);
  /** Agent-only state; every session also starts its own monitor watch. */
  let session: AgentSession | undefined;
  const callerGate: CallerGate = { daemon, now, caller: undefined, key: undefined };

  on("session.start", async ($, event, next) => {
    const started = await next(event);
    const key = await $.env.get("ORCH_AGENT_ID");
    if (key !== undefined && key !== "") {
      const agent: AgentSession = { key, now, daemon, isInteractive: event.isInteractive, asks: new Map(), launchEnv: await readOnlyLaunchEnv($), taken: new Set(), reports: Promise.resolve(), events: [], tokens: undefined, turns: 0, turnId: undefined, wakesLater: false };
      agent.reports = reportStart($, agent);
      session = agent;
    }
    // An agent's reports and deliveries do not depend on a watch credential.
    callerGate.caller = await watchCaller($, key).catch(() => undefined);
    const source = pushSource(callerGate.caller, session);
    if (source !== undefined) void followPushes($, { daemon, source });
    return started;
  });

  // Every event of an agent's session that says what it does goes to orchd's event log.
  on("*", ($, event, next) => {
    if (session !== undefined && REPORTED_EVENTS.has(next.event)) reportEvent($, session, next.event, event);
    return next(event);
  });

  on("prompt.submit", async ($, event, next) => {
    const entered = await next(event);
    const agent = session;
    if (agent !== undefined && enteredFromOutside(event, entered)) {
      sendAfter($, agent, () => Promise.resolve([{ method: "report-prompt", params: { key: agent.key, prompt: entered.text, delivery: null } }]));
    }
    return entered;
  });

  on("turn.start", ($, event, next) => {
    if (session !== undefined && event.agentId === undefined) session.turnId = event.turnId;
    return next(event);
  });

  on("turn.step", async function* ($, event, next) {
    const pin = session?.pin;
    if (event.agentId !== undefined || pin === undefined) return yield* next(event);
    const pinned = { ...event, model: pin.model };
    return yield* next(pin.effort === undefined ? pinned : { ...pinned, effort: pin.effort });
  });

  on("classic.Notification", ($, event, next) => {
    const agent = session;
    // A question that waits already says what Claude asks, in more detail than the notice.
    if (agent?.asks.size === 0 && WAITING_NOTICES.has(event.notification_type)) {
      sendAfter($, agent, async () => [await statusReport($, agent, { state: "asking", blockedMessage: event.message })]);
    }
    return next(event);
  });

  // Claude stops the main loop just before that turn completes.
  on("classic.Stop", ($, event, next) => {
    if (session !== undefined) session.wakesLater = stopWakesLater(event);
    return next(event);
  });

  on("turn.complete", ($, event, next) => {
    const agent = session;
    if (agent !== undefined && event.agentId === undefined) {
      const wakesLater = agent.wakesLater;
      agent.wakesLater = false;
      agent.turnId = undefined;
      sendAfter($, agent, () => turnEndReports($, agent, event, wakesLater));
      $.session.waitUntil(agent.reports, { label: "orch reports" });
    }
    return next(event);
  });

  on("session.end", async ($, event, next) => {
    const ended = await next(event);
    const agent = session;
    if (agent !== undefined && FRESH_SESSION_REASONS.has(event.reason)) {
      agent.tokens = undefined;
      agent.turns = 0;
      sendAfter($, agent, async () => [await statusReport($, agent, { state: "idle", finishedAt: null, blockedMessage: null })]);
    }
    return ended;
  });

  on("classic.PermissionRequest", async ($, event, next) => {
    const beneath = await next(event);
    const agent = session;
    if (agent === undefined || beneath.decision !== undefined) return beneath;
    const ask = askOfPermission(event, agent.daemon.reportTextChars);
    const answer = await askOrch($, agent, event.tool_name, ask.question, ask.options, () => next.signal.aborted);
    return answer === undefined ? beneath : { ...beneath, decision: ask.decisionOf(answer.optionId) };
  }).catch(($, event, next) => next(event));

  on("tool.call", async ($, event, next) => {
    const agent = session;
    if (agent === undefined) return gateCaller($, callerGate, event, next);
    const ask = event.tool === "AskUserQuestion" ? askOfQuestions(event.questions) : undefined;
    if (ask !== undefined) return answerTool($, agent, ask, event, next);
    const ruled: RuledCall = isGatedTool(event.tool) ? await ruledByOrch($, agent, event) : { kind: "runs", call: event };
    if (ruled.kind === "refused") return { deny: ruled.reason };
    // The call holds its own permission prompt: when it settles, that prompt was answered at the pane.
    try { return await next(ruled.call); } finally { settleToolAsks($, agent, event.tool); }
  }).catch(($, event, next) => next.called ? next(event) : { deny: "orch: the tool gate failed" });
}
