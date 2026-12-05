# How much a model thinks, as resolveThinking in src/policy/thinking.ts decides it: the flag,
# then the model spec's suffix, then this harness's entry in defaults.thinking_by_harness, then
# defaults.thinking. A source that names no level is skipped.
import Base

type Level is Data:
  LevelOff{}
  LevelMinimal{}
  LevelLow{}
  LevelMedium{}
  LevelHigh{}
  LevelXhigh{}
  LevelMax{}

# One source's value: absent, a level, or a value that names no level, shown as it is.
type Pick is Data:
  PickAbsent{}
  PickLevel{level: Level}
  PickJunk{shown: String}

# defaults.thinking_by_harness, as the harness being resolved sees it: no entry, an entry for
# this harness, or only an entry for another harness.
type Override is Data:
  OverrideNone{}
  OverrideOwn{pick: Pick}
  OverrideOther{level: Level}

type ThinkingRow is Data:
  ThinkingRow{flag: Pick, suffix: Pick, override: Override, fallback: Level, answer: Level}

# The level a source names, or `otherwise`.
def or_pick(pick: Pick, otherwise: Level) -> Level:
  match pick:
    case PickLevel{level}:
      level
    case PickAbsent{}:
      otherwise
    case PickJunk{_}:
      otherwise

def or_override(override: Override, otherwise: Level) -> Level:
  match override:
    case OverrideOwn{pick}:
      or_pick(pick, otherwise)
    case OverrideNone{}:
      otherwise
    case OverrideOther{_}:
      otherwise

def resolve_thinking(flag: Pick, suffix: Pick, override: Override, fallback: Level) -> Level:
  or_pick(flag, or_pick(suffix, or_override(override, fallback)))

def show_level(level: Level) -> String:
  match level:
    case LevelOff{}:
      "off"
    case LevelMinimal{}:
      "minimal"
    case LevelLow{}:
      "low"
    case LevelMedium{}:
      "medium"
    case LevelHigh{}:
      "high"
    case LevelXhigh{}:
      "xhigh"
    case LevelMax{}:
      "max"

def show_pick(pick: Pick) -> String:
  match pick:
    case PickAbsent{}:
      "absent"
    case PickLevel{level}:
      show_level(level)
    case PickJunk{shown}:
      "junk " ++ shown

def show_override(override: Override) -> String:
  match override:
    case OverrideNone{}:
      "none"
    case OverrideOwn{pick}:
      "own " ++ show_pick(pick)
    case OverrideOther{level}:
      "other " ++ show_level(level)

def show_input(flag: Pick, suffix: Pick, override: Override, fallback: Level) -> String:
  "flag=" ++ show_pick(flag) ++ " suffix=" ++ show_pick(suffix) ++ " harness=" ++ show_override(override) ++ " default=" ++ show_level(fallback)

def keep(+line: String, differs: Bool, rest: List<String>) -> List<String>:
  match differs:
    case True{}:
      line <> rest
    case False{}:
      rest

def check_row(+flag: Pick, +suffix: Pick, +override: Override, +fallback: Level, answer: Level, rest: List<String>) -> List<String>:
  +want = show_level(resolve_thinking(flag, suffix, override, fallback))
  +got = show_level(answer)
  keep(show_input(flag, suffix, override, fallback) ++ ": code says " ++ got ++ ", model says " ++ want, Bool.not(String.eq(got, want)), rest)

def disagreements(rows: List<ThinkingRow>) -> List<String>:
  match rows:
    case Nil{}:
      []
    case Con{ThinkingRow{flag, suffix, override, fallback, answer}, rest}:
      check_row(flag, suffix, override, fallback, answer, disagreements(rest))

def inputs(rows: List<ThinkingRow>) -> List<String>:
  match rows:
    case Nil{}:
      []
    case Con{ThinkingRow{flag, suffix, override, fallback, _}, rest}:
      show_input(flag, suffix, override, fallback) <> inputs(rest)

# The probes: each source gets its own level, so the answer names the source that decided.
def flags() -> List<Pick>:
  [PickAbsent{}, PickLevel{LevelHigh{}}, PickJunk{"\"bogus\""}]

def suffixes() -> List<Pick>:
  [PickAbsent{}, PickLevel{LevelLow{}}, PickJunk{"\"bogus\""}]

# An own entry naming no level is not probed: settings' type and schema admit only levels there.
def overrides() -> List<Override>:
  [OverrideNone{}, OverrideOwn{PickLevel{LevelMedium{}}}, OverrideOther{LevelMinimal{}}]

def domain_overrides(+flag: Pick, +suffix: Pick, xs: List<Override>) -> List<String>:
  match xs:
    case Nil{}:
      []
    case Con{override, rest}:
      show_input(flag, suffix, override, LevelOff{}) <> domain_overrides(flag, suffix, rest)

def domain_suffixes(+flag: Pick, xs: List<Pick>) -> List<String>:
  match xs:
    case Nil{}:
      []
    case Con{suffix, rest}:
      List.append(&1, String, domain_overrides(flag, suffix, overrides()), domain_suffixes(flag, rest))

def domain_flags(xs: List<Pick>) -> List<String>:
  match xs:
    case Nil{}:
      []
    case Con{flag, rest}:
      List.append(&1, String, domain_suffixes(flag, suffixes()), domain_flags(rest))

# Every probe, flag outermost, then suffix, then harness entry; the default is always `off`.
def domain() -> List<String>:
  domain_flags(flags())
