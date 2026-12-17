import type { OrchDir } from "../types/core.ts";
import type { BridgeAction, BridgeDelivery } from "../protocol/bridge.ts";
import type { HereAgent } from "../types/agent-place.ts";
import { normalizeControlTarget } from "./normalize-target.ts";
import type { Here } from "../protocol/shapes/host.ts";

/** One live link orchd can push a delivery down to an agent: a bridge's connection, or an ACP session orchd holds. */
export interface AgentLink {
  readonly takes: readonly BridgeAction[];
  push(delivery: BridgeDelivery): void;
  /** Aborts the agent's current turn, null when the link cannot. */
  readonly abort: (() => void) | null;
  /** Starts a fresh conversation in place of the current one, null when the link cannot. */
  readonly reset: (() => Promise<void>) | null;
  /** End the link. Whoever owns it attaches again. */
  close(): void;
}

/** The error a closed link reports for a delivery it can no longer send. */
export function closedLinkError(link: string, delivery: BridgeDelivery): Error {
  return new Error(`${link} link is closed: ${delivery.message.action} ${delivery.id} was not sent`);
}

/** No link is held for the key: the row stays open and the drain retries. */
export class LinkDetachedError extends Error {
  constructor(key: string) {
    super(`no link for ${key}`);
    this.name = "LinkDetachedError";
  }
}

export function isLinkDetached(error: unknown): error is LinkDetachedError {
  return error instanceof LinkDetachedError;
}

/** Daemon-only registry: canonical target key to the link held for that agent. */
const links = new Map<string, AgentLink>();

/** Replace any link held for the key: a restarted bridge wins over the one it replaced. Answers the
 *  canonical key the link is held under, the key waiters on the agent are woken by. */
export function attachLink(here: Here, orchDir: OrchDir, key: string, link: AgentLink): string {
  const canonical = normalizeControlTarget(here, orchDir, key);
  const prior = links.get(canonical);
  links.set(canonical, link);
  if (prior !== undefined && prior !== link) prior.close();
  return canonical;
}

/** Remove the link only if it is still the one held, so a stale close never drops a newer attach.
 *  A key that no longer resolves, because the agent's rows are gone, is found by the link itself.
 *  Answers the key the link was held under, or null when no key held it. */
export function detachLink(here: Here, orchDir: OrchDir, key: string, link: AgentLink): string | null {
  let canonical: string | null;
  try {
    canonical = normalizeControlTarget(here, orchDir, key);
  } catch {
    canonical = null;
  }
  if (canonical !== null && links.get(canonical) === link) {
    links.delete(canonical);
    return canonical;
  }
  let released: string | null = null;
  for (const [held, value] of links) {
    if (value !== link) continue;
    links.delete(held);
    released = held;
  }
  return released;
}

/** Whether a bridge holds a link for this canonical key. A key no bridge holds,
 *  including one that names no agent, is simply not attached; nothing resolves
 *  and nothing throws. */
export function linkAttached(key: string): boolean {
  return links.has(key);
}

/** Read the attached link for an agent this orchd runs, or null when detached. */
export function attachedLink(agent: HereAgent): AgentLink | null {
  return links.get(agent.id) ?? null;
}

/** Push down the link the bridge of an agent this orchd runs holds. Throws
 *  LinkDetachedError when no link is held. */
export function pushToLink(agent: HereAgent, delivery: BridgeDelivery): void {
  const link = links.get(agent.id);
  if (link === undefined) throw new LinkDetachedError(agent.id);
  link.push(delivery);
}

/** Close every link, so each bridge attaches again to what orchd holds now. Answers how many closed. */
export function dropLinks(): number {
  const held = [...links.values()];
  links.clear();
  for (const link of held) link.close();
  return held.length;
}

/** Whether the link held for a target takes `action`. A target that names no agent, or one no
 *  link is held for, takes nothing. */
export function linkTakes(here: Here, orchDir: OrchDir, target: string, action: BridgeAction): boolean {
  let key: string;
  try {
    key = normalizeControlTarget(here, orchDir, target);
  } catch {
    return false;
  }
  return links.get(key)?.takes.includes(action) === true;
}

export function attachedBridgeKeys(): readonly string[] {
  return [...links.keys()];
}
