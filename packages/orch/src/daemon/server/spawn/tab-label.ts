import { TAB_FIRST_WORDS, TAB_SECOND_WORDS } from "./tab-words.ts";
import { SpawnRefusalError } from "../../../refusal.ts";
import type { Backend } from "../../../types/backend.ts";
import { notDead } from "../../../types/presence.ts";
import type { PresenceEntry } from "../../../protocol/shapes/fleet.ts";
import type { AgentView } from "../../../protocol/shapes/fleet.ts";

/** The label's number runs 01 to this. */
const TAB_NUMBER_MAX = 99;

/** Rolls before a spawn with no free label gives up. */
export const TAB_LABEL_ATTEMPTS = 100;

/** A number in [0, 1), as `Math.random` returns. Tests pass a fixed sequence. */
export type RandomSource = () => number;

/** An index in [0, size), clamped so a source that returns 1 still lands on the last slot. */
function rollIndex(size: number, random: RandomSource): number {
  return Math.min(Math.floor(random() * size), size - 1);
}

function pick(words: readonly string[], random: RandomSource): string {
  return words[rollIndex(words.length, random)] ?? "";
}

/** One `<first>-<second>-<NN>` label, as `elk-glacier-01`. */
export function rollTabLabel(random: RandomSource): string {
  const first = pick(TAB_FIRST_WORDS, random);
  const second = pick(TAB_SECOND_WORDS, random);
  const number = rollIndex(TAB_NUMBER_MAX, random) + 1;
  return `${first}-${second}-${String(number).padStart(2, "0")}`;
}

/** A rolled label no live tab carries, rerolled on a collision. */
export function freeTabLabel(taken: ReadonlySet<string>, random: RandomSource = Math.random): string {
  for (let attempt = 0; attempt < TAB_LABEL_ATTEMPTS; attempt++) {
    const label = rollTabLabel(random);
    if (!taken.has(label)) return label;
  }
  throw new SpawnRefusalError(`no free tab label after ${TAB_LABEL_ATTEMPTS} rolls; name one with --tab <tab>`);
}

/** Labels of the tabs on this plexer that hold an agent presence reports alive. */
export async function liveTabLabels(backend: Pick<Backend, "id" | "placementInventory">, views: ReadonlyMap<string, AgentView>, presence: ReadonlyMap<string, PresenceEntry>): Promise<Set<string>> {
  const handles = new Set([...views.values()]
    .filter((view) => view.environment.plexer === backend.id && notDead(presence.get(view.id)))
    .map((view) => view.environment.handle));
  return new Set(((await backend.placementInventory?.list()) ?? [])
    .filter((target) => handles.has(String(target.handle)))
    .flatMap((target) => target.groupLabel === null ? [] : [target.groupLabel]));
}
