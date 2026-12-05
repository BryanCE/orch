# The laws of a task's state: `task_states` in src/db/schema.ts answers what Tasks.bend's model
# answers, for every input it can meet, and the model has the properties below.
import Base
import ./Tasks.bend as Tasks
import ./TasksFacts.bend as Facts

# The extractor built a task for every input the view can meet, in the model's order.
law task_states_cover_domain:
  {Tasks.inputs(Facts.task_rows()) == Tasks.domain() : List<String>}

# `task_states` answers what the model answers, for every one of them.
law task_states_match_model:
  {Tasks.disagreements(Facts.task_rows()) == [] : List<String>}

# A cancelled task is cancelled, whatever its scope and attempts.
law task_cancel_wins:
  for gone: Bool
  for attempt: Tasks.Attempt
  {Tasks.task_state(True{}, gone, attempt) == Tasks.Cancelled{} : Tasks.TaskState}

# While a task's scope has a live agent, its state is its latest attempt's: never unrunnable.
law task_live_scope_follows_attempt:
  for attempt: Tasks.Attempt
  {Tasks.task_state(False{}, False{}, attempt) == Tasks.attempt_state(attempt) : Tasks.TaskState}

# A done task stays done when its scope goes.
law task_done_is_final:
  for gone: Bool
  {Tasks.task_state(False{}, gone, Tasks.ClosedAttempt{Tasks.OutcomeDone{}}) == Tasks.Settled{Tasks.OutcomeDone{}} : Tasks.TaskState}
