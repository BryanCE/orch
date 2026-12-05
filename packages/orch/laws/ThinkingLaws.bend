# The laws of thinking-level resolution: resolveThinking answers what Thinking.bend answers for
# every probe, and the precedence below holds for every level and every value.
import Base
import ./Thinking.bend as Thinking
import ./ThinkingFacts.bend as Facts

law thinking_covers_domain:
  {Thinking.inputs(Facts.thinking_rows()) == Thinking.domain() : List<String>}

law thinking_matches_model:
  {Thinking.disagreements(Facts.thinking_rows()) == [] : List<String>}

# A flag naming a level decides, whatever else holds.
law thinking_flag_decides:
  for level: Thinking.Level
  for suffix: Thinking.Pick
  for override: Thinking.Override
  for fallback: Thinking.Level
  {Thinking.resolve_thinking(Thinking.PickLevel{level}, suffix, override, fallback) == level : Thinking.Level}

# With no flag, or one naming no level, a suffix naming a level decides.
law thinking_suffix_decides_without_flag:
  for level: Thinking.Level
  for override: Thinking.Override
  for fallback: Thinking.Level
  {Thinking.resolve_thinking(Thinking.PickAbsent{}, Thinking.PickLevel{level}, override, fallback) == level : Thinking.Level}

law thinking_suffix_decides_past_junk_flag:
  for shown: String
  for level: Thinking.Level
  for override: Thinking.Override
  for fallback: Thinking.Level
  {Thinking.resolve_thinking(Thinking.PickJunk{shown}, Thinking.PickLevel{level}, override, fallback) == level : Thinking.Level}

# Another harness's entry never decides for this one.
law thinking_other_harness_ignored:
  for flag: Thinking.Pick
  for suffix: Thinking.Pick
  for other: Thinking.Level
  for fallback: Thinking.Level
  {Thinking.resolve_thinking(flag, suffix, Thinking.OverrideOther{other}, fallback) == Thinking.resolve_thinking(flag, suffix, Thinking.OverrideNone{}, fallback) : Thinking.Level}

# With nothing naming a level, defaults.thinking decides.
law thinking_default_last:
  for fallback: Thinking.Level
  {Thinking.resolve_thinking(Thinking.PickAbsent{}, Thinking.PickAbsent{}, Thinking.OverrideNone{}, fallback) == fallback : Thinking.Level}
