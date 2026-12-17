/**
 * Claude Code settings.json hook shim: orch's `hooks` extension, the classic one beside the mod.
 *
 * Bundled by `bun run build:hooks` into dist/scripts/claude-hooks.js as plain
 * node-compatible ESM. The installed hook runs it with the runtime the user
 * declared — node, deno, or bun; never assume one. Usage: `<runtime> <shim> <HookEvent>`;
 * Claude sends the hook payload as JSON on stdin. Identity parsing stays in its one boundary
 * module (src/shared/agent-id.ts) and every report goes over the daemon socket — this
 * shim holds only Claude's hook vocabulary. The bundle inlines both.
 *
 * Presence fidelity is coarse by design: hooks report over the daemon socket;
 * orchd is down -> the report is dropped and history has a gap; the agent keeps
 * running. A tool call orchd gives no ruling on is refused.
 */
import { randomUUID } from "node:crypto";
import { readFileSync } from "node:fs";
import { callerCredential } from "orch/core/identity/credential.ts";
import { presenceSession } from "orch/core/daemon/client/report-session.ts";
import { machineFromProcess, type Machine } from "orch/core/machine.ts";
import { reportOnce, reportUntilAccepted, requestUntilAnswered, type ReportMethod } from "orch/core/daemon/client/socket.ts";
import type { ParamsOf } from "../../src/protocol/methods.ts";
import { isRecord } from "orch/core/json.ts";
import { projectRoot } from "orch/core/util.ts";
import { textValue, truncate, truncateOptional } from "orch/core/text.ts";
import { lastAssistantFromJsonl, trailingQuestion } from "orch/core/shared/transcript.ts";
import { OUT_DIR_ENV, READ_ONLY_ENV } from "orch/core/policy/read-only.ts";
import { gateRequest, hookToolCall, preToolUseOutput } from "./tool-gate.ts";
import { transcriptUsage, type TranscriptUsage } from "./transcript-usage.ts";
import { stopWakesLater } from "./stop.ts";
import { eventSummary } from "./event-summary.ts";
import { CLASSIC_EVENT_PREFIX } from "./vocabulary.ts";
import type { JsonRecord } from "orch/core/types/core.ts";
import type { StatusPatch } from "orch/core/protocol/shapes/reports.ts";

/** Read a claude transcript file to raw JSONL, or undefined when absent/unreadable. */
function readTranscript(transcriptPath: string | undefined): string | undefined {
  if (!transcriptPath) return undefined;
  try {
    return readFileSync(transcriptPath, "utf8");
  } catch {
    return undefined;
  }
}

/** Claude sends the hook payload as JSON on stdin. */
function readJsonStdin(): JsonRecord {
  try {
    const parsed: unknown = JSON.parse(readFileSync(0, "utf8"));
    return isRecord(parsed) ? parsed : {};
  } catch {
    return {};
  }
}

function eventName(argument: string | undefined, input: JsonRecord): string {
  const hookEventName = textValue(input.hook_event_name) ?? "";
  return (argument ?? hookEventName).toLowerCase().replace(/[^a-z]/g, "");
}

function modelValue(input: JsonRecord): { provider: string; id: string } | undefined {
  const model = input.model ?? input.model_id ?? input.modelId;
  if (typeof model === "string" && model.trim()) return { provider: "anthropic", id: model.trim() };
  if (isRecord(model) && typeof model.id === "string") {
    return { provider: typeof model.provider === "string" ? model.provider : "anthropic", id: model.id };
  }
  return undefined;
}

/** The env names of a read-only launch that are set, with their values: orchd reads them at each tool call. */
function readOnlyLaunchEnv(getenv: Machine["getenv"]): Record<string, string> {
  return Object.fromEntries([READ_ONLY_ENV, OUT_DIR_ENV].flatMap((name) => {
    const text = getenv(name);
    return text === undefined ? [] : [[name, text]];
  }));
}

const input = readJsonStdin();
const machine = machineFromProcess();
const session = presenceSession(machine.getenv);
if (session.kind === "not-orch") process.exit(0);
const { key, orchDir, settings } = session;
const cliEvent = process.argv.slice(2).find((argument) => !argument.startsWith("-"));
const event = eventName(cliEvent, input);
const transcriptPath = textValue(input.transcript_path ?? input.transcriptPath);
const sessionRefs: StatusPatch = {
  sessionPath: transcriptPath ?? undefined,
  sessionId: textValue(input.session_id ?? input.sessionId) ?? undefined,
  project: projectRoot(machine.getenv),
};

function report<M extends ReportMethod>(method: M, params: ParamsOf<M>): Promise<boolean> {
  return reportOnce(orchDir, method, params, settings.daemon.report_timeout_ms);
}

function reportStatus(status: StatusPatch): Promise<boolean> {
  const combined = { ...sessionRefs, ...status };
  return report("report-status", { key, status: { ...combined, filesTouched: combined.filesTouched == null ? combined.filesTouched : [...combined.filesTouched] } });
}

