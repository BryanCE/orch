import type { Logger, OrchDir } from "../../types/core.ts";
import { notify } from "../../notify/router.ts";
import { abstractAgentLabel, spaceLabelForKey } from "../../notify/format.ts";
import type { NotifyEvent } from "../../protocol/notify.ts";
import type { NotifyEntry } from "../../settings/schema.ts";
import type { GlobalSettingsManager } from "../../types/services.ts";
import type { DaemonState } from "./state.ts";
import type { Machine } from "../../machine.ts";

/** How many events this daemon has published for each agent. The publish point is the
 * one place every event passes through, so the ordinal it stamps is unique per agent. */
const published = new Map<string, number>();

/** The signature of the last event published for each agent. */
const lastPublished = new Map<string, string>();

/** True when this event is the same transition as the last one published for its agent, with
 *  no other event of that agent between them. A turn a message starts inside a run ends on the
 *  same transition as the run's first turn; the flip to working between them makes it new. */
export function isRepeatTransition(event: NotifyEvent): boolean {
  let oldState = "";
  let dispatchId = "";
  let task = "";
  let askCount = "";
  let gaveUp = "";
  switch (event.type) {
    case "transition":
    case "asking":
      oldState = event.oldState;
      dispatchId = event.dispatchId ?? "";
      task = event.task ?? "";
      if (event.type === "asking") {
        askCount = String(event.askCount);
        gaveUp = event.gaveUp ? "gave-up" : "";
      }
      break;
    case "closed":
      oldState = event.oldState;
      break;
    case "task":
      oldState = event.oldState;
      task = event.task;
      break;
    // Two messages, or two events of a harness, that read alike are two events.
    case "message":
    case "harness":
      return false;
    default: {
      const exhaustive: never = event;
      return exhaustive;
    }
  }
  const signature = `${oldState}>${event.newState}|${dispatchId}|${task}|${askCount}|${gaveUp}`;
  const repeated = lastPublished.get(event.key) === signature;
  lastPublished.set(event.key, signature);
  return repeated;
}

/** Publish one event to the RPC stream and every configured sink. */
export function emitAndNotify(
  emit: (event: NotifyEvent) => void,
  sinks: NotifyEntry[],
  event: NotifyEvent,
  orchDir: OrchDir | undefined,
  settings: GlobalSettingsManager,
  logger: Logger | undefined,
  getenv: Machine["getenv"],
): void {
  if (isRepeatTransition(event)) return;
  deliverEvent(emit, sinks, event, orchDir, settings, logger, getenv);
}

/** Stamp one event with this orchd's per-agent ordinal and hand it to the stream and the sinks. */
function deliverEvent(
  emit: (event: NotifyEvent) => void,
  sinks: NotifyEntry[],
  event: NotifyEvent,
  orchDir: OrchDir | undefined,
  settings: GlobalSettingsManager,
  logger: Logger | undefined,
  getenv: Machine["getenv"],
): void {
  const space = event.space ?? spaceLabelForKey(event.key);
  const seq = (published.get(event.key) ?? 0) + 1;
  published.set(event.key, seq);
  const named = event.agent?.trim() ? event : { ...event, agent: abstractAgentLabel(space, event.key), space };
  const canonical: NotifyEvent = { ...named, seq };
  emit(canonical);
  if (orchDir !== undefined) notify(orchDir, settings.current(), sinks, canonical, getenv, logger);
}

/** Publish one event as orchd: to every subscriber on its socket and every configured sink. */
export function publishFromOrchd(state: DaemonState, event: NotifyEvent): void {
  const settings = state.services.settings;
  emitAndNotify((value) => state.server?.emit(value), settings.current().notify, event, state.directory, settings, state.services.logger, state.services.machine.getenv);
}

/** Publish, as orchd, an event a linked host's orchd published about its own agent. That orchd
 *  already held back a repeat, so every event it sends is published here. */
export function publishRelayed(state: DaemonState, event: NotifyEvent): void {
  const settings = state.services.settings;
  deliverEvent((value) => state.server?.emit(value), settings.current().notify, event, state.directory, settings, state.services.logger, state.services.machine.getenv);
}
