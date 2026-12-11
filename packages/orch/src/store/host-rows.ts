import type { OrchDir } from "../types/core.ts";
import { and, asc, desc, eq, isNull } from "drizzle-orm";
import { orm, withTransaction, type Orm } from "./connection.ts";
import { hostEventCursors, hostLinks, hostNames, hostPlexers as hostPlexerTable, hosts } from "../db/schema.ts";
import type { HostPlexerRow } from "../types/store.ts";
import type { HostId, HostOffline } from "../types/host.ts";
import type { HostIdentity } from "../protocol/shapes/host.ts";
import type { LinkedHost } from "../types/process.ts";
import type { EventLogPlace } from "../protocol/event-log-place.ts";

/** The hosts orch reaches over SSH: the name settings gives each, bound to the host id
 *  it answered as, and the stretches of time orch held a link to it. A host's id is its
 *  own ({@link hostIdentity}); a hostname or a settings name only points at one.
 */

/** What binding a settings name to the host that answered on its route decided. */
export type HostBinding =
  | { readonly kind: "bound" }
  | { readonly kind: "mismatch"; readonly boundId: HostId };

/** Bind `name` to the host that answered as `host`, recording that host. The first answer
 *  binds the name; a later answer from another id is a different machine and is refused. */
export function bindHostName(orchDir: OrchDir, name: string, host: HostIdentity, now: number): HostBinding {
  return withTransaction(orchDir, () => {
    const db = orm(orchDir);
    const bound = db.select({ hostId: hostNames.hostId }).from(hostNames).where(eq(hostNames.name, name)).get();
    if (bound !== undefined && bound.hostId !== host.id) return { kind: "mismatch", boundId: bound.hostId };
    ensureHost(orchDir, host, now);
    if (bound === undefined) db.insert(hostNames).values({ name, hostId: host.id, boundAt: now }).run();
    return { kind: "bound" };
  });
}

/** The host id a settings name is bound to, or null before that host first answered. */
export function hostIdOfName(orchDir: OrchDir, name: string): HostId | null {
  return orm(orchDir).select({ hostId: hostNames.hostId }).from(hostNames).where(eq(hostNames.name, name)).get()?.hostId ?? null;
}

/** Forget which host a name meant, so the next host to answer on its route binds it. */
export function unbindHostName(orchDir: OrchDir, name: string): void {
  orm(orchDir).delete(hostNames).where(eq(hostNames.name, name)).run();
}

/** This orchd's place in a host's event log; null when it holds none. */
export function hostEventCursor(orchDir: OrchDir, hostId: HostId): EventLogPlace | null {
  return orm(orchDir).select({ seq: hostEventCursors.seq, log: hostEventCursors.log }).from(hostEventCursors).where(eq(hostEventCursors.hostId, hostId)).get() ?? null;
}

/** Record that every event in a host's log up to the cursor has been taken. */
export function setHostEventCursor(orchDir: OrchDir, hostId: HostId, cursor: EventLogPlace): void {
  orm(orchDir).insert(hostEventCursors).values({ hostId, seq: cursor.seq, log: cursor.log })
    .onConflictDoUpdate({ target: hostEventCursors.hostId, set: { seq: cursor.seq, log: cursor.log } }).run();
}

/** Drop this orchd's place in a host's event log: it no longer continues there. */
export function forgetHostEventCursor(orchDir: OrchDir, hostId: HostId): void {
  orm(orchDir).delete(hostEventCursors).where(eq(hostEventCursors.hostId, hostId)).run();
}

/** Close a host's open link row. `until > since` forbids closing a row at its own start,
 *  so a link opened this same millisecond closes one later. */
function closeOpenLink(db: Orm, hostId: HostId, at: number): void {
  const open = db.select({ since: hostLinks.since }).from(hostLinks)
    .where(and(eq(hostLinks.hostId, hostId), isNull(hostLinks.until))).get();
  if (open === undefined) return;
  db.update(hostLinks).set({ until: Math.max(at, open.since + 1) })
    .where(and(eq(hostLinks.hostId, hostId), isNull(hostLinks.until))).run();
}

/** Record that the link to a host came up. */
export function openHostLink(orchDir: OrchDir, hostId: HostId, now: number): void {
  withTransaction(orchDir, () => {
    const db = orm(orchDir);
    closeOpenLink(db, hostId, now);
    const since = db.select({ until: hostLinks.until }).from(hostLinks)
      .where(eq(hostLinks.hostId, hostId)).orderBy(desc(hostLinks.since)).limit(1).get()?.until ?? now;
    const opensAt = Math.max(now, since);
    db.insert(hostLinks).values({ hostId, since: opensAt, until: null, lastSeen: opensAt }).run();
  });
}

