import type { AgentState } from "../agent-state.ts";
import { agentInScope } from "../policy/scope.ts";
import { isAgentId } from "../shared/agent-id.ts";
import { withinSpaceCeiling } from "../shared/space.ts";
import { truncate } from "../text.ts";
import type { NotifyEvent, NotifyMail } from "../protocol/notify.ts";
import type { ResolvedCallerScope } from "../types/policy.ts";
import { ARROW } from "../util.ts";
import { eventState } from "./event.ts";
import { notificationText, oneLine } from "./format.ts";

/** Whether one streamed event belongs on this caller's default stream. */
export function inWatcherScope(event: NotifyEvent, scope: ResolvedCallerScope, callerSpace: string | null): boolean {
  const key = event.key;
  // The key IS the minted id (A1), so there is one lookup and no second id space.
  const agentId = isAgentId(key) ? key : null;
  // A message event is keyed by its RECIPIENT, so mail a worker sent this session
  // carries this session's own key. That is the only event of its own a session
  // watches: its own transitions are what it is doing, not what it owns.
  if (key === scope.address) return event.type === "message";
  if (agentId === null || !withinSpaceCeiling(event.space ?? null, callerSpace)) return false;
  return agentInScope({
    spaceWide: !scope.mine,
    mineAddress: scope.address,
    leaseOwner: event.holder ?? null,
    recordSpawnedBy: event.spawnedBy,
  });
}

/** Whether one event belongs on the monitor: an agent state in `monitor.on`, a
 *  worker's report, or the end of a watched lock wait (got it, or gave up). A mid-turn
 *  flip (working, idle, a blocked signal and release) is the noise the monitor exists to drop. */
export function onMonitor(on: readonly AgentState[]): (event: NotifyEvent) => boolean {
  return (event) => {
    if (event.type === "message") return true;
    if (event.type === "transition" && event.oldState === "waiting" && on.includes("waiting")) return true;
    const state = eventState(event);
    return state !== undefined && on.includes(state);
  };
}

/** One readable line: what happened, and nothing about the fleet's books. Cost and pack
 *  capacity are `orch status` columns; on a stream they buried the one thing the line says. */
export function renderEventLine(event: NotifyEvent, coordinate: string | null, summaryChars: number): string {
  // The plexer coordinate is opaque: echo it verbatim and never resolve it to a
  // configured label that could make the coordinate look like an orch-chosen name.
  const textEvent: NotifyEvent = { ...event, space: coordinate ?? "" };
  // Mail is keyed by its recipient, so its line names the event, not that recipient.
  if (event.type === "message") return mailLine(event.mail, summaryChars);
  if (event.type === "harness") return notificationText(textEvent, { colorize: true, summaryChars }).title;
  return `${notificationText(textEvent, { colorize: true, summaryChars }).title}  ${eventStateChange(event)}`;
}

/** The code `orch message read` takes: the first group of the mail's id. */
function mailCode(id: string): string {
  return id.split("-")[0] ?? id;
}

/** `MESSAGE <code> from <name>: <text>`, the text cut at `summaryChars`; the code reads all of it. */
function mailLine(mail: NotifyMail, summaryChars: number): string {
  const sender = mail.from === null ? "" : ` from ${mail.from}`;
  return `MESSAGE ${mailCode(mail.id)}${sender}: ${truncate(oneLine(mail.text), summaryChars)}`;
}

function eventStateChange(event: Exclude<NotifyEvent, { type: "message" | "harness" }>): string {
  switch (event.type) {
    case "asking":
      return `${event.oldState}${ARROW}asking (asked ${event.askCount}x${event.gaveUp ? "; gave up" : ""})`;
    case "transition":
    case "closed":
    case "task":
      return `${event.oldState}${ARROW}${event.newState}`;
    default: {
      const exhaustive: never = event;
      return exhaustive;
    }
  }
}
