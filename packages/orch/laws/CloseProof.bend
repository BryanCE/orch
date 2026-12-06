# The proofs of CloseLaws.bend.
import Base
import ./Close.bend as Close
import ./CloseLaws.bend as Laws

# Every Nat equals itself, as `Nat.is_eq` answers it.
def eq_refl(a: Nat) -> {True{} == Nat.is_eq(a, a) : Bool}:
  match a:
    case 0n:
      {==}
    case 1n+p:
      eq_refl(p)

def Laws.closes_cover_domain():
  {==}

def Laws.closes_match_model():
  {==}

def Laws.sweeps_cover_domain():
  {==}

def Laws.sweeps_match_model():
  {==}

def Laws.human_close_never_refused(tree, leases, agent):
  {==}

def Laws.agent_may_close_itself(tree, leases, agent):
  %eq_refl(agent) : {Bool.not(Bool.or(_, Bool.or(Close.descends(Close.size(tree), tree, agent, agent), Close.held_by(Close.lookup(leases, agent), agent)))) == False{} : Bool}
  {==}

def Laws.sweep_never_takes_the_caller(tree, leases, agent):
  %eq_refl(agent) : {Bool.and(Bool.not(_), Close.owns(tree, leases, agent, agent)) == False{} : Bool}
  {==}
