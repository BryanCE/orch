# A human's consent to one exact action: the `grant_states` view in src/db/schema.ts, and the
# writers in src/store/grant-rows.ts that drive a request: approve, then spend, then deny.
import Base

type GrantState is Data:
  GrantPending{}
  GrantApproved{}
  GrantDenied{}
  GrantSpent{}

# What driving the writers did: the view's state, or the spend refused.
type GrantOutcome is Data:
  GrantRefused{}
  GrantIn{state: GrantState}

# One request: which writers were asked to act on it, in the order approve, spend, deny, and
# what came of it.
type GrantRow is Data:
  GrantRow{approve: Bool, spend: Bool, deny: Bool, outcome: GrantOutcome}

def or_approved(approved: Bool) -> GrantState:
  match approved:
    case True{}:
      GrantApproved{}
    case False{}:
      GrantPending{}

def or_denied(denied: Bool, approved: Bool) -> GrantState:
  match denied:
    case True{}:
      GrantDenied{}
    case False{}:
      or_approved(approved)

# The CASE of `grant_states`: a spend, then a denial, then an approval decides.
def grant_state(approved: Bool, spent: Bool, denied: Bool) -> GrantState:
  match spent:
    case True{}:
      GrantSpent{}
    case False{}:
      or_denied(denied, approved)

# spendGrant spends only an approved, unspent, undenied request; at its turn nothing has denied
# it yet, so it spends exactly when the request was approved.
def spent_outcome(approved: Bool, denied: Bool) -> GrantOutcome:
  match approved:
    case True{}:
      GrantIn{GrantSpent{}}
    case False{}:
      GrantRefused{}

def grant_outcome(approved: Bool, spend: Bool, denied: Bool) -> GrantOutcome:
  match spend:
    case True{}:
      spent_outcome(approved, denied)
    case False{}:
      GrantIn{or_denied(denied, approved)}

def show_state(state: GrantState) -> String:
  match state:
    case GrantPending{}:
      "pending"
    case GrantApproved{}:
      "approved"
    case GrantDenied{}:
      "denied"
    case GrantSpent{}:
      "spent"

def show_outcome(outcome: GrantOutcome) -> String:
  match outcome:
    case GrantRefused{}:
      "spend refused"
    case GrantIn{state}:
      show_state(state)

def yes_no(b: Bool) -> String:
  match b:
    case True{}:
      "yes"
    case False{}:
      "no"

def show_input(approve: Bool, spend: Bool, deny: Bool) -> String:
  "approve=" ++ yes_no(approve) ++ " spend=" ++ yes_no(spend) ++ " deny=" ++ yes_no(deny)

def keep(+line: String, differs: Bool, rest: List<String>) -> List<String>:
  match differs:
    case True{}:
      line <> rest
    case False{}:
      rest

def check_row(+approve: Bool, +spend: Bool, +deny: Bool, outcome: GrantOutcome, rest: List<String>) -> List<String>:
  +want = show_outcome(grant_outcome(approve, spend, deny))
  +got = show_outcome(outcome)
  keep(show_input(approve, spend, deny) ++ ": code says " ++ got ++ ", model says " ++ want, Bool.not(String.eq(got, want)), rest)

def disagreements(rows: List<GrantRow>) -> List<String>:
  match rows:
    case Nil{}:
      []
    case Con{GrantRow{approve, spend, deny, outcome}, rest}:
      check_row(approve, spend, deny, outcome, disagreements(rest))

def inputs(rows: List<GrantRow>) -> List<String>:
  match rows:
    case Nil{}:
      []
    case Con{GrantRow{approve, spend, deny, _}, rest}:
      show_input(approve, spend, deny) <> inputs(rest)

def domain_deny(+approve: Bool, +spend: Bool, xs: List<Bool>) -> List<String>:
  match xs:
    case Nil{}:
      []
    case Con{deny, rest}:
      show_input(approve, spend, deny) <> domain_deny(approve, spend, rest)

def domain_spend(+approve: Bool, xs: List<Bool>) -> List<String>:
  match xs:
    case Nil{}:
      []
    case Con{spend, rest}:
      List.append(&1, String, domain_deny(approve, spend, [False{}, True{}]), domain_spend(approve, rest))

def domain_approve(xs: List<Bool>) -> List<String>:
  match xs:
    case Nil{}:
      []
    case Con{approve, rest}:
      List.append(&1, String, domain_spend(approve, [False{}, True{}]), domain_approve(rest))

# Approve outermost, then spend, then deny, each no before yes.
def domain() -> List<String>:
  domain_approve([False{}, True{}])
