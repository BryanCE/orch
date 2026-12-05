# The laws of consent: the grant writers and `grant_states` answer what Grants.bend answers for
# every order of approve, spend and deny, and the model has the properties below.
import Base
import ./Grants.bend as Grants
import ./GrantsFacts.bend as Facts

law grants_cover_domain:
  {Grants.inputs(Facts.grant_rows()) == Grants.domain() : List<String>}

law grants_match_model:
  {Grants.disagreements(Facts.grant_rows()) == [] : List<String>}

# A spent grant reads spent, whatever else holds: a denial after the spend changes nothing.
law grant_spent_wins:
  for approved: Bool
  for denied: Bool
  {Grants.grant_state(approved, True{}, denied) == Grants.GrantSpent{} : Grants.GrantState}

# An unspent denied grant reads denied, approved or not.
law grant_denial_over_approval:
  for approved: Bool
  {Grants.grant_state(approved, False{}, True{}) == Grants.GrantDenied{} : Grants.GrantState}

# A request nothing has answered is pending.
law grant_untouched_is_pending:
  {Grants.grant_state(False{}, False{}, False{}) == Grants.GrantPending{} : Grants.GrantState}

# Nothing spends a grant no human approved.
law grant_spend_needs_approval:
  for denied: Bool
  {Grants.grant_outcome(False{}, True{}, denied) == Grants.GrantRefused{} : Grants.GrantOutcome}
