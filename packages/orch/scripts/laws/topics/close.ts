/** Facts about src/policy/close-authority.ts: one fixture of agents written by the real writers,
 *  and what refuseClose and sweeps answer for every caller and every agent in it. The fixture's
 *  spawn tree and its open leases are facts too: Close.bend works out ownership from them. */
import { mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { hostIdentity } from "../../../src/hosts/identity.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { callerAuthority, refuseClose, sweeps } from "../../../src/policy/close-authority.ts";
import { ensureHarness, insertAgent } from "../../../src/store/agent-rows.ts";
import { closeAllStores } from "../../../src/store/connection.ts";
import { acquireLease, releaseLease } from "../../../src/store/lease-rows.ts";
import type { OrchDir } from "../../../src/types/core.ts";
import type { CloseAuthority } from "../../../src/types/policy.ts";
import { bendBool, bendDef, bendList, bendNat, type FactsFile } from "../bend.ts";

const HARNESS = "pi";

/** Each agent by its number: who spawned it. Two trees three deep and two wide, and a stray. */
const SPAWNED_BY: readonly (number | null)[] = [null, 0, 1, null, 3, null];
/** Open leases: agent → holder. A lease outside the holder's tree. */
const OPEN_LEASES: ReadonlyMap<number, number> = new Map([[5, 1]]);
/** Leases taken and released: agent → holder. A released lease owns nothing. */
const RELEASED_LEASES: ReadonlyMap<number, number> = new Map([[4, 2]]);

function idOf(agent: number): string {
  return `agent-${agent}`;
}

function up(agent: number | undefined | null): string {
  return agent === undefined || agent === null ? "Close.UpNone{}" : `Close.UpBy{${bendNat(agent)}}`;
}

/** A list of spawners or holders, as Close.Ups spells it. */
function ups(items: readonly string[]): string {
  return items.reduceRight((tail, head) => `Close.UpsCon{${head}, ${tail}}`, "Close.UpsEnd{}");
}

function seed(dir: OrchDir): void {
  ensureHarness(dir, HARNESS, HARNESS, 1);
  SPAWNED_BY.forEach((spawner, agent) => {
    insertAgent(dir, {
      host: hostIdentity(), id: idOf(agent), spawnedBy: spawner === null ? null : idOf(spawner),
      harnessId: HARNESS, cwd: process.cwd(), name: idOf(agent), createdAt: agent + 1,
    });
  });
  for (const [agent, holder] of RELEASED_LEASES) {
    acquireLease(dir, idOf(agent), idOf(holder), 10);
    releaseLease(dir, idOf(agent), idOf(holder), 11);
  }
  for (const [agent, holder] of OPEN_LEASES) acquireLease(dir, idOf(agent), idOf(holder), 12);
}

function authorityOf(caller: number | null): CloseAuthority {
  const authority = caller === null ? callerAuthority("operator", null) : callerAuthority("agent", { id: idOf(caller) });
  if (authority === null) throw new Error(`agent ${caller} has no close authority`);
  return authority;
}

export function facts(): FactsFile {
  const dir = orchDirAt(mkdtempSync(join(tmpdir(), "orch-laws-close-")));
  try {
    seed(dir);
    const agents = SPAWNED_BY.map((_, agent) => agent);
    const closers = [null, ...agents];
    const closeRows = closers.flatMap((caller) => agents.map((target) => {
      const closer = caller === null ? "Close.CloserHuman{}" : `Close.CloserAgent{${bendNat(caller)}}`;
      const refused = refuseClose(dir, authorityOf(caller), idOf(target)) !== null;
      return `Close.CloseRow{${closer}, ${bendNat(target)}, ${bendBool(refused)}}`;
    }));
    const sweepRows = agents.flatMap((caller) => agents.map((target) =>
      `Close.SweepRow{${bendNat(caller)}, ${bendNat(target)}, ${bendBool(sweeps(dir, idOf(caller), idOf(target)))}}`));
    return {
      topic: "Close",
      defs: [
        bendDef("Who spawned each agent of the fixture.", "close_tree", "Close.Ups", ups(SPAWNED_BY.map(up))),
        bendDef("Who holds each agent's open lease.", "close_leases", "Close.Ups", ups(agents.map((agent) => up(OPEN_LEASES.get(agent))))),
        bendDef("The human and every agent closing every agent, and whether refuseClose refused.", "close_rows", "List<Close.CloseRow>", bendList(closeRows)),
        bendDef("Every agent's `close --all` over every agent, and whether sweeps took it.", "sweep_rows", "List<Close.SweepRow>", bendList(sweepRows)),
      ],
    };
  } finally {
    closeAllStores();
    rmSync(dir, { recursive: true, force: true });
  }
}
