// A plexer home for orch's own structure. orchd drives the caller's plexer, which runs on this
// machine, and records the coordinate it hands back in the same breath.
import { clearHome, homeHandle, recordHome } from "../../store/home-rows.ts";
import { guardOf } from "../../grants/registry.ts";
import type { Guard } from "../../types/grants.ts";
import type { OrchDir } from "../../types/core.ts";
import type { GrantAction } from "../../types/store.ts";
import type { CreatedHome, HomeSubject, SpaceHomeRole } from "../../types/backend.ts";
import type { OpenHomeRequest } from "../../types/command.ts";
import type { DaemonContext } from "../../types/services.ts";

/** The mark every home orch opens carries: allowable, but never unmarked.
 *  Without it a fleet's home is indistinguishable from the human's own panes and
 *  its agents read as random agents with no discoverable origin. */
export const ORCH_HOME_LABEL = "orch";

/** The label orch asks a plexer to put on a home it opens for itself. */
export function homeLabel(name: string): string {
  return `${ORCH_HOME_LABEL}/${name}`;
}

/**
 * Open a plexer home for one space or pack and record its coordinate. A home
 * opened on a human's approval spends that approval here, by `actor`, before the record, so a spent approval never records a second home.
 *
 * Returns the home as the plexer created it — coordinate, root group and root
 * place. The coordinate is for orch to STORE and to hand back to the plexer —
 * never to display and never to use as an orch id.
 */
export async function openHome(request: OpenHomeRequest): Promise<CreatedHome> {
  const { services, subject, plexerId, home, cwd, label, env, grant, actor } = request;
  const created = await home.create(subject, { cwd, label: homeLabel(label), env });
  recordSubjectHome(services.orchDir, guardOf(services.orchDir, services.settings.current().grants, services.machine.getenv, services.machine.environ), { subject, plexerId, handle: created.coordinate, grant: grant ?? null, actor }, services.machine.now());
  return created;
}

/** The recorded home coordinate the plexer still lists. A home the human closed
 *  from the plexer side leaves its row open; that row is dropped here so the
 *  subject is owed a fresh home instead of a spawn into a coordinate that is gone. */
export async function listedHomeHandle(services: DaemonContext, subject: HomeSubject, plexerId: string, role: SpaceHomeRole | null): Promise<string | null> {
  const handle = homeHandle(services.orchDir, subject, plexerId);
  if (handle === null) return null;
  if (role === null || (await role.list()).some((home) => home.coordinate === handle)) return handle;
  clearHome(services.orchDir, subject);
  return null;
}

/** Record a home the caller's plexer opened. A home opened on a human's approval spends that
 *  approval here, by `actor`, in the same transaction as the record, so a home that never opened
 *  costs no grant and a retry finds the approval unspent. */
function recordSubjectHome(directory: OrchDir, guard: Guard, record: { readonly subject: HomeSubject; readonly plexerId: string; readonly handle: string; readonly grant: GrantAction | null; readonly actor: string | null }, now: number): void {
  if (record.grant !== null && !guard.spend(record.grant, record.actor)) {
    throw new Error("the approval to open this home was already spent by another spawn; run the spawn again to ask for a new one");
  }
  recordHome(directory, record.subject, record.plexerId, record.handle, now);
}
