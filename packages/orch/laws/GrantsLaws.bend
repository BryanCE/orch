# The laws of consent: the grant writers move a request exactly as Grants.bend's state machine
# does, from every state on every event, and the machine has the properties below.
import Base
import ./Grants.bend as Grants
import ./GrantsFacts.bend as Facts

law grants_cover_domain:
  {Grants.inputs(Facts.grant_rows()) == Grants.domain() : List<String>}

law grants_match_model:
  {Grants.disagreements(Facts.grant_rows()) == [] : List<String>}

# Denied and spent are terminal: nothing moves them.
law grant_denied_is_final:
  for event: Grants.GrantEvent
  {Grants.step(Grants.GrantDenied{}, event) == Grants.GrantRefused{} : Grants.GrantStep}

law grant_spent_is_final:
  for event: Grants.GrantEvent
  {Grants.step(Grants.GrantSpent{}, event) == Grants.GrantRefused{} : Grants.GrantStep}

# A human decides a request once: an approved request is never approved or denied again.
law grant_approved_not_redecided:
  {Grants.step(Grants.GrantApproved{}, Grants.GrantDeny{}) == Grants.GrantRefused{} : Grants.GrantStep}

# Nothing spends a request no human approved.
law grant_spend_needs_approval:
  {Grants.step(Grants.GrantPending{}, Grants.GrantSpend{}) == Grants.GrantRefused{} : Grants.GrantStep}

# Single use: once spent or denied, no sequence of events ever spends the request again.
law grant_spent_never_spends:
  for events: List<Grants.GrantEvent>
  {Grants.spends(events, Grants.GrantSpent{}) == 0n : Nat}

law grant_denied_never_spends:
  for events: List<Grants.GrantEvent>
  {Grants.spends(events, Grants.GrantDenied{}) == 0n : Nat}
