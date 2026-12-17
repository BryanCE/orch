// Whether a caller may drive an agent: it holds the open lease, or it is the
// human operator of the agent's space. Ownership is the lease and nothing else (Rule 11).
import { selfIdentityOf, spaceOfAgent } from "../identity/self.ts";
import { callerKindOf } from "./caller.ts";
import { operatorControls } from "./space.ts";
import type { OrchDir } from "../types/core.ts";
import type { CallerCredential } from "../protocol/shapes/caller.ts";
import type { Here } from "../protocol/shapes/host.ts";

export function callerOwns(here: Here, directory: OrchDir, credential: CallerCredential, agentId: string, holder: string | null): boolean {
  const token = selfIdentityOf(here, directory, credential)?.id;
  if (token === undefined) return false;
  if (holder === token) return true;
  return callerKindOf(here, directory, credential) === "operator"
    && operatorControls(directory, token, agentId, spaceOfAgent(directory, token), true);
}
