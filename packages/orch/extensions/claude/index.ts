/**
 * orch's Claude Code mod: the hooks module of the plugin orch loads into each Claude session it
 * launches. It reports the session to orchd and applies what orchd delivers, and it holds only
 * Claude's vocabulary: orchd rules on every tool call and binds every prompt to its run.
 *
 * Bundled by `bun run build:mod` into dist/extensions/claude-mod.js. A mod has no Node API, so
 * nothing this file imports may reach a `node:` module (`scripts/check-bridge.ts` enforces it).
 */
import { trailingQuestion } from "orch/core/shared/transcript.ts";
import { truncate } from "orch/core/text.ts";
import { splitThinkingSuffix } from "orch/core/policy/thinking.ts";
import { CLAUDE_EFFORT_LEVELS } from "./vocabulary.ts";
import type { BridgeDelivery, BridgeMessage } from "orch/core/shared/bridge-message.ts";
import type { ParamsOf } from "orch/core/daemon/client/protocol.ts";
import { daemonOptions, nextPushes, report, toolRuling, type DaemonOptions, type Request } from "./daemon.ts";
import { gateRequest, isGatedTool, ruledCall } from "./tool-gate.ts";
import type { Engine, On, PluginOptions, PromptSubmitInput, PromptSubmitResult, TurnCompleteInput, TurnUsage, SessionState, TurnStepInput } from "./mod-api.ts";

const MAX_TEXT = 400;

/** Where a prompt comes from when no delivery of orch's carried it: a person, or the session's launch. */
const OUTSIDE_ORIGINS: ReadonlySet<string> = new Set(["composer", "bridge", "sdk"]);

/** How a session ends when the process goes on under a fresh conversation. */
const FRESH_SESSION_REASONS: ReadonlySet<string> = new Set(["clear", "resume"]);

type Status = ParamsOf<"report-status">["status"];
type Tokens = NonNullable<Status["tokens"]>;
type PromptDelivery = Extract<BridgeMessage, { text: string }>;

/** One Claude session that is an orch agent. */
interface AgentSession {
  readonly key: string;
  readonly daemon: DaemonOptions;
  /** The read-only env of the session's launch, which orchd reads at each tool call. */
  readonly launchEnv: Readonly<Record<string, string>>;
  /** The deliveries this session took, so one that orchd sends twice is applied once. */
  readonly taken: Set<string>;
  /** The reports on their way to orchd. Each goes out after the one before it. */
  reports: Promise<unknown>;
  /** The tokens of every turn since the conversation started, absent until a turn reports some. */
  tokens: Tokens | undefined;
  turns: number;
  turnId: string | undefined;
  lastStatus: SessionState["status"] | undefined;
  pin?: { model: string; effort: TurnStepInput["effort"] };
}

interface WatchSession {
  readonly daemon: DaemonOptions;
  readonly caller: ParamsOf<"watch">["caller"];
  readonly agent: AgentSession | undefined;
  since?: number;
}

/** Retry the same batch only when orchd could not be reached. */
async function reportReachable($: Engine, daemon: DaemonOptions, requests: readonly Request[]): Promise<"accepted" | "refused"> {
  for (;;) {
    const outcome = await report($, daemon, requests);
    if (outcome !== "unreachable") return outcome;
    await $.clock.sleep(daemon.retryMs);
  }
}

/** Send reports after the ones already on their way. */
function sendAfter($: Engine, session: AgentSession, requests: () => Promise<readonly Request[]>): void {
  session.reports = session.reports.catch(() => undefined).then(async () => reportReachable($, session.daemon, await requests()));
}

async function statusReport($: Engine, session: AgentSession, status: Status): Promise<Request> {
  const [sessionId, info] = await Promise.all([$.session.id(), $.session.info()]);
  const sessionPath = info.transcriptPath === "" ? undefined : info.transcriptPath;
  return { method: "report-status", params: { key: session.key, status: { sessionId, sessionPath, ...status } } };
}

/** A session waits for its first prompt. It can start before its spawn registers it, so this repeats until orchd takes it. */
async function reportStart($: Engine, session: AgentSession): Promise<void> {
  const model = { provider: "anthropic", id: await $.session.model() };
  for (;;) {
    if (await report($, session.daemon, [await statusReport($, session, { state: "idle", finishedAt: null, blockedMessage: null, model })]) === "accepted") return;
    await $.clock.sleep(session.daemon.retryMs);
  }
}

