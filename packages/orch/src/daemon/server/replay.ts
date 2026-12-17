import type { OrchDir } from "../../types/core.ts";
import { appendEvent, newestEventSeq, oldestEventSeq, selectEventsSince } from "../../store/event-rows.ts";
import type { NotifyEvent } from "../../protocol/notify.ts";
import { NOTIFY_EVENT } from "../../protocol/notify.ts";
import { storeId } from "../../store/store-identity.ts";
import type { StoredEvent } from "../../types/store.ts";
import type { BufferedEvent } from "../../types/daemon.ts";
import type { EventLogPlace } from "../../protocol/event-log-place.ts";
import type { HostId } from "../../types/host.ts";

/** The identity of the event log this orchd writes: the store it is in, and the build writing
 *  it. A place held in a log continues only in that same log: a rebuilt store numbers its
 *  events from the start again, and another build may not write what the old one did. */
export function eventLogId(orchDir: OrchDir, at: number, codeHash: string): string {
  return `${storeId(orchDir, at)}@${codeHash}`;
}

/** Stored rows as the events a subscriber is sent; a row this build cannot read is left out. */
function buffered(rows: readonly StoredEvent[]): BufferedEvent[] {
  return rows.flatMap(({ event, seq }) => {
    const parsed = NOTIFY_EVENT.safeParse(event);
    return parsed.success ? [{ event: parsed.data, seq }] : [];
  });
}

/** Maximum number of durable events returned by one replay request. Retention is configured
 * separately; this bound prevents a subscriber from being flooded by an unbounded replay. */
export const REPLAY_WINDOW = 1_000;

export class ReplayBuffer {
  constructor(private readonly orchDir: OrchDir, private readonly now: () => number, private readonly codeHash: string) {}

  push(event: NotifyEvent): BufferedEvent {
    const stored = appendEvent(this.orchDir, this.now(), event);
    return { event, seq: stored.seq };
  }

  /** This log's current position. */
  place(): EventLogPlace {
    return { seq: newestEventSeq(this.orchDir), log: eventLogId(this.orchDir, this.now(), this.codeHash) };
  }

  /** What a linked host's orchd missed since the place it holds: the events about the agents it
   *  asked this host to run. Null when that place does not continue here: it was read from
   *  another log, this log never issued it, events after it were pruned, or more wait than one
   *  replay carries. That host then reloads the state of its agents here instead. */
  resume(place: EventLogPlace, origin: HostId | null): BufferedEvent[] | null {
    if (place.log !== eventLogId(this.orchDir, this.now(), this.codeHash) || place.seq > newestEventSeq(this.orchDir)) return null;
    const oldestSeq = oldestEventSeq(this.orchDir);
    if (oldestSeq !== undefined && place.seq < oldestSeq - 1) return null;
    const missed = selectEventsSince(this.orchDir, place.seq, REPLAY_WINDOW + 1, origin);
    return missed.length > REPLAY_WINDOW ? null : buffered(missed);
  }
}
