# An agent's state, as src/agent-state.ts reads one: the vocabulary, the normalizer
# `agentStateFrom`, and the predicates `isRunEndState` and `isTurnState`.
import Base

type AgentState is Data:
  AgentIdle{}
  AgentWorking{}
  AgentWaiting{}
  AgentBlocked{}
  AgentAsking{}
  AgentDone{}
  AgentError{}
  AgentAborted{}
  AgentExited{}
  AgentUnknown{}

# A value handed to the code: one of the states, or a value that names none, shown as it is.
type AgentInput is Data:
  AgentNamed{state: AgentState}
  AgentJunk{shown: String}

# One input, and what the three functions answered for it.
type AgentRow is Data:
  AgentRow{input: AgentInput, state: AgentState, run_end: Bool, turn: Bool}

def agent_state_from(input: AgentInput) -> AgentState:
  match input:
    case AgentNamed{state}:
      state
    case AgentJunk{_}:
      AgentUnknown{}

# A run has settled in these, whether or not its report landed.
def is_run_end(state: AgentState) -> Bool:
  match state:
    case AgentDone{}:
      True{}
    case AgentError{}:
      True{}
    case AgentAborted{}:
      True{}
    case AgentExited{}:
      True{}
    case _:
      False{}

# An agent is inside a turn, which an abort ends, in these.
def is_turn(state: AgentState) -> Bool:
  match state:
    case AgentWorking{}:
      True{}
    case AgentWaiting{}:
      True{}
    case AgentBlocked{}:
      True{}
    case _:
      False{}

def show_state(state: AgentState) -> String:
  match state:
    case AgentIdle{}:
      "idle"
    case AgentWorking{}:
      "working"
    case AgentWaiting{}:
      "waiting"
    case AgentBlocked{}:
      "blocked"
    case AgentAsking{}:
      "asking"
    case AgentDone{}:
      "done"
    case AgentError{}:
      "error"
    case AgentAborted{}:
      "aborted"
    case AgentExited{}:
      "exited"
    case AgentUnknown{}:
      "unknown"

def show_input(input: AgentInput) -> String:
  match input:
    case AgentNamed{state}:
      show_state(state)
    case AgentJunk{shown}:
      "junk " ++ shown

def yes_no(b: Bool) -> String:
  match b:
    case True{}:
      "yes"
    case False{}:
      "no"

# What one row answered, or what the model answers for it, as a line.
def show_answer(state: AgentState, run_end: Bool, turn: Bool) -> String:
  show_state(state) ++ " run_end=" ++ yes_no(run_end) ++ " turn=" ++ yes_no(turn)

# The model's answer for an input. The predicates take the raw value, and a value that names no
# state is neither, which is what the normalized `unknown` answers too.
def model_answer(+input: AgentInput) -> String:
  +state = agent_state_from(input)
  show_answer(state, is_run_end(state), is_turn(state))

def keep(+line: String, differs: Bool, rest: List<String>) -> List<String>:
  match differs:
    case True{}:
      line <> rest
    case False{}:
      rest

def check_row(+input: AgentInput, state: AgentState, run_end: Bool, turn: Bool, rest: List<String>) -> List<String>:
  +want = model_answer(input)
  +got = show_answer(state, run_end, turn)
  keep(show_input(input) ++ ": code says " ++ got ++ ", model says " ++ want, Bool.not(String.eq(got, want)), rest)

def disagreements(rows: List<AgentRow>) -> List<String>:
  match rows:
    case Nil{}:
      []
    case Con{AgentRow{input, state, run_end, turn}, rest}:
      check_row(input, state, run_end, turn, disagreements(rest))

def inputs(rows: List<AgentRow>) -> List<String>:
  match rows:
    case Nil{}:
      []
    case Con{AgentRow{input, _, _, _}, rest}:
      show_input(input) <> inputs(rest)

# The inputs the extractor must try, in its order: every state, then the junk it probes with.
def domain() -> List<String>:
  ["idle", "working", "waiting", "blocked", "asking", "done", "error", "aborted", "exited", "unknown",
   "junk \"\"", "junk \"Idle\"", "junk \"done \"", "junk \"running\"", "junk null", "junk 0", "junk undefined"]
