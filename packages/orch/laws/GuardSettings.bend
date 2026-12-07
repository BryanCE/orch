# The settings that guard what an agent may do, as src/policy/agent-settings.ts and
# src/settings/project.ts keep them: the commands that need the human's grant, the commands an agent
# may never run, the settings an agent may write, and how grants are approved. The sections are
# fixed here, not read from the code: a key under one is never written by an agent, never allowed to
# one, and never set by a project file, which sits in the repo where agents edit files.
import Base

type GuardRow is Data:
  GuardRow{section: String, key: String, agent_writes: Bool, allowable: Bool, project_sets: Bool}

def found_or(here: Bool, later: Bool) -> Bool:
  match here:
    case True{}:
      True{}
    case False{}:
      later

def member(+name: String, xs: List<String>) -> Bool:
  match xs:
    case Nil{}:
      False{}
    case Con{x, rest}:
      found_or(String.eq(name, x), member(name, rest))

def guard_sections() -> List<String>:
  ["gated_commands", "denied_commands", "agents", "grants", "update"]

def is_guard(+section: String) -> Bool:
  member(section, guard_sections())

def keep(+line: String, differs: Bool, rest: List<String>) -> List<String>:
  match differs:
    case True{}:
      line <> rest
    case False{}:
      rest

# What a guard key lets through, as words; empty when it lets nothing through.
def breaches(+key: String, agent_writes: Bool, allowable: Bool, project_sets: Bool) -> List<String>:
  keep(key ++ ": an agent may write it", agent_writes, keep(key ++ ": an agent can be allowed to write it", allowable, keep(key ++ ": a project file may set it", project_sets, [])))

def guarded(guard: Bool, found: List<String>, rest: List<String>) -> List<String>:
  match guard:
    case True{}:
      List.append(&1, String, found, rest)
    case False{}:
      rest

def disagreements(rows: List<GuardRow>) -> List<String>:
  match rows:
    case Nil{}:
      []
    case Con{GuardRow{section, key, agent_writes, allowable, project_sets}, rest}:
      guarded(is_guard(section), breaches(key, agent_writes, allowable, project_sets), disagreements(rest))

def or(a: Bool, b: Bool) -> Bool:
  found_or(a, b)

def pick(here: Bool, n: Nat, otherwise: Nat) -> Nat:
  match here:
    case True{}:
      n
    case False{}:
      otherwise

# Which guard section a row's section is: 1 to 5 in guard_sections' order, 0 for none.
def code(+section: String) -> Nat:
  pick(String.eq(section, "gated_commands"), 1n, pick(String.eq(section, "denied_commands"), 2n, pick(String.eq(section, "agents"), 3n, pick(String.eq(section, "grants"), 4n, pick(String.eq(section, "update"), 5n, 0n)))))

# Which guard sections the rows seen so far have a key under, then the ones they lack.
def walk(rows: List<GuardRow>, gated: Bool, denied: Bool, agents: Bool, grants: Bool, update: Bool) -> List<String>:
  match rows:
    case Nil{}:
      keep("gated_commands", Bool.not(gated), keep("denied_commands", Bool.not(denied), keep("agents", Bool.not(agents), keep("grants", Bool.not(grants), keep("update", Bool.not(update), [])))))
    case Con{GuardRow{section, _, _, _, _}, rest}:
      +c = code(section)
      walk(rest, or(gated, Nat.is_eq(c, 1n)), or(denied, Nat.is_eq(c, 2n)), or(agents, Nat.is_eq(c, 3n)), or(grants, Nat.is_eq(c, 4n)), or(update, Nat.is_eq(c, 5n)))

# The guard sections the registry has no key under: a section renamed away from the law. Keep the
# names here in step with guard_sections.
def missing_sections(rows: List<GuardRow>) -> List<String>:
  walk(rows, False{}, False{}, False{}, False{}, False{})
