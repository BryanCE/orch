# The laws of tampering: garm refuses a history it did not seal or that falls behind its mark, and
# a spent approval never passes again, whatever was done to the history.
import Base
import ./Rollback.bend as Rollback
import ./RollbackFacts.bend as Facts

# A history cut short or copied back is refused.
law cut_history_is_refused:
  {Rollback.opens(Rollback.CutTail{}) == False{} : Bool}

law copied_back_history_is_refused:
  {Rollback.opens(Rollback.CopyBack{}) == False{} : Bool}

law deleted_history_is_refused:
  {Rollback.opens(Rollback.Deleted{}) == False{} : Bool}

# A line garm did not seal, written by anything else, is refused.
law forged_line_is_refused:
  {Rollback.opens(Rollback.Forged{}) == False{} : Bool}

law rollback_covers_domain:
  {Rollback.rollback_inputs(Facts.rollback_rows()) == Rollback.rollback_domain() : List<String>}

# The real history does as the model says under every tamper, and no spent approval passes again.
law rollback_matches_model:
  {Rollback.rollback_disagreements(Facts.rollback_rows()) == [] : List<String>}
