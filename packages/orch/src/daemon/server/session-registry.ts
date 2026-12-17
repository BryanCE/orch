import type { OrchDir } from "../../types/core.ts";
import { agentById, agentIdByProcess, claimAgent, getOrCreateSessionAgent } from "../../store/agent-rows.ts";
import { placeSession } from "../../store/session-placement.ts";
import { enclosingAgent } from "../../identity/ancestry.ts";
import { OPERATOR_HARNESS_ID } from "../../identity/operator.ts";
import { orphanAgents } from "../../policy/orphan.ts";
import { freshStartToken } from "../../process-identity.ts";
import { placeProcess } from "../../process-place.ts";
import { detectPlexer } from "../../backends/detect.ts";
import { versionInRange } from "../../shared/versions.ts";
import { getBackend } from "../../backends/registry.ts";
import type { HostIdentity } from "../../protocol/shapes/host.ts";
import type { ProcessPlace } from "../../types/process.ts";
import type { HostedProcess } from "../../protocol/shapes/caller.ts";
import type { Logger } from "../../types/core.ts";
import type { ClaimIdentityResponse, RegisterSessionResponse } from "../../types/daemon.ts";
import type { ParamsOf } from "../../protocol/methods.ts";
import type { SessionClaim } from "../../protocol/shapes/caller.ts";
import { RpcError } from "../client/wire.ts";
import type { Here } from "../../protocol/shapes/host.ts";

/** A caller's process, proven where it runs, with its start token. */
interface VerifiedProcess {
  readonly process: HostedProcess & { readonly startToken: string };
}

/** The caller's process, verified by the OS here. A CLI only dials its own host's orchd, and the
 *  other OS side of a box runs its own, so the caller's host is orchd's host. */
function verifiedSessionProcess(here: Here, orchDir: OrchDir, claim: SessionClaim): VerifiedProcess {
  const host = here.host;
  const place: ProcessPlace = placeProcess(here, orchDir, { host: host.id, pid: claim.pid, startToken: null });
  switch (place.kind) {
    case "local": {
      const startToken = freshStartToken(place.process.pid);
      if (!startToken) throw new RpcError("IDENTITY_UNAVAILABLE", "session registration could not verify the caller's session process");
      return { process: { host: host.id, pid: place.process.pid, startToken } };
    }
    case "linked":
      throw new RpcError("IDENTITY_UNAVAILABLE", `a session on host ${place.host.name} registers with the orchd on that host, not this one`);
    case "unreachable":
      throw new RpcError("IDENTITY_UNAVAILABLE", `host ${host.name} is not this machine, so its process ${claim.pid} cannot be verified`);
    default: {
      const exhaustive: never = place;
      throw new Error(`unknown process place ${String(exhaustive)}`);
    }
  }
}

/** The caller's environment: what it stated, orchd's own host, and the plexer orchd detects from
 *  its raw markers. */
/** What a caller's session says about where it runs. */
interface ClaimedEnvironment { sessionToken: string | null; label: string; host: HostIdentity; plexerId: string | null; plexerVersion: string | null; handle: string | null; space: string | null }

async function claimedEnvironment(here: Here, claim: SessionClaim): Promise<ClaimedEnvironment> {
  const plexer = await detectPlexer(claim.plexerEnv);
  const handle = plexer?.handle?.trim();
  return {
    sessionToken: claim.sessionToken && claim.sessionToken.length > 0 ? claim.sessionToken : null,
    label: claim.label?.trim() ?? "",
    host: here.host,
    plexerId: plexer?.plexer ?? null,
    plexerVersion: plexer?.plexerVersion?.trim() ?? null,
    handle: handle && handle.length > 0 ? handle : null,
    space: claim.space && claim.space.trim().length > 0 ? claim.space.trim() : null,
  };
}

function plexerRegistrationWarning(plexerId: string | null, plexerVersion: string | null): string | undefined {
  if (!plexerId || !plexerVersion) return undefined;
  const range = getBackend(plexerId)?.versionInfo?.supported();
  if (!range || versionInRange(plexerVersion, range)) return undefined;
  return `plexer ${plexerId} ${plexerVersion} is older than orch's supported ${range}; update ${plexerId}`;
}


