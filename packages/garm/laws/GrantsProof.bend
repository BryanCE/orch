# The proofs of GrantsLaws.bend.
import Base
import ./Grants.bend as Grants
import ./GrantsLaws.bend as Laws

def Laws.grants_cover_domain():
  {==}

def Laws.grants_match_model():
  {==}

def Laws.grant_denied_is_final(event):
  {==}

def Laws.grant_spent_is_final(event):
  {==}

def Laws.grant_approved_not_redecided():
  {==}

def Laws.grant_spend_needs_approval():
  {==}

# Induction on the events: each one is refused, so the request stays spent and adds no spend.
def Laws.grant_spent_never_spends(events):
  match events:
    case Nil{}:
      {==}
    case Con{event, rest}:
      Laws.grant_spent_never_spends(rest)

def Laws.grant_denied_never_spends(events):
  match events:
    case Nil{}:
      {==}
    case Con{event, rest}:
      Laws.grant_denied_never_spends(rest)
