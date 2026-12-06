/** Facts about src/policy/caller.ts: callerKindOf over every credential shape. For each row the
 *  store can hold for the caller's process there is one fresh store, written by the real writers;
 *  in it, every launch id and session token the credential can carry. */
import { mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { hostIdentity } from "../../../src/hosts/identity.ts";
import { OPERATOR_HARNESS_ID } from "../../../src/identity/operator.ts";
import { orchDirAt } from "../../../src/orch-dir.ts";
import { callerKindOf, type CallerKind } from "../../../src/policy/caller.ts";
import { processStartToken } from "../../../src/process-identity.ts";
import { hereAgentIfAny } from "../../../src/process-place.ts";
import { mintAgentId } from "../../../src/shared/agent-id.ts";
import { claimAgent, ensureHarness, getOrCreateSessionAgent, insertAgent } from "../../../src/store/agent-rows.ts";
import { closeAllStores } from "../../../src/store/connection.ts";
import { recordProcess } from "../../../src/store/interval-rows.ts";
import type { CallerCredential, OrchDir } from "../../../src/types/core.ts";
import { bendDef, bendList, type FactsFile } from "../bend.ts";

const LAUNCHES = ["none", "claimed", "unclaimed", "unknown"] as const;
type Launch = (typeof LAUNCHES)[number];
const SESSIONS = ["none", "own", "other"] as const;
type Session = (typeof SESSIONS)[number];
const PROCESSES = ["operator", "session", "agent", "none"] as const;
type ProcessRow = (typeof PROCESSES)[number];

const LAUNCH_TERMS: Record<Launch, string> = {
  none: "Callers.LaunchNone{}", claimed: "Callers.LaunchClaimed{}", unclaimed: "Callers.LaunchUnclaimed{}", unknown: "Callers.LaunchUnknown{}",
};
const SESSION_TERMS: Record<Session, string> = { none: "Callers.SessionNone{}", own: "Callers.SessionOwn{}", other: "Callers.SessionOther{}" };
const PROCESS_TERMS: Record<ProcessRow, string> = {
  operator: "Callers.ProcOperator{}", session: "Callers.ProcSession{}", agent: "Callers.ProcAgent{}", none: "Callers.ProcNone{}",
};
const KIND_TERMS: Record<CallerKind, string> = { operator: "Callers.KindOperator{}", session: "Callers.KindSession{}", agent: "Callers.KindAgent{}" };

const HARNESS = "pi";
const OWN_TOKEN = "own";
const OTHER_TOKEN = "other";
const PROCESS_TOKEN = "process";

/** The ids one store's credentials name. */
interface Seeded {
  readonly dir: OrchDir;
  readonly claimed: string;
  readonly unclaimed: string;
}

/** This process's start token: the caller every credential here reports is this process. */
function startToken(): string {
  const token = processStartToken(process.pid);
  if (token === undefined) throw new Error(`no start token for pid ${process.pid}`);
  return token;
}

/** Give the caller's process the row `shape` names, through the writer that files that row. */
function fileProcess(dir: OrchDir, shape: ProcessRow): void {
  const now = Date.now();
  const caller = { pid: process.pid, startToken: startToken(), cwd: process.cwd(), host: hostIdentity(), now };
  if (shape === "operator") getOrCreateSessionAgent(dir, { ...caller, sessionToken: null, harnessId: OPERATOR_HARNESS_ID, label: "operator" });
  if (shape === "session") getOrCreateSessionAgent(dir, { ...caller, sessionToken: PROCESS_TOKEN, harnessId: HARNESS, label: "session" });
  if (shape === "agent") {
    const id = mintAgentId();
    insertAgent(dir, { host: hostIdentity(), id, harnessId: HARNESS, cwd: process.cwd(), name: "agent", createdAt: now });
    const here = hereAgentIfAny(dir, id);
    if (here === null) throw new Error(`agent ${id} does not run here`);
    recordProcess(dir, here, now, { pid: process.pid, startToken: startToken() });
  }
}

function seed(shape: ProcessRow): Seeded {
  const dir = orchDirAt(mkdtempSync(join(tmpdir(), "orch-laws-callers-")));
  const now = Date.now();
  ensureHarness(dir, HARNESS, HARNESS, now);
  const claimed = mintAgentId();
  const unclaimed = mintAgentId();
  insertAgent(dir, { host: hostIdentity(), id: claimed, harnessId: HARNESS, cwd: process.cwd(), name: "claimed", createdAt: now });
  insertAgent(dir, { host: hostIdentity(), id: unclaimed, harnessId: HARNESS, cwd: process.cwd(), name: "unclaimed", createdAt: now });
  if (claimAgent(dir, claimed, OWN_TOKEN, now).kind !== "stamped") throw new Error("the claim was refused");
  fileProcess(dir, shape);
  return { dir, claimed, unclaimed };
}

function credential(seeded: Seeded, launch: Launch, session: Session): CallerCredential {
  const ids: Record<Launch, string | null> = { none: null, claimed: seeded.claimed, unclaimed: seeded.unclaimed, unknown: mintAgentId() };
  const tokens: Record<Session, string | null> = { none: null, own: OWN_TOKEN, other: OTHER_TOKEN };
  const token = tokens[session];
  return {
    launch: ids[launch],
    session: token === null ? null : { harnessId: HARNESS, sessionId: token, pid: null },
    pid: process.pid,
  };
}

function rowsFrom(shape: ProcessRow): string[] {
  const seeded = seed(shape);
  try {
    return LAUNCHES.flatMap((launch) => SESSIONS.map((session) => {
      const kind = callerKindOf(seeded.dir, credential(seeded, launch, session));
      return `Callers.CallerRow{${[LAUNCH_TERMS[launch], SESSION_TERMS[session], PROCESS_TERMS[shape], KIND_TERMS[kind]].join(", ")}}`;
    }));
  } finally {
    closeAllStores();
    rmSync(seeded.dir, { recursive: true, force: true });
  }
}

/** The rows in Callers.domain()'s order: launch, then session, then process row. */
export function facts(): FactsFile {
  const byShape = new Map(PROCESSES.map((shape) => [shape, rowsFrom(shape)]));
  const rows = LAUNCHES.flatMap((launch, l) => SESSIONS.flatMap((session, s) => PROCESSES.map((shape) => {
    const row = byShape.get(shape)?.[l * SESSIONS.length + s];
    if (row === undefined) throw new Error(`no row for ${launch}, ${session}, ${shape}`);
    return row;
  })));
  return { topic: "Callers", defs: [bendDef("Every credential shape, and the kind callerKindOf gives it.", "caller_rows", "List<Callers.CallerRow>", bendList(rows))] };
}
