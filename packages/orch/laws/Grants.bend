# A human's consent to one exact action, as a state machine: the states `grant_states` in
# src/db/schema.ts reads, and the events the writers in src/store/grant-rows.ts apply. A human
# decides a request once; an approval is spent once. Expiry is the clock's, not a state: the view
# leaves it out on purpose, and a spend refuses an expired approval.
import Base

type GrantState is Data:
  GrantPending{}
  GrantApproved{}
  GrantDenied{}
  GrantSpent{}

type GrantEvent is Data:
  GrantApprove{}
  GrantDeny{}
  GrantSpend{}

# What one event did: the state it moved the request to, or refused.
type GrantStep is Data:
  GrantRefused{}
  GrantMoved{state: GrantState}

# One request driven to `from` by the real writers, then `event`, and what came of it.
type GrantRow is Data:
  GrantRow{from: GrantState, event: GrantEvent, step: GrantStep}

def from_pending(event: GrantEvent) -> GrantStep:
  match event:
    case GrantApprove{}:
      GrantMoved{GrantApproved{}}
    case GrantDeny{}:
      GrantMoved{GrantDenied{}}
    case GrantSpend{}:
      GrantRefused{}

def from_approved(event: GrantEvent) -> GrantStep:
  match event:
    case GrantSpend{}:
      GrantMoved{GrantSpent{}}
    case GrantApprove{}:
      GrantRefused{}
    case GrantDeny{}:
      GrantRefused{}

def step(state: GrantState, event: GrantEvent) -> GrantStep:
  match state:
    case GrantPending{}:
      from_pending(event)
    case GrantApproved{}:
      from_approved(event)
    case GrantDenied{}:
      GrantRefused{}
    case GrantSpent{}:
      GrantRefused{}

# Where a request stands after a step: the new state, or where it was when refused.
def settle(state: GrantState, result: GrantStep) -> GrantState:
  match result:
    case GrantMoved{next}:
      next
    case GrantRefused{}:
      state

def is_spend(result: GrantStep) -> Nat:
  match result:
    case GrantMoved{next}:
      match next:
        case GrantSpent{}:
          1n
        case _:
          0n
    case GrantRefused{}:
      0n

# How many of `events` spend the request, starting from `state`. The events come first: they are
# what shrinks, which is how Bend sees the recursion end.
def spends(events: List<GrantEvent>, +state: GrantState) -> Nat:
  match events:
    case Nil{}:
      0n
    case Con{event, rest}:
      +result = step(state, event)
      Nat.add(is_spend(result), spends(rest, settle(state, result)))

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

def show_event(event: GrantEvent) -> String:
  match event:
    case GrantApprove{}:
      "approve"
    case GrantDeny{}:
      "deny"
    case GrantSpend{}:
      "spend"

def show_step(result: GrantStep) -> String:
  match result:
    case GrantRefused{}:
      "refused"
    case GrantMoved{state}:
      show_state(state)

def show_input(from: GrantState, event: GrantEvent) -> String:
  show_state(from) ++ " + " ++ show_event(event)

def keep(+line: String, differs: Bool, rest: List<String>) -> List<String>:
  match differs:
    case True{}:
      line <> rest
    case False{}:
      rest

def check_row(+from: GrantState, +event: GrantEvent, got_step: GrantStep, rest: List<String>) -> List<String>:
  +want = show_step(step(from, event))
  +got = show_step(got_step)
  keep(show_input(from, event) ++ ": code says " ++ got ++ ", model says " ++ want, Bool.not(String.eq(got, want)), rest)

def disagreements(rows: List<GrantRow>) -> List<String>:
  match rows:
    case Nil{}:
      []
    case Con{GrantRow{from, event, got_step}, rest}:
      check_row(from, event, got_step, disagreements(rest))

def inputs(rows: List<GrantRow>) -> List<String>:
  match rows:
    case Nil{}:
      []
    case Con{GrantRow{from, event, _}, rest}:
      show_input(from, event) <> inputs(rest)

def events() -> List<GrantEvent>:
  [GrantApprove{}, GrantDeny{}, GrantSpend{}]

def domain_events(+from: GrantState, xs: List<GrantEvent>) -> List<String>:
  match xs:
    case Nil{}:
      []
    case Con{event, rest}:
      show_input(from, event) <> domain_events(from, rest)

def domain_states(xs: List<GrantState>) -> List<String>:
  match xs:
    case Nil{}:
      []
    case Con{from, rest}:
      List.append(&1, String, domain_events(from, events()), domain_states(rest))

# Every state, each met by every event.
def domain() -> List<String>:
  domain_states([GrantPending{}, GrantApproved{}, GrantDenied{}, GrantSpent{}])
