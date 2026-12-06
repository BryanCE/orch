# The proofs of CallersLaws.bend.
import Base
import ./Callers.bend as Callers
import ./CallersLaws.bend as Laws

def Laws.callers_cover_domain():
  {==}

def Laws.callers_match_model():
  {==}

def operator_unlaunched(session: Callers.Session, process: Callers.ProcessRow) -> {Callers.is_operator(Callers.unlaunched(session, process)) == Bool.and(Callers.no_session(session), Callers.operator_row(process)) : Bool}:
  match session process:
    case Callers.SessionNone{} Callers.ProcOperator{}:
      {==}
    case Callers.SessionNone{} Callers.ProcSession{}:
      {==}
    case Callers.SessionNone{} Callers.ProcAgent{}:
      {==}
    case Callers.SessionNone{} Callers.ProcNone{}:
      {==}
    case Callers.SessionOwn{} _:
      {==}
    case Callers.SessionOther{} _:
      {==}

def operator_claimed(session: Callers.Session) -> {Callers.is_operator(Callers.claimed(session)) == False{} : Bool}:
  match session:
    case Callers.SessionNone{}:
      {==}
    case Callers.SessionOwn{}:
      {==}
    case Callers.SessionOther{}:
      {==}

def Laws.operator_is_proven(launch, session, process):
  match launch:
    case Callers.LaunchNone{}:
      operator_unlaunched(session, process)
    case Callers.LaunchClaimed{}:
      operator_claimed(session)
    case Callers.LaunchUnclaimed{}:
      {==}
    case Callers.LaunchUnknown{}:
      {==}

def Laws.operator_never_by_default(launch, session):
  match launch session:
    case Callers.LaunchNone{} Callers.SessionNone{}:
      {==}
    case Callers.LaunchNone{} Callers.SessionOwn{}:
      {==}
    case Callers.LaunchNone{} Callers.SessionOther{}:
      {==}
    case Callers.LaunchClaimed{} s:
      operator_claimed(s)
    case Callers.LaunchUnclaimed{} _:
      {==}
    case Callers.LaunchUnknown{} _:
      {==}

def Laws.launch_needs_its_claim(session, process):
  {==}

def Laws.launch_needs_its_token(process):
  {==}

def Laws.registrations_cover_domain():
  {==}

def Laws.registrations_match_model():
  {==}

def Laws.registering_never_fails(prior):
  match prior:
    case Callers.PriorNone{}:
      {==}
    case Callers.PriorLive{}:
      {==}
    case Callers.PriorEnded{}:
      {==}
