/** Facts about isOrphan, evaluated against leases whose holders are live or ended. */
import { processStartToken } from "../../../src/process-identity.ts";
import { ensureHarness, endAgent, getOrCreateSessionAgent, insertAgent } from "../../../src/store/agent-rows.ts";
import { acquireLease } from "../../../src/store/lease-rows.ts";
import { isOrphan } from "../../../src/policy/orphan.ts";
import type { OrchDir } from "../../../src/types/core.ts";
import { removeTempDir, tempOrchDir } from "../../../test/helpers/tempdir.ts";
import { bendBool, bendDef, bendList, type FactsFile } from "../bend.ts";
import { TEST_HERE, TEST_HOST } from "../../../test/helpers/host.ts";

const HOLDERS = ["none", "live", "dead"] as const;
type Holder = (typeof HOLDERS)[number];
interface Input { readonly root: boolean; readonly holder: Holder }

function domain(): Input[] {
  return [true, false].flatMap((root) => HOLDERS.map((holder) => ({ root, holder })));
}

function seed(dir: OrchDir): { live: string; dead: string } {
  ensureHarness(dir, "pi", "pi", 1);
  const startToken = processStartToken(process.pid);
  if (startToken === undefined) throw new Error("no start token for current process");
  const live = getOrCreateSessionAgent(dir, { pid: process.pid, startToken, sessionToken: "live", harnessId: "pi", cwd: dir, label: "live", host: TEST_HOST, now: 1 }).id;
  const dead = getOrCreateSessionAgent(dir, { pid: 999_999_999, startToken: "gone", sessionToken: "dead", harnessId: "pi", cwd: dir, label: "dead", host: TEST_HOST, now: 1 }).id;
  endAgent(dir, dead, 2, null);
  return { live, dead };
}

function terms(input: Input, result: boolean): string {
  const holder = input.holder === "none" ? "Orphans.OrphansNoLease{}" : input.holder === "live" ? "Orphans.OrphansLive{}" : "Orphans.OrphansDead{}";
  return `Orphans.OrphansRow{${bendBool(input.root)}, ${holder}, ${bendBool(result)}}`;
}

export function facts(): FactsFile {
  const dir = tempOrchDir("orch-laws-orphans-");
  try {
    const holders = seed(dir);
    const rows = domain().map((input, index) => {
      const id = `orphan-${index}`;
      const spawnedBy = input.root ? null : holders.live;
      insertAgent(dir, { id, harnessId: "pi", host: TEST_HOST, cwd: dir, name: id, createdAt: 3, spawnedBy });
      if (input.holder !== "none") acquireLease(dir, id, input.holder === "live" ? holders.live : holders.dead, 4);
      return terms(input, isOrphan(TEST_HERE, dir, { id, spawnedBy }));
    });
    return { topic: "Orphans", defs: [bendDef("Every root/spawned and lease-holder liveness input.", "orphan_rows", "List<Orphans.OrphansRow>", bendList(rows))] };
  } finally {
    removeTempDir(dir);
  }
}