/** The env names of a read-only launch that are set, with their values. */
async function readOnlyLaunchEnv($: Engine): Promise<Record<string, string>> {
  const env = { ORCH_READ_ONLY: await $.env.get("ORCH_READ_ONLY"), ORCH_OUT_DIR: await $.env.get("ORCH_OUT_DIR") };
  return Object.fromEntries(Object.entries(env).flatMap(([name, text]) => (text === undefined ? [] : [[name, text]])));
}

function isPromptDelivery(message: BridgeMessage): message is PromptDelivery {
  return message.action !== "model" && message.action !== "abort";
}

/** Give Claude the text. A steer enters the running turn; a dispatch or an answer starts the next one.
 *  A call Claude rejects is a prompt it did not take. */
function submitDelivery($: Engine, message: PromptDelivery): Promise<PromptSubmitResult> {
  const input = message.action === "steer" ? { text: message.text, asUser: true as const, wait: false } : { text: message.text, asUser: true as const };
  return $.prompt.submit(input).catch((error: unknown) => ({ drop: String(error) }));
}

/** What orchd reads when Claude did not take a delivery. Only a dispatch that never started ends its run. */
function droppedStatus(message: PromptDelivery, reason: string): Status {
  const lastError = `Claude did not take the ${message.action}: ${reason}`;
  return message.action === "dispatch" ? { state: "error", lastError, finishedAt: Date.now() } : { lastError };
}

/** Give Claude a delivery's text, then tell orchd the prompt it became, or that Claude did not take it. */
async function applyDelivery($: Engine, session: AgentSession, id: string, message: PromptDelivery): Promise<void> {
  const entered = await submitDelivery($, message);
  sendAfter($, session, async () => entered.drop === undefined
    ? [{ method: "report-prompt", params: { key: session.key, prompt: message.text, delivery: { id, action: message.action } } }]
    : [await statusReport($, session, droppedStatus(message, entered.drop))]);
}

/** Pin the main loop's next steps and confirm the exact model and thinking level to orchd. */
async function pinModel($: Engine, session: AgentSession, id: string, model: string): Promise<void> {
  const { bare, thinking } = splitThinkingSuffix(model);
  session.pin = { model: bare, effort: thinking === undefined ? undefined : CLAUDE_EFFORT_LEVELS[thinking] };
  const applied = thinking === undefined ? { model: bare } : { model: bare, thinking };
  sendAfter($, session, async () => [{ method: "control-outcome", params: { id, key: session.key, command: "model", requested: { model }, applied } }]);
}

/** Ack one delivery before the next attach, so orchd does not send it again, and apply it once. */
async function takeDelivery($: Engine, session: AgentSession, delivery: BridgeDelivery): Promise<void> {
  const { id, message } = delivery;
  if (message.action === "abort") {
    if (session.turnId !== undefined) await $.turn.abort({ turnId: session.turnId }).catch(() => undefined);
    return;
  }
  if (message.action === "model") {
    await pinModel($, session, id, message.model);
    return;
  }
  if (await reportReachable($, session.daemon, [{ method: "ack", params: { id } }]) !== "accepted") return;
  if (session.taken.has(id) || !isPromptDelivery(message)) return;
  session.taken.add(id);
  void applyDelivery($, session, id, message);
}

/** One long poll carries both the watch and, for an orch agent, its delivery link. */
async function followPushes($: Engine, session: WatchSession): Promise<void> {
  for (;;) {
    try {
      const requests: Request[] = [{ method: "watch", params: { caller: session.caller, ...(session.since === undefined ? {} : { since: session.since }) } }];
      if (session.agent !== undefined) requests.push({ method: "attach", params: { key: session.agent.key } });
      const pushes = await nextPushes($, session.daemon, requests);
      for (const monitor of pushes.monitor) {
        session.since = monitor.seq;
        await $.prompt.submit({ text: monitor.line, wait: false });
      }
      if (session.agent !== undefined) for (const delivery of pushes.deliveries) await takeDelivery($, session.agent, delivery);
    } catch {
      await $.clock.sleep(session.daemon.retryMs);
    }
  }
}

