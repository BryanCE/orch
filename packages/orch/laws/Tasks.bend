# A task's state, as the `task_states` view in src/db/schema.ts derives it from its rows.
import Base

# Where a task may run. The view asks each scope the same question: is any agent in it still
# alive? The model takes the answer, `gone`, and so ignores which scope asked it.
type Scope is Data:
  ScopeAgent{}
  ScopePack{}
  ScopeSpace{}

type Outcome is Data:
  OutcomeDone{}
  OutcomeFailed{}

# The task's latest attempt.
type Attempt is Data:
  NoAttempt{}
  OpenAttempt{}
  ClosedAttempt{outcome: Outcome}

type TaskState is Data:
  Cancelled{}
  Unrunnable{}
  Queued{}
  Claimed{}
  Settled{outcome: Outcome}

# One task the extractor built in a real store, and the state the view read back for it.
type TaskRow is Data:
  TaskRow{cancelled: Bool, scope: Scope, gone: Bool, attempt: Attempt, state: TaskState}

# A task nothing can claim is unrunnable once its scope is gone: no attempt, an open one, or a
# failed one. A done task stays done.
def or_gone(gone: Bool, state: TaskState) -> TaskState:
  match gone:
    case True{}:
      Unrunnable{}
    case False{}:
      state

def by_attempt(gone: Bool, attempt: Attempt) -> TaskState:
  match attempt:
    case NoAttempt{}:
      or_gone(gone, Queued{})
    case OpenAttempt{}:
      or_gone(gone, Claimed{})
    case ClosedAttempt{outcome}:
      match outcome:
        case OutcomeDone{}:
          Settled{OutcomeDone{}}
        case OutcomeFailed{}:
          or_gone(gone, Settled{OutcomeFailed{}})

# The CASE of `task_states`: cancellation wins over everything.
def task_state(cancelled: Bool, gone: Bool, attempt: Attempt) -> TaskState:
  match cancelled:
    case True{}:
      Cancelled{}
    case False{}:
      by_attempt(gone, attempt)

# The state a task reaches when its scope is alive: its attempt's, and nothing else's.
def attempt_state(attempt: Attempt) -> TaskState:
  match attempt:
    case NoAttempt{}:
      Queued{}
    case OpenAttempt{}:
      Claimed{}
    case ClosedAttempt{outcome}:
      Settled{outcome}

def yes_no(b: Bool) -> String:
  match b:
    case True{}:
      "yes"
    case False{}:
      "no"

def show_scope(scope: Scope) -> String:
  match scope:
    case ScopeAgent{}:
      "agent"
    case ScopePack{}:
      "pack"
    case ScopeSpace{}:
      "space"

def show_outcome(outcome: Outcome) -> String:
  match outcome:
    case OutcomeDone{}:
      "done"
    case OutcomeFailed{}:
      "failed"

def show_attempt(attempt: Attempt) -> String:
  match attempt:
    case NoAttempt{}:
      "none"
    case OpenAttempt{}:
      "open"
    case ClosedAttempt{outcome}:
      show_outcome(outcome)

# A state as the view spells it.
def show_state(state: TaskState) -> String:
  match state:
    case Cancelled{}:
      "cancelled"
    case Unrunnable{}:
      "unrunnable"
    case Queued{}:
      "queued"
    case Claimed{}:
      "claimed"
    case Settled{outcome}:
      show_outcome(outcome)

# One input to the view, as a line.
def show_input(cancelled: Bool, scope: Scope, gone: Bool, attempt: Attempt) -> String:
  "cancelled=" ++ yes_no(cancelled) ++ " scope=" ++ show_scope(scope) ++ " gone=" ++ yes_no(gone) ++ " attempt=" ++ show_attempt(attempt)

def keep(+line: String, differs: Bool, rest: List<String>) -> List<String>:
  match differs:
    case True{}:
      line <> rest
    case False{}:
      rest

def check_row(+cancelled: Bool, +scope: Scope, +gone: Bool, +attempt: Attempt, +state: TaskState, rest: List<String>) -> List<String>:
  +want = show_state(task_state(cancelled, gone, attempt))
  +got = show_state(state)
  line = show_input(cancelled, scope, gone, attempt) ++ ": view says " ++ got ++ ", model says " ++ want
  keep(line, Bool.not(String.eq(got, want)), rest)

# The rows where the view and the model disagree, each as a line naming both answers.
def disagreements(rows: List<TaskRow>) -> List<String>:
  match rows:
    case Nil{}:
      []
    case Con{TaskRow{cancelled, scope, gone, attempt, state}, rest}:
      check_row(cancelled, scope, gone, attempt, state, disagreements(rest))

# The inputs the extractor tried, in its order.
def inputs(rows: List<TaskRow>) -> List<String>:
  match rows:
    case Nil{}:
      []
    case Con{TaskRow{cancelled, scope, gone, attempt, _}, rest}:
      show_input(cancelled, scope, gone, attempt) <> inputs(rest)

def attempts() -> List<Attempt>:
  [NoAttempt{}, OpenAttempt{}, ClosedAttempt{OutcomeDone{}}, ClosedAttempt{OutcomeFailed{}}]

def domain_attempts(+cancelled: Bool, +scope: Scope, +gone: Bool, xs: List<Attempt>) -> List<String>:
  match xs:
    case Nil{}:
      []
    case Con{attempt, rest}:
      show_input(cancelled, scope, gone, attempt) <> domain_attempts(cancelled, scope, gone, rest)

def domain_gone(+cancelled: Bool, +scope: Scope, xs: List<Bool>) -> List<String>:
  match xs:
    case Nil{}:
      []
    case Con{gone, rest}:
      List.append(&1, String, domain_attempts(cancelled, scope, gone, attempts()), domain_gone(cancelled, scope, rest))

def domain_scope(+cancelled: Bool, xs: List<Scope>) -> List<String>:
  match xs:
    case Nil{}:
      []
    case Con{scope, rest}:
      List.append(&1, String, domain_gone(cancelled, scope, [False{}, True{}]), domain_scope(cancelled, rest))

def domain_cancelled(xs: List<Bool>) -> List<String>:
  match xs:
    case Nil{}:
      []
    case Con{cancelled, rest}:
      List.append(&1, String, domain_scope(cancelled, [ScopeAgent{}, ScopePack{}, ScopeSpace{}]), domain_cancelled(rest))

# Every input the view can meet: cancelled or not, each scope alive or gone, each attempt.
def domain() -> List<String>:
  domain_cancelled([False{}, True{}])
