import { agentIdByProcess, agentIdBySessionToken } from "../store/agent-rows.ts";
import { environmentOf } from "../store/agent-view.ts";
import { enclosingAgent } from "./ancestry.ts";
import { hostedHere } from "../local-process.ts";
import { processStartToken } from "../process-identity.ts";
import type { OrchDir, SelfIdentity } from "../types/core.ts";
import type { CallerCredential } from "../protocol/shapes/caller.ts";
import type { HostedProcess } from "../protocol/shapes/caller.ts";
import type { Here } from "../protocol/shapes/host.ts";

/** The caller's process as this host's OS sees it. A caller only ever dials its own host's
 *  orchd, so its pid is this host's and orchd reads the start token itself. */
function processOfCaller(here: Here, credential: CallerCredential): HostedProcess {
  return hostedHere(here, credential.pid, processStartToken(credential.pid) ?? null);
}

/** The agent a credential names, resolved against the store. orchd's half of identity. */
export function selfIdentityOf(here: Here, orchDir: OrchDir, credential: CallerCredential): SelfIdentity | null {
  // A spawned agent was handed its own id at launch; that IS orch's record of it.
  // The key is the whole id, so there is nothing to parse out of it — and a key
  // that is not a minted id names no agent orch ever registered.
  if (credential.launch !== null) return { id: credential.launch };
  // A driving session: its harness's session token is the pointer to the row
  // `register-session` minted. The token is environment; the id it resolves to is identity.
  const token = credential.session?.sessionId;
  if (token) {
    const id = agentIdBySessionToken(orchDir, token);
    return id === null ? null : { id };
  }
  // No token: the session IS a process — the harness's own, or the shell that
  // ran this command. Registration filed it under that process, so this
  // resolves the same way, and a plain terminal inside a plexer has an id.
  const process = processOfCaller(here, credential);
  const id = agentIdByProcess(orchDir, process)
    // No harness marker and no row: a process started inside a live agent's tree is that agent.
    ?? (credential.session === null ? enclosingAgent(here, orchDir, process) : null);
  return id === null ? null : { id };
}

/** The space one agent is composed into. A missing row is a real ANSWER: an
 *  agent in no space is unscoped, and inventing a place for it is exactly what
 *  produced the fictional "local" (Rule 11, A7). */
export function spaceOfAgent(orchDir: OrchDir, id: string): string | null {
  return environmentOf(orchDir, id).space;
}

/** The space the credential's agent is composed into; null for an unregistered caller. */
export function callerSpaceOf(here: Here, orchDir: OrchDir, credential: CallerCredential): string | null {
  const id = selfIdentityOf(here, orchDir, credential)?.id;
  return id === undefined ? null : spaceOfAgent(orchDir, id);
}
