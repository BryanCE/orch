# The proofs of AgentStatesLaws.bend.
import Base
import ./AgentStates.bend as AgentStates
import ./AgentStatesLaws.bend as Laws

def Laws.agent_states_cover_domain():
  {==}

def Laws.agent_states_match_model():
  {==}

def Laws.agent_run_end_never_turn(state):
  match state:
    case AgentStates.AgentIdle{}:
      {==}
    case AgentStates.AgentWorking{}:
      {==}
    case AgentStates.AgentWaiting{}:
      {==}
    case AgentStates.AgentBlocked{}:
      {==}
    case AgentStates.AgentAsking{}:
      {==}
    case AgentStates.AgentDone{}:
      {==}
    case AgentStates.AgentError{}:
      {==}
    case AgentStates.AgentAborted{}:
      {==}
    case AgentStates.AgentExited{}:
      {==}
    case AgentStates.AgentUnknown{}:
      {==}

def Laws.agent_state_from_named(state):
  {==}

def Laws.agent_junk_is_unknown(shown):
  {==}

def Laws.agent_unknown_is_neither():
  {==}

def Laws.agent_idle_is_neither():
  {==}

def Laws.agent_asking_is_neither():
  {==}
