// Leading orchs talking to each other: who counts as one, the pairs the human made, and the list.
import { agentById, liveAgents } from "../../store/agent-rows.ts";
import { agentView } from "../../store/agent-view.ts";
import { selfIdentityOf } from "../../identity/self.ts";
import { recordedProcessIsLive } from "../../process-place.ts";
import { repoRootOf } from "../../policy/space.ts";
import { term } from "../../policy/vocabulary.ts";
import { callerKindOf, requireOperator } from "../../policy/caller.ts";
import { deleteOrchPair, insertOrchPair, orchPair, pairedOrchIds, type OrchPair } from "../../store/orch-pair-rows.ts";
import type { AgentRow } from "../../types/store.ts";
import type { OrchDir } from "../../types/core.ts";
import type { CallerCredential } from "../../protocol/shapes/caller.ts";
import type { ParamsOf, ResultOf } from "../../protocol/methods.ts";
import type { PeerOrch } from "../../protocol/shapes/machine.ts";
import type { Here } from "../../protocol/shapes/host.ts";

const PAIR_HINT = `The human pairs two ${term("orch")}s from their own terminal with: orch orchs pair <orch> <orch>`;

/** A leading orch is a harness session a human started: no spawner, or a raw terminal as its spawner. */
export function isLeadingOrch(orchDir: OrchDir, row: Pick<AgentRow, "kind" | "spawnedBy">): boolean {
  if (row.kind !== "session") return false;
  return row.spawnedBy === null || agentById(orchDir, row.spawnedBy)?.kind === "operator";
}

/** Whether both ends of a mail are leading orchs. */
export function joinsLeadingOrchs(orchDir: OrchDir, from: string, target: string): boolean {
  const sender = agentById(orchDir, from);
  const recipient = agentById(orchDir, target);
  return sender !== null && recipient !== null && isLeadingOrch(orchDir, sender) && isLeadingOrch(orchDir, recipient);
}

/** Throws unless the human paired these two leading orchs. */
export function requirePaired(orchDir: OrchDir, from: string, target: string): void {
  if (pairedOrchIds(orchDir, from).has(target)) return;
  throw new Error(`${agentView(orchDir, target)?.name ?? target} is not paired with you. ${PAIR_HINT}`);
}

/** The id of a caller that is a leading orch; any other caller is refused. */
function leadingCallerId(here: Here, orchDir: OrchDir, credential: CallerCredential): string {
  const id = selfIdentityOf(here, orchDir, credential)?.id;
  const row = id === undefined ? null : agentById(orchDir, id);
  if (id === undefined || row === null || !isLeadingOrch(orchDir, row)) {
    throw new Error(`only a leading ${term("orch")}, a harness session a human started, may reach other ${term("orch")}s`);
  }
  return id;
}

function peerOrchOf(orchDir: OrchDir, id: string): PeerOrch | null {
  const view = agentView(orchDir, id);
  if (view === null) return null;
  const { cwd, space, host } = view.environment;
  return { id, name: view.name, label: view.label, harness: view.harnessId, space, host: host.name, cwd, project: repoRootOf(cwd) ?? cwd };
}

/** The live leading orchs a caller may see: every one for the operator, and the ones paired
 *  with it for a leading orch. */
export function peerOrchs(here: Here, orchDir: OrchDir, credential: CallerCredential): PeerOrch[] {
  const seen = callerKindOf(here, orchDir, credential) === "operator" ? null : pairedOrchIds(orchDir, leadingCallerId(here, orchDir, credential));
  return liveLeadingOrchs(here, orchDir)
    .filter((row) => seen === null || seen.has(row.id))
    .map((row) => peerOrchOf(orchDir, row.id))
    .filter((orch) => orch !== null);
}

function liveLeadingOrchs(here: Here, orchDir: OrchDir): AgentRow[] {
  return liveAgents(orchDir).filter((row) => isLeadingOrch(orchDir, row) && recordedProcessIsLive(here, orchDir, row.id));
}

/** The pair two named leading orchs make, for the operator alone. */
function operatorPair(here: Here, orchDir: OrchDir, params: ParamsOf<"orch-pair">, act: string): OrchPair {
  requireOperator(here, orchDir, params.caller, act);
  for (const id of params.orchs) {
    const row = agentById(orchDir, id);
    if (row === null || !isLeadingOrch(orchDir, row)) throw new Error(`${id} is not a leading ${term("orch")}`);
  }
  return orchPair(...params.orchs);
}

/** Pair two leading orchs, so each may list and message the other. */
export function pairOrchs(here: Here, orchDir: OrchDir, at: number, params: ParamsOf<"orch-pair">): ResultOf<"orch-pair"> {
  insertOrchPair(orchDir, operatorPair(here, orchDir, params, "orch orchs pair"), at);
  return { ok: true };
}

/** Part two paired leading orchs. */
export function unpairOrchs(here: Here, orchDir: OrchDir, params: ParamsOf<"orch-unpair">): ResultOf<"orch-unpair"> {
  const pair = operatorPair(here, orchDir, params, "orch orchs unpair");
  if (!deleteOrchPair(orchDir, pair)) throw new Error(`${params.orchs[0]} and ${params.orchs[1]} are not paired`);
  return { ok: true };
}
