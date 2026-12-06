# The laws of close authority: refuseClose and sweeps answer what Close.bend answers over the
# fixture's every pair of agents, and the model keeps the human's and the caller's guarantees.
import Base
import ./Close.bend as Close
import ./CloseFacts.bend as Facts

law closes_cover_domain:
  {Close.close_inputs(Facts.close_rows()) == Close.close_domain(Facts.close_tree()) : List<String>}

law closes_match_model:
  {Close.close_disagreements(Facts.close_tree(), Facts.close_leases(), Facts.close_rows()) == [] : List<String>}

law sweeps_cover_domain:
  {Close.sweep_inputs(Facts.sweep_rows()) == Close.sweep_domain(Facts.close_tree()) : List<String>}

law sweeps_match_model:
  {Close.sweep_disagreements(Facts.close_tree(), Facts.close_leases(), Facts.sweep_rows()) == [] : List<String>}

# The human's close is never refused, whatever the agent and whoever owns it.
law human_close_never_refused:
  for tree: Close.Ups
  for leases: Close.Ups
  for agent: Nat
  {Close.refused(Close.CloserHuman{}, tree, leases, agent) == False{} : Bool}

# An agent may always end itself.
law agent_may_close_itself:
  for +tree: Close.Ups
  for leases: Close.Ups
  for +agent: Nat
  {Close.refused(Close.CloserAgent{agent}, tree, leases, agent) == False{} : Bool}

# `close --all` never takes the agent that ran it.
law sweep_never_takes_the_caller:
  for +tree: Close.Ups
  for leases: Close.Ups
  for +agent: Nat
  {Close.swept(tree, leases, agent, agent) == False{} : Bool}