/** PreToolUse asks orchd to rule on the call and prints what the ruling means to Claude. */
async function gateToolCall(): Promise<void> {
  const call = hookToolCall(input);
  if (call === undefined) return;
  const cwd = textValue(input.cwd) ?? process.cwd();
  const wait = { deadline: performance.now() + settings.daemon.request_timeout_ms, timeoutMs: settings.daemon.request_timeout_ms, pollMs: settings.daemon.bridge_reconnect_ms };
  const answer = await requestUntilAnswered(orchDir, "tool-gate", gateRequest(key, cwd, readOnlyLaunchEnv(machine.getenv), call), wait, () => true);
  const output = preToolUseOutput(call, answer);
  if (output !== undefined) process.stdout.write(JSON.stringify(output));
}

/** A new, resumed or cleared session waits for its first prompt. A compaction happens
 *  mid-run and keeps the state. The session can start before its spawn registers it. */
async function reportStart(): Promise<void> {
  const waiting: StatusPatch = input.source === "compact" ? {} : { state: "idle", finishedAt: null, blockedMessage: null };
  const combined = { ...sessionRefs, ...waiting, model: modelValue(input) };
  const status = { ...combined, filesTouched: combined.filesTouched == null ? combined.filesTouched : [...combined.filesTouched] };
  await reportUntilAccepted(orchDir, { key, caller: callerCredential(machine.getenv) }, "report-status", { key, status }, {
    timeoutMs: settings.daemon.report_timeout_ms,
    waitMs: settings.timeouts.spawn_attach_ms,
    pollMs: settings.timeouts.spawn_attach_poll_ms,
  });
}

/** The session's token totals and model calls, as a status patch and a result carry them. */
function usageFields(usage: TranscriptUsage | undefined): Pick<StatusPatch, "tokens" | "turns"> {
  return usage === undefined ? {} : { tokens: usage.tokens, turns: usage.turns };
}

/** A turn that ends on a question waits for its answer as the next prompt. */
async function reportQuestion(question: string, text: string, usage: TranscriptUsage | undefined): Promise<void> {
  const notice: ParamsOf<"question"> = { notice: "question", agentId: key, questionId: randomUUID(), question: truncate(question, settings.daemon.report_text_chars), options: [], askedAt: machine.now() };
  await report("question", notice);
  await reportStatus({ state: "asking", blockedMessage: notice.question, lastText: truncateOptional(text, settings.daemon.report_text_chars), ...usageFields(usage) });
}

/** Every other turn end settles the run, with its final text as the result. */
async function reportDone(text: string | undefined, usage: TranscriptUsage | undefined): Promise<void> {
  const finishedAt = machine.now();
  await reportStatus({ state: "done", finishedAt, blockedMessage: null, lastText: truncateOptional(text, settings.daemon.report_text_chars) ?? null, ...usageFields(usage) });
  if (text === undefined) return;
  await report("report-result", { key, result: { text, sessionPath: transcriptPath ?? null, finishedAt, ...usageFields(usage) } });
}

/** Claude names the final reply in the Stop payload; the transcript can lag behind it.
 *  The transcript holds the session's token counts; Claude reports no cost. A question waits for
 *  its answer, and work in flight wakes the session later, so neither ends the run. */
async function reportStop(): Promise<void> {
  const transcript = readTranscript(transcriptPath);
  const usage = transcriptUsage(transcript);
  const text = textValue(input.last_assistant_message) ?? lastAssistantFromJsonl(transcript);
  const question = text === undefined ? undefined : trailingQuestion(text);
  if (text !== undefined && question !== undefined) await reportQuestion(question, text, usage);
  else if (stopWakesLater(input)) await reportStatus({ state: "working", lastText: truncateOptional(text, settings.daemon.report_text_chars) ?? null, ...usageFields(usage) });
  else await reportDone(text, usage);
}

async function reportStopFailure(): Promise<void> {
  const reason = [textValue(input.error), textValue(input.error_details)].filter((part) => part !== undefined).join(": ");
  await reportStatus({
    state: "error",
    lastError: reason || "Claude ended the turn on an API error",
    lastText: truncateOptional(textValue(input.last_assistant_message), settings.daemon.report_text_chars) ?? null,
    finishedAt: machine.now(),
  });
}

/** The hook's matcher passes only the notification types that wait on the human. */
async function reportNotification(): Promise<void> {
  await reportStatus({ state: "asking", blockedMessage: textValue(input.message) ?? "Claude is waiting for input" });
}

/** Each prompt Claude takes. orchd matches it to the delivery it typed by its echo. */
async function reportPrompt(): Promise<void> {
  const prompt = textValue(input.prompt);
  if (prompt !== undefined) await report("report-prompt", { key, prompt, delivery: null });
}

const handlers: Record<string, () => void | Promise<void>> = {
  pretooluse: gateToolCall,
  sessionstart: reportStart,
  userpromptsubmit: reportPrompt,
  notification: reportNotification,
  stop: reportStop,
  stopfailure: reportStopFailure,
};
/** The hook event that ran, under the name the mod reports it by, with what its payload carries. */
async function reportEvent(): Promise<void> {
  const name = textValue(input.hook_event_name) ?? cliEvent;
  if (name === undefined) return;
  const summary = eventSummary(input, settings.daemon.harness_event_chars);
  await report("report-harness-event", { key, events: [{ event: `${CLASSIC_EVENT_PREFIX}${name}`, at: machine.now(), summary }] });
}

await handlers[event]?.();
await reportEvent();