/** Record that the far side of an open link answered at `now`. */
export function touchHostLink(orchDir: OrchDir, hostId: HostId, now: number): void {
  orm(orchDir).update(hostLinks).set({ lastSeen: now })
    .where(and(eq(hostLinks.hostId, hostId), isNull(hostLinks.until))).run();
}

/** Record that the link to a host went down at `now`. */
export function closeHostLink(orchDir: OrchDir, hostId: HostId, now: number): void {
  withTransaction(orchDir, () => closeOpenLink(orm(orchDir), hostId, now));
}

/** Close every link a previous orchd left open, at the last instant each was seen: a link
 *  dies with the orchd that held it, and nothing after its last answer was ever observed. */
export function closeOrphanedHostLinks(orchDir: OrchDir): void {
  withTransaction(orchDir, () => {
    const db = orm(orchDir);
    const open = db.select({ hostId: hostLinks.hostId, lastSeen: hostLinks.lastSeen }).from(hostLinks).where(isNull(hostLinks.until)).all();
    for (const link of open) closeOpenLink(db, link.hostId, link.lastSeen);
  });
}

/** Record a host if it has not already been recorded. */
export function ensureHost(orchDir: OrchDir, host: HostIdentity, createdAt: number): void {
  orm(orchDir).insert(hosts).values({ id: host.id, name: host.name, os: host.os, createdAt }).onConflictDoNothing().run();
}

/** Record the currently installed version for one host/plexer pair. Upgrading
 * closes the old interval before opening exactly one new row. */
export function ensureHostPlexer(orchDir: OrchDir, hostId: HostId, plexerId: string, version: string, since: number): void {
  const normalized = version.trim();
  if (!normalized) throw new Error("host plexer version must not be empty");
  withTransaction(orchDir, () => {
    const db = orm(orchDir);
    const current = db.select({ since: hostPlexerTable.since, version: hostPlexerTable.version }).from(hostPlexerTable)
      .where(and(eq(hostPlexerTable.hostId, hostId), eq(hostPlexerTable.plexerId, plexerId), isNull(hostPlexerTable.until))).get();
    if (current?.version === normalized) return;
    const at = current ? Math.max(since, current.since + 1) : since;
    if (current) db.update(hostPlexerTable).set({ until: at }).where(and(eq(hostPlexerTable.hostId, hostId), eq(hostPlexerTable.plexerId, plexerId), isNull(hostPlexerTable.until))).run();
    db.insert(hostPlexerTable).values({ hostId, plexerId, since: at, until: null, version: normalized }).run();
  });
}

/** Read host plexer history, or only the current open row when requested. */
export function hostPlexers(orchDir: OrchDir, hostId?: HostId, plexerId?: string): HostPlexerRow[] {
  const query = orm(orchDir).select().from(hostPlexerTable);
  const rows = hostId === undefined
    ? (plexerId === undefined ? query : query.where(eq(hostPlexerTable.plexerId, plexerId)))
    : (plexerId === undefined ? query.where(eq(hostPlexerTable.hostId, hostId)) : query.where(and(eq(hostPlexerTable.hostId, hostId), eq(hostPlexerTable.plexerId, plexerId))));
  return rows.orderBy(asc(hostPlexerTable.hostId), asc(hostPlexerTable.plexerId), asc(hostPlexerTable.since)).all()
    .map((row) => ({ hostId: row.hostId, plexerId: row.plexerId, since: row.since, until: row.until, version: row.version }));
}

/** Whether a host's link is down, with when the host was last seen; null while its link is up. */
export interface HostLinkRecord {
  readonly since: number;
  readonly until: number | null;
  readonly lastSeen: number;
}

export function latestHostLink(orchDir: OrchDir, hostId: HostId): HostLinkRecord | null {
  const row = orm(orchDir).select({ since: hostLinks.since, until: hostLinks.until, lastSeen: hostLinks.lastSeen }).from(hostLinks)
    .where(eq(hostLinks.hostId, hostId)).orderBy(desc(hostLinks.since)).limit(1).get();
  return row ?? null;
}

/** Whether a host's link is down, with when the host was last seen; null while its link is up. */
export function hostOffline(orchDir: OrchDir, hostId: HostId): HostOffline | null {
  const link = latestHostLink(orchDir, hostId);
  if (link === null) return { lastSeen: null };
  return link.until === null ? null : { lastSeen: link.lastSeen };
}

/** The hosts orch reaches over a link, by id: every host a configured name is bound to. */
export function linkedHosts(orchDir: OrchDir): ReadonlyMap<HostId, LinkedHost> {
  const rows = orm(orchDir).select({ id: hostNames.hostId, name: hostNames.name }).from(hostNames).all();
  return new Map(rows.map((row) => [row.id, { id: row.id, name: row.name }]));
}
