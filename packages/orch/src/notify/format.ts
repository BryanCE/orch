// Leaf module: the canonical notification formatter. It imports no notify module,
// so the sink builtins can format without re-entering the router that composes them.
import { errorMessage } from "../util.ts";
import { textValue, truncate } from "../text.ts";
import type { NotifyEvent } from "../protocol/notify.ts";
import type { NotifyEntry } from "../settings/schema.ts";

/** ANSI foreground code for blue. */
const ANSI_FG_BLUE = 34;
/** ANSI foreground code for green. */
const ANSI_FG_GREEN = 32;
/** ANSI foreground code for yellow. */
const ANSI_FG_YELLOW = 33;
/** ANSI foreground code for red. */
const ANSI_FG_RED = 31;
/** ANSI foreground code for magenta. */
const ANSI_FG_MAGENTA = 35;
/** ANSI foreground code for cyan. */
const ANSI_FG_CYAN = 36;
/** FNV-1a 32-bit hash multiplier. */
const FNV_32_PRIME = 16777619;

export function oneLine(error: unknown): string {
  return errorMessage(error).replace(/\s+/g, " ").trim();
}

const SPACE_COLORS = ["#2563eb", "#16a34a", "#d97706", "#dc2626", "#9333ea", "#0891b2", "#db2777", "#4f46e5"] as const;
const SPACE_ANSI = [ANSI_FG_BLUE, ANSI_FG_GREEN, ANSI_FG_YELLOW, ANSI_FG_RED, ANSI_FG_MAGENTA, ANSI_FG_CYAN, ANSI_FG_MAGENTA, ANSI_FG_BLUE] as const;

function hashSpaceName(space: string): number {
  let hash = 2166136261;
  for (let index = 0; index < space.length; index++) {
    hash ^= space.charCodeAt(index);
    hash = Math.imul(hash, FNV_32_PRIME);
  }
  return hash >>> 0;
}

/** Stable palette color for a space. */
export function spaceColor(space: string): string {
  const color = SPACE_COLORS[hashSpaceName(space) % SPACE_COLORS.length];
  if (color === undefined) throw new Error(`no palette color for space ${space}`);
  return color;
}

function spaceAnsi(space: string): string {
  const ansi = SPACE_ANSI[hashSpaceName(space) % SPACE_ANSI.length];
  if (ansi === undefined) throw new Error(`no palette color for space ${space}`);
  return `\u001b[${ansi}m`;
}

export function spaceLabelForKey(_key: string): string {
  return "space";
}

function eventSpace(event: NotifyEvent): string {
  return event.space ?? spaceLabelForKey(event.key);
}

/** Harness-neutral label used when presence has no human-assigned name. */
export function abstractAgentLabel(space: string, key: string): string {
  const shortId = key.includes(":") ? key.slice(key.lastIndexOf(":") + 1) : key;
  return `${space}/agent-${shortId}`;
}

function eventAgent(event: NotifyEvent, space: string): string {
  const name = event.name?.trim();
  const agent = event.agent?.trim();
  const fallback = abstractAgentLabel(space, event.key);
  return [name, agent, fallback].find((value) => value !== undefined && value.length > 0) ?? fallback;
}

/** Structured form of the canonical notification text and event metadata. */
interface NotificationPayload {
  title: string;
  body: string;
  space: string;
  spaceColor: string;
  host: string;
  key: string;
  agent: string | null;
  /** Human/registry display name. */
  name: string | null;
  tab: string | null;
  model: string | null;
  oldState: string | null;
  newState: string;
  /** Transition ordinal for this agent; `(key, seq)` identifies the event. */
  seq: number | null;
  task: string | null;
  cost: number | null;
  ts: string;
  lastError: string | null;
};

/** Build the canonical structured payload consumed by non-text sinks. */
function notificationPayload(event: NotifyEvent, summaryChars: number): NotificationPayload {
  const space = eventSpace(event);
  const { title, body } = notificationText(event, { summaryChars });
  const cost = "cost" in event ? event.cost : undefined;
  return {
    title,
    body,
    space,
    spaceColor: spaceColor(space),
    host: event.host.name,
    key: event.key,
    agent: eventAgent(event, space),
    name: event.name ?? null,
    tab: event.tab,
    model: event.model,
    oldState: "oldState" in event ? event.oldState : null,
    newState: event.newState,
    seq: event.seq ?? null,
    task: "task" in event ? event.task ?? null : null,
    cost: cost ?? null,
    ts: event.ts,
    lastError: "lastError" in event ? event.lastError ?? null : null,
  };
}

