/** Facts about resolveThinking in src/policy/thinking.ts: every probe of flag, model suffix and
 *  harness entry, each source with a level of its own, and the level it resolves to. */
import { resolveThinking } from "../../../src/policy/thinking.ts";
import type { ThinkingLevel } from "../../../src/types/policy.ts";
import type { OrchSettings } from "../../../src/types/settings.ts";
import { bendDef, bendList, bendString, type FactsFile } from "../bend.ts";

const HARNESS = "pi";
const FALLBACK: ThinkingLevel = "off";
const JUNK = "bogus";

const LEVEL_TERMS: Record<ThinkingLevel, string> = {
  off: "Thinking.LevelOff{}",
  minimal: "Thinking.LevelMinimal{}",
  low: "Thinking.LevelLow{}",
  medium: "Thinking.LevelMedium{}",
  high: "Thinking.LevelHigh{}",
  xhigh: "Thinking.LevelXhigh{}",
  max: "Thinking.LevelMax{}",
};

interface Probe { value: string | undefined; term: string }

/** A source absent, naming its own level, or naming none. */
function picks(level: ThinkingLevel): Probe[] {
  return [
    { value: undefined, term: "Thinking.PickAbsent{}" },
    { value: level, term: `Thinking.PickLevel{${LEVEL_TERMS[level]}}` },
    { value: JUNK, term: `Thinking.PickJunk{${bendString(JSON.stringify(JUNK))}}` },
  ];
}

interface OverrideProbe { entries: OrchSettings["defaults"]["thinking_by_harness"]; term: string }

const OVERRIDES: readonly OverrideProbe[] = [
  { entries: {}, term: "Thinking.OverrideNone{}" },
  { entries: { [HARNESS]: "medium" }, term: `Thinking.OverrideOwn{Thinking.PickLevel{${LEVEL_TERMS.medium}}}` },
  { entries: { claude: "minimal" }, term: `Thinking.OverrideOther{${LEVEL_TERMS.minimal}}` },
];

function defaults(entries: OverrideProbe["entries"]): OrchSettings["defaults"] {
  return { forms: {}, integrations: {}, models: {}, thinking: FALLBACK, thinking_by_harness: entries, worktree: false };
}

export function facts(): FactsFile {
  const rows = picks("high").flatMap((flag) => picks("low").flatMap((suffix) => OVERRIDES.map((override) => {
    const answer = resolveThinking({ flag: flag.value, modelSuffix: suffix.value, harness: HARNESS, settings: { defaults: defaults(override.entries) } });
    const fields = [flag.term, suffix.term, override.term, LEVEL_TERMS[FALLBACK], LEVEL_TERMS[answer]];
    return `Thinking.ThinkingRow{${fields.join(", ")}}`;
  })));
  return {
    topic: "Thinking",
    defs: [bendDef("Every probe, and the level resolveThinking answers for it.", "thinking_rows", "List<Thinking.ThinkingRow>", bendList(rows))],
  };
}
