# The laws of an agent's state: src/agent-state.ts answers what AgentStates.bend answers for
# every state and every junk value probed, and the model has the properties below.
import Base
import ./AgentStates.bend as AgentStates
import ./AgentStatesFacts.bend as Facts

law agent_states_cover_domain:
  {AgentStates.inputs(Facts.agent_state_rows()) == AgentStates.domain() : List<String>}

law agent_states_match_model:
  {AgentStates.disagreements(Facts.agent_state_rows()) == [] : List<String>}

# No state is both a run end and a turn state: an abort never meets a settled run.
law agent_run_end_never_turn:
  for state: AgentStates.AgentState
  {Bool.and(AgentStates.is_run_end(state), AgentStates.is_turn(state)) == False{} : Bool}

# Normalizing a state gives the state back.
law agent_state_from_named:
  for state: AgentStates.AgentState
  {AgentStates.agent_state_from(AgentStates.AgentNamed{state}) == state : AgentStates.AgentState}

# A value that names no state is `unknown`, which is neither a run end nor a turn state.
law agent_junk_is_unknown:
  for shown: String
  {AgentStates.agent_state_from(AgentStates.AgentJunk{shown}) == AgentStates.AgentUnknown{} : AgentStates.AgentState}

law agent_unknown_is_neither:
  {Bool.or(AgentStates.is_run_end(AgentStates.AgentUnknown{}), AgentStates.is_turn(AgentStates.AgentUnknown{})) == False{} : Bool}

# An idle or asking agent is neither settled nor inside a turn.
law agent_idle_is_neither:
  {Bool.or(AgentStates.is_run_end(AgentStates.AgentIdle{}), AgentStates.is_turn(AgentStates.AgentIdle{})) == False{} : Bool}

law agent_asking_is_neither:
  {Bool.or(AgentStates.is_run_end(AgentStates.AgentAsking{}), AgentStates.is_turn(AgentStates.AgentAsking{})) == False{} : Bool}
