# Whether an agent is an orphan, as isOrphan in src/policy/orphan.ts decides: it has a spawner
# and no live lease holder. A root is never one.
import Base

type OrphansHolder is Data:
  OrphansNoLease{}
  OrphansLive{}
  OrphansDead{}

type OrphansRow is Data:
  OrphansRow{root: Bool, holder: OrphansHolder, orphan: Bool}

def orphan(root: Bool, holder: OrphansHolder) -> Bool:
  match root:
    case True{}:
      False{}
    case False{}:
      match holder:
        case OrphansNoLease{}:
          True{}
        case OrphansLive{}:
          False{}
        case OrphansDead{}:
          True{}

def yes_no(value: Bool) -> String:
  match value:
    case True{}:
      "yes"
    case False{}:
      "no"

def holder_name(holder: OrphansHolder) -> String:
  match holder:
    case OrphansNoLease{}:
      "none"
    case OrphansLive{}:
      "live"
    case OrphansDead{}:
      "dead"

def input_name(root: Bool, holder: OrphansHolder) -> String:
  "spawned=" ++ yes_no(Bool.not(root)) ++ " holder=" ++ holder_name(holder)

def keep(+line: String, differs: Bool, rest: List<String>) -> List<String>:
  match differs:
    case True{}:
      line <> rest
    case False{}:
      rest

def check_row(+root: Bool, +holder: OrphansHolder, found: Bool, rest: List<String>) -> List<String>:
  +want = yes_no(orphan(root, holder))
  +got = yes_no(found)
  keep(input_name(root, holder) ++ ": code says " ++ got ++ ", model says " ++ want, Bool.not(String.eq(got, want)), rest)

def disagreements(rows: List<OrphansRow>) -> List<String>:
  match rows:
    case Nil{}:
      []
    case Con{OrphansRow{root, holder, found}, rest}:
      check_row(root, holder, found, disagreements(rest))

def inputs(rows: List<OrphansRow>) -> List<String>:
  match rows:
    case Nil{}:
      []
    case Con{OrphansRow{root, holder, _}, rest}:
      input_name(root, holder) <> inputs(rest)

def domain() -> List<String>:
  [input_name(True{}, OrphansNoLease{}), input_name(True{}, OrphansLive{}), input_name(True{}, OrphansDead{}), input_name(False{}, OrphansNoLease{}), input_name(False{}, OrphansLive{}), input_name(False{}, OrphansDead{})]