export function payload(event: NotifyEvent, summaryChars: number): string {
  return JSON.stringify(notificationPayload(event, summaryChars));
}

function notificationSummary(event: NotifyEvent, summaryChars: number): string {
  let summary: string;
  switch (event.type) {
    case "transition":
      // A finished agent is summarized by what it REPORTED, not by what it was asked. An
      // empty lastText is no report at all, so it falls through to the task rather than
      // rendering a blank line — `textValue` says "absent or blank" where `||` only implied it.
      if (event.newState === "done") summary = textValue(event.lastText) ?? textValue(event.task) ?? "state changed";
      else if (event.newState === "error") summary = event.lastError ?? event.task ?? "agent error";
      else if (event.newState === "blocked") summary = event.task ?? "agent needs input";
      else if (event.newState === "waiting" || event.oldState === "waiting") summary = event.reason ?? event.task ?? "lock wait";
      else summary = event.task ?? "state changed";
      break;
    case "asking":
      summary = event.task ?? "agent is asking";
      break;
    case "message":
      summary = event.mail.from === null ? event.mail.text : `${event.mail.from}: ${event.mail.text}`;
      break;
    case "closed":
      summary = "closed";
      break;
    case "harness":
      summary = event.summary === "" ? event.event : `${event.event} ${event.summary}`;
      break;
    case "task":
      summary = event.task;
      break;
    default: {
      const exhaustive: never = event;
      return exhaustive;
    }
  }
  return truncate(oneLine(summary).replace(/^Q:\s*/i, ""), summaryChars);
}

function notificationDetails(event: NotifyEvent, title: string, space: string, color: string): string {
  const details: string[] = [title, `Space: ${space} (${color})`];
  if (event.tab) details.push(`Tab: ${event.tab}`);
  if (event.model) details.push(`Model: ${event.model}`);
  if ("task" in event && event.task && event.newState !== "blocked") details.push(`Task: ${oneLine(event.task)}`);
  if ("lastError" in event && event.lastError && event.newState !== "error") details.push(`Error: ${oneLine(event.lastError)}`);
  const cost = "cost" in event ? event.cost : undefined;
  if (typeof cost === "number") details.push(`Cost: $${cost.toFixed(2)}`);
  return details.join("\n");
}

/** `STATE [space] agent:` — the part of a title that names the event, with no summary.
 *  An agent in no space gets no bracket: `[]` on every line said nothing. */
function notificationHeading(event: NotifyEvent, options: { colorize?: boolean } = {}): string {
  const space = eventSpace(event);
  const agent = eventAgent(event, space);
  const state = oneLine(textValue(event.newState) ?? "unknown").toUpperCase();
  if (space.length === 0) return `${state} ${agent}:`;
  return `${state} ${spaceTag(space, options.colorize === true)} ${agent}:`;
}

/** `[space]`, colored per space when asked. */
export function spaceTag(space: string, colorize: boolean): string {
  return colorize ? `${spaceAnsi(space)}[${space}]\u001b[0m` : `[${space}]`;
}

/** `summaryChars` is how much of the report the title keeps: a notification takes
 *  `notification.title_chars`, a stream line takes `monitor.summary_chars`. */
export function notificationText(event: NotifyEvent, options: { colorize?: boolean; summaryChars: number }): { title: string; body: string } {
  const space = eventSpace(event);
  const title = `${notificationHeading(event, options)} ${notificationSummary(event, options.summaryChars)}`;
  const body = notificationDetails(event, title, space, spaceColor(space));
  return { title, body };
}

/** A sink as `orch settings notify` and `orch notify test` name it. */
export function notifySinkLabel(sink: NotifyEntry): string {
  if (sink.id === "webhook") {
    const url = sink.url;
    return `webhook ${typeof url === "string" ? url : ""}`;
  }
  if (sink.id === "command") {
    const command = sink.command;
    return `command ${Array.isArray(command) ? command.map((part) => String(part)).join(" ") : ""}`;
  }
  return sink.id;
}

