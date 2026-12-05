# The proofs of TasksLaws.bend.
import Base
import ./Tasks.bend as Tasks
import ./TasksLaws.bend as Laws

def Laws.task_states_cover_domain():
  {==}

def Laws.task_states_match_model():
  {==}

def Laws.task_cancel_wins(gone, attempt):
  {==}

def Laws.task_live_scope_follows_attempt(attempt):
  match attempt:
    case Tasks.NoAttempt{}:
      {==}
    case Tasks.OpenAttempt{}:
      {==}
    case Tasks.ClosedAttempt{outcome}:
      match outcome:
        case Tasks.OutcomeDone{}:
          {==}
        case Tasks.OutcomeFailed{}:
          {==}

def Laws.task_done_is_final(gone):
  {==}
