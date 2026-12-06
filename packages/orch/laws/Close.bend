# Who may end an agent, as src/policy/close-authority.ts decides it. The human may end anything. An
# agent may end what it owns: itself, any agent it spawned at any depth, and any agent it holds an
# open lease on. `close --all` sweeps what the caller owns, never the caller.
#
# Agents are numbered by their place in the fixture the facts come from: its spawn tree (who spawned
# each agent) and its leases (who holds each agent's open lease).
import Base

# Who spawned an agent, or who holds its lease: nobody, or the agent at that number.
type Up is Data:
  UpNone{}
  UpBy{agent: Nat}

# Each agent's spawner or lease holder, by its number. Its own list, so a law may read it twice.
type Ups is Data:
  UpsEnd{}
  UpsCon{head: Up, tail: Ups}

type Closer is Data:
  CloserHuman{}
  CloserAgent{agent: Nat}

# One close asked by `closer` of agent `target`, and whether refuseClose refused it.
type CloseRow is Data:
  CloseRow{closer: Closer, target: Nat, refused: Bool}

# One `close --all` from agent `caller`, and whether sweeps took agent `target`.
type SweepRow is Data:
  SweepRow{caller: Nat, target: Nat, swept: Bool}

def lookup(ups: Ups, n: Nat) -> Up:
  match ups:
    case UpsEnd{}:
      UpNone{}
    case UpsCon{up, rest}:
      match n:
        case 0n:
          up
        case 1n+p:
          lookup(rest, p)

def size(ups: Ups) -> Nat:
  match ups:
    case UpsEnd{}:
      0n
    case UpsCon{_, rest}:
      (1n + size(rest) : Nat)

# Whether `owner` is up the spawn tree from `spawner`, the agent that spawned the one asked about:
# walk up at most `fuel` steps.
def climb(fuel: Nat, +tree: Ups, spawner: Up, +owner: Nat) -> Bool:
  match fuel:
    case 0n:
      False{}
    case 1n+f:
      match spawner:
        case UpNone{}:
          False{}
        case UpBy{+parent}:
          Bool.or(Nat.is_eq(parent, owner), climb(f, tree, lookup(tree, parent), owner))

# Whether `owner` spawned `agent` at any depth.
def descends(fuel: Nat, +tree: Ups, agent: Nat, owner: Nat) -> Bool:
  climb(fuel, tree, lookup(tree, agent), owner)

def held_by(up: Up, owner: Nat) -> Bool:
  match up:
    case UpNone{}:
      False{}
    case UpBy{holder}:
      Nat.is_eq(holder, owner)

def owns(+tree: Ups, leases: Ups, +owner: Nat, +agent: Nat) -> Bool:
  Bool.or(Nat.is_eq(owner, agent), Bool.or(descends(size(tree), tree, agent, owner), held_by(lookup(leases, agent), owner)))

def refused(closer: Closer, tree: Ups, leases: Ups, agent: Nat) -> Bool:
  match closer:
    case CloserHuman{}:
      False{}
    case CloserAgent{owner}:
      Bool.not(owns(tree, leases, owner, agent))

def swept(tree: Ups, leases: Ups, +caller: Nat, +agent: Nat) -> Bool:
  Bool.and(Bool.not(Nat.is_eq(caller, agent)), owns(tree, leases, caller, agent))

# ── Conformance ────────────────────────────────────────────────────────────────────────────

def show_bool(b: Bool) -> String:
  match b:
    case True{}:
      "yes"
    case False{}:
      "no"

def show_closer(closer: Closer) -> String:
  match closer:
    case CloserHuman{}:
      "human"
    case CloserAgent{agent}:
      "agent " ++ Nat.show(agent)

def show_close(closer: Closer, target: Nat) -> String:
  show_closer(closer) ++ " closes agent " ++ Nat.show(target)

def show_sweep(caller: Nat, target: Nat) -> String:
  "agent " ++ Nat.show(caller) ++ " sweeps agent " ++ Nat.show(target)

def keep(+line: String, differs: Bool, rest: List<String>) -> List<String>:
  match differs:
    case True{}:
      line <> rest
    case False{}:
      rest

def judge(input: String, got: Bool, want: Bool, rest: List<String>) -> List<String>:
  +said = show_bool(got)
  +meant = show_bool(want)
  keep(input ++ ": code says " ++ said ++ ", model says " ++ meant, Bool.not(String.eq(said, meant)), rest)

def close_disagreements(+tree: Ups, +leases: Ups, rows: List<CloseRow>) -> List<String>:
  match rows:
    case Nil{}:
      []
    case Con{CloseRow{+closer, +target, got}, rest}:
      judge(show_close(closer, target), got, refused(closer, tree, leases, target), close_disagreements(tree, leases, rest))

def sweep_disagreements(+tree: Ups, +leases: Ups, rows: List<SweepRow>) -> List<String>:
  match rows:
    case Nil{}:
      []
    case Con{SweepRow{+caller, +target, got}, rest}:
      judge(show_sweep(caller, target), got, swept(tree, leases, caller, target), sweep_disagreements(tree, leases, rest))

def close_inputs(rows: List<CloseRow>) -> List<String>:
  match rows:
    case Nil{}:
      []
    case Con{CloseRow{closer, target, _}, rest}:
      show_close(closer, target) <> close_inputs(rest)

def sweep_inputs(rows: List<SweepRow>) -> List<String>:
  match rows:
    case Nil{}:
      []
    case Con{SweepRow{caller, target, _}, rest}:
      show_sweep(caller, target) <> sweep_inputs(rest)

# The agents 0 .. n-1, from `from` up.
def agents_from(n: Nat, +from: Nat) -> List<Nat>:
  match n:
    case 0n:
      []
    case 1n+p:
      from <> agents_from(p, (1n + from : Nat))

def closes_by(+closer: Closer, targets: List<Nat>) -> List<String>:
  match targets:
    case Nil{}:
      []
    case Con{target, rest}:
      show_close(closer, target) <> closes_by(closer, rest)

def closes_by_agents(callers: List<Nat>, +count: Nat) -> List<String>:
  match callers:
    case Nil{}:
      []
    case Con{caller, rest}:
      List.append(&1, String, closes_by(CloserAgent{caller}, agents_from(count, 0n)), closes_by_agents(rest, count))

# The human, then every agent, each closing every agent.
def close_domain(tree: Ups) -> List<String>:
  +count = size(tree)
  List.append(&1, String, closes_by(CloserHuman{}, agents_from(count, 0n)), closes_by_agents(agents_from(count, 0n), count))

def sweeps_by(+caller: Nat, targets: List<Nat>) -> List<String>:
  match targets:
    case Nil{}:
      []
    case Con{target, rest}:
      show_sweep(caller, target) <> sweeps_by(caller, rest)

def sweeps_by_agents(callers: List<Nat>, +count: Nat) -> List<String>:
  match callers:
    case Nil{}:
      []
    case Con{caller, rest}:
      List.append(&1, String, sweeps_by(caller, agents_from(count, 0n)), sweeps_by_agents(rest, count))

# Every agent sweeping, over every agent.
def sweep_domain(tree: Ups) -> List<String>:
  +count = size(tree)
  sweeps_by_agents(agents_from(count, 0n), count)