interface CallerFacts<C extends SessionClaim> { readonly claim: C; readonly verified: VerifiedProcess; readonly harness: string; readonly cwd: string; readonly environment: ClaimedEnvironment; }
async function callerFacts<C extends SessionClaim>(here: Here, orchDir: OrchDir, claim: C, daemonToken: string): Promise<CallerFacts<C>> {
  if (claim.token !== daemonToken) throw new RpcError("IDENTITY_REQUIRED", "identity RPC requires the daemon token");
  const harness = claim.harness.trim();
  const cwd = claim.cwd.trim();
  if (!harness || !cwd) throw new RpcError("IDENTITY_UNAVAILABLE", "session registration requires the caller's harness and cwd");
  const verified = verifiedSessionProcess(here, orchDir, claim);
  return { claim, verified, harness, cwd, environment: await claimedEnvironment(here, claim) };
}

/** The registration answer for a caller that resolved to the agent it was started inside. */
function enclosingIdentity(orchDir: OrchDir, id: string): RegisterSessionResponse {
  const row = agentById(orchDir, id);
  if (row === null) throw new RpcError("IDENTITY_UNAVAILABLE", `agent ${id} has no row`);
  return { id, label: row.label ?? row.name, kind: "session", unleased: [] };
}

export async function registerSession(here: Here, orchDir: OrchDir, at: number, params: ParamsOf<"register-session">, daemonToken: string, logger?: Logger): Promise<RegisterSessionResponse> {
  const facts = await callerFacts(here, orchDir, params, daemonToken);
  const { process } = facts.verified;
  const alreadyRegistered = agentIdByProcess(orchDir, process) !== null;
  // The live agent this process was started inside: the terminal a harness was typed into.
  const startedInside = alreadyRegistered ? null : enclosingAgent(here, orchDir, process);
  // A process with no harness marker inside a live agent's tree IS that agent, the way a
  // launched agent's own calls resolve to it. It gets no row, and never the human's.
  if (startedInside !== null && facts.harness === OPERATOR_HARNESS_ID) return enclosingIdentity(orchDir, startedInside);
  const input = {
    pid: process.pid, startToken: process.startToken, sessionToken: facts.environment.sessionToken,
    harnessId: facts.harness, cwd: facts.cwd, label: facts.environment.label || `${facts.harness} session ${process.pid}`,
    host: facts.environment.host,
    plexerId: facts.environment.plexerId, plexerVersion: facts.environment.plexerVersion, handle: facts.environment.handle,
    space: facts.environment.space, spawnedBy: startedInside, now: at,
  };
  const identity = getOrCreateSessionAgent(orchDir, input);
  placeSession(here, orchDir, identity.id, input);
  if (identity.repointed) logger?.info("session.repointed", { agentId: identity.id, harnessId: facts.harness });
  const registrationWarning = plexerRegistrationWarning(facts.environment.plexerId, facts.environment.plexerVersion);
  return { id: identity.id, label: identity.label, kind: identity.kind, ...(registrationWarning ? { registrationWarning } : {}), unleased: alreadyRegistered ? [] : orphanAgents(here, orchDir) };
}

export async function claimIdentity(here: Here, orchDir: OrchDir, at: number, params: ParamsOf<"claim-identity">, daemonToken: string): Promise<ClaimIdentityResponse> {
  const facts = await callerFacts(here, orchDir, params, daemonToken);
  const id = facts.claim.id;
  if (!id) throw new RpcError("IDENTITY_REQUIRED", "claim-identity requires an agent id");
  const token = facts.environment.sessionToken;
  if (!token) throw new RpcError("IDENTITY_REQUIRED", "claim-identity requires a session token");
  const result = claimAgent(orchDir, id, token, at);
  if (result.kind === "refused") {
    if (result.reason === "unknown-agent") throw new RpcError("UNKNOWN_AGENT", `unknown agent: ${id}`);
    throw new RpcError("IDENTITY_REQUIRED", "not the agent");
  }
  return { id };
}