async function watchCaller($: Engine, launch: string | undefined): Promise<ParamsOf<"watch">["caller"]> {
  const env = await $.process.hookEnv();
  const pid = Number(env.CLAUDE_PID);
  if (!Number.isInteger(pid) || pid <= 0) throw new Error("Claude hookEnv has no valid CLAUDE_PID");
  return { launch: launch === undefined || launch === "" ? null : launch, session: { harnessId: "claude", sessionId: await $.session.id(), pid }, pid };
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

/** A turn that ends on a question waits for its answer as the next prompt. Every other answer settles the run, with its text as the result. */
async function answerReports($: Engine, session: AgentSession, text: string | undefined, usage: Pick<Status, "tokens" | "turns">): Promise<Request[]> {
  const finishedAt = Date.now();
  const lastText = text === undefined ? null : truncate(text, MAX_TEXT);
  const question = text === undefined ? undefined : trailingQuestion(text);
  if (question !== undefined) {
    const notice = { notice: "question" as const, agentId: session.key, questionId: crypto.randomUUID(), question: truncate(question, MAX_TEXT), options: [], askedAt: finishedAt };
    return [{ method: "question", params: notice }, await statusReport($, session, { state: "asking", blockedMessage: notice.question, lastText, ...usage })];
  }
  const done = await statusReport($, session, { state: "done", finishedAt, blockedMessage: null, lastText, ...usage });
  if (text === undefined || done.method !== "report-status") return [done];
  const sessionPath = done.params.status.sessionPath ?? null;
  return [done, { method: "report-result", params: { key: session.key, result: { text, sessionPath, finishedAt, ...usage } } }];
}

/** What orchd reads when a turn of the main conversation ends. */
async function turnEndReports($: Engine, session: AgentSession, turn: TurnCompleteInput): Promise<Request[]> {
  addUsage(session, turn.usage);
  const usage = { tokens: session.tokens, turns: session.turns };
  const text = turn.answer.trim() === "" ? undefined : turn.answer;
  if (turn.reason === "answer") return answerReports($, session, text, usage);
  const lastText = text === undefined ? null : truncate(text, MAX_TEXT);
  if (turn.reason === "aborted") return [await statusReport($, session, { state: "aborted", finishedAt: Date.now(), lastText, ...usage })];
  return [await statusReport($, session, { state: "error", lastError: failureOf(turn), finishedAt: Date.now(), lastText, ...usage })];
}

/** True for a prompt that entered the session and that no delivery of orch's carried. */
function enteredFromOutside(prompt: PromptSubmitInput, entered: PromptSubmitResult): entered is PromptSubmitResult & { text: string } {
  return entered.drop === undefined && prompt.command === undefined && OUTSIDE_ORIGINS.has(prompt.origin.kind) && entered.text.trim() !== "";
}

export function register(on: On, options: PluginOptions): void {
  const daemon = daemonOptions(options);
  /** Set at the session's start when orch launched it. Absent in every other session, where each hook passes its event on. */
  let session: AgentSession | undefined;

  on("session.start", async ($, event, next) => {
    const started = await next(event);
    const key = await $.env.get("ORCH_AGENT_ID");
    const caller = await watchCaller($, key);
    if (key !== undefined && key !== "") {
      const agent: AgentSession = { key, daemon, launchEnv: await readOnlyLaunchEnv($), taken: new Set(), reports: Promise.resolve(), tokens: undefined, turns: 0, turnId: undefined, lastStatus: undefined };
      agent.reports = reportStart($, agent);
      session = agent;
    }
    void followPushes($, { daemon, caller, agent: session });
    return started;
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

  on("session.state", ($, event, next) => {
    const agent = session;
    if (agent !== undefined) {
      if (event.status === "waiting") {
        sendAfter($, agent, async () => [await statusReport($, agent, { state: "asking", blockedMessage: `Claude waits for: ${event.waitingFor}` })]);
      } else if (agent.lastStatus === "waiting" && event.status === "busy") {
        sendAfter($, agent, async () => [await statusReport($, agent, { state: "working", blockedMessage: null })]);
      }
      agent.lastStatus = event.status;
    }
    return next(event);
  });

  on("turn.complete", ($, event, next) => {
    const agent = session;
    if (agent !== undefined && event.agentId === undefined) {
      agent.turnId = undefined;
      sendAfter($, agent, () => turnEndReports($, agent, event));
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

  on("tool.call", async ($, event, next) => {
    const agent = session;
    if (agent === undefined || !isGatedTool(event.tool)) return next(event);
    let ruled;
    try {
      ruled = ruledCall(event, await toolRuling($, agent.daemon, gateRequest(agent.key, await $.session.cwd(), agent.launchEnv, event)));
    } catch {
      return { deny: "orch could not rule on this tool call: orchd did not answer. Make the call again." };
    }
    return ruled.kind === "refused" ? { deny: ruled.reason } : next(ruled.call);
  }).catch(($, event, next) => next.called ? next(event) : { deny: "orch: the tool gate failed" });
}
